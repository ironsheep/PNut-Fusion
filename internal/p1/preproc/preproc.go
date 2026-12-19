// Package preproc is the preprocessor of the P1 compiler, in OpenSpin's
// dialect. It is a different language from the P2 preprocessor, and shares
// nothing with it but the files it reads.
//
// A directive is a line whose first character is "#", on a file's first line
// the first after its byte order mark. Names are case sensitive. A define is
// replaced by its text in one pass, and only a name that starts with a letter
// or an underscore is replaced. Brace comments are counted word by word across
// a file's lines, outside strings and ' comments, and a line inside a brace
// comment is left alone. Text is merged, not kept as lines of files: the lines
// of an #include follow the #include line, and every line a directive or a
// skipped branch removes becomes an empty one, so a position in the result is a
// position in the merged text. The result also says which line of which file
// each line of the merged text came from, so that a place in the merged text
// can be named by the file and line it is on, and, when asked, of each file's
// lines, which are active and which symbols its conditionals tested.
//
// A preprocess takes a State, the defines in force, and returns the next. It
// returns its messages instead of printing them. Whether an error among them
// fails the compile is for Options to say.
package preproc

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// Level is how serious a message is.
type Level uint8

const (
	// LevelError is an error message; it fails the compile under
	// Options.Strict.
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

// Options are the rules a preprocess follows. Without either, an error is a
// message only, an #error among them, and the compile goes on.
type Options struct {
	// Alternate is OpenSpin's alternate rules: a name defined as nothing is not
	// substituted, and every #error line ends the compile where it stands,
	// whether its branch is live or skipped.
	Alternate bool
	// Strict makes an error fail the compile. The rest of the text is still
	// read, so that every error in it is reported, but an #error in a live
	// branch ends the reading where it stands.
	Strict bool
}

// OpenSpin returns the options of an OpenSpin compile, with or without its -a
// switch, which exists only there.
func OpenSpin(alternate bool) Options { return Options{Alternate: alternate} }

// Unified returns the options of a compile under the unified switches, where
// an error the preprocessor reports fails the compile, as it does on P2.
func Unified() Options { return Options{Strict: true} }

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
	// Path is the path the file preprocessed first was read from, by which an
	// #include of it is known; its name when it is "".
	Path string
	// Opens notes every file an #include opens, found or not, and refuses the
	// open past its limit. When it is nil, the run keeps its own log with
	// the limit source.MaxOpens.
	Opens   *source.OpenLog
	Options Options
	// Lines asks for the text of each file read and what the preprocess
	// decided about its lines (File.Lines and File.Activity); without it both
	// are nil.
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
	// Stop says the compile ends here, for an error among Messages. When that
	// is an #error, Text is what was merged before it.
	Stop bool
	// Files are the files the merged text was read from: the file
	// preprocessed first, then the file of each #include, in the order the
	// #includes were done, a file included twice once for each time.
	Files []File
	// Lines says where each line of Text came from: Lines[n-1] is line n, the
	// lines counted as the lexer counts them (token.LineStarts). It is the
	// map by which a place in Text is named by its file's own name and line,
	// in an error and in a listing alike.
	Lines []Origin
}

// Source is the merged text as a source file of its own: Text with the byte
// order marks that begin the lines of its included files taken out, and one
// mark at its start, so the file reads back as the UTF-8 it is.
func (r Result) Source() []byte {
	text := strings.ReplaceAll(r.Text, "\n"+mark, "\n")
	if !strings.HasPrefix(text, mark) {
		text = mark + text
	}
	return []byte(text)
}

// File is a file a preprocess read.
type File struct {
	// Name is the file's name as messages give it, and Path the path it was
	// read from: Env.Path for the file preprocessed first, and "" for an
	// #include of a file that could not be opened, which adds no text.
	Name, Path string
	// Lines are the file's own lines, as it was read, decoded to UTF-8: the
	// lines counted as the lexer counts them, each without its line end and
	// the byte order mark. Only a run whose Env asks for Lines has them.
	Lines []string
	// Activity is what the preprocess decided about those lines. A line is
	// read with the lines up to its "\n", so a file whose lines end with "\r"
	// alone is read as one line, whose lines are all active or none is. Only
	// a run whose Env asks for Lines has it.
	Activity source.Activity
}

// RecursiveIncludeError is an #include of a file that is being read already,
// made in the state the file began to be read in, with the same defines and
// the same conditionals open: the file would be read again from inside
// itself, without end. An #include of a file being read in another state,
// as a file guarded by an #ifndef of a name it defines is, is read.
type RecursiveIncludeError struct {
	// Name is the file's name as the #include gives it.
	Name string
}

func (e *RecursiveIncludeError) Error() string {
	return "File [" + e.Name + "] includes itself; remove this #include, or guard the file with #ifndef"
}

// IncludeError is an #include that ends the preprocess, at the file and line
// it is on: a *source.AmbiguousError or a *RecursiveIncludeError.
type IncludeError struct {
	File string
	Line int
	Err  error
}

func (e *IncludeError) Error() string { return e.Err.Error() }

func (e *IncludeError) Unwrap() error { return e.Err }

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

// branch is what a conditional that is open has decided.
type branch struct {
	// skip is set while the branch in force is not taken.
	skip bool
	// skipRest is set once a branch has been taken, or the conditional began in a
	// skipped branch, so every later branch is skipped.
	skipRest bool
	sawElse  bool
}

// ifFrame is a conditional that is open: the reading of the file it began
// in, and the line it began on.
type ifFrame struct {
	owner *fileFrame
	line  int
	branch
}

// entryState is the state a file begins to be read in, which decides what
// its reading does: the defines in force, and what the conditionals open
// have decided.
type entryState struct {
	defs     []Define
	branches []branch
}

func (s entryState) equal(o entryState) bool {
	return slices.Equal(s.defs, o.defs) && slices.Equal(s.branches, o.branches)
}

// run is one preprocess.
type run struct {
	env   Env
	defs  Defs
	ifs   []ifFrame
	files []*fileFrame
	out   []byte
	msgs  []Message
	// stop ends the reading at the line it is set on, and failed fails the
	// compile once the reading has ended.
	stop, failed bool
	// read are the files read, in the order they were opened, and chunks
	// what each line read put in out, in order.
	read   []readFile
	chunks []chunk
}

// readFile is a file a preprocess has read: how many lines the text read so
// far has ended, and, for a run whose Env asks for Lines, those lines, as
// the lexer counts them, each with its line end and any byte order mark.
type readFile struct {
	name, path string
	lines      []string
	ended      int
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
// env.Opens, or an *IncludeError: a *source.AmbiguousError when the name of
// an #include is two files that differ from it only in letter case, or a
// *RecursiveIncludeError.
// The Result is what had been done up to there.
func Run(name string, src []byte, st State, env Env) (Result, error) {
	env.Roots.Order = source.OpenSpin
	if env.Opens == nil {
		env.Opens = &source.OpenLog{Max: source.MaxOpens}
	}
	r := &run{env: env, defs: st.Defs}
	r.push(name, env.Path, src)
	var err error
	for len(r.files) > 0 && !r.stop && err == nil {
		f := r.current()
		line, n := f.nextLine()
		if n <= 0 {
			r.pop()
			continue
		}
		r.note(f, line[:len(line)-1])
		var active bool
		active, err = r.doLine(cstring(line))
		if env.Lines {
			r.read[f.index].mark(active)
		}
	}
	return Result{
		Text:     string(r.out),
		Messages: r.msgs,
		State:    State{Defs: r.defs},
		Stop:     r.stop || r.failed,
		Files:    r.filesRead(),
		Lines:    r.origins(),
	}, err
}

// current is the file being read.
func (r *run) current() *fileFrame { return r.files[len(r.files)-1] }

// note records the line raw that the file f read, without the NUL that ends
// it, before it is merged: where its merged text starts, and the lines of
// the file it is on.
func (r *run) note(f *fileFrame, raw []byte) {
	rf := &r.read[f.index]
	text := string(raw)
	starts := token.LineStarts(text)
	ends := len(starts) - 1
	inner := ends
	if ends > 0 && starts[ends] == len(raw) {
		inner--
	}
	r.chunks = append(r.chunks, chunk{at: len(r.out), file: f.index, first: rf.ended + 1, ends: ends, inner: inner})
	rf.ended += ends
	if r.env.Lines {
		rf.add(text, starts)
	}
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
// that starts at the end of the merged text is where the file preprocessed
// first ends, every #include in it having ended before it: the line after its
// last read, though the last text read may be an #include's.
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
			out[i] = Origin{File: 0, Line: r.read[0].ended + 1}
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

// push starts reading the file name, read from path, whose bytes are data,
// in the state the run is in now.
func (r *run) push(name, path string, data []byte) {
	f := &fileFrame{name: name, path: cmp.Or(path, name), mem: memFile{buf: data}, index: len(r.read), entry: r.state()}
	r.files = append(r.files, f)
	r.read = append(r.read, readFile{name: name, path: path})
}

// pop ends the file being read. Each conditional that began in this reading
// of the file is reported unterminated and dropped, innermost first; one that
// began in another reading of a file of the same name, which may still be
// being read, is left to that reading's end.
func (r *run) pop() {
	f := r.current()
	for _, frame := range slices.Backward(r.ifs) {
		if frame.owner == f {
			r.report(LevelError, fmt.Sprintf("Unterminated #if starting at line %d", frame.line))
		}
	}
	r.ifs = slices.DeleteFunc(r.ifs, func(frame ifFrame) bool { return frame.owner == f })
	r.files = r.files[:len(r.files)-1]
}

// state is the state a file begun now would begin to be read in.
func (r *run) state() entryState {
	s := entryState{defs: r.defs.All()}
	for _, frame := range r.ifs {
		s.branches = append(s.branches, frame.branch)
	}
	return s
}

// rereads reports whether a file read from path, begun now, would read again
// a file being read, from inside it, in the state that reading began in.
func (r *run) rereads(path string) bool {
	path = filepath.Clean(path)
	now := r.state()
	for _, f := range r.files {
		if filepath.Clean(f.path) == path && f.entry.equal(now) {
			return true
		}
	}
	return false
}

// report adds a message at the line the current file has read to.
func (r *run) report(level Level, text string) {
	f := r.current()
	r.msgs = append(r.msgs, Message{File: f.name, Line: f.lineno, Level: level, Text: text})
	if level == LevelError && r.env.Options.Strict {
		r.failed = true
	}
}

func (r *run) active() bool {
	return len(r.ifs) == 0 || !r.ifs[len(r.ifs)-1].skip
}

// leadingMarkLen is how many bytes at the start of a line are the byte order
// mark, which a file's first line begins with in the merged text: a directive
// on a file's first line follows it.
func leadingMarkLen(line string) int {
	if strings.HasPrefix(line, mark) {
		return len(mark)
	}
	return 0
}

// doLine merges one line of the current file: a directive is done, and the
// line becomes an empty one; any other line is substituted, or becomes empty if
// it is skipped or comes to nothing. It reports whether the line is active:
// text on a branch that is not skipped.
func (r *run) doLine(line string) (active bool, err error) {
	var merged string
	skip := leadingMarkLen(line)
	if len(line) <= skip || line[skip] != '#' || r.current().inComment > 0 {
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
		if o := r.env.Options; o.Alternate || (o.Strict && live) {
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
	f := r.current()
	frame := ifFrame{owner: f, line: f.lineno}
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
	if r.env.Lines {
		rf := &r.read[r.current().index]
		rf.tests = append(rf.tests, source.SymbolTest{Name: name, Defined: defined})
	}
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
// conditional open, which names the directive's own keyword.
func orphanElseifText(keyword string) string { return "#" + keyword + " without matching #if" }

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
// not white space to the line's end, "\n" or "\r\n", with its own names
// substituted at once.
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
	value := strings.TrimSuffix(c.restOfLine(), "\r")
	r.defs = r.defs.Define(name, r.expand(value))
}

// include does an #include, when the branch is live: the named file, searched
// for as OpenSpin searches, is read from its first line next. A name that is
// not between double quotes, and a file that cannot be opened, are reported;
// an empty file adds nothing. An #include that would read a file being read
// again from inside it, in the state that reading began in, is a
// *RecursiveIncludeError.
func (r *run) include(c *cursor) error {
	if !r.active() {
		return nil
	}
	name, ok := c.quoted()
	if !ok {
		r.report(LevelError, msgIncludeNoName)
		return nil
	}
	found, err := source.LocateAs(source.Include, r.env.Roots, name, r.env.Files)
	var ambiguous *source.AmbiguousError
	switch {
	case errors.Is(err, source.ErrNotFound):
		if err := r.env.Opens.Record(name); err != nil {
			return err
		}
		r.cannotOpen(name)
		return nil
	case errors.As(err, &ambiguous):
		return r.includeError(err)
	case err != nil:
		return err
	case r.rereads(found.Path):
		return r.includeError(&RecursiveIncludeError{Name: name})
	}
	if err := r.env.Opens.Record(found.Spec); err != nil {
		return err
	}
	data, err := r.env.Files.LoadBinary(found.Path)
	if err != nil {
		r.cannotOpen(name)
		return nil
	}
	if r.env.Read != nil {
		r.env.Read(found, data)
	}
	r.push(name, found.Path, data)
	return nil
}

// includeError is err at the line the current file has read to.
func (r *run) includeError(err error) error {
	f := r.current()
	return &IncludeError{File: f.name, Line: f.lineno, Err: err}
}

// cannotOpen reports that the file an #include names, name, could not be
// opened, and records it as a file read that adds no text.
func (r *run) cannotOpen(name string) {
	r.report(LevelError, "Unable to open file "+name)
	r.push(name, "", nil)
}
