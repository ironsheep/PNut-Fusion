package token

import (
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
)

// symbolLimit is the most characters a name may have.
const symbolLimit = 256

// Lex lexes the text src of the object in the file name. It stops at the end
// of the text, or at its first NUL, or at the first lexical error, which it
// records in the File's Err.
func Lex(name string, src []byte) *File {
	f := &File{Name: name, Src: src}
	l := &lexer{src: src}
	pos := newTracker(src)
	for {
		tok, err := l.next()
		tok.Pos = pos.at(tok.Start)
		if l.docSeen {
			if f.docs == nil {
				f.docs = make(map[int]string)
			}
			f.docs[len(f.Tokens)] = string(l.doc)
		}
		f.Tokens = append(f.Tokens, tok)
		if err != "" {
			f.Err = &Error{Msg: err, Start: tok.Start, End: tok.End, Pos: tok.Pos}
			break
		}
		if tok.EOF {
			break
		}
	}
	f.DocComments = l.sawDoc
	return f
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
	// sawDoc is set when a '' or {{ comment has been read.
	sawDoc bool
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
				// The multiply is checked for overflow and the add is not, so a
				// carry out of the add is lost.
				old := value
				value *= base
				if value/base != old {
					over = true
				}
				value += d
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
				l.off++
				l.sawDoc, l.docSeen, l.docMode = true, true, true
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
			if err = l.braceComment(); err != "" {
				start = l.off
				break scan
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
				err = errtext.BadDoubleBinary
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
				if len(name) > symbolLimit {
					err = errtext.SymbolTooLong
					break scan
				}
				l.off--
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
	if l.at(l.off) == '{' {
		l.off++
		l.sawDoc, l.docSeen, l.docMode = true, true, true
		if l.at(l.off) == '\r' {
			l.off++
		}
	}
	level := 1
	for {
		c := l.read()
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
