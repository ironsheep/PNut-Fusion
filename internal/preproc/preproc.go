// Package preproc is the Spin2 preprocessor: it turns the lines of a source
// file into the lines the lexer reads.
//
// It acts on lines that begin with "#": #define and #undef, the conditionals
// #ifdef, #ifndef, #elseifdef, #elseifndef, #else and #endif, #include,
// #error, #warn, and #pragma exportdef. Text is substituted for the symbols
// #define makes, and the lines of an #include come in after it. Each line it
// emits remembers the file and line number it came from, so a diagnostic
// about a line can name them. A directive stays in the output as a comment.
//
// Run is a function of what it is given. It writes no file, prints nothing
// but the trace lines of the Tracer it is given, and reads neither the
// environment nor the clock; the files an #include needs are read through Env,
// and what was done is in the Result.
package preproc

import (
	"errors"
	"slices"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/diag"
	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
	"github.com/ironsheep/PNut-Fusion/internal/source"
	"github.com/ironsheep/PNut-Fusion/internal/trace"
)

// Env is what a preprocessing run is given besides the lines.
type Env struct {
	// File is the file the lines are of, named as the build reached it. It
	// is how diagnostics name the file, what __FILE__ and the folder an
	// #include searches last are taken from, and what the file is read as
	// by Tree.
	File string
	// Path, when not empty, is where the file is read from in place of File:
	// the spelling the folders give a name that was found in another letter
	// case. The file is still named File.
	Path string
	// Tree reads the files an #include names.
	Tree source.Tree
	// Registry holds the documents of the compile. A file already in it is
	// not read again when an #include names it, and new documents are
	// numbered from it. A nil Registry gives the run one of its own.
	Registry *source.Registry

	// Version is the compiler's version, the value of __VERSION__; with none,
	// the symbol is not defined. Debug defines __DEBUG__.
	Version string
	Debug   bool
	// Clock gives the time __DATE__ and __TIME__ show. They show the time of
	// the day in the zone of the time it returns.
	Clock func() time.Time

	// Defines are the symbols -D defined, in upper case, and Exported those
	// that files read earlier exported with #pragma exportdef. Undefines are
	// the -U symbols.
	Defines, Exported, Undefines []string
	// IncludeDirs are the -I folders, absolute and existing.
	IncludeDirs []string
	// AsWritten turns the directives off: a line that begins with "#" is
	// source like any other, and no symbol is substituted. Comments are read
	// as always, and a header comment still selects the Spin2 version.
	AsWritten bool
	// Record keeps, on each document, which of its lines are active, which
	// symbols its conditionals tested and where block comments lie
	// (source.Activity). Without it the documents carry none of that.
	Record bool

	// Trace, when set, is told which files are preprocessed and where each
	// #include is found. It only reports: the result does not depend on it.
	Trace *trace.Tracer
}

func (e *Env) now() time.Time {
	if e.Clock == nil {
		return time.Time{}
	}
	return e.Clock()
}

// Error says why preprocessing did not complete. The Diagnostics of the
// Result already tell the author what was wrong, and a caller prints none of
// this.
type Error struct {
	Msg string
	// Stopped says an #error directive ended the pass, which ends the whole
	// run. Any other failure ends only the file it was in: the file that
	// includes it goes on, so that its own errors are reported in the same run.
	Stopped bool
}

func (e *Error) Error() string { return e.Msg }

// Result is what a run did.
type Result struct {
	// Doc is the preprocessed document of the file, nil if Err is not nil.
	Doc *source.Document
	// Docs are the documents the run made, each when it was complete: a
	// file that is included is before the file that includes it, and one
	// included twice is there twice. A file read before another failed is
	// among them; the files that failed are not.
	Docs []*source.Document
	// Diagnostics are every message, in the order they arose, across the
	// files of the run.
	Diagnostics []diag.Diagnostic
	// Exports are the symbols #pragma exportdef added to the symbols defined
	// from outside, in the order added. The files read next are to be given
	// them with Env.Defines.
	Exports []string
	// Err is nil if the file and every file it includes preprocessed
	// without an error. A warning is not one.
	Err error
}

// frame is one file on the nesting of #includes, from the file the run began
// with down to the file being preprocessed.
type frame struct {
	// path is the absolute path of the file, its identity.
	path string
	// name is the file as its reader knows it: as the #include line that
	// named it wrote it, or the file's own name at the top.
	name string
	// includedAt is the #include line that named the file, as "file:line", and
	// is empty at the top.
	includedAt string
}

// run is the state of one Run, shared by the files it reads.
type run struct {
	env Env
	reg *source.Registry

	// defs are the symbols of the top file, which the files it includes share.
	defs *defines
	// defined is Env.Defines, Env.Exported and then every symbol exported
	// since.
	defined []string
	exports []string
	// frames are the files being preprocessed, outermost first, to find an
	// #include that closes a loop.
	frames    []frame
	diags     []diag.Diagnostic
	completed []*source.Document
}

// Run preprocesses lines, the lines of env.File, and every file they
// include.
//
// The order of events is observable. A live #error ends the run there:
// nothing later in the file is looked at, and nothing is reported for it. An
// included file that fails otherwise has said why, and the file including it
// goes on, so that all its errors are reported.
func Run(lines []string, env Env) Result {
	r := &run{env: env, reg: env.Registry, defs: newDefines()}
	r.defined = slices.Concat(env.Defines, env.Exported)
	if r.reg == nil {
		r.reg = &source.Registry{}
	}
	path := env.Path
	if path == "" {
		path = env.File
	}
	doc, err := r.document(source.Found{Spec: env.File, Path: path}, lines, "", "")
	res := Result{Docs: r.completed, Diagnostics: r.diags, Exports: r.exports, Err: err}
	if err == nil {
		res.Doc = doc
	}
	return res
}

// unreadable reports why the file of d could not be used as source: it could
// not be read, or it holds a NUL byte that no byte order mark or UTF-16 text
// explains, which is reported at the line it is on.
func (r *run) unreadable(d *source.Document, err error) error {
	num, msg := 1, "Unable to read file: "+err.Error()
	if nul, ok := errors.AsType[*source.NulError](err); ok {
		num, msg = nul.Line, nul.Error()
	}
	r.diags = append(r.diags, diag.Diagnostic{File: d.Spec(), Line: num, Severity: diag.Error, Msg: msg})
	return &Error{Msg: "Preprocessing failed for [" + d.Base + "]"}
}

// document preprocesses one file, named as f.Spec and read from f.Path, with
// the lines it holds, or reads them when lines is nil. A file that is
// included is given the name its #include line wrote and where that line is;
// the top file has neither.
func (r *run) document(f source.Found, lines []string, name, includedAt string) (*source.Document, error) {
	clean := source.SpecFromURI(f.Spec)
	d := &source.Document{
		ID:   r.reg.NewID(),
		Dir:  jsstr.Dir(clean),
		Base: jsstr.Base(clean, ""),
		Path: r.env.Tree.Resolve(f.Path),
	}
	if name == "" {
		name = d.Base
	}
	top := len(r.frames) == 0
	r.frames = append(r.frames, frame{path: d.Path, name: name, includedAt: includedAt})
	defer func() { r.frames = r.frames[:len(r.frames)-1] }()

	if lines == nil {
		var err error
		if lines, err = r.env.Tree.Load(f.Path); err != nil {
			return nil, r.unreadable(d, err)
		}
	}
	d.Written = lines
	p := newPass(r, d, lines, top)
	if err := p.preprocess(); err != nil {
		return nil, err
	}
	d.Lines = p.out
	if tr := r.env.Trace; tr.On(trace.PreProcessor) {
		tr.Printf(trace.PreProcessor, "%s: %d lines read, %d lines out, %d included files",
			name, len(lines), len(d.Lines), len(d.Includes))
	}
	r.completed = append(r.completed, d)
	return d, nil
}
