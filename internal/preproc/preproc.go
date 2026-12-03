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
// and reads neither the environment nor the clock; the files an #include
// needs are read through Env, and what was done is in the Result.
package preproc

import (
	"slices"
	"strconv"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// Env is what a preprocessing run is given besides the lines.
type Env struct {
	// File is the file the lines are of, named as the build reached it. It
	// is how diagnostics name the file, what __FILE__ and the folder an
	// #include searches last are taken from, and what the file is read as
	// by Tree.
	File string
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

	// Defines are the symbols defined from outside the file, in upper case:
	// -D, and what files read earlier exported. Undefines are the -U symbols.
	Defines, Undefines []string
	// IncludeDirs are the -I folders, absolute and existing.
	IncludeDirs []string
}

func (e *Env) now() time.Time {
	if e.Clock == nil {
		return time.Time{}
	}
	return e.Clock()
}

// Diagnostic is a message about a line of a file.
type Diagnostic struct {
	File    string // as the build reached it
	Line    int    // from 1
	Warning bool   // otherwise an error
	Text    string
}

// String is the diagnostic as the compiler prints it: file:line:error:text,
// or warning in place of error.
func (d Diagnostic) String() string {
	kind := "error"
	if d.Warning {
		kind = "warning"
	}
	return d.File + ":" + strconv.Itoa(d.Line) + ":" + kind + ":" + d.Text
}

// Error says why preprocessing did not complete. The Diagnostics of the
// Result already tell the author what was wrong, and a caller prints none of
// this.
type Error struct {
	Msg string
}

func (e *Error) Error() string { return e.Msg }

// Result is what a run did.
type Result struct {
	// Doc is the preprocessed document of the file, nil if Err is not nil.
	Doc *source.Document
	// Docs are the documents the run made, each when it was complete: a
	// file that is included is before the file that includes it. A file read
	// before another failed is among them; the files that failed are not.
	Docs []*source.Document
	// Diagnostics are every message, in the order they arose, across the
	// files of the run.
	Diagnostics []Diagnostic
	// Exports are the symbols #pragma exportdef added to the symbols defined
	// from outside, in the order added. The files read next are to be given
	// them with Env.Defines.
	Exports []string
	// Err is nil if the file and every file it includes preprocessed
	// without an error. A warning is not one.
	Err error
}

// run is the state of one Run, shared by the files it reads.
type run struct {
	env Env
	reg *source.Registry

	// defines is Env.Defines and then every symbol exported since: what each
	// file read from now on starts with.
	defines []string
	exports []string
	// chain holds the paths of the files being preprocessed, outermost
	// first, to find an #include that closes a loop.
	chain     []string
	diags     []Diagnostic
	completed []*source.Document
}

// Run preprocesses lines, the lines of env.File, and every file they
// include.
//
// The order of events is observable. A directive that stops the pass, a
// live #error or an included file that fails, ends the run there: nothing
// later in the file is looked at, and nothing is reported for it.
func Run(lines []string, env Env) Result {
	r := &run{env: env, reg: env.Registry, defines: slices.Clone(env.Defines)}
	if r.reg == nil {
		r.reg = &source.Registry{}
	}
	doc, err := r.document(env.File, lines)
	res := Result{Docs: r.completed, Diagnostics: r.diags, Exports: r.exports, Err: err}
	if err == nil {
		res.Doc = doc
	}
	return res
}

// document preprocesses one file, given as spec, with the lines it holds.
func (r *run) document(spec string, lines []string) (*source.Document, error) {
	clean := source.SpecFromURI(spec)
	d := &source.Document{
		ID:   r.reg.NewID(),
		Dir:  jsstr.Dir(clean),
		Base: jsstr.Base(clean, ""),
		Path: r.env.Tree.Resolve(spec),
	}
	r.chain = append(r.chain, d.Path)
	defer func() { r.chain = r.chain[:len(r.chain)-1] }()

	p := newPass(r, d, lines)
	if err := p.preprocess(); err != nil {
		return nil, err
	}
	d.Lines = p.out
	r.completed = append(r.completed, d)
	return d, nil
}
