package token

import (
	"errors"
	"unicode/utf16"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// Lex returns the tokens of doc, the last of them a TypeEndFile. The
// language version doc selects decides which built-in names it has; any
// other name is a TypeUndefined.
//
// A line's tokens end with one TypeEnd, which a line with no tokens does
// not get. A '...' joins the next line to the current one and drops the
// rest of the current one. Comments are skipped: {{ }} does not nest, { }
// does, and either may run over lines.
//
// In a DEBUG that starts a line, the text between backticks is a string:
// after DEBUG( and a backtick, and again after the closing parenthesis of
// each backtick command, its characters up to the next backtick, or failing
// that the next ')', are emitted as string characters at their own offsets.
func Lex(doc *source.Document) ([]Token, error) {
	l := newLexer(doc)
	for !l.done {
		if err := l.scan(); err != nil {
			return nil, err
		}
	}
	return l.toks, nil
}

// LexAll lexes doc as Lex does, but goes on past each lexical error that
// belongs to one element: a bad number, a name that is too long, a character
// that is no operator, a stray "}" or an empty string. The element is skipped
// and stands in the tokens as a Broken term, a TypeUndefined with no name, and
// the error is kept. Errors that swallow the rest of the text (a comment, a
// string or a brace that is never closed) end the lexing: the Errors say so
// with Barrier, and the tokens are those read before it, with no end of file.
//
// The errors are in source order. They are nil when the text has none, and
// then the tokens are Lex's.
func LexAll(doc *source.Document) ([]Token, *Errors) {
	l := newLexer(doc)
	l.resume = true
	for !l.done {
		if err := l.scan(); err != nil {
			if e, ok := errors.AsType[*Error](err); ok {
				l.errs = append(l.errs, e)
			}
			l.barrier = true
			break
		}
	}
	if len(l.errs) == 0 {
		return l.toks, nil
	}
	return l.toks, &Errors{List: l.errs, Barrier: l.barrier}
}

// Errors are the lexical errors of one document that LexAll found, in source
// order. When Barrier is set the last of them is one that ended the lexing.
type Errors struct {
	List    []*Error
	Barrier bool
}

// Error is the text of the first of the errors.
func (e *Errors) Error() string { return e.List[0].Msg }

// newLexer returns a lexer at the start of doc.
func newLexer(doc *source.Document) *lexer {
	l := &lexer{doc: doc, version: doc.Version, index: -1, line: doc.LineAt(-1), lastWasEnd: true}
	l.nextLine()
	return l
}

// lexer reads one document, a line at a time. It keeps two cursors in the
// line, as PNut-TS does: rest, the start of the text still to scan, and
// pos, the offset tokens are reported at. They move together until a step
// reaches the end of the line. Then pos moves on but rest stays where that
// step began, and the text from there (the stale tail) is what the next
// scan reads for whitespace and comments before it sees the end of the
// line. A stale tail that starts with '{' is therefore skipped once more as
// a comment.
type lexer struct {
	doc     *source.Document
	version int

	index int         // index of the current line in doc.Lines
	line  source.Line // the current line
	text  []uint16    // the current line in UTF-16 units
	rest  int         // index in text of the text still to scan
	pos   int         // offset of the scan in the line
	eol   bool        // the current line is used up
	eof   bool        // there is no line after the current one

	// at is the location a single token is reported at: where the last
	// step began, or the end of the line.
	at struct{ file, line, offset int }

	lastWasEnd bool // the last token emitted is a TypeEnd
	lastEnd    int  // the column after the last token emitted
	done       bool // the TypeEndFile is emitted
	toks       []Token
	markers    []Marker // the keep markers read
	// code is how many of the first counted tokens are not the ends of lines.
	code, counted int

	// debug is where the scan is in a DEBUG statement's backtick strings,
	// and parens the depth of parentheses inside a backtick command. A
	// scan that starts a line leaves the DEBUG statement; parens is reset
	// only by a backtick.
	debug  debugState
	parens int

	// resume is set for a lexing that goes on past the errors of one element
	// (LexAll); errs are the errors it has found, and barrier is set when it
	// ended at one that swallows the rest of the text.
	resume  bool
	errs    []*Error
	barrier bool
}

// debugState is where the scan is in a DEBUG statement.
type debugState uint8

const (
	notInDebug        debugState = iota
	foundDebug                   // DEBUG started the line
	foundOpenParen               // its '(' is read
	inLeadingTick                // a backtick after the '(' opened a string
	waitingCloseParen            // a backtick command's parentheses are open
	inTrailingTick               // the command closed: the string goes on
)

// maxNameLen is the longest name, in characters.
const maxNameLen = 30

// scan reads past whitespace, line continuations and comments, then emits
// the next token, or the characters of a string. The order of the steps is
// PNut-TS's and decides results: a continuation is only seen before the
// comments are skipped, and a {{ after a { comment is read as a { comment.
// Inside a backtick string after a command, whitespace is kept as part of
// the string.
func (l *lexer) scan() error {
	first := l.pos == 0
	if first {
		l.debug = notInDebug
	}
	if l.debug != inTrailingTick {
		l.skipSpace()
	}
	if l.hasPrefix("...") {
		for {
			l.nextLine()
			l.skipSpace()
			if l.eof || !l.hasPrefix("...") {
				break
			}
		}
	}
	if l.hasPrefix("{{") {
		for {
			if err := l.skipDocComment(); err != nil {
				return err
			}
			l.skipSpace()
			if !l.hasPrefix("{{") {
				break
			}
		}
	}
	if l.hasPrefix("{") {
		for {
			l.noteBraceMarker()
			if err := l.skipComment(); err != nil {
				return err
			}
			l.skipSpace()
			if !l.hasPrefix("{") {
				break
			}
		}
	}

	switch c := l.unit(0); {
	case l.eof:
		l.mark()
		l.emit(Token{Type: spin2.TypeEndFile})
		l.done = true
	case l.eol:
		l.mark()
		l.nextLine()
		l.emit(Token{Type: spin2.TypeEnd})
	case l.debug == inLeadingTick, l.debug == inTrailingTick:
		return l.tickString()
	case c == '"':
		return l.str()
	case c == '\'':
		if l.unit(1) == '\'' {
			l.noteMarker(source.KeepMarker(l.text16(2, l.restLen())))
		}
		l.mark()
		l.nextLine()
		l.emit(Token{Type: spin2.TypeEnd})
	case isDigit(c):
		return l.decimal()
	case c == '$':
		return l.dollar()
	case c == '%':
		return l.percent()
	case c == '}':
		return l.lexical(errtext.StrayClosingBrace, 1)
	case isNameStart(c):
		return l.name(first)
	default:
		return l.operator()
	}
	return nil
}

// name reads a name: a built-in one becomes its token, with its value as a
// signed 32-bit number, so TRUE is -1; any other is a TypeUndefined carrying
// the name upper-cased. first reports that the scan started the line, which
// a DEBUG must for backtick strings to be read in it.
func (l *lexer) name(first bool) error {
	n := 1
	for n < l.restLen() && isNameChar(l.unit(n)) {
		n++
	}
	if n > maxNameLen {
		return l.lexical(errtext.SymbolTooLong, n)
	}
	name := l.upperText(n)
	t := Token{Type: spin2.TypeUndefined, Name: name, Len: n}
	if b, ok := symbols.Lookup(name, l.version); ok {
		t = Token{Type: b.Type, Value: int64(int32(b.Value)), Name: name, Len: n}
		if b.Type == spin2.TypeDebug && first {
			l.debug = foundDebug
		}
	}
	l.skip(n)
	l.emit(t)
	return nil
}

// operator reads an operator or other punctuation, the longest that fits.
func (l *lexer) operator() error {
	var b [3]byte
	n := 0
	for n < len(b) && n < l.restLen() && l.unit(n) < 0x80 {
		b[n] = byte(l.unit(n))
		n++
	}
	op, ok := symbols.MatchOperator(string(b[:n]))
	if !ok {
		width := 1
		if hi := l.unit(0); hi >= 0xD800 && hi < 0xDC00 && l.unit(1) >= 0xDC00 && l.unit(1) < 0xE000 {
			width = 2
		}
		return l.lexical(errtext.UnrecognizedCharacter, width)
	}
	t := Token{Type: op.Type, Name: op.Text, Len: len(op.Text)}
	if op.Type == spin2.TypeOp {
		t.Value = int64(op.Code.Value())
	}
	l.skip(len(op.Text))
	l.emit(t)
	l.debugPunctuation(op.Type)
	return nil
}

// debugPunctuation follows a DEBUG statement through its parentheses and
// backticks.
func (l *lexer) debugPunctuation(typ spin2.ElementType) {
	switch {
	case typ == spin2.TypeLeft && l.debug == foundDebug:
		l.debug = foundOpenParen
	case typ == spin2.TypeLeft && l.debug == waitingCloseParen:
		l.parens++
	case typ == spin2.TypeRight && l.debug == waitingCloseParen:
		if l.parens > 0 {
			l.parens--
		}
		if l.parens == 0 {
			l.debug = inTrailingTick
		}
	case typ == spin2.TypeTick:
		if l.debug == foundOpenParen {
			l.debug = inLeadingTick
		}
		l.parens = 0
	}
}

// str reads a double-quoted string and emits its characters, with a
// mid-string comma between each two. Each character is reported one offset
// to the left of where it is, the first at the opening quote, as PNut-TS
// reports them; DEBUG output that quotes the source by these offsets
// depends on it.
func (l *lexer) str() error {
	end := l.indexOf('"', 1)
	switch {
	case end < 0:
		return l.fail(errtext.NoClosingQuote)
	case end == 1:
		return l.lexical(errtext.EmptyString, 2)
	}
	l.chars(1, end, l.pos)
	l.skip(end + 1)
	return nil
}

// tickString reads the string part of a DEBUG backtick string: the rest up
// to its first backtick, or failing that its first ')'. Its characters are
// reported at their own offsets, once its braces are found to be sound.
// Nothing is read when the rest starts with the end, or has none; either way
// the scan then waits for a backtick command's closing parenthesis.
func (l *lexer) tickString() error {
	end := l.indexOf('`', 0)
	if end < 0 {
		end = l.indexOf(')', 0)
	}
	if end > 0 {
		if err := l.checkTickBraces(end); err != nil {
			return err
		}
		l.chars(0, end, l.pos)
		l.skip(end)
	}
	l.lastWasEnd = false
	l.debug = waitingCloseParen
	return nil
}

// chars emits units from to to-1 of the rest as string characters, with a
// mid-string comma after each but the last, the first reported at offset
// off and each next one offset on.
func (l *lexer) chars(from, to, off int) {
	for i := from; i < to; i++ {
		pos := Pos{File: l.line.File, Line: l.line.Num, Offset: off, Col: l.column(off)}
		l.toks = append(l.toks, Token{Type: spin2.TypeConInt, Value: int64(l.unit(i)), Pos: pos})
		if i < to-1 {
			l.toks = append(l.toks, Token{Type: spin2.TypeComma, Pos: pos, MidString: true})
		}
		l.lastEnd = pos.Col + 1
		off++
	}
	l.lastWasEnd = false
}

// skipDocComment skips a {{ }} comment. The scan is at its {{.
func (l *lexer) skipDocComment() error {
	l.rest += 2
	l.pos += 2
	for {
		if i := l.indexOfPair('}'); i >= 0 {
			l.skip(i + 2)
			return nil
		}
		l.nextLine()
		if l.eof {
			return l.fail(errtext.NoClosingDocBrace)
		}
	}
}

// skipComment skips a { } comment and the comments nested in it. The scan
// is at its {.
func (l *lexer) skipComment() error {
	l.rest++
	l.pos++
	depth := 1
	for {
		i, open := l.firstBrace()
		if i < 0 {
			l.nextLine()
			if l.eof {
				return l.fail(errtext.NoClosingBrace)
			}
			continue
		}
		if open {
			depth++
		} else {
			depth--
		}
		if depth == 0 {
			l.skip(i + 1)
			return nil
		}
		l.rest += i + 1
		l.pos += i + 1
	}
}

// emit appends a token found at the location of the last step. A TypeEnd
// right after another, or at the start of the file, is dropped. A TypeEnd
// is put in the column after the last token emitted; any other token in
// the column of its offset.
func (l *lexer) emit(t Token) {
	t.Pos = Pos{File: l.at.file, Line: l.at.line, Offset: l.at.offset}
	if t.Type == spin2.TypeEnd {
		if l.lastWasEnd {
			return
		}
		t.Pos.Col = l.lastEnd + 1
	} else {
		t.Pos.Col = l.column(t.Pos.Offset)
	}
	l.lastEnd = t.Pos.Col + t.Len
	l.lastWasEnd = t.Type == spin2.TypeEnd
	l.toks = append(l.toks, t)
}

func (l *lexer) fail(msg errtext.Error) error {
	return &Error{File: l.line.File, Line: l.line.Num, Msg: string(msg)}
}

// lexical reports the error msg of the element of n units the scan is at. A
// lexing that stops at its first error returns it. One that goes on notes it,
// skips the element and emits a Broken term in its place, and returns nil.
func (l *lexer) lexical(msg errtext.Error, n int) error {
	if err := l.soft(msg); err != nil {
		return err
	}
	l.skip(n)
	l.emit(Token{Type: spin2.TypeUndefined, Len: n, Broken: true})
	return nil
}

// soft reports the error msg at the scan, one a lexing that goes on can go on
// from: it notes it and returns nil. A lexing that stops at its first error
// returns it.
func (l *lexer) soft(msg errtext.Error) error {
	if !l.resume {
		return l.fail(msg)
	}
	l.errs = append(l.errs, &Error{File: l.line.File, Line: l.line.Num, Col: l.column(l.pos), Msg: string(msg)})
	return nil
}

// nextLine makes the next line of the document current. Past the last line
// it sets eof and leaves the last line current.
func (l *lexer) nextLine() {
	if l.eof {
		return
	}
	if l.index >= len(l.doc.Lines)-1 {
		l.eol, l.eof = true, true
		return
	}
	l.index++
	l.line = l.doc.Lines[l.index]
	l.text = utf16.Encode([]rune(l.line.Text))
	l.rest, l.pos = 0, 0
	l.eol = len(l.text) == 0
}

// mark records the scan's place as the location of the next token.
func (l *lexer) mark() {
	l.at.file, l.at.line, l.at.offset = l.line.File, l.line.Num, l.pos
}

// skip moves the scan n units on, after marking where it was. A skip that
// reaches the end of the line leaves the stale tail as the rest.
func (l *lexer) skip(n int) {
	l.mark()
	l.pos += n
	if n >= l.restLen() {
		l.eol = true
		return
	}
	l.rest += n
}

// skipSpace skips the whitespace, by JavaScript's \s, at the start of the
// rest.
func (l *lexer) skipSpace() {
	n := 0
	for n < l.restLen() && jsstr.IsSpace(rune(l.unit(n))) {
		n++
	}
	if n > 0 {
		l.skip(n)
	}
}

// column is the column, from 1, of offset off in the current line, with
// tabs stopping every 8 columns.
func (l *lexer) column(off int) int {
	col := 0
	if len(l.text) > 0 {
		for i := 0; i < off; i++ {
			if i < len(l.text) && l.text[i] == '\t' {
				col += 8 - col%8
			} else {
				col++
			}
		}
	}
	return col + 1
}

func (l *lexer) restLen() int { return len(l.text) - l.rest }

// unit returns unit i of the rest, or 0 past its end.
func (l *lexer) unit(i int) uint16 {
	if j := l.rest + i; j < len(l.text) {
		return l.text[j]
	}
	return 0
}

// upperText is the first n units of the rest, upper-cased.
func (l *lexer) upperText(n int) string {
	units := make([]uint16, n)
	for i := range units {
		units[i] = l.unit(i)
	}
	return jsstr.ToUpper(string(utf16.Decode(units)))
}

// text16 is units from to to-1 of the rest.
func (l *lexer) text16(from, to int) string {
	units := make([]uint16, 0, max(to-from, 0))
	for i := from; i < to; i++ {
		units = append(units, l.unit(i))
	}
	return string(utf16.Decode(units))
}

// noteBraceMarker notes the { } comment the scan is at as a keep marker when
// it closes on its line with no comment inside it and its text is one.
func (l *lexer) noteBraceMarker() {
	for i := 1; i < l.restLen(); i++ {
		switch l.unit(i) {
		case '{':
			return
		case '}':
			l.noteMarker(source.KeepMarker(l.text16(1, i)))
			return
		}
	}
}

// noteMarker notes the comment the scan is at as a keep marker of kind, if it
// is one. A comment the scan reads twice is noted once.
func (l *lexer) noteMarker(kind source.KeepKind) {
	if kind == source.NotKeep {
		return
	}
	pos := Pos{File: l.line.File, Line: l.line.Num, Offset: l.pos, Col: l.column(l.pos)}
	if n := len(l.markers); n > 0 && l.markers[n-1].Pos == pos {
		return
	}
	for ; l.counted < len(l.toks); l.counted++ {
		if t := l.toks[l.counted].Type; t != spin2.TypeEnd && t != spin2.TypeEndFile {
			l.code++
		}
	}
	l.markers = append(l.markers, Marker{Kind: kind, Pos: pos, At: l.code})
}

func (l *lexer) hasPrefix(s string) bool {
	if l.restLen() < len(s) {
		return false
	}
	for i := 0; i < len(s); i++ {
		if l.unit(i) != uint16(s[i]) {
			return false
		}
	}
	return true
}

// indexOf returns the index in the rest of the first c at or after from,
// or -1.
func (l *lexer) indexOf(c uint16, from int) int {
	for i := from; i < l.restLen(); i++ {
		if l.unit(i) == c {
			return i
		}
	}
	return -1
}

// indexOfPair returns the index in the rest of the first two c in a row,
// or -1.
func (l *lexer) indexOfPair(c uint16) int {
	for i := 0; i+1 < l.restLen(); i++ {
		if l.unit(i) == c && l.unit(i+1) == c {
			return i
		}
	}
	return -1
}

// firstBrace returns the index in the rest of the first { or }, and
// whether it is a {; the index is -1 when there is neither.
func (l *lexer) firstBrace() (int, bool) {
	for i := 0; i < l.restLen(); i++ {
		switch l.unit(i) {
		case '{':
			return i, true
		case '}':
			return i, false
		}
	}
	return -1, false
}

func isDigit(c uint16) bool     { return c >= '0' && c <= '9' }
func isNameStart(c uint16) bool { return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c == '_' }
func isNameChar(c uint16) bool  { return isNameStart(c) || isDigit(c) }
