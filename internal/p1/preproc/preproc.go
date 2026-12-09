// Package preproc is the preprocessor of the P1 compiler, in OpenSpin's
// dialect. It is a different language from the P2 preprocessor, and shares
// nothing with it but the files it reads.
//
// A directive is a line whose first character is "#". Names are case
// sensitive. A define is replaced by its text in one pass, and only a name that
// starts with a letter is replaced. Braces are counted word by word across
// lines, and a line inside a brace comment is left alone. Text is merged, not
// kept as lines of files: the lines of an #include follow the #include line,
// and every line a directive or a skipped branch removes becomes an empty one,
// so a position in the result is a position in the merged text.
//
// A preprocess takes a State, the defines in force, and returns the next. It
// returns its messages instead of printing them. They never fail a compile,
// except that an #error may, as Options says.
package preproc

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// Level is how serious a message is.
type Level uint8

const (
	// LevelError is an error message; it does not fail the compile by itself.
	LevelError Level = iota
	// LevelWarning is a warning.
	LevelWarning
	// LevelInfo is an information message.
	LevelInfo
)

func (l Level) String() string {
	switch l {
	case LevelWarning:
		return "warning"
	case LevelInfo:
		return "info"
	}
	return "error"
}

// Message is something the preprocessor reports. File is the name of the file
// as it was given, and Line is the line of that file, counted from 1 by the
// file's own lines.
type Message struct {
	File  string
	Line  int
	Level Level
	Text  string
}

// String is the message as OpenSpin writes it on its error stream, without the
// line end: file:line: level: text.
func (m Message) String() string {
	return fmt.Sprintf("%s:%d: %s: %s", m.File, m.Line, m.Level, m.Text)
}

// ErrorStop is when an #error directive ends the compile.
type ErrorStop uint8

const (
	// ErrorMessageOnly reports the message and goes on, as OpenSpin does
	// without its alternate rules.
	ErrorMessageOnly ErrorStop = iota
	// ErrorStopAny ends the compile at every #error line, whether its branch is
	// live or skipped, as OpenSpin does with its alternate rules.
	ErrorStopAny
	// ErrorStopLive ends the compile at an #error line in a live branch.
	ErrorStopLive
)

// Options are the rules a preprocess follows.
type Options struct {
	// Alternate is OpenSpin's alternate rules: a name defined as nothing is not
	// substituted.
	Alternate bool
	// ErrorStop is when an #error ends the compile.
	ErrorStop ErrorStop
}

// OpenSpin returns the options of an OpenSpin compile, with or without its -a
// switch, which exists only there.
func OpenSpin(alternate bool) Options {
	if alternate {
		return Options{Alternate: true, ErrorStop: ErrorStopAny}
	}
	return Options{}
}

// Unified returns the options of a compile under the unified switches, where an
// #error in a live branch always fails the compile.
func Unified() Options { return Options{ErrorStop: ErrorStopLive} }

// FS is the files a preprocess reads: the search of an #include and the bytes
// of the file it finds. source.Tree is one.
type FS interface {
	source.Files
	LoadBinary(name string) ([]byte, error)
}

// Env is what a preprocess reads and the rules it follows.
type Env struct {
	Files FS
	// Roots are the folders an #include is searched in. The search is always
	// OpenSpin's.
	Roots source.Roots
	// Opens notes every file an #include opens, found or not, and refuses the
	// open past its limit. When it is nil, the run keeps its own log with
	// the limit source.MaxOpens, so an #include that reaches itself always
	// ends.
	Opens   *source.OpenLog
	Options Options
}

// Result is a preprocess's output.
type Result struct {
	// Text is the merged text: UTF-8, with the byte order mark at the start of
	// every file's first line, and a first byte above 127 of a Latin-1 file
	// as it was read.
	Text     string
	Messages []Message
	// State is the state the next preprocess starts from.
	State State
	// Stop says an #error ended the compile where it stood: Text is what was
	// merged before it.
	Stop bool
}

const (
	msgElseOrphan    = "#else without matching #if"
	msgElseTwice     = "multiple #else statements in #if"
	msgEndifOrphan   = "#endif without matching #if"
	msgIncludeNoName = "no string found for include"
)

// ifFrame is a conditional that is open: the file it began in, found again by
// name, and the line it began on.
type ifFrame struct {
	file string
	line int
	// skip is set while the branch in force is not taken.
	skip bool
	// skipRest is set once a branch has been taken, or the conditional began in a
	// skipped branch, so every later branch is skipped.
	skipRest bool
	sawElse  bool
}

// run is one preprocess.
type run struct {
	env       Env
	defs      Defs
	inComment int
	ifs       []ifFrame
	files     []*fileFrame
	out       []byte
	msgs      []Message
	stop      bool
}

// Run preprocesses the file name, whose bytes are src, starting from st.
// The error, which is nil unless the run could not finish, is
// source.ErrTooManyFiles when an #include opens a file past the limit of
// env.Opens, or a *source.AmbiguousError when the name of an #include is two
// files that differ from it only in letter case. The Result is what had been
// done up to there.
func Run(name string, src []byte, st State, env Env) (Result, error) {
	env.Roots.Order = source.OpenSpin
	if env.Opens == nil {
		env.Opens = &source.OpenLog{Max: source.MaxOpens}
	}
	r := &run{env: env, defs: st.Defs, inComment: st.carriedComment()}
	r.push(name, src)
	var err error
	for len(r.files) > 0 && !r.stop && err == nil {
		f := r.files[len(r.files)-1]
		line, n := f.nextLine()
		if n <= 0 {
			r.pop()
			continue
		}
		err = r.doLine(cstring(line))
	}
	return Result{
		Text:     string(r.out),
		Messages: r.msgs,
		State:    State{Defs: r.defs, InComment: r.inComment},
		Stop:     r.stop,
	}, err
}

// cstring is the text of a line: its bytes up to the first NUL.
func cstring(line []byte) string {
	if i := bytes.IndexByte(line, 0); i >= 0 {
		line = line[:i]
	}
	return string(line)
}

func (r *run) push(name string, data []byte) {
	r.files = append(r.files, &fileFrame{name: name, mem: memFile{buf: data}})
}

// pop ends the file being read. A conditional that began in a file of the same
// name is reported unterminated and dropped, innermost first, which may be one
// that began in an earlier file of that name that is still being read.
func (r *run) pop() {
	f := r.files[len(r.files)-1]
	kept := r.ifs[:0:0]
	for i := len(r.ifs) - 1; i >= 0; i-- {
		frame := r.ifs[i]
		if frame.file != f.name {
			kept = append(kept, frame)
			continue
		}
		r.report(LevelError, fmt.Sprintf("Unterminated #if starting at line %d", frame.line))
	}
	for i, j := 0, len(kept)-1; i < j; i, j = i+1, j-1 {
		kept[i], kept[j] = kept[j], kept[i]
	}
	r.ifs = kept
	r.files = r.files[:len(r.files)-1]
}

// report adds a message at the line the current file has read to.
func (r *run) report(level Level, text string) {
	f := r.files[len(r.files)-1]
	r.msgs = append(r.msgs, Message{File: f.name, Line: f.lineno, Level: level, Text: text})
}

func (r *run) active() bool {
	return len(r.ifs) == 0 || !r.ifs[len(r.ifs)-1].skip
}

// leadingMarkLen is how many bytes at the start of a line are the byte order
// mark that a directive follows. The comparison OpenSpin makes against the
// mark never matches the mark's bytes, so it is none, and the first line of a
// file is text.
func leadingMarkLen(string) int { return 0 }

// doLine merges one line of the current file: a directive is done, and the
// line becomes an empty one; any other line is substituted, or becomes empty if
// it is skipped or comes to nothing.
func (r *run) doLine(line string) error {
	var merged string
	skip := leadingMarkLen(line)
	if len(line) <= skip || line[skip] != '#' || r.inComment > 0 {
		merged = r.text(line)
	} else {
		var err error
		merged, err = r.directive(line, skip)
		if err != nil {
			return err
		}
	}
	if merged == "" {
		merged = "\n"
	}
	r.out = append(r.out, merged...)
	return nil
}

// text substitutes a line that is not a directive. A line in a skipped branch
// has no text.
func (r *run) text(line string) string {
	if !r.active() {
		return ""
	}
	return r.expand(line)
}

// directive does the directive on line, whose "#" is at line[at]. It returns the
// text the line leaves behind, which is none unless the word after the "#" is
// not a directive, and then the line is text.
func (r *run) directive(line string, at int) (string, error) {
	c := &cursor{s: line, pos: at + 1}
	c.skipSpaces()
	word := c.word()
	switch word {
	case "ifdef":
		r.ifdef(c, false)
	case "ifndef":
		r.ifdef(c, true)
	case "else":
		r.elseBranch()
	case "elseifdef":
		r.elseifdef(c, false, word)
	case "elseifndef":
		r.elseifdef(c, true, word)
	case "endif":
		r.endif()
	case "error":
		live := r.active()
		r.message(c, LevelError)
		if stop := r.env.Options.ErrorStop; stop == ErrorStopAny || (stop == ErrorStopLive && live) {
			r.stop = true
		}
	case "warning", "warn":
		r.message(c, LevelWarning)
	case "info":
		r.message(c, LevelInfo)
	case "define":
		r.define(c, true)
	case "undef":
		r.define(c, false)
	case "include":
		return "", r.include(c)
	default:
		return r.text(line), nil
	}
	return "", nil
}

func (r *run) ifdef(c *cursor, invert bool) {
	f := r.files[len(r.files)-1]
	frame := ifFrame{file: f.name, line: f.lineno}
	if !r.active() {
		frame.skip, frame.skipRest = true, true
		r.ifs = append(r.ifs, frame)
		return
	}
	taken := r.defs.Defined(c.wordAfterSpaces()) != invert
	frame.skip = !taken
	frame.skipRest = taken
	r.ifs = append(r.ifs, frame)
}

func (r *run) elseBranch() {
	if len(r.ifs) == 0 {
		r.report(LevelError, msgElseOrphan)
		return
	}
	top := &r.ifs[len(r.ifs)-1]
	if top.sawElse {
		r.report(LevelError, msgElseTwice)
		return
	}
	top.sawElse = true
	top.skip = top.skipRest
}

// orphanElseifText is the message for an #elseifdef or #elseifndef with no
// conditional open. It is the #else message, whichever the keyword.
func orphanElseifText(string) string { return msgElseOrphan }

// elseifdef does an #elseifdef or, inverted, an #elseifndef. It does not
// look at whether the conditional has had its #else.
func (r *run) elseifdef(c *cursor, invert bool, keyword string) {
	if len(r.ifs) == 0 {
		r.report(LevelError, orphanElseifText(keyword))
		return
	}
	top := &r.ifs[len(r.ifs)-1]
	if top.skipRest {
		top.skip = true
		return
	}
	if r.defs.Defined(c.wordAfterSpaces()) != invert {
		top.skip, top.skipRest = false, true
	} else {
		top.skip = true
	}
}

func (r *run) endif() {
	if len(r.ifs) == 0 {
		r.report(LevelError, msgEndifOrphan)
		return
	}
	r.ifs = r.ifs[:len(r.ifs)-1]
}

// message reports the rest of the line, with the level's name before it and the
// space after the directive's word still in it, when the branch is live.
func (r *run) message(c *cursor, level Level) {
	if !r.active() {
		return
	}
	r.report(level, "#"+level.String()+": "+c.restOfLine())
}

// define does a #define, or an #undef, when the branch is live. The value of a
// define is the rest of the line after the name, from its first character that is
// not white space, with its own names substituted at once. A "\r" at the end of a
// line stays in it.
func (r *run) define(c *cursor, isDef bool) {
	if !r.active() {
		return
	}
	name := c.wordAfterSpaces()
	if name == "" || classOf(name[0]) != classIdent {
		r.report(LevelError, name+" is not a valid identifier for define")
		return
	}
	if !isDef {
		r.defs = r.defs.Undef(name)
		return
	}
	if r.defs.Defined(name) {
		r.report(LevelWarning, "redefining `"+name+"'")
	}
	c.skipSpaces()
	r.defs = r.defs.Define(name, r.expand(c.restOfLine()))
}

// include does an #include, when the branch is live: the named file is read
// from its first line next. A name that is not between double quotes is
// reported. A file that is not found, or is empty, adds nothing and says
// nothing.
func (r *run) include(c *cursor) error {
	if !r.active() {
		return nil
	}
	name, ok := c.quoted()
	if !ok {
		r.report(LevelError, msgIncludeNoName)
		return nil
	}
	data, err := r.openInclude(name)
	if err != nil {
		return err
	}
	r.push(name, data)
	return nil
}

// openInclude returns the bytes of the file an #include names, searched as
// OpenSpin searches. A file that is not there reads as an empty one.
func (r *run) openInclude(name string) ([]byte, error) {
	found, err := source.Locate(source.Include, r.env.Roots, name, r.env.Files)
	spec := name
	if err == nil {
		spec = found.Spec
	} else if !errors.Is(err, source.ErrNotFound) {
		return nil, err
	}
	if err := r.env.Opens.Record(spec); err != nil {
		return nil, err
	}
	if err != nil {
		return nil, nil
	}
	data, loadErr := r.env.Files.LoadBinary(found.Path)
	if loadErr != nil {
		return nil, nil
	}
	return data, nil
}
