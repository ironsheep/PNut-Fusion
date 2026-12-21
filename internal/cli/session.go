package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/cache"
	"github.com/ironsheep/PNut-Fusion/internal/cli/cmdline"
	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/diag"
	"github.com/ironsheep/PNut-Fusion/internal/docgen"
	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
	model "github.com/ironsheep/PNut-Fusion/internal/layout"
	"github.com/ironsheep/PNut-Fusion/internal/mapfile"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p2/ext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/listing"
	"github.com/ironsheep/PNut-Fusion/internal/p2/regression"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
	"github.com/ironsheep/PNut-Fusion/internal/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/prune"
	"github.com/ironsheep/PNut-Fusion/internal/source"
	"github.com/ironsheep/PNut-Fusion/internal/trace"
)

// Texts the driver reports.
const (
	// errMoreThanOne is pnut-ts's text, and errMoreThanOneP1 what a P1 command
	// line says instead.
	errMoreThanOne   = "Compiling more than one .spin2 files at a time, not supported!"
	errMoreThanOneP1 = "Cannot compile more than one file at a time; give one .spin file"
	errNoFilename    = "Missing filename argument"
	defaultCacheDir  = ".pnut-fusion-cache"
)

// signOn is the sign-on line of a P2 build run as program.
func signOn(program string) string {
	return "Propeller Spin2/PASM2 Compiler '" + program + "' (c) 2026 Iron Sheep Productions, LLC, Parallax Inc."
}

// session is one run of the command after its arguments parsed: what it
// resolved and what it decided, step by step.
type session struct {
	env     Env
	args    []string // as given, for the echo line
	opts    cmdline.Options
	report  *reporter
	paths   jsstr.Flavor   // how output names are formed
	workDir string         // absolute
	target  cmdline.Target // the chip the build is for
	forced  bool           // a target word chose it

	// The source as typed, and the names of its outputs, once the source
	// has resolved to an existing .spin2 file; empty until then.
	source  string
	outputs outputFiles

	// The documents of the build, once the source has preprocessed: every
	// file read, and the source's own.
	registry *source.Registry
	document *source.Document
	// lexErrs are the lexical errors of the document the build goes on past.
	lexErrs *token.Errors

	// What the build is given besides the source.
	includes  []string // -I folders that exist, absolute
	defines   []string // -D symbols, upper case
	p1Defines []string // -D symbols of a P1 compile, as given
	undefines []string // -U symbols, upper case
	exports   []string // #pragma exportdef symbols, upper case, once preprocessed

	// store is the object cache of the build, nil when it uses none.
	store *cache.Store
	// reference is what an uncached build left, for --cache-verify.
	reference *reference
	// duplicates notices source reached at two paths.
	duplicates source.DuplicateWatch
	// trace writes the log of the areas --log switches on; nil when none is.
	trace *trace.Tracer
	// recorder keeps every file the compile reads, for --archive; nil without it.
	recorder *source.Recorder
	// removal is what -u did to the build, nil without -u or before the build.
	removal *removal
	// keepOutputs is set when the run fails after the build wrote its outputs
	// and they are good: a refused archive does not take them away.
	keepOutputs bool

	abort bool // a step failed; the run ends with "Aborted!" and exit 1
}

func newSession(args []string, opts cmdline.Options, env Env, report *reporter) *session {
	s := &session{
		env:     env,
		args:    args,
		opts:    opts,
		report:  report,
		paths:   jsstr.Native(),
		workDir: workDirOf(env),
	}
	if areas := loggedAreas(opts.Log); len(areas) > 0 {
		s.trace = trace.New(env.Stdout, areas...)
	}
	return s
}

// logArea is an area --log names: the choice that switches it on, and the
// name -v gives it.
type logArea struct {
	choice, name string
	area         trace.Area
}

// logAreas are the areas --log switches on, in the order the driver reports
// them. The choice "all" switches on every one of them; the preprocessor is
// the only area it leaves out.
var logAreas = []logArea{
	{"outline", "Outline", trace.Outline},
	{"distiller", "Distiller", trace.Distiller},
	{"elementizer", "Elementizer", trace.Elementizer},
	{"parser", "Parser", trace.Parser},
	{"compiler", "Compile", trace.Compile},
	{"resolver", "Resolver", trace.Resolver},
}

// preprocLog is the --log choice for the preprocessor's area.
var preprocLog = logArea{"preproc", "PreProcessor", trace.PreProcessor}

// loggedAreas returns the areas the --log choices switch on, in order.
func loggedAreas(choices []string) []trace.Area {
	var areas []trace.Area
	all := slices.Contains(choices, "all")
	for _, a := range logAreas {
		if all || slices.Contains(choices, a.choice) {
			areas = append(areas, a.area)
		}
	}
	if slices.Contains(choices, preprocLog.choice) {
		areas = append(areas, preprocLog.area)
	}
	return areas
}

// run takes the steps pnut-ts takes between parsing its arguments and
// compiling, in the same order, because their messages interleave on the
// two streams. It returns the exit code.
func (s *session) run() int {
	o := &s.opts
	showingHelp := slices.Contains(o.Operands, "-h") || slices.Contains(o.Operands, "--help")

	if o.Verbose {
		s.report.enableVerbose()
	}
	if o.AltBin {
		s.report.verboseLine("Writing .binary suffix binary files")
	}
	if o.CacheClear && !s.clearCache() {
		return 1
	}
	if !o.Quiet {
		s.report.info("* " + signOn(s.env.program()))
		s.report.info("* Version " + s.env.Version + ", Build date: " + buildDate(s.env.Built))
		if !showingHelp {
			s.report.info("* " + s.env.program() + " " + strings.Join(s.args, " "))
		}
	}

	chosen, named, ok := chooseSource(o)
	if !ok {
		if s.target == cmdline.P1 {
			s.report.error(errMoreThanOneP1)
		} else {
			s.report.error(errMoreThanOne)
		}
		return 1
	}
	filename := chosen

	requiresFilename := !showingHelp || o.Regression != nil || o.Log != nil || o.Pass != nil || o.Debug
	s.reportModes()
	if o.Output != "" {
		s.report.verboseLine("* Override output filename, now [" + o.Output + "]")
	}
	if o.Debug && !o.Quiet {
		s.report.info("Compiling with DEBUG")
	}
	s.includes = s.includeFolders()
	s.defines = s.symbols("-D", "* Def", o.Define, chosen, named)
	s.undefines = s.symbols("-U", "* Undef", o.Undefine, chosen, named)
	if s.target == cmdline.P1 {
		s.p1Defines = definedAsGiven(o.Define, chosen, named)
	}

	// A .json file is never a source; a name with no extension is the
	// source file of that name, for the target, when there is one.
	haveFile := named && filename != "" && !strings.HasSuffix(filename, ".json")
	ext := sourceExtension(s.target)
	if haveFile && s.paths.Ext(filename) == "" && s.exists(filename+ext) {
		s.report.verboseLine("Resolved [" + filename + "] to [" + filename + ext + "]")
		filename += ext
	}

	valid := false
	switch {
	case haveFile:
		s.report.verboseLine("Working with file [" + filename + "]")
		valid = s.exists(filename) && s.isSource(filename)
		if !valid {
			s.report.error("File [" + filename + "] does not exist or is not a " + ext + " file!")
			s.abort = true
			break
		}
		s.source = filename
		if o.Archive {
			s.recorder = source.NewRecorder(s.tree().Resolve(filename))
		}
		outputs := nameOutputs(s.paths, filename, o, s.target)
		if clash, found := outputs.overwrites(filename, s.resolve); found {
			// A name given with -o is shown as it was typed.
			if clash == outputs.binary && o.Output != "" {
				clash = o.Output
			}
			s.report.error("Output file [" + clash + "] would overwrite the source")
			s.abort = true
			break
		}
		s.outputs = outputs
		if s.target == cmdline.P1 {
			// The P1 compile preprocesses each file as it reaches it.
			break
		}
		// A source that fails to preprocess has told its author why, so the
		// run ends with nothing more said.
		if !s.preprocess() {
			return 1
		}
		if s.writesListing() {
			s.report.verboseLine("* Write listing file: " + s.outputs.listing)
		}
		if o.Map {
			s.report.verboseLine("* Write memory map file: " + s.outputs.mapFile)
		}
		if o.Obj {
			s.report.verboseLine("* Write object file: " + s.outputs.object)
		}
	case requiresFilename && !o.CacheClear:
		// --cache-clear has done its work, so it needs no source file.
		if o.Verbose {
			var shown *string
			if named {
				shown = &chosen
			}
			s.report.raw(argumentDump(o.Operands, s.args, o, shown))
		}
		s.report.error(errNoFilename)
		s.abort = true
	}

	if !s.abort {
		s.reportFolders(valid)
	}
	if !s.abort && valid && !showingHelp {
		s.report.verboseLine("Compiling file [" + filename + "]")
		if s.target == cmdline.P1 {
			if code := s.compileP1(); code != 0 {
				return code
			}
		} else if !slices.Contains(o.Pass, "preprocess") {
			if code := s.compile(); code != 0 {
				return code
			}
		}
	}
	if !o.Quiet && !showingHelp {
		if s.abort {
			s.report.info("Aborted!")
		} else {
			s.report.info("Done")
		}
	}
	if s.abort {
		return 1
	}
	return 0
}

// chooseSource picks the source file from the parsed arguments o. named
// reports whether there is one at all (it may be the empty string); ok is
// false when more than one was given.
//
// The first operand is the source, unless a later one names a Spin file.
// With no operand, the source may have been taken as one more value of a
// list option (-D SYM file.spin2), so the -D, -U and -I values are
// searched for a name ending in .spin2 or .spin. No other option's value is
// searched: the value of -o is never taken for the source.
func chooseSource(o *cmdline.Options) (filename string, named, ok bool) {
	nonEmpty := 0
	for _, a := range o.Operands {
		if a != "" {
			nonEmpty++
		}
	}
	if nonEmpty > 1 {
		return "", false, false
	}
	if len(o.Operands) > 0 {
		filename, named = o.Operands[0], true
	}
	for _, a := range o.Operands {
		if a != "" && strings.Contains(strings.ToLower(a), ".spin") {
			filename, named = a, true
		}
	}
	if named {
		return filename, true, true
	}
	for _, values := range [][]string{o.Define, o.Undefine, o.Include} {
		for _, v := range values {
			if _, spin := spinTarget(v); !spin {
				continue
			}
			if named {
				return "", false, false
			}
			filename, named = v, true
		}
	}
	return filename, named, true
}

// reportModes announces the --regression, --log and --pass choices in
// verbose output, each list in a fixed order whatever order they were
// given in.
func (s *session) reportModes() {
	o := &s.opts
	if o.Regression != nil {
		s.report.verboseLine("MODE: Regression Testing- Gen Reports:")
		s.verboseIf(slices.Contains(o.Regression, "preproc"), "  preProcessor Report")
		s.verboseIf(slices.Contains(o.Regression, "resolver"), "  resolver Report")
	}
	if o.Log != nil {
		all := slices.Contains(o.Log, "all")
		s.report.verboseLine("MODE: Logging:")
		for _, a := range logAreas {
			s.verboseIf(all || slices.Contains(o.Log, a.choice), "  "+a.name)
		}
		s.verboseIf(slices.Contains(o.Log, preprocLog.choice), "  "+preprocLog.name)
	}
	if o.Pass != nil {
		s.report.verboseLine("MODE: End after:")
		s.verboseIf(slices.Contains(o.Pass, "preprocess"), "  PreProcessing")
		s.verboseIf(slices.Contains(o.Pass, "elementize"), "  Elementizer")
		s.verboseIf(slices.Contains(o.Pass, "con-block"), "  ConBlocks")
	}
}

func (s *session) verboseIf(cond bool, msg string) {
	if cond {
		s.report.verboseLine(msg)
	}
}

// includeFolders returns the -I folders, each made absolute against the
// working directory, leaving out any that is not an existing folder. A folder
// written in another letter case than the disk's is an existing folder, and
// stays as written; the search finds how the disk spells it.
func (s *session) includeFolders() []string {
	var folders []string
	tree := source.Tree{Root: s.workDir}
	for _, dir := range s.opts.Include {
		abs := s.resolve(dir)
		disk, err := source.FolderOnDisk(abs, tree)
		if err != nil {
			folders = append(folders, abs)
			continue
		}
		if info, err := os.Stat(disk); err == nil && info.IsDir() {
			folders = append(folders, abs)
		}
	}
	return folders
}

// symbols checks the -D or -U values and returns them in upper case. A
// value that is the source file's name is skipped; a value that is not a
// bare symbol name is reported and fails the run, and checking goes on.
func (s *session) symbols(flag, label string, values []string, filename string, named bool) []string {
	if values == nil {
		return nil
	}
	s.report.verboseLine(label + " [" + strings.Join(values, ",") + "]")
	var symbols []string
	for _, v := range values {
		if named && v == filename {
			continue
		}
		switch {
		case strings.Contains(v, "="):
			bare, _, _ := strings.Cut(v, "=")
			s.report.error(fmt.Sprintf("%s %s is not supported; %s takes a presence-only symbol name (use %s %s)",
				flag, v, flag, flag, bare))
			s.abort = true
		case !isSymbolName(v):
			shown := v
			if shown == "" {
				shown = `""`
			}
			s.report.error(flag + " " + shown + " is not a valid preprocessor symbol name")
			s.abort = true
		default:
			symbols = append(symbols, strings.ToUpper(v))
		}
	}
	return symbols
}

// reportFolders writes, in verbose output, the folders the build uses and
// what each is for, which differs by chip: a P1 compile searches the working
// folder first and the source's own last, and has no library folder. After
// them come the runtime images the compiler carries and their
// versions, and the Go runtime the compiler runs on. A compiler whose
// embedded runtime is unusable stops the run.
func (s *session) reportFolders(haveSource bool) {
	wkg := s.workDir
	if haveSource {
		wkg = s.paths.Dir(s.source)
	}
	cacheDir := s.opts.CacheDir
	if cacheDir == "" {
		cacheDir = defaultCacheDir
	}
	cacheState := "off"
	if s.opts.Cache || s.opts.CacheVerify {
		cacheState = "on"
	}
	inc := strings.Join(s.includes, ",")
	s.report.verboseLine("")
	if s.target == cmdline.P1 {
		s.report.verboseLine("wkg dir [" + s.workDir + "] (searched 1st for OBJ, FILE and #include)")
		s.report.verboseLine("inc dir [" + inc + "] (searched 2nd for OBJ, FILE and #include)")
		s.report.verboseLine("src dir [" + wkg + "] (searched 3rd for OBJ, FILE and #include)")
	} else {
		s.report.verboseLine("wkg dir [" + wkg + "] (searched 1st for OBJ and FILE)")
		s.report.verboseLine("lib dir [" + s.resolve("lib") + "] (searched 2nd for OBJ and FILE)")
		s.report.verboseLine("inc dir [" + inc + "] (searched 3rd for OBJ and FILE, 1st for #include)")
	}
	s.report.verboseLine("cache dir [" + s.resolve(cacheDir) + "] (object cache " + cacheState + ")")
	s.report.verboseLine("")
	rt, err := ext.Get()
	if err != nil {
		s.report.error(err.Error())
		s.abort = true
		return
	}
	s.report.verboseLine("runtime embedded: interpreter " + rt.InterpreterVersion.String() +
		", debugger " + rt.DebuggerVersion.String() + ", flash loader, clock setter")
	s.report.verboseLine("Go version: " + runtime.Version())
}

// compile builds the preprocessed source, after writing the resolver
// report when --regression asks for it. A compile error ends the run with
// the error and nothing more; under --max-errors, with each error the compile
// found, and, when it stopped at its limit, a line saying there are more. A
// build that gets past the part of the compiler that is built fails with a
// line saying so.
func (s *session) compile() int {
	if s.opts.CacheVerify {
		ref, ok := s.captureReference()
		if !ok {
			return 1
		}
		s.reference = ref
	}
	if s.cacheOn() && s.p2CacheMode().used() && !s.openCache() {
		return 1
	}
	s.noteDuplicate(s.document.Path)
	if slices.Contains(s.opts.Regression, "resolver") {
		name := regression.ResolverName(s.document.Dir, s.document.Base)
		if err := s.writeFile(name, regression.ResolverReport(s.now())); err != nil {
			// The report is written before the first line is compiled, so the
			// failure is at the first line of the source.
			s.report.diagnostic(s.diagnostic(&compile.Error{Msg: err.Error(), Pos: token.Pos{File: s.document.ID, Line: 1}}))
			return 1
		}
	}
	if slices.Contains(s.opts.Pass, "elementize") || slices.Contains(s.opts.Pass, "con-block") {
		if err := s.compileFront(); err != nil {
			s.report.diagnostic(s.diagnostic(err))
			return 1
		}
		return 0
	}
	res, cs, err := s.build()
	s.reportCache(cs)
	if list, ok := errors.AsType[*errlist.List](err); ok {
		// The compile reported each error it recorded as it found it
		// (errorPolicy). What remains is the error it ended at, if it was not
		// one to record, or else the line saying it stopped at its limit.
		if list.End == nil {
			if list.More {
				s.report.notice(stoppedAfter(len(list.Errs)))
			}
			return 1
		}
		err = list.End
	}
	if errors.Is(err, compile.ErrReported) {
		return 1
	}
	if dir, ok := cacheDirFailure(err); ok {
		s.report.error(dir.Error())
		return 1
	}
	if ie, ok := errors.AsType[*prune.InternalError](err); ok {
		s.report.error(ie.Error())
		return 1
	}
	if err != nil {
		s.report.diagnostic(s.diagnostic(err))
		return 1
	}
	if s.env.Inspect != nil {
		s.env.Inspect(res)
	}
	if mode := s.p2CacheMode(); s.cacheOn() && !mode.used() {
		s.report.info(cacheLine(nil, mode))
	}
	if s.removal != nil {
		s.reportRemoval(s.removal)
	}
	if code := s.writeBuild(res); code != 0 {
		return code
	}
	if s.reference != nil && !s.verifyAgainst(s.reference) {
		return 1
	}
	return 0
}

// noteDuplicate warns when the source file at path has the bytes of a file the
// build has reached by another path. It is a warning and never an error, and
// -q does not hide it.
func (s *session) noteDuplicate(path string) {
	if warning := s.duplicates.Note(path); warning != "" {
		s.report.info("WARNING: " + warning)
	}
}

// build lexes and compiles the preprocessed source. It returns the compile's
// session, nil when the source did not lex, for what it knows of the compile.
func (s *session) build() (*compile.Result, *compile.Session, error) {
	toks, err := s.lexTop()
	if err != nil {
		return nil, nil, err
	}
	if s.opts.Unused {
		res, err := s.buildPruned(toks)
		return res, nil, err
	}
	cs := s.compiler()
	res, err := cs.Compile(toks)
	return res, cs, err
}

// buildPruned compiles the lexed source under dead-code removal: the program
// as it is with what the code never reaches left out, which every output
// describes. An error of the removal itself is reported as an error of the
// compiler, as it is not the program's.
func (s *session) buildPruned(toks []token.Token) (*compile.Result, error) {
	opts := s.compileOptions()
	opts.Analysis = &compile.Analysis{FileName: s.fileName}
	out, err := prune.Run(compile.NewProgram(opts, toks))
	if err != nil {
		return nil, err
	}
	rem, err := newRemoval(out, out.Result.Sizes())
	if err != nil {
		return nil, err
	}
	s.removal = rem
	return out.Result, nil
}

// compileFront runs the passes --pass asks the build to end after, which
// write nothing: the lexing of the preprocessed source (elementize), and
// then the compile of its CON blocks (con-block). Elementize ends first
// when both are asked for.
func (s *session) compileFront() error {
	toks, err := s.lex(s.document, false)
	if err != nil || slices.Contains(s.opts.Pass, "elementize") {
		return err
	}
	return s.compiler().CompileCon(toks)
}

// lexTop reads the top object's preprocessed file into tokens. A build that
// reports more than its first error goes on past the lexical errors of one
// element, which the compile then reports (compile.Options.LexErrors); the
// error returned is one that ends the build before it starts.
func (s *session) lexTop() ([]token.Token, error) {
	toks, err := s.lex(s.document, s.opts.ErrorLimit() != 1)
	if lexErrs, ok := errors.AsType[*token.Errors](err); ok {
		s.lexErrs = lexErrs
		err = nil
	}
	return toks, err
}

// lex reads a preprocessed file into tokens, and traces what it read. With
// all set it goes on past the errors of one element, and returns the tokens
// with a *token.Errors holding them.
func (s *session) lex(doc *source.Document, all bool) ([]token.Token, error) {
	var toks []token.Token
	var err error
	if all {
		var lexErrs *token.Errors
		if toks, lexErrs = token.LexAll(doc); lexErrs != nil {
			err = lexErrs
		}
	} else {
		toks, err = token.Lex(doc)
	}
	if err == nil && s.trace.On(trace.Elementizer) {
		s.trace.Printf(trace.Elementizer, "%s: %d lines read into %d tokens", doc.Base, len(doc.Lines), len(toks))
	}
	return toks, err
}

// compiler returns a compile session with the build's options.
func (s *session) compiler() *compile.Session {
	cs := compile.NewSession()
	cs.Configure(s.compileOptions())
	return cs
}

// compileOptions are the options of the build's compiles.
func (s *session) compileOptions() compile.Options {
	return compile.Options{
		Debug:     s.opts.Debug,
		Flash:     s.opts.FlashFile,
		Source:    s.document,
		LexErrors: s.lexErrs,
		Defined:   slices.Concat(s.defines, s.exports),
		DataFile:  s.dataFile,
		Objects:   newObjectFiles(s),
		Cache:     s.cacheOptions(),
		Trace:     s.trace,

		VerifyReplays: s.env.VerifyReplays,
		Lines:         s.opts.ListVerbose || s.env.Inspect != nil,
		Forms:         s.env.Forms,
		Analysis:      s.analysis(),
		// Each error is printed as the compile finds it, so it comes in order
		// among the preprocessor's messages of the object files loaded after it.
		Errors: s.errorPolicy(func(err error) { s.report.diagnostic(s.diagnostic(err)) }),
	}
}

// errorPolicy is how the build's compile reports its errors: nil for a limit
// of 1, the default, so the compile ends at its first error, which the
// session reports; otherwise the --max-errors limit, with report, when set,
// given each error as the compile finds it.
func (s *session) errorPolicy(report func(error)) *errlist.Policy {
	n := s.opts.ErrorLimit()
	if n == 1 {
		return nil
	}
	return &errlist.Policy{Max: n, Report: report}
}

// analysis is the build's Analysis, if the host gave one, with the files of
// its positions named as the diagnostics name them.
func (s *session) analysis() *compile.Analysis {
	a := s.env.Analysis
	if a != nil && a.FileName == nil {
		a.FileName = s.fileName
	}
	return a
}

// fileName is the name of the file of the document id, as the diagnostics name
// it, or "" for a document the build has not read.
func (s *session) fileName(id int) string {
	if doc, ok := s.registry.ByID(id); ok {
		return doc.Spec()
	}
	return ""
}

// writesListing reports whether the build writes a listing: -l asks for the
// plain one, and --list-verbose for the annotated one in its place.
func (s *session) writesListing() bool { return s.opts.List || s.opts.ListVerbose }

// tree is the file system the compile reads: the working folder, and under
// --archive a record of what is read.
func (s *session) tree() source.Tree { return source.Tree{Root: s.workDir, Record: s.recorder} }

// dataFile finds and reads the data file of a DAT FILE statement: in the
// folder of the source, then the library folder, then the include folders,
// without regard to letter case. It is read as the folders spell its name,
// and named as the statement wrote it.
func (s *session) dataFile(name string) (compile.DataFile, error) {
	roots := source.Roots{Folder: s.document.Dir, Library: s.resolve("lib"), Includes: s.includes}
	tree := s.tree()
	found, err := source.LocateAs(source.Data, roots, name, tree)
	if err != nil {
		return compile.DataFile{}, err
	}
	data, err := tree.LoadBinary(found.Path)
	return compile.DataFile{
		Path:     tree.Resolve(found.Path),
		Data:     data,
		Readable: err == nil,
		Name:     filepath.Base(tree.Resolve(found.Spec)),
		Rel:      found.Rel,
	}, nil
}

// now is the time the host's clock reports, or the zero time when it has none.
func (s *session) now() time.Time {
	if s.env.Clock == nil {
		return time.Time{}
	}
	return s.env.Clock()
}

// writeBuild writes the outputs of a build that compiled: the object, listing,
// memory map and interface document the options ask for, and the program's
// image.
func (s *session) writeBuild(res *compile.Result) int {
	a := artifacts{binary: append([]byte{}, res.Image...), flash: res.Flash}
	if s.opts.Obj {
		a.object = append([]byte{}, res.Object()...)
	}
	if s.writesListing() {
		l := res.Listing
		l.Version = s.document.Version
		if s.opts.ListVerbose {
			a.listing = listing.RenderAnnotated(l, res.Annotation(s.registry.ByID))
		} else {
			a.listing = listing.Render(l)
		}
	}
	var tree []byte
	a.mapFile, tree = s.layoutReports(res.Layout, "Spin2_v"+strconv.Itoa(s.document.Version))
	facts := docgen.Facts{
		Version: res.RequiredVersion(), Constant: res.Constant, StructSize: res.StructSize,
		Lines: res.Activity(), Code: preproc.Code, After: preproc.AfterComment,
	}
	if s.removal != nil {
		facts.Removed = s.removal.removesMethodAt(s.document.Spec())
	}
	doc, err := s.interfaceDocument(facts)
	if err != nil {
		s.report.error(err.Error())
		return 1
	}
	a.doc = doc
	if err := s.writeOutputs(s.outputs, a); err != nil {
		s.report.diagnostic(s.diagnostic(&compile.Error{Msg: err.Error(), Pos: res.End}))
		return 1
	}
	if s.opts.Archive {
		if code := s.writeArchive(s.p2ArchiveTree(res.Record.Top), archiveFiles(s.recorder.Reads()), a); code != 0 {
			return code
		}
	}
	s.report.raw(string(tree))
	return 0
}

// layoutReports are the reports of the layout of a built program that the
// options ask for: the memory map (-m), whose second header line is language,
// and the object tree (-t), which is the map's OBJECT TREE section, to be
// printed. layoutOf reads the layout. A report is nil when it is not asked for
// or cannot be made. Both are explanation, not part of the build: a layout
// that cannot be read is reported as a warning and the build goes on, and a
// map an earlier build left is removed, so a map beside the new binary always
// describes it.
func (s *session) layoutReports(layoutOf func() (*model.Layout, error), language string) (mapFile, tree []byte) {
	if !s.opts.Map && !s.opts.Tree {
		return nil, nil
	}
	l, err := layoutOf()
	if err != nil {
		if s.opts.Map {
			s.mapNotWritten(err.Error())
		}
		if s.opts.Tree {
			s.report.info("WARNING: object tree not printed: " + err.Error())
		}
		return nil, nil
	}
	if s.opts.Map {
		if s.removal != nil {
			mapFile = mapfile.RenderRemoved(l, language, s.now(), s.removal.mapRows())
		} else {
			mapFile = mapfile.Render(l, language, s.now())
		}
	}
	if s.opts.Tree {
		tree = mapfile.ObjectTree(l)
	}
	return mapFile, tree
}

// mapNotWritten says why no memory map is written and removes the stale one.
func (s *session) mapNotWritten(reason string) {
	s.report.info("WARNING: memory map not written: " + reason)
	name := s.outputs.mapFile
	path := s.resolve(name)
	if path == s.resolve(s.source) {
		return
	}
	if info, err := os.Lstat(path); err == nil && !info.IsDir() {
		if err := os.Remove(path); err != nil {
			s.report.error(err.Error())
		}
	}
}

// diagnostic is a lexer or compiler error, or a keep marker placed wrongly, as
// a diagnostic: the message and the line of the file it was found in.
func (s *session) diagnostic(err error) diag.Diagnostic {
	if me, ok := errors.AsType[*dce.MarkerError](err); ok {
		return markerDiagnostic(me)
	}
	d := diag.Diagnostic{File: s.document.Spec(), Msg: err.Error()}
	file := s.document.ID
	if e, ok := errors.AsType[*token.Error](err); ok {
		file, d.Line = e.File, e.Line
	} else if e, ok := errors.AsType[*compile.Error](err); ok {
		file, d.Line = e.Pos.File, e.Pos.Line
	}
	if doc, ok := s.registry.ByID(file); ok {
		d.File = doc.Spec()
	}
	return d
}

// markerDiagnostic is the error of a keep marker placed wrongly, of either
// chip, as a diagnostic at the marker's line.
func markerDiagnostic(e *dce.MarkerError) diag.Diagnostic {
	return diag.Diagnostic{File: e.At.File, Line: e.At.Line, Msg: e.Msg}
}

// exists reports whether name, relative to the working directory, is an
// existing file or folder.
func (s *session) exists(name string) bool {
	return existsIn(s.workDir, name)
}

// existsIn reports whether name, relative to the folder dir when it is not
// absolute, is an existing file or folder.
func existsIn(dir, name string) bool {
	if name == "" {
		return false
	}
	if !filepath.IsAbs(name) {
		name = filepath.Join(dir, name)
	}
	_, err := os.Stat(name)
	return err == nil
}

// isSymbolName reports whether s is a name a preprocessor conditional can
// test: a letter or underscore, then letters, digits and underscores.
func isSymbolName(s string) bool {
	for i, c := range []byte(s) {
		letter := ('A' <= c && c <= 'Z') || ('a' <= c && c <= 'z') || c == '_'
		if !letter && (i == 0 || c < '0' || c > '9') {
			return false
		}
	}
	return s != ""
}

// isSource reports whether name is a source file of the session's target by
// its extension, in any case. A target a target word chose also takes the
// other chip's extension: -p2 compiles x.spin as Spin2.
func (s *session) isSource(name string) bool {
	t, spin := spinTarget(name)
	return spin && (t == s.target || s.forced)
}

// buildDate is the banner's build date: the day, in UTC, the source was
// committed, or "unknown".
func buildDate(built time.Time) string {
	if built.IsZero() {
		return "unknown"
	}
	return built.UTC().Format(time.DateOnly)
}
