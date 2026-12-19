package token

import (
	"bytes"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// symbolLimit is the most characters a name may have.
const symbolLimit = symbols.MaxName

// Code returns the code of line, one line read from outside any comment, as
// the lexer reads it: its elements from the first to the last before the
// line's end, with what lies between two of them as written when it is blank,
// and one space where it holds a comment. A ' comment and the rest of the line
// are left out, and a string, a quote or a brace in it included, is code. An
// element in error, and what follows it, are left out. FromUTF8 makes one
// byte of each character but the byte order mark, so a line holding the mark
// is taken from after its last.
func Code(line string) string {
	if i := strings.LastIndex(line, byteOrderMark); i >= 0 {
		line = line[i+len(byteOrderMark):]
	}
	chars := []rune(line)
	f := Lex("", FromUTF8(line))
	var out []rune
	end := -1
	for i, tok := range f.Tokens {
		if tok.Type == symbols.End || (f.Err != nil && i == len(f.Tokens)-1) {
			break
		}
		if end >= 0 {
			if gap := chars[end:tok.Start]; blank(gap) {
				out = append(out, gap...)
			} else {
				out = append(out, ' ')
			}
		}
		out = append(out, chars[tok.Start:tok.End]...)
		end = tok.End
	}
	return string(out)
}

// AfterComment returns the text of line after the brace comment in, which the
// line begins inside, closes on it, as the lexer reads it, and whether it
// closes there. A line that begins outside any comment is all after it.
func AfterComment(line string, in source.BlockComment) (rest string, closes bool) {
	if in.Kind == source.NoComment {
		return line, true
	}
	l := &lexer{src: FromUTF8(line), docMode: in.Kind == source.DocComment}
	if l.commentBody(max(in.Depth, 1)) != "" {
		return "", false
	}
	// FromUTF8 makes one byte of each character but the byte order mark.
	n := 0
	for i, r := range line {
		if n == l.off {
			return line[i:], true
		}
		if string(r) != byteOrderMark {
			n++
		}
	}
	return "", true
}

// blank reports whether text is spaces and tabs alone.
func blank(text []rune) bool {
	for _, c := range text {
		if c != ' ' && c != '\t' {
			return false
		}
	}
	return true
}

// Lex lexes the text src of the object in the file name. It stops at the end
// of the text, or at its first NUL, or at the first lexical error, which it
// records in the File's Err.
func Lex(name string, src []byte) *File { return lex(name, src, false) }

// LexAll lexes the text as Lex does, but goes on past each lexical error that
// belongs to one element: a bad number, a name that is too long, a character
// that is no operator, a stray "}" or an empty string. Each such element is a
// token of the File as it was found, with no name and no meaning, and the
// cursor returns the element's error for it, as it returns Lex's for its last
// token. Every error is in the File's Errs, in the order of the text, and Err
// is nil.
//
// An error that swallows the rest of the text (a comment, a string or a brace
// that is never closed) ends the lexing, as it ends Lex's: Barrier is set, and
// the element is the last token.
func LexAll(name string, src []byte) *File { return lex(name, src, true) }

// lex lexes the text, and with all goes on past the errors of one element.
func lex(name string, src []byte, all bool) *File {
	f := &File{Name: name, Src: src}
	l := &lexer{src: src}
	pos, markPos := newTracker(src), newTracker(src)
	for {
		tok, err := l.next()
		tok.Pos = pos.at(tok.Start)
		var failed *Error
		if err != "" && all {
			failed = &Error{Msg: err, Start: tok.Start, End: tok.End, Pos: tok.Pos, Cause: l.cause(err), Lexical: true}
			if !endsText(err) {
				tok = l.skipElement(tok, err)
			}
		}
		for _, m := range l.markers {
			f.Markers = append(f.Markers, Marker{Kind: m.kind, Pos: markPos.at(m.off), At: len(f.Tokens)})
		}
		l.markers = l.markers[:0]
		if l.docSeen {
			if f.docs == nil {
				f.docs = make(map[int]string)
			}
			f.docs[len(f.Tokens)] = string(l.doc)
		}
		f.Tokens = append(f.Tokens, tok)
		if failed != nil {
			f.Errs = append(f.Errs, failed)
			if f.broken == nil {
				f.broken = make(map[int]*Error)
			}
			f.broken[len(f.Tokens)-1] = failed
			if f.Barrier = endsText(err); f.Barrier {
				break
			}
			continue
		}
		if err != "" {
			f.Err = &Error{Msg: err, Start: tok.Start, End: tok.End, Pos: tok.Pos, Cause: l.cause(err)}
			break
		}
		if tok.EOF {
			break
		}
	}
	f.DocComments = l.sawDoc
	line, from := 1, 0
	for _, s := range l.inComment {
		line += bytes.Count(src[from:s.off], []byte{'\r'})
		from = s.off
		f.Comments = append(f.Comments, CommentLine{Line: line, Doc: s.doc, Depth: s.depth})
	}
	return f
}

// endsText reports whether the lexical error msg swallows the rest of the text,
// so that nothing after it can be read: a comment, a string or a brace never
// closed.
func endsText(msg errtext.Error) bool {
	switch msg {
	case errtext.NoClosingBrace, errtext.NoClosingDocBrace, errtext.NoClosingQuote:
		return true
	}
	return false
}

// cause returns the bytes the mistake of the lexical error msg is in, where
// they are not the element's: for a comment or a string that is never closed,
// the braces or the quote that open it.
func (l *lexer) cause(msg errtext.Error) *Span {
	var opener string
	switch msg {
	case errtext.NoClosingBrace:
		opener = "{"
	case errtext.NoClosingDocBrace:
		opener = "{{"
	case errtext.NoClosingQuote:
		opener = `"`
	default:
		return nil
	}
	return &Span{Start: l.opened, End: l.opened + len(opener)}
}

// skipElement moves the lexer past the rest of the element tok, which was read
// in error msg, and returns it as the term that stands for it: a name with no
// name. The element's bytes are what the error blames, but for what the error
// read of the next element, which it gives back.
func (l *lexer) skipElement(tok Token, msg errtext.Error) Token {
	switch msg {
	case errtext.BadBinary, errtext.BadDoubleBinary:
		// The character that is no digit was read with the prefix. A letter or a
		// digit is the rest of the element; any other is the next one's.
		if !isWordChar(upper(l.at(l.off - 1))) {
			l.off--
			break
		}
		for isWordChar(upper(l.at(l.off))) {
			l.off++
		}
	case errtext.FloatOutOfRange:
		l.off = tok.Start
		l.skipFloat()
	case errtext.SymbolTooLong:
		for isWordChar(upper(l.at(l.off))) {
			l.off++
		}
	}
	tok.Entry = symbols.Entry{Type: symbols.Undefined}
	tok.End = min(l.off, len(l.src))
	return tok
}

// lexer reads one element at a time from the text.
type lexer struct {
	src []byte
	off int // the next byte to read
	// str is where the lexer is in a string: 0 outside one, 1 when the comma
	// before the next character comes next, 2 when the next character does.
	str uint8
	// doc is the doc comment text read with the element being read.
	doc []byte
	// docSeen is set when a doc comment has been read with the element being
	// read, whether or not it has any text.
	docSeen bool
	// docMode is set once a doc comment has begun in the element being read, and
	// stays set to its end: a comment after it in the same element is read as
	// the doc comment kind of its own, as OpenSpin's flag for it is not cleared
	// until the element is over (OpenSpin d1991aa Elementizer.cpp:89,284-382).
	// A ' comment then keeps its text, and a { comment ends at "}}" alone.
	docMode bool
	// opened is the offset of the quote or the first brace that opens the string
	// or the brace comment read last, the outermost of comments that nest.
	opened int
	// sawDoc is set when a '' or {{ comment has been read.
	sawDoc bool
	// inComment are the lines that begin inside a brace comment, each by the
	// offset of its first byte.
	inComment []commentStart
	// markers are the keep markers read with the element being read, each by
	// the offset of its first byte.
	markers []lexMarker
}

// lexMarker is a keep marker the lexer has read.
type lexMarker struct {
	kind source.KeepKind
	off  int
}

// lineMarker is the kind of keep marker the bytes of the text from offset from
// to the end of the line are: none when the line has more than the marker, or
// when the element being read has a doc comment already.
func (l *lexer) lineMarker(from int) source.KeepKind {
	if l.docMode {
		return source.NotKeep
	}
	end := from
	for l.at(end) != '\r' && l.at(end) != 0 {
		end++
	}
	return source.KeepMarker(string(l.src[from:end]))
}

// braceMarker notes the { } comment that starts at offset open and has just
// been read as a keep marker when its text, on one line, is one. A comment
// that nests, or that starts a doc comment, is none.
func (l *lexer) braceMarker(open int) {
	text := l.src[open+1 : l.off-1]
	if bytes.IndexByte(text, '\r') >= 0 {
		return
	}
	if kind := source.KeepMarker(string(text)); kind != source.NotKeep {
		l.markers = append(l.markers, lexMarker{kind: kind, off: open})
	}
}

// commentStart is a line that begins inside a brace comment: the offset of
// its first byte, and the comment there.
type commentStart struct {
	off   int
	doc   bool
	depth int
}

// lineEnd notes, after the "\r" ending a line inside a brace comment has been
// read, that the next line begins inside it.
func (l *lexer) lineEnd(level int) {
	depth := level
	if l.docMode {
		depth = 1
	}
	l.inComment = append(l.inComment, commentStart{off: l.off, doc: l.docMode, depth: depth})
}

// at returns the byte at offset i, or 0 past the end of the text.
func (l *lexer) at(i int) byte {
	if i < len(l.src) {
		return l.src[i]
	}
	return 0
}

// read returns the next byte and moves past it, even past the end of the
// text, where the byte is 0.
func (l *lexer) read() byte {
	c := l.at(l.off)
	l.off++
	return c
}

// next reads the next element. It returns the error text when the element is
// in error, and the element as far as it was read.
func (l *lexer) next() (Token, errtext.Error) {
	var (
		tok   Token
		err   errtext.Error
		start = l.off
		base  uint32 // the base of the number being read, 0 when none is
		value uint32
		over  bool
		name  []byte
		entry symbols.Entry
		found bool
	)
	l.doc, l.docSeen, l.docMode = l.doc[:0], false, false
scan:
	for {
		c := l.read()
		switch {
		case base > 0:
			if c == '_' {
				continue
			}
			if d, ok := digit(c, base); ok {
				// Both the multiply and the add are checked for overflow.
				// OpenSpin checks the multiply alone, and so wraps the
				// decimals 4294967296 to 4294967299 (ledger entry 31).
				old := value
				value *= base
				if value/base != old {
					over = true
				}
				if value += d; value < d {
					over = true
				}
				continue
			}
			_, nextIsDigit := digit(l.at(l.off), base)
			if (base == 10 && c == '.' && nextIsDigit) || c == 'e' || c == 'E' {
				// The element is read again from its start as a float.
				over = false
				l.off = start
				bits, ok := l.float()
				if !ok {
					err = errtext.FloatOutOfRange
					break scan
				}
				l.off--
				tok.Type, tok.Value = symbols.ConFloat, int32(bits)
				break scan
			}
			l.off--
			tok.Type, tok.Value = symbols.Con, int32(value)
			break scan

		case l.str == 1:
			l.str = 2
			l.off--
			tok.Type = symbols.Comma
			break scan

		case l.str == 2:
			l.str = 0
			if err = stringChar(c); err != "" {
				if c == 0 {
					l.off--
				}
				break scan
			}
			tok.Type, tok.Value = symbols.Con, int32(c)
			l.endOrContinueString()
			break scan

		case c == '"':
			l.opened = l.off - 1
			c = l.read()
			if err = stringChar(c); err != "" {
				if c == 0 {
					l.off--
				}
				break scan
			}
			tok.Type, tok.Value = symbols.Con, int32(c)
			l.endOrContinueString()
			break scan

		case c == 0:
			l.off--
			start = l.off
			tok.Type, tok.EOF = symbols.End, true
			break scan

		case c == '\r':
			tok.Type = symbols.End
			break scan

		case c <= ' ':
			start = l.off

		case c == '\'':
			if l.at(l.off) == '\'' {
				if kind := l.lineMarker(l.off + 1); kind != source.NotKeep {
					// A marker is read as a ' comment, which has no text to keep.
					l.markers = append(l.markers, lexMarker{kind: kind, off: l.off - 1})
				} else {
					l.off++
					l.sawDoc, l.docSeen, l.docMode = true, true, true
				}
			}
			for {
				c = l.read()
				if c == 0 {
					l.off--
					tok.Type, tok.EOF = symbols.End, true
					break scan
				}
				if l.docMode {
					l.doc = append(l.doc, c)
				}
				if c == '\r' {
					tok.Type = symbols.End
					break scan
				}
			}

		case c == '{':
			open, plain := l.off-1, !l.docMode && l.at(l.off) != '{'
			if err = l.braceComment(); err != "" {
				start = l.off
				break scan
			}
			if plain {
				l.braceMarker(open)
			}
			start = l.off

		case c == '}':
			err = errtext.StrayClosingBrace
			break scan

		case c == '%':
			c = l.read()
			base = 2
			if c == '%' {
				c = l.read()
				base = 4
			}
			if _, ok := digit(c, base); !ok {
				// OpenSpin reports a bad binary number as a double-binary one
				// too (ledger entry 30).
				err = errtext.BadDoubleBinary
				if base == 2 {
					err = errtext.BadBinary
				}
				break scan
			}
			l.off--

		case c == '$':
			if _, ok := digit(l.at(l.off), 16); !ok {
				tok.Type = symbols.AsmOrg
				break scan
			}
			base = 16

		case '0' <= c && c <= '9':
			base = 10
			l.off--

		default:
			c = upper(c)
			if isWordChar(c) {
				for isWordChar(c) && len(name) <= symbolLimit {
					name = append(name, c)
					c = upper(l.read())
				}
				l.off--
				if len(name) > symbolLimit {
					// The name is blamed as far as it was read: one
					// character past the limit.
					err = errtext.SymbolTooLong
					break scan
				}
				entry, found = symbols.Builtin(string(name))
				break scan
			}
			entry, found, name = l.operator(c)
			if !found {
				err = errtext.UnrecognizedChar
			}
			break scan
		}
	}
	if over {
		err = errtext.ConstantTooBig
	}
	tok.Start, tok.End = start, min(l.off, len(l.src))
	switch {
	case found:
		tok.Entry = entry
	case name != nil:
		tok.Name = string(name)
	}
	return tok, err
}

// stringChar returns the error for c as a character of a string, or "" when
// it is one.
func stringChar(c byte) errtext.Error {
	switch c {
	case '"':
		return errtext.EmptyString
	case 0, '\r':
		return errtext.NoClosingQuote
	}
	return ""
}

// endOrContinueString moves past the closing quote of a string when it is
// next, and otherwise makes the comma before the string's next character the
// next element.
func (l *lexer) endOrContinueString() {
	if l.at(l.off) == '"' {
		l.off++
		return
	}
	l.str = 1
}

// braceComment reads a { or {{ comment whose first { has been read, and keeps
// the text of a {{ comment. A { comment nests; a {{ comment ends at the first
// }}, as does a { comment read after a doc comment of the same element
// (docMode).
func (l *lexer) braceComment() errtext.Error {
	l.opened = l.off - 1
	if l.at(l.off) == '{' {
		l.off++
		l.sawDoc, l.docSeen, l.docMode = true, true, true
		if l.at(l.off) == '\r' {
			l.off++
			l.lineEnd(1)
		}
	}
	return l.commentBody(1)
}

// commentBody reads the rest of a brace comment, level deep in { } comments,
// or a doc comment with docMode, up to its end.
func (l *lexer) commentBody(level int) errtext.Error {
	for {
		c := l.read()
		if c == '\r' {
			l.lineEnd(level)
		}
		switch {
		case c == 0:
			l.off--
			if l.docMode {
				return errtext.NoClosingDocBrace
			}
			return errtext.NoClosingBrace
		case c == '{' && !l.docMode:
			level++
		case c == '}' && l.docMode:
			if l.at(l.off) == '}' {
				l.off++
				return ""
			}
		case c == '}':
			level--
			if level < 1 {
				return ""
			}
		case l.docMode:
			l.doc = append(l.doc, c)
		}
	}
}

// operator reads the operator whose first character c has been read: the
// longest of three, two and one characters that is a built-in, where only a
// character above the blanks can be the second. No built-in has three.
func (l *lexer) operator(c byte) (symbols.Entry, bool, []byte) {
	name := []byte{c}
	second := l.read()
	if second > ' ' {
		name = append(name, second, l.read())
		if e, ok := symbols.Builtin(string(name)); ok {
			return e, true, name
		}
		name = name[:2]
		l.off--
		if e, ok := symbols.Builtin(string(name)); ok {
			return e, true, name
		}
		name = name[:1]
	}
	l.off--
	e, ok := symbols.Builtin(string(name))
	return e, ok, name
}

// digit returns the value of c as a digit of base, and whether it is one.
// Hex digits are read in either case.
func digit(c byte, base uint32) (uint32, bool) {
	var d uint32
	switch {
	case '0' <= c && c <= '9':
		d = uint32(c - '0')
	case 'A' <= c && c <= 'F':
		d = uint32(c-'A') + 10
	case 'a' <= c && c <= 'f':
		d = uint32(c-'a') + 10
	default:
		return 0, false
	}
	return d, d < base
}

// upper returns c with a to z in upper case.
func upper(c byte) byte {
	if 'a' <= c && c <= 'z' {
		return c - ('a' - 'A')
	}
	return c
}

// isWordChar reports whether c, upper-cased, can be in a name.
func isWordChar(c byte) bool {
	return '0' <= c && c <= '9' || 'A' <= c && c <= 'Z' || c == '_'
}
