package cli

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/cli/cmdline"
	"github.com/ironsheep/PNut-Fusion/internal/cli/openspinargs"
	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/p1/program"
	"github.com/ironsheep/PNut-Fusion/internal/p1/unused"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// The texts of a run under --openspin, which speaks as OpenSpin's driver
// does, in OpenSpin's two-line banner, under pnut-fusion's name.
const (
	openSpinTitle = "Propeller Spin/PASM Compiler 'pnut-fusion' (c) 2026 Iron Sheep Productions, LLC, Parallax Inc."
	openSpinUsage = programName + " " + cmdline.OpenSpinWord
)

// runOpenSpin carries out a command line given --openspin: args, the
// arguments less the words that choose the target, read as OpenSpin's driver
// reads them (package openspinargs). Its messages, their streams and its exit
// codes are the driver's. Every line ends with LF.
func runOpenSpin(args []string, env Env) int {
	out := func(s string) { _, _ = io.WriteString(env.Stdout, s) }
	banner := func() {
		out(openSpinTitle + "\n")
		out("Version " + env.Version + " Compiled on " + buildDate(env.Built) + "\n")
	}
	usage := func() int {
		banner()
		_, _ = io.WriteString(env.Stderr, openspinargs.Usage(openSpinUsage))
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
// written or not, 1 for an error, and OpenSpin's own code for too many files.
// -t, -f and -s compile the program and write no image, so they exit 1, and -f
// lists no files. -s prints the top object's symbols after the compile; -v,
// when the run is not quiet, prints the top object's listing after them, and -d
// with it the documentation, none of which a compile of DAT blocks alone has.
//
// -u compiles the program twice, the second time without the methods and
// objects the first shows to be unused (package unused), and prints what it
// left out between "Done." and the program's size. The first compile says
// nothing of its walk; its preprocessor messages are printed with the
// second's. -t, -f and -s with -u compile once, for no image, without the
// size check and without a tree of the walk.
func compileOpenSpin(cfg openspinargs.Config, defines preproc.Defs, env Env) int {
	out := func(s string) { _, _ = io.WriteString(env.Stdout, s) }
	workDir := workDirOf(env)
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
	}
	noImage := cfg.Tree || cfg.FileList || cfg.Symbols
	if (!cfg.Quiet || cfg.Tree) && (!cfg.Unused || !noImage) {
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
		return 1
	}
	writeImage(workDir, cfg.Output, image)
	return 0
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
