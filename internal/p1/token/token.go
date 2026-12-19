// Package token turns the text of a Spin1 object into its elements, the
// tokens every later stage of the compiler reads.
//
// The whole text is lexed at once, before any stage reads it, and Lex stops at
// the first lexical error. The element the error was found in is the last
// token, and a stage that reads that far meets the error there. The first
// stage reads the whole text, so a lexical error is reported before any error a
// later stage would find, wherever that error is in the text; only an error the
// first stage itself finds earlier in the text comes first.
//
// LexAll, for a compile that reports more than its first error, goes on past
// each error that belongs to one element, which stays in the tokens as an
// element a stage meets the error at, and keeps every error.
//
// A stage that requires one particular element next, such as "(", ")", "]",
// ",", "#", ":", ".", a method name or the end of a line, and meets the
// lexical error there, reports its own text for that element (Expected end of
// line, Expected ")", ...) in place of the lexical one, at the span of the
// element the lexical error was found in (OpenSpin d1991aa
// Elementizer.cpp:563-588).
package token

import (
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// Token is one element of the text: a name, a number, an operator, a
// character of a string, the comma between two characters of a string, or the
// end of a line or of the file.
//
// The embedded Entry says what the element is. A built-in name or operator
// carries its built-in symbol. A name no built-in has is Undefined, with Name
// its upper-cased text; the compiler looks it up among its own symbols. A
// number is Con with its value, or ConFloat with its float32 bits; a character
// of a string is Con with the character's byte; "$" alone is AsmOrg; the end of
// a line or of the file is End. Name is empty for numbers, strings, "$" and
// ends.
type Token struct {
	symbols.Entry

	// Start and End are the element's bytes in the text, End exclusive: from
	// its first byte after any blanks and comments before it, to the byte
	// after its last. The comma between two characters of a string is empty,
	// at the second character. The end of a line is its "\r"; the end of the
	// file is empty, at the end of the text, unless a ' comment runs into it,
	// when it is the comment.
	Start, End int
	// Pos is where Start is.
	Pos Pos
	// EOF marks the end of the file.
	EOF bool
}

// Pos is a place in the text: its line, counted from 1, and its column,
// counted from 1 with a tab moving to the next multiple of 8, on line 1 as on
// any other. The end of a line is column 1.
type Pos struct {
	Line, Col int
}

// Span is a run of bytes of the text, End exclusive.
type Span struct{ Start, End int }

// Error is the lexical error that stopped the lexer, and the bytes it blames.
type Error struct {
	Msg        errtext.Error
	Start, End int
	Pos        Pos
	// Cause is the bytes the mistake is in, where they are not the ones blamed:
	// OpenSpin reports some errors at the place it notices them, as a comment
	// that is never closed at the end of the text. It is nil when the bytes
	// blamed are the mistake's own, or no bytes are.
	Cause *Span
	// CauseMsg is the text of the mistake at Cause, where it is another than
	// Msg: the one that tells what is missing there, for an error met further on
	// because something was. It is "" when Msg tells it.
	CauseMsg errtext.Error
	// Lexical is set for an error the lexer found, which LexAll keeps in the
	// File's Errs. The compiler's own errors are not.
	Lexical bool
	// Recorded is set for an error that stands for a cause the compile has
	// reported already: a statement or line that cannot go on past a value it
	// does not know ends with it, and it adds nothing to what is reported.
	Recorded bool
}

func (e *Error) Error() string { return string(e.Msg) }

// File is a lexed text.
type File struct {
	// Name is the name of the object's file, which the compiler's messages
	// show.
	Name string
	// Src is the text: Parallax's character set, one byte a character, with a
	// "\r" ending each line. The text ends at its end or at its first NUL.
	Src []byte
	// Tokens are the elements in the order of the text. The last is the end of
	// the file, or, when Err is set, the element the error was found in.
	Tokens []Token
	// Err is the lexical error that stopped the lexer, or nil.
	Err *Error
	// Errs are the lexical errors LexAll found, in the order of the text, each
	// at a token of Tokens; Barrier is set when the last of them ended the
	// lexing. A File that Lex lexed has neither.
	Errs    []*Error
	Barrier bool
	// DocComments reports that a '' or {{ comment was read.
	DocComments bool
	// Comments are the lines of the text that begin inside a brace comment, in
	// order, as far as the text was read. Every other line begins outside one.
	Comments []CommentLine
	// Markers are the keep markers read, in order: comments the elements do not
	// show.
	Markers []Marker

	// docs is the text of the '' and {{ comments read with each token, by
	// token index.
	docs map[int]string
	// broken are the errors of the tokens LexAll went on past, by token index.
	broken map[int]*Error
}

// Broken reports whether the bytes from start to end are those of an element
// LexAll found in error, or part of one: an error found there is the lexical
// error already, in Errs.
func (f *File) Broken(start, end int) bool {
	for i := range f.broken {
		if t := f.Tokens[i]; t.Start <= start && end <= t.End {
			return true
		}
	}
	return false
}

// ItemEnd returns the index of the element that ends the list item whose first
// element is Tokens[from]: the comma after it, outside parentheses and brackets,
// or the end of its line. balanced is false when the line ended inside them.
func (f *File) ItemEnd(from int) (end int, balanced bool) {
	last := len(f.Tokens) - 1
	depth := 0
	for i := max(from, 0); ; i++ {
		if i >= last {
			return last, depth <= 0
		}
		switch f.Tokens[i].Type {
		case symbols.End:
			return i, depth <= 0
		case symbols.Comma:
			if depth <= 0 {
				return i, true
			}
		case symbols.Left, symbols.LeftB:
			depth++
		case symbols.Right, symbols.RightB:
			depth--
		}
	}
}

// FailedItem returns where the list item whose first element is Tokens[from]
// ends, once it has failed with the cursor at the element Tokens[at]: at the
// comma or the end of the line that ends it, or past the element the failure
// was found at, when that is further on, as it is when an operator at the end of
// a line has the next line for its operand. The names it takes with it are the
// elements of the span that may have been definitions of their own: a name that
// starts a line, and, when the line ended inside parentheses or brackets, a name
// after a comma. Their names are in upper case.
func (f *File) FailedItem(from, at int) (end int, hidden []string) {
	end, balanced := f.ItemEnd(from)
	if at > end {
		end, balanced = f.ItemEnd(at)
	}
	for i := from + 1; i < end; i++ {
		t, before := f.Tokens[i], f.Tokens[i-1].Type
		if t.Type == symbols.Undefined && t.Name != "" && (before == symbols.End || !balanced && before == symbols.Comma) {
			hidden = append(hidden, t.Name)
		}
	}
	return end, hidden
}

// CommentLine is a line of the text, numbered from 1, that begins inside a
// brace comment: one read as a doc comment, which ends at "}}", or a { }
// comment nested Depth deep. A doc comment's depth is 1.
type CommentLine struct {
	Line  int
	Doc   bool
	Depth int
}

// Marker is a keep marker: a { } comment, or a comment of two apostrophes,
// whose whole text is Spin2_Keep, Spin2_Keep_Begin or Spin2_Keep_End in either
// case, on one line. A comment of two apostrophes that is one is read as a '
// comment: it is no doc comment.
type Marker struct {
	Kind source.KeepKind
	// Pos is where the comment starts.
	Pos Pos
	// At is the number of tokens read before the comment: the tokens before
	// the marker are Tokens[:At].
	At int
}

// Doc returns the text of the doc comments read with token i, in the order
// they were read: for a comment that starts with two apostrophes, every byte
// after them up to and including the "\r" that ends it; for a {{ comment, every
// byte between {{ and }} except a "\r" right after the {{ and a lone } inside.
func (f *File) Doc(i int) string { return f.docs[i] }

// HasDoc reports whether a doc comment was read with token i, though it may
// have no text: "{{}}" is one.
func (f *File) HasDoc(i int) bool {
	_, ok := f.docs[i]
	return ok
}

// Position returns where offset off of the text is.
func (f *File) Position(off int) Pos { return newTracker(f.Src).at(off) }

// LineBounds returns the bytes of the line offset off is in: from the byte
// after the "\r" before it, or the start of the text, to the next "\r" or the
// end of the text, exclusive.
func (f *File) LineBounds(off int) (start, end int) {
	for i := off - 1; i >= 0; i-- {
		if f.Src[i] == '\r' {
			start = i + 1
			break
		}
	}
	end = off
	for end < len(f.Src) && f.Src[end] != '\r' && f.Src[end] != 0 {
		end++
	}
	return start, end
}

// BeforeLineEnd returns the bytes of the element before the end of a line whose
// element starts at offset end, as that of a line that ends in a ' comment does
// at the comment. ok is false when the element at end is not the end of a line,
// or is one with no element before it on the line.
func (f *File) BeforeLineEnd(end int) (last Span, ok bool) {
	for i, t := range f.Tokens {
		if t.Start < end {
			continue
		}
		if t.Start > end || t.Type != symbols.End || t.EOF || i == 0 || f.Tokens[i-1].Type == symbols.End {
			break
		}
		return Span{Start: f.Tokens[i-1].Start, End: f.Tokens[i-1].End}, true
	}
	return Span{}, false
}

// Cursor returns a cursor at the first token of f.
func (f *File) Cursor() *Cursor { return &Cursor{f: f} }

// Cursor reads the tokens of a File in order, and can step back.
type Cursor struct {
	f *File
	i int // the number of tokens read
}

// Next returns the next token. At the end of the file it returns the end of
// the file again each time it is called. At the element a lexical error was
// found in it returns that element and the error, each time. A File LexAll
// lexed has an error for each element it went on past.
func (c *Cursor) Next() (Token, *Error) {
	last := len(c.f.Tokens) - 1
	i := min(c.i, last)
	c.i++
	if i == last && c.f.Err != nil {
		return c.f.Tokens[i], c.f.Err
	}
	return c.f.Tokens[i], c.f.broken[i]
}

// Backup steps back over the token Next returned last, so Next returns it
// again.
func (c *Cursor) Backup() {
	if c.i > 0 {
		c.i--
	}
}

// Mark returns the cursor's place, for Seek.
func (c *Cursor) Mark() int { return c.i }

// Seek puts the cursor back at a place Mark returned; Seek(0) is the start of
// the file.
func (c *Cursor) Seek(mark int) { c.i = mark }
