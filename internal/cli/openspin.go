package cli

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/cache"
	"github.com/ironsheep/PNut-Fusion/internal/cli/cmdline"
	"github.com/ironsheep/PNut-Fusion/internal/cli/openspinargs"
	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/p1/program"
	"github.com/ironsheep/PNut-Fusion/internal/p1/unused"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// The texts of a run under --openspin, which speaks as OpenSpin's driver
// does, in OpenSpin's two-line banner, under the name the command was invoked
// as.
func openSpinTitle(program string) string {
	return "Propeller Spin/PASM Compiler '" + program + "' (c) 2026 Iron Sheep Productions, LLC, Parallax Inc."
}

// openSpinUsage is the command line the usage text shows, for program.
func openSpinUsage(program string) string { return program + " " + cmdline.OpenSpinWord }

// runOpenSpin carries out a command line given --openspin: args, the
// arguments less the words that choose the target, read as OpenSpin's driver
// reads them (package openspinargs). Its messages, their streams and its exit
// codes are the driver's. Every line ends with LF.
func runOpenSpin(args []string, env Env) int {
	out := printer(env.Stdout)
	banner := func() {
		out(openSpinTitle(env.program()) + "\n")
		out("Version " + env.Version + " Compiled on " + buildDate(env.Built) + "\n")
	}
	usage := func() int {
		banner()
		_, _ = io.WriteString(env.Stderr, openspinargs.Usage(openSpinUsage(env.program())))
		return 1
	}

	cfg, err := openspinargs.Parse(args)
	if err == nil {
		err = cfg.Resolve(func(name string) bool { return existsIn(env.WorkDir, name) })
	}
	if ext, ok := errors.AsType[*openspinargs.ExtensionError](err); ok {
		out(ext.Error() + "\n")
		return usage()
	}
	if err != nil {
		return usage()
	}
	if !cfg.Quiet {
		banner()
		out("Compiling...\n" + cfg.Input + "\n")
	}
	var defines preproc.Defs
	if cfg.Preprocess {
		given, err := openspinargs.Defines(args, cfg.AltPreprocess)
		if err != nil {
			return usage()
		}
		var names []string
		value := "1"
		for _, d := range given {
			names, value = append(names, d.Name), d.Value
		}
		defines = p1Defines(names, value)
	}
	return compileOpenSpin(cfg, defines, env)
}

// compileOpenSpin compiles the program cfg names, as OpenSpin's driver does
// once its command line is read (OpenSpin d1991aa openspin.cpp:426-473,
// CompileSpin.cpp:599-741): every line on stdout but the preprocessor's
// messages, which go to stderr. It returns the exit code: 0 for an image
// written, or for a compile of -t, -f or -s that succeeds, 1 for an error or
// an image that cannot be written, and OpenSpin's own code for too many files.
// -t, -f and -s compile the program and write no image. -f then lists the
// files the compile read (fileList). OpenSpin exits 1 from all three, and -f
// lists nothing, since the driver takes the missing image for a failed compile
// (ledger entry 2). -s prints the top object's symbols after the compile; -v,
// when the run is not quiet, prints the top object's listing after them, and -d
// with it the documentation, none of which a compile of DAT blocks alone has.
//
// -u compiles the program twice, the second time without the methods and
// objects the first shows to be unused (package unused), and prints what it
// left out between "Done." and the program's size. The first compile says
// nothing of its walk, and the preprocessor's messages are printed once.
// -t, -f and -s with -u compile once, for no image, without the size check;
// -t prints the tree of that compile's walk, as it does without -u, where
// OpenSpin prints the top file alone (ledger entry 38).
//
// The object cache options work as on the unified command line, but for the
// modes that ask for another compile than a plain one (openSpinCacheMode); -v
// without -q says how the build used the cache, in a line of its own before
// "Done.".
func compileOpenSpin(cfg openspinargs.Config, defines preproc.Defs, env Env) int {
	workDir := workDirOf(env)
	c := cfg.Cache
	dir := absoluteIn(workDir, cmp.Or(c.Dir, defaultCacheDir))
	if c.Clear {
		if _, err := cache.Clear(dir); err != nil {
			printer(env.Stdout)("ERROR: " + err.Error() + "\n")
			return 1
		}
	}
	if c.Verify {
		return verifyOpenSpin(cfg, defines, env, workDir, dir)
	}
	return buildOpenSpin(cfg, defines, env, workDir, dir)
}

// printer returns a function that writes its text to w, unchecked, as the
// driver prints.
func printer(w io.Writer) func(string) {
	return func(s string) { _, _ = io.WriteString(w, s) }
}

// absoluteIn is the name made absolute against dir, unless it is absolute.
func absoluteIn(dir, name string) string {
	if filepath.IsAbs(name) {
		return name
	}
	return filepath.Join(dir, name)
}

// openSpinCacheMode is how a build of cfg uses the object cache. -v, -s and
// -d ask for a report of the compile itself, so the objects are compiled, and
// kept; -u compiles the program twice, and -c makes objects no program links,
// so neither uses the cache.
func openSpinCacheMode(cfg openspinargs.Config) cacheMode {
	switch cfg.CacheUse() {
	case openspinargs.CacheUnused:
		if cfg.Unused {
			return cacheMode{option: "-u", why: whyCompilesTwice}
		}
		return cacheMode{option: "-c", why: whyLinksNothing}
	case openspinargs.CacheWritesThrough:
		option := "-d"
		if cfg.Verbose {
			option = "-v"
		} else if cfg.Symbols {
			option = "-s"
		}
		return cacheMode{option: option, why: whyAsksForObjects, writes: true}
	}
	return cacheMode{}
}

// buildOpenSpin is compileOpenSpin once the cache folder, dir, is cleared if
// asked: the build itself, in the folder workDir.
func buildOpenSpin(cfg openspinargs.Config, defines preproc.Defs, env Env, workDir, dir string) int {
	out := printer(env.Stdout)
	var (
		store *cache.Store
		mode  cacheMode
	)
	if cfg.Cache.On || cfg.Cache.Verify {
		if mode = openSpinCacheMode(cfg); mode.used() {
			var err error
			if store, err = cache.Open(dir); err != nil {
				out("ERROR: " + err.Error() + "\n")
				return 1
			}
		}
	}
	if cfg.Tree {
		out(cfg.Input + "\n")
	}
	pc := program.Config{
		Top:          cfg.Input,
		Files:        source.Tree{Root: workDir},
		Includes:     append(append([]string{}, cfg.Includes...), topFolder(cfg.Input)...),
		Defines:      defines,
		Preprocess:   preproc.OpenSpin(cfg.AltPreprocess),
		NoPreprocess: !cfg.Preprocess,
		EepromSize:   int(cfg.EepromSize),
		DatOnly:      cfg.DatOnly,
		Doc:          cfg.Doc,
		Lines:        env.InspectP1 != nil,

		// OpenSpin loads an object with children again after them.
		ReloadParents: true,
	}
	if store != nil {
		pc.Cache = &program.CacheOptions{Store: store, Version: env.Version, Now: nowOf(env), NoServe: !mode.reads()}
	}
	noImage := cfg.Tree || cfg.FileList || cfg.Symbols
	if !cfg.Quiet || cfg.Tree {
		pc.Reached = func(level int, file string) { out(treeLine(level, file)) }
	}
	var (
		res     *program.Result
		removal *unused.Report
		err     error
	)
	switch {
	case cfg.Unused && !noImage:
		res, removal, err = unused.Compile(pc)
	case cfg.Unused:
		pc.SkipSizeCheck = true
		res, err = program.Compile(pc)
	default:
		pc.Analysis = env.AnalysisP1
		res, err = program.Compile(pc)
	}
	for _, m := range res.Messages {
		_, _ = io.WriteString(env.Stderr, m.String()+"\n")
	}
	switch {
	case errors.Is(err, program.ErrStopped):
		return 1
	case errors.Is(err, source.ErrTooManyFiles):
		out(msgTooManyFiles + "\n")
		return exitTooManyFiles
	case err != nil:
		out(err.Error())
		if !strings.HasSuffix(err.Error(), "\n") {
			out("\n")
		}
		return 1
	}
	if env.InspectP1 != nil {
		env.InspectP1(res)
	}
	if cfg.Verbose && !cfg.Quiet && (cfg.Cache.On || cfg.Cache.Verify) {
		if line := cacheLine(store, mode); line != "" {
			out(line + "\n")
		}
	}
	if !cfg.Quiet {
		out("Done.\n")
	}
	image := res.Image
	if !noImage && !cfg.DatOnly && !cfg.Binary {
		if image, err = res.Eeprom(int(cfg.EepromSize)); err != nil {
			out("ERROR: " + err.Error() + "\n")
			return 1
		}
	}
	if removal != nil && !cfg.Quiet {
		out(strings.Join(removal.Lines(cfg.Verbose), "\n") + "\n")
	}
	if !noImage && !cfg.Quiet {
		out("Program size is " + strconv.Itoa(len(image)) + " bytes\n")
	}
	report := res.Top.Report
	if cfg.Symbols {
		out(string(report.Info.Symbols()))
	}
	if cfg.Verbose && !cfg.Quiet && !cfg.DatOnly {
		out(string(report.Listing.Lines()))
		if cfg.Doc {
			out(string(report.Documentation.Lines()))
		}
	}
	if noImage {
		if cfg.FileList {
			out(fileList(res.Opened, workDir))
		}
		return 0
	}
	if err := writeImage(workDir, cfg.Output, image); err != nil {
		out(msgUnwritable(cfg.Input, cfg.Output))
		return 1
	}
	return 0
}

// fileList is what -f prints of a compile that opened the files opened, in
// the folder workDir: each file once, in the order first opened, a line each,
// as OpenSpin's driver would list them (OpenSpin d1991aa openspin.cpp:446-464).
// The driver records a file found by its name as given by its real path, so a
// path in workDir is written relative to it, as the program's files are
// named: the list names the same files wherever the program's folder is. A
// file found in a folder of the search is named by that folder and its name,
// and one not found by its name, as OpenSpin records them.
func fileList(opened []string, workDir string) string {
	base := source.RealPath(workDir)
	var b strings.Builder
	seen := map[string]bool{}
	for _, p := range opened {
		if seen[p] {
			continue
		}
		seen[p] = true
		if filepath.IsAbs(p) {
			if rel, err := filepath.Rel(base, p); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				p = filepath.ToSlash(rel)
			}
		}
		b.WriteString(p + "\n")
	}
	return b.String()
}

// msgUnwritable is the line of a compile of top whose image cannot be written
// to the file output, in the form of OpenSpin's errors about a whole file.
func msgUnwritable(top, output string) string {
	return top + " : error : Unable to write output file " + output + "\n"
}

// nowOf is the time env's clock reports, or the zero time when it has none.
func nowOf(env Env) time.Time {
	if env.Clock == nil {
		return time.Time{}
	}
	return env.Clock()
}

// verifyOpenSpin is --cache-verify under --openspin: the build is made first
// with no cache, then with it, and the two must print the same and write the
// same image. The build with the cache is the one whose lines are printed and
// whose image is kept, and its exit code is the run's; a disagreement, in the
// lines printed, the image or the exit code, says which differs and exits
// with 1.
func verifyOpenSpin(cfg openspinargs.Config, defines preproc.Defs, env Env, workDir, dir string) int {
	out := printer(env.Stdout)
	image := func() []byte { return readIfPresent(absoluteIn(workDir, cfg.Output)) }
	refCfg := cfg
	refCfg.Cache = openspinargs.Cache{}
	var refOut, refErr bytes.Buffer
	refEnv := env
	refEnv.Stdout, refEnv.Stderr, refEnv.InspectP1 = &refOut, &refErr, nil
	refCode := buildOpenSpin(refCfg, defines, refEnv, workDir, dir)
	refImage := image()

	var got bytes.Buffer
	cachedEnv := env
	cachedEnv.Stdout = io.MultiWriter(env.Stdout, &got)
	code := buildOpenSpin(cfg, defines, cachedEnv, workDir, dir)
	var v verdict
	if code != refCode {
		v.add(fmt.Sprintf("exit code differs: cached %d, uncached %d", code, refCode))
	}
	if !bytes.Equal(withoutCacheLines(got.Bytes()), refOut.Bytes()) {
		v.add("printed output differs from the uncached build")
	}
	if code == 0 {
		v.compareBinary(image(), refImage)
	}
	if !v.agrees() {
		out("ERROR: " + v.failure() + "\n")
		return 1
	}
	if cfg.Verbose && !cfg.Quiet {
		out(verifiedLine + "\n")
	}
	return code
}

// withoutCacheLines is the printed output out less the lines that say how the
// build used the cache, which a build with no cache does not print.
func withoutCacheLines(out []byte) []byte {
	var kept []byte
	for line := range bytes.Lines(out) {
		if !bytes.HasPrefix(line, []byte("Object cache:")) {
			kept = append(kept, line...)
		}
	}
	return kept
}

// workDirOf is the folder env's relative paths are resolved against, made
// absolute.
func workDirOf(env Env) string {
	dir := env.WorkDir
	if dir == "" {
		dir, _ = os.Getwd()
	}
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	return dir
}
