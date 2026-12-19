package cli

import (
	"cmp"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/diag"
	"github.com/ironsheep/PNut-Fusion/internal/docgen"
	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
	model "github.com/ironsheep/PNut-Fusion/internal/layout"
	"github.com/ironsheep/PNut-Fusion/internal/listing"
	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/p1/program"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
	"github.com/ironsheep/PNut-Fusion/internal/prune"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// msgTooManyFiles is what OpenSpin prints when a compile opens more files
// than it records (OpenSpin d1991aa openspin.cpp:107).
const msgTooManyFiles = "Too many files!"

// exitTooManyFiles is the code OpenSpin exits with after msgTooManyFiles: its
// exit(-2), as a process reports it.
const exitTooManyFiles = 254

// p1Intermediates are the preprocessed texts of the files a P1 compile loaded,
// each by the path it was read from, in the order the compile first loaded
// them.
type p1Intermediates []p1Intermediate

// p1Intermediate is the preprocessed text of one file.
type p1Intermediate struct {
	path string
	text []byte
}

// add notes the text of the file read from path. A file loaded again keeps its
// place, with the text of its last load, which is the text the compile went on
// with.
func (m *p1Intermediates) add(path string, text []byte) {
	for i := range *m {
		if (*m)[i].path == path {
			(*m)[i].text = text
			return
		}
	}
	*m = append(*m, p1Intermediate{path: path, text: text})
}

// p1IntermediateName is the name of the preprocessed source of the P1 file read
// from path: the file's name without ".spin", then "__pre.spin", in the same
// folder. Only a lower-case ".spin" is removed.
func p1IntermediateName(path string) string {
	return jsstr.Join(jsstr.Dir(path), jsstr.Base(path, ".spin")+"__pre.spin")
}

// writeIntermediates writes the preprocessed source of each file of a P1
// compile. It returns the first write that failed, as a *writeError.
func (s *session) writeIntermediates(files p1Intermediates) error {
	for _, f := range files {
		if err := s.writeFile(p1IntermediateName(f.path), f.text); err != nil {
			return err
		}
	}
	return nil
}

// p1Defines are the defines a P1 compile starts from: each name defines as
// value, in order, and then OpenSpin's own.
func p1Defines(names []string, value string) preproc.Defs {
	var defs preproc.Defs
	for _, name := range names {
		defs = defs.Define(name, value)
	}
	return defs.WithBuiltins()
}

// topFolder is the folder OpenSpin adds to the end of its search for the top
// file top: the text before its last "/", or none when it has no "/"
// (OpenSpin d1991aa pathentry.cpp:54-74).
func topFolder(top string) []string {
	if i := strings.LastIndexByte(top, '/'); i >= 0 {
		return []string{top[:i]}
	}
	return nil
}

// treeLine is the line OpenSpin prints for a child file it reaches at level
// levels below the top object (OpenSpin d1991aa CompileSpin.cpp:210-218).
func treeLine(level int, file string) string {
	return strings.Repeat("  ", max(level-1, 0)) + "|-" + file + "\n"
}

// writeImage writes data to the file name, relative to dir, and returns the
// error of a file that cannot be written. OpenSpin tells no one of it, and
// exits 0 (ledger entry 34).
func writeImage(dir, name string, data []byte) error {
	if !filepath.IsAbs(name) {
		name = filepath.Join(dir, name)
	}
	return os.WriteFile(name, data, 0o644)
}

// compileP1 compiles the session's source for P1 and writes its images: the
// .binary, or the .dat under --dat-only, and the .eeprom under -F, each
// announced as a P2 build announces its outputs, under -l the listing, in the
// shape of a P2 listing, under --list-verbose the annotated listing in its
// place, under -m the memory map, and under --doc the interface document;
// -t prints the map's object tree once the files are written. The
// preprocessor's messages go to stderr as OpenSpin writes them, and an error
// as a diagnostic, on stderr. Under -u the program is compiled under dead-code
// removal (package prune), the build's report is told before the files
// written are announced, and the map gains its REMOVED section; -q leaves the
// report out. The preprocessor's messages are those of the program's compile
// without removal, told once. It returns the exit code.
func (s *session) compileP1() int {
	o := &s.opts
	var pre p1Intermediates
	cfg := program.Config{
		Top:          s.source,
		Files:        s.tree(),
		Includes:     append(append([]string{}, s.includes...), topFolder(s.source)...),
		Preprocess:   preproc.Unified(),
		NoPreprocess: o.NoPreprocess,
		EepromSize:   o.EepromBytes(),
		DatOnly:      o.DatOnly,
		// The interface document reads which lines are active from the
		// documents a compile with line tables keeps.
		Lines: o.ListVerbose || o.Doc || s.env.InspectP1 != nil,
		Forms: s.env.Forms,
		// The errors are printed after the compile, after the preprocessor's
		// messages, as the first error alone is.
		Errors: s.errorPolicy(nil),
	}
	if !o.NoPreprocess {
		cfg.Defines = p1Defines(s.p1Defines, "1")
	}
	if o.Intermediate {
		cfg.Preprocessed = pre.add
	}
	if o.CacheVerify {
		ref, ok := s.captureReference()
		if !ok {
			return 1
		}
		s.reference = ref
	}
	mode := s.p1CacheMode()
	if s.cacheOn() && mode.used() {
		if !s.openCache() {
			return 1
		}
		cfg.Cache = &program.CacheOptions{Store: s.store, Version: s.env.Version, Now: s.now(), NoServe: !mode.reads()}
	}
	var (
		res      *program.Result
		rem      *removal
		messages []preproc.Message
		err      error
	)
	if o.Unused {
		res, rem, messages, err = compilePruned(cfg)
	} else {
		cfg.Analysis = s.env.AnalysisP1
		res, err = program.Compile(cfg)
		messages = res.Messages
	}
	for _, m := range messages {
		_, _ = io.WriteString(s.env.Stderr, m.String()+"\r\n")
	}
	// The files are written for each file that was loaded, even when the
	// compile then fails, as a P2 run leaves them.
	if werr := s.writeIntermediates(pre); werr != nil {
		s.report.error(werr.Error())
		return 1
	}
	if err != nil {
		s.p1Failure(err)
		return 1
	}
	if s.cacheOn() {
		if line := cacheLine(s.store, mode); line != "" {
			s.report.info(line)
		}
	}
	if s.env.InspectP1 != nil {
		s.env.InspectP1(res)
	}
	if rem != nil {
		s.removal = rem
		s.reportRemoval(rem)
	}
	a := artifacts{binary: res.Image}
	switch {
	case s.writesListing() && o.DatOnly:
		// A compile of DAT blocks alone has no clock and no object file to list.
		s.report.info("WARNING: no listing written: --dat-only compiles the DAT blocks alone; leave out --dat-only to get the listing")
	case o.ListVerbose:
		a.listing = listing.RenderAnnotated(res.Listing(), res.Annotation())
	case o.List:
		a.listing = listing.Render(res.Listing())
	}
	if o.FlashFile && !o.DatOnly {
		eeprom, err := res.Eeprom(o.EepromBytes())
		if err != nil {
			s.report.error(err.Error())
			return 1
		}
		a.flash = eeprom
	}
	var tree []byte
	a.mapFile, tree = s.layoutReports(func() (*model.Layout, error) {
		if o.DatOnly {
			return nil, errDatOnlyLayout
		}
		return res.Layout()
	}, "Spin1")
	facts := docgen.Facts{Constant: res.Constant, Lines: res.Top.Activity, Code: token.Code, After: token.AfterComment}
	if rem != nil {
		facts.Removed = rem.removesMethodAt(res.Top.Name)
	}
	if a.doc, err = s.interfaceDocument(facts); err != nil {
		s.report.error(err.Error())
		return 1
	}
	if err := s.writeOutputs(s.outputs, a); err != nil {
		s.report.error(err.Error())
		return 1
	}
	if o.Archive {
		if code := s.writeArchive(p1ArchiveTree(res.Top), archiveFiles(s.recorder.Reads()), a); code != 0 {
			return code
		}
	}
	s.report.raw(string(tree))
	if s.reference != nil && !s.verifyAgainst(s.reference) {
		return 1
	}
	return 0
}

// compilePruned compiles the P1 program cfg names under dead-code removal. It
// returns the compile that was made, the removal it did, and the
// preprocessor's messages, which are those of the program's compile without
// removal and are returned whether or not the build went on. The result and the
// removal are nil when it failed.
func compilePruned(cfg program.Config) (*program.Result, *removal, []preproc.Message, error) {
	prog := program.NewProgram(cfg)
	out, err := prune.Run(prog)
	if err != nil {
		return nil, nil, prog.Messages(), err
	}
	rem, err := newRemoval(out, out.Result.Sizes())
	if err != nil {
		return nil, nil, prog.Messages(), err
	}
	return out.Result, rem, prog.Messages(), nil
}

// errDatOnlyLayout is why a compile of DAT blocks alone has no memory map or
// object tree: it makes no program.
var errDatOnlyLayout = errors.New("--dat-only compiles the DAT blocks alone, which are not a program to lay out; leave out --dat-only")

// p1Failure reports the error a P1 compile ended with. A compile the
// preprocessor ended has said why in its messages. A compile under
// --max-errors that found its errors reports each, in the order found, then
// the error it ended at, if it was not one to record, or else, when it
// stopped at its limit, a line saying there are more.
func (s *session) p1Failure(err error) {
	if list, ok := errors.AsType[*errlist.List](err); ok {
		for _, e := range list.Errs {
			s.p1Failure(e)
		}
		switch {
		case list.End != nil:
			s.p1Failure(list.End)
		case list.More:
			s.report.notice(stoppedAfter(len(list.Errs)))
		}
		return
	}
	var pe *program.Error
	var marker *dce.MarkerError
	switch {
	case errors.Is(err, program.ErrStopped):
	case errors.Is(err, source.ErrTooManyFiles):
		s.report.error(msgTooManyFiles)
	case isCacheDirFailure(err):
		s.report.error(err.Error())
	case errors.As(err, &pe):
		s.report.diagnostic(p1Diagnostic(pe))
	case errors.As(err, &marker):
		s.report.diagnostic(markerDiagnostic(marker))
	default:
		s.report.error(err.Error())
	}
}

// p1Diagnostic is a P1 compile error as a diagnostic: at the place of the
// mistake, in the file and line it is on, which may be a file the object's
// text #includes, or at line 1 of the object's file when it is of the object
// as a whole, with the source line and the item it blames.
func p1Diagnostic(e *program.Error) diag.Diagnostic {
	d := e.Where()
	out := diag.Diagnostic{File: cmp.Or(d.File, e.File), Line: max(d.Line, 1), Column: d.Column, Msg: e.Message()}
	switch {
	case d.EndOfFile:
		out.Context = &diag.Context{EndOfFile: true}
	case d.EndOfLine:
		out.Context = &diag.Context{Source: d.Source, Item: "end of line"}
	case d.Item != "":
		out.Context = &diag.Context{Source: d.Source, Item: d.Item}
	}
	return out
}

// definedAsGiven returns the -D values of a P1 compile as they were given,
// for OpenSpin's preprocessor tells names apart by case: each value the
// symbol check passed (session.symbols), less the one that is the source
// file's name.
func definedAsGiven(values []string, filename string, named bool) []string {
	var names []string
	for _, v := range values {
		if (named && v == filename) || !isSymbolName(v) {
			continue
		}
		names = append(names, v)
	}
	return names
}
