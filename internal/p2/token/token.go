// Package token turns a preprocessed Spin2 source file into its tokens, the
// elements every later stage of the compiler reads.
package token

import (
	"strconv"

	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// Token is one element of a source file: a name, a number, an operator, a
// character of a string, or the end of a line or of the file.
type Token struct {
	Type spin2.ElementType

	// Value is what the token stands for, by type:
	//
	//   - an integer literal: its value, 0 to 0xFFFFFFFF;
	//   - a packed-character literal (%"abcd"): the characters ORed in at
	//     8-bit steps as 32-bit signed numbers, so it is negative when a
	//     shifted character reaches bit 31;
	//   - a float literal: its float32 bits, as an unsigned number;
	//   - a character of a string: its UTF-16 code unit;
	//   - a TypeOp operator: its packed operator value (symbols.UnpackOp);
	//   - a built-in name: its value in the built-in tables
	//     (symbols.Lookup) as a 32-bit signed number, so TRUE is -1 and
	//     NEGX is -0x80000000;
	//   - anything else: 0.
	Value int64

	// Name is the upper-cased source text of a name, a number or an
	// operator: the token's first Len units. The compiler looks up the name
	// of a TypeUndefined, one no built-in table holds; a local label of a
	// DAT block is spelt as the text of whatever token follows its dot or
	// colon, so .BYTE and .5 are labels too. Empty when Len is 0.
	Name string

	Pos Pos

	// Len is the length in UTF-16 units of the source text of a name, a
	// number or an operator. It is 0 for a string character, $, $$, %,
	// and the end of a line or file.
	Len int

	// MidString marks the TypeComma between two characters of a string.
	MidString bool

	// Broken marks the TypeUndefined, with no name, that stands for an element
	// the lexer found in error and skipped (LexAll).
	Broken bool
}

// Bits returns the low 32 bits of Value: the float bits of a float literal,
// the packed value of an operator.
func (t Token) Bits() uint32 { return uint32(t.Value) }

// Pos is where a token starts.
type Pos struct {
	File int // ID of the document the line came from
	Line int // line number in that file, from 1
	// Offset is the token's offset in its line, in UTF-16 code units.
	Offset int
	// Col is the token's column, from 1, with tabs stopping every 8
	// columns. The end of a line is put one column past the line's last
	// token.
	Col int
}

// Marker is a keep marker: a { } comment, or a comment of two apostrophes,
// whose whole text is Spin2_Keep, Spin2_Keep_Begin or Spin2_Keep_End in either
// case, on one line.
type Marker struct {
	Kind source.KeepKind
	// Pos is where the comment starts.
	Pos Pos
	// At is the number of tokens before the comment, not counting the ends of
	// lines and of the file.
	At int
}

// Markers returns the keep markers of doc, in order. The lines of comment
// alone the preprocessor left out are read as well, where they were. A
// document that does not lex has none.
func Markers(doc *source.Document) []Marker {
	if len(doc.Dropped) > 0 {
		merged := *doc
		merged.Lines = make([]source.Line, 0, len(doc.Lines)+len(doc.Dropped))
		next := 0
		for i, line := range doc.Lines {
			for ; next < len(doc.Dropped) && doc.Dropped[next].Before <= i; next++ {
				merged.Lines = append(merged.Lines, doc.Dropped[next].Line)
			}
			merged.Lines = append(merged.Lines, line)
		}
		for ; next < len(doc.Dropped); next++ {
			merged.Lines = append(merged.Lines, doc.Dropped[next].Line)
		}
		doc = &merged
	}
	l := newLexer(doc)
	for !l.done {
		if err := l.scan(); err != nil {
			return nil
		}
	}
	return l.markers
}

// Error is a source error the lexer found. Line is the line being read when
// the error was found: for a comment or string that is never closed, the
// last line of the file.
type Error struct {
	File int // ID of the document the line came from
	Line int // line number in that file, from 1
	// Col is the column of the element in error, from 1, for an error LexAll
	// found; 0 for one Lex stops at, which is reported by its line alone.
	Col int
	Msg string
}

func (e *Error) Error() string { return e.Msg }

// Place is the file, by its document's number, the line and the column the
// error is reported at.
func (e *Error) Place() (file string, line, column int) { return strconv.Itoa(e.File), e.Line, e.Col }
