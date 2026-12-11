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
// so a position in the result is a position in the merged text. The result
// also says which line of which file each line of the merged text came from,
// and, of each file's lines, which are active and which symbols its
// conditionals tested.
//
// A preprocess takes a State, the defines in force, and returns the next. It
// returns its messages instead of printing them. They never fail a compile,
// except that an #error may, as Options says.
package preproc

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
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
	// Lines asks for the files read and where each line of the merged text
	// came from (Result.Files and Result.Lines); without it both are nil.
	Lines bool
	// Read, when set, is told of each file an #include reads: how the search
	// found it, and the bytes read.
	Read func(found source.Located, data []byte)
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
	// Files are the files the merged text was read from: the file
	// preprocessed first, then the file of each #include, in the order the
	// #includes were done, a file included twice once for each time. Only a
	// run whose Env asks for Lines has them.
	Files []File
	// Lines says where each line of Text came from: Lines[n-1] is line n, the
	// lines counted as the lexer counts them (token.LineStarts). Messages and
	// errors name the lines of Text; a listing names the line each came from.
	// Only a run whose Env asks for Lines has them.
	Lines []Origin
}

// File is a file a preprocess read.
type File struct {
	// Name is the file's name as messages give it, and Path the path an
	// #include found it at: "" for the file preprocessed first, whose path is
	// the caller's, and for an #include of a file not found, which adds no
	// text.
	Name, Path string
	// Lines are the file's own lines, as it was read, decoded to UTF-8: the
	// lines counted as the lexer counts them, each without its line end and
	// the byte order mark.
	Lines []string
	// Activity is what the preprocess decided about those lines. A line is
	// read with the lines up to its "\n", so a file whose lines end with "\r"
	// alone is read as one line, whose lines are all active or none is.
	Activity source.Activity
}

// Origin is the line of a file that a line of the merged text came from.
type Origin struct {
	// File is the index of the file in Result.Files, and Line the line's
	// number in it, from 1.
	File, Line int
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
	// read are the files read, in the order they were opened, and chunks
	// what each line read put in out, in order.
	read   []readFile
	chunks []chunk
}

// readFile is a file a preprocess has read: the lines of the text read so
// far, as the lexer counts them, each with its line end and any byte order
// mark, and how many lines the text has ended.
type readFile struct {
	name, path string
	lines      []string
	ended      int
	// markAt, when held, is where the mark of a first read that was the mark
	// alone went in the merged text: the next read's text is merged after it,
	// and its line starts there.
	markAt int
	held   bool
	// active says of each of lines whether it is active, and tests are the
	// symbol tests of the file's conditionals.
	active []bool
	tests  []source.SymbolTest
}

// mark records that the lines of the file's last read, those its lines have
// gained since the last mark, are active or not.
func (rf *readFile) mark(active bool) {
	for len(rf.active) < len(rf.lines) {
		rf.active = append(rf.active, active)
	}
}

// chunk is the merged text of one line a file read: where it starts in the
// merged text, the file, the number in the file of the first line the
// read's text is on, and how many lines that text ends, the last at its end
// or not.
type chunk struct {
	at, file, first, ends int
	// inner is how many of the ends are before the text's end: the text is on
	// inner+1 lines of the file.
	inner int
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
	r.push(name, "", src)
	var err error
	for len(r.files) > 0 && !r.stop && err == nil {
		f := r.files[len(r.files)-1]
		line, n := f.nextLine()
		if n <= 0 {
			r.pop()
			continue
		}
		if env.Lines {
			r.note(f, line[:len(line)-1])
		}
		var active bool
		active, err = r.doLine(cstring(line))
		if env.Lines {
			r.read[f.index].mark(active)
		}
	}
	res := Result{
		Text:     string(r.out),
		Messages: r.msgs,
		State:    State{Defs: r.defs, InComment: r.inComment},
		Stop:     r.stop,
	}
	if env.Lines {
		res.Files, res.Lines = r.filesRead(), r.origins()
	}
	return res, err
}

// note records the line raw that the file f read, without the NUL that ends
// it, before it is merged: where its merged text starts, and the lines of
// the file it is on.
func (r *run) note(f *fileFrame, raw []byte) {
	rf := &r.read[f.index]
	if f.swallowed {
		// The read is the mark alone: the file's first line, which ended at
		// the "\n" the reading took, is empty, and the mark is the first
		// character of the next read's line in the merged text.
		f.swallowed = false
		rf.lines = append(rf.lines, "")
		rf.ended++
		rf.markAt, rf.held = len(r.out), true
		return
	}
	at := len(r.out)
	if rf.held {
		at, rf.held = rf.markAt, false
	}
	text := string(raw)
	starts := token.LineStarts(text)
	ends := len(starts) - 1
	inner := ends
	if ends > 0 && starts[ends] == len(raw) {
		inner--
	}
	r.chunks = append(r.chunks, chunk{at: at, file: f.index, first: rf.ended + 1, ends: ends, inner: inner})
	rf.ended += ends
	rf.add(text, starts)
}

// add appends the lines of the text of a read, whose line starts are starts,
// to the file's lines. Every read but a file's last ends with its line end, so
// a read starts a line of its own.
func (rf *readFile) add(text string, starts []int) {
	if starts[len(starts)-1] == len(text) {
		starts = starts[:len(starts)-1]
	}
	for i, at := range starts {
		end := len(text)
		if i+1 < len(starts) {
			end = starts[i+1]
		}
		rf.lines = append(rf.lines, text[at:end])
	}
}

// filesRead returns the files the run read, each with its lines as the lexer
// counts them, each without its line end and the byte order mark.
func (r *run) filesRead() []File {
	out := make([]File, len(r.read))
	for i, rf := range r.read {
		var lines []string
		if len(rf.lines) > 0 {
			lines = make([]string, len(rf.lines))
		}
		for k, line := range rf.lines {
			lines[k] = strings.TrimRight(strings.ReplaceAll(line, mark, ""), "\r\n")
		}
		out[i] = File{Name: rf.name, Path: rf.path, Lines: lines, Activity: source.Activity{Active: rf.active, Tests: rf.tests}}
	}
	return out
}

// origins returns where each line of the merged text came from. A line is
// the line of the file its first character came from: the first line of
// that file's read, and, of a read whose text the lexer takes as more than
// one line, as a file in which a lone "\r" ends a line is, the line of the
// file that many lines on, as far as the read's own text has lines. A line
// that starts at the end of the merged text is the line after the last read.
func (r *run) origins() []Origin {
	starts := token.LineStarts(string(r.out))
	out := make([]Origin, len(starts))
	c, k := -1, 0
	for i, at := range starts {
		for c+1 < len(r.chunks) && r.chunks[c+1].at <= at && at < len(r.out) {
			c, k = c+1, 0
		}
		switch {
		case c < 0:
			out[i] = Origin{File: 0, Line: 1}
		case at == len(r.out):
			last := r.chunks[len(r.chunks)-1]
			out[i] = Origin{File: last.file, Line: last.first + last.ends}
		default:
			ch := r.chunks[c]
			out[i] = Origin{File: ch.file, Line: ch.first + min(k, ch.inner)}
			k++
		}
	}
	return out
}

// cstring is the text of a line: its bytes up to the first NUL.
func cstring(line []byte) string {
	if i := bytes.IndexByte(line, 0); i >= 0 {
		line = line[:i]
	}
	return string(line)
}

// push starts reading the file name, read from path, whose bytes are data.
func (r *run) push(name, path string, data []byte) {
	r.files = append(r.files, &fileFrame{name: name, mem: memFile{buf: data}, index: len(r.read)})
	r.read = append(r.read, readFile{name: name, path: path})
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
// it is skipped or comes to nothing. It reports whether the line is active:
// text on a branch that is not skipped.
func (r *run) doLine(line string) (active bool, err error) {
	var merged string
	skip := leadingMarkLen(line)
	if len(line) <= skip || line[skip] != '#' || r.inComment > 0 {
		active, merged = r.active(), r.text(line)
	} else {
		merged, active, err = r.directive(line, skip)
		if err != nil {
			return false, err
		}
	}
	if merged == "" {
		merged = "\n"
	}
	r.out = append(r.out, merged...)
	return active, nil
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
// not a directive, and then the line is text, active when its branch is.
func (r *run) directive(line string, at int) (text string, active bool, err error) {
	c := &cursor{s: line, pos: at + 1}
	c.skipSpaces()
	word := c.word()
	if !isDirectiveWord(word) {
		return r.text(line), r.active(), nil
	}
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
		return "", false, r.include(c)
	}
	return "", false, nil
}

// isDirectiveWord reports whether word, the word after a line's '#', names a
// directive: one of those directive does.
func isDirectiveWord(word string) bool {
	switch word {
	case "ifdef", "ifndef", "else", "elseifdef", "elseifndef", "endif",
		"error", "warning", "warn", "info", "define", "undef", "include":
		return true
	}
	return false
}

func (r *run) ifdef(c *cursor, invert bool) {
	f := r.files[len(r.files)-1]
	frame := ifFrame{file: f.name, line: f.lineno}
	if !r.active() {
		frame.skip, frame.skipRest = true, true
		r.ifs = append(r.ifs, frame)
		return
	}
	taken := r.test(c.wordAfterSpaces()) != invert
	frame.skip = !taken
	frame.skipRest = taken
	r.ifs = append(r.ifs, frame)
}

// test reports whether name is defined, for a conditional that chooses its
// branch by it, and records the test against the file being read.
func (r *run) test(name string) bool {
	defined := r.defs.Defined(name)
	rf := &r.read[r.files[len(r.files)-1].index]
	rf.tests = append(rf.tests, source.SymbolTest{Name: name, Defined: defined})
	return defined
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
	if r.test(c.wordAfterSpaces()) != invert {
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
	data, path, err := r.openInclude(name)
	if err != nil {
		return err
	}
	r.push(name, path, data)
	return nil
}

// openInclude returns the bytes of the file an #include names, searched as
// OpenSpin searches, and the path it was found at. A file that is not there
// reads as an empty one, found at no path.
func (r *run) openInclude(name string) (data []byte, path string, err error) {
	found, err := source.LocateAs(source.Include, r.env.Roots, name, r.env.Files)
	spec := name
	if err == nil {
		spec = found.Spec
	} else if !errors.Is(err, source.ErrNotFound) {
		return nil, "", err
	}
	if err := r.env.Opens.Record(spec); err != nil {
		return nil, "", err
	}
	if err != nil {
		return nil, "", nil
	}
	data, loadErr := r.env.Files.LoadBinary(found.Path)
	if loadErr != nil {
		return nil, "", nil
	}
	if r.env.Read != nil {
		r.env.Read(found, data)
	}
	return data, found.Path, nil
}
