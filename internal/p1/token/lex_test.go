package token_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// lex lexes s, written with "\n" line ends, as the compiler lexes it.
func lex(s string) *token.File {
	return token.Lex("top.spin", token.FromUTF8(s))
}

// elem is what a test checks of a token.
type elem struct {
	typ        symbols.Type
	value      int32
	name       string
	start, end int
}

func elems(f *token.File) []elem {
	var out []elem
	for _, t := range f.Tokens {
		out = append(out, elem{t.Type, t.Value, t.Name, t.Start, t.End})
	}
	return out
}

func checkElems(t *testing.T, src string, want []elem) {
	t.Helper()
	f := lex(src)
	if f.Err != nil {
		t.Fatalf("%q: error %v", src, f.Err)
	}
	got := elems(f)
	if len(got) != len(want) {
		t.Fatalf("%q: %d tokens %+v, want %d %+v", src, len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%q token %d = %+v, want %+v", src, i, got[i], want[i])
		}
	}
	if last := f.Tokens[len(f.Tokens)-1]; !last.EOF {
		t.Errorf("%q: last token %+v is not the end of the file", src, last)
	}
}

const (
	und = symbols.Undefined
	con = symbols.Con
	end = symbols.End
)

func TestNames(t *testing.T) {
	checkElems(t, "foo Bar_1 _x", []elem{
		{und, 0, "FOO", 0, 3},
		{und, 0, "BAR_1", 4, 9},
		{und, 0, "_X", 10, 12},
		{end, 0, "", 12, 12},
	})
	checkElems(t, "pub Waitcnt and", []elem{
		{symbols.Block, symbols.BlockPub, "PUB", 0, 3},
		{symbols.NoReturn, 0x63, "WAITCNT", 4, 11},
		{symbols.Binary, 9, "AND", 12, 15},
		{end, 0, "", 15, 15},
	})
	f := lex("waitcnt AND x")
	if w := f.Tokens[0]; !w.Dual || !w.HasAsm() || w.Asm != 0x7E {
		t.Errorf("WAITCNT = %+v, want a dual instruction with PASM 0x7E", w)
	}
	if a := f.Tokens[1]; !a.HasAsm() || a.Asm != 0x58 || a.Op != symbols.OpLogAnd {
		t.Errorf("AND = %+v, want OpLogAnd with PASM 0x58", a)
	}
}

func TestOperators(t *testing.T) {
	checkElems(t, "a:=b<<2", []elem{
		{und, 0, "A", 0, 1},
		{symbols.Assign, 0, ":=", 1, 3},
		{und, 0, "B", 3, 4},
		{symbols.Binary, 1, "<<", 4, 6},
		{con, 2, "", 6, 7},
		{end, 0, "", 7, 7},
	})
	// The longest of two and one characters that is an operator, and a
	// second character that is a blank is never part of one.
	checkElems(t, "||x|<y< =", []elem{
		{symbols.Unary, 0, "||", 0, 2},
		{und, 0, "X", 2, 3},
		{symbols.Unary, 0, "|<", 3, 5},
		{und, 0, "Y", 5, 6},
		{symbols.Binary, 7, "<", 6, 7},
		{symbols.Equal, 0, "=", 8, 9},
		{end, 0, "", 9, 9},
	})
	checkElems(t, "1..5 @@x ~~", []elem{
		{con, 1, "", 0, 1},
		{symbols.DotDot, 0, "..", 1, 3},
		{con, 5, "", 3, 4},
		{symbols.AtAt, 0, "@@", 5, 7},
		{und, 0, "X", 7, 8},
		{symbols.TilTil, 0, "~~", 9, 11},
		{end, 0, "", 11, 11},
	})
	if f := lex("-"); f.Tokens[0].Op != symbols.OpSub || f.Tokens[0].Type != symbols.Binary {
		t.Errorf("- = %+v, want the binary OpSub", f.Tokens[0])
	}
}

func TestDollar(t *testing.T) {
	// "$" with no hex digit after it is the PASM origin; "_" is not a digit.
	checkElems(t, "$ $_1 $1F", []elem{
		{symbols.AsmOrg, 0, "", 0, 1},
		{symbols.AsmOrg, 0, "", 2, 3},
		{und, 0, "_1", 3, 5},
		{con, 0x1F, "", 6, 9},
		{end, 0, "", 9, 9},
	})
}

func TestStrings(t *testing.T) {
	// A string is its characters with a comma between each two; the comma is
	// empty, at the next character, and the last character's element takes
	// the closing quote.
	checkElems(t, `x "abc" "d"`, []elem{
		{und, 0, "X", 0, 1},
		{con, 'a', "", 2, 4},
		{symbols.Comma, 0, "", 4, 4},
		{con, 'b', "", 4, 5},
		{symbols.Comma, 0, "", 5, 5},
		{con, 'c', "", 5, 7},
		{con, 'd', "", 8, 11},
		{end, 0, "", 11, 11},
	})
	// There are no escapes, and a character above 127 is its byte.
	checkElems(t, "\"\\\xC3\xA9\"", []elem{
		{con, '\\', "", 0, 2},
		{symbols.Comma, 0, "", 2, 2},
		{con, 0xE9, "", 2, 4},
		{end, 0, "", 4, 4},
	})
}

func TestEnds(t *testing.T) {
	checkElems(t, "a\n\nb", []elem{
		{und, 0, "A", 0, 1},
		{end, 0, "", 1, 2},
		{end, 0, "", 2, 3},
		{und, 0, "B", 3, 4},
		{end, 0, "", 4, 4},
	})
	f := lex("a\nb")
	if f.Tokens[1].EOF || !f.Tokens[3].EOF {
		t.Errorf("EOF flags %v %v, want false true", f.Tokens[1].EOF, f.Tokens[3].EOF)
	}
	// A NUL ends the text.
	f = token.Lex("top.spin", []byte("a\x00b"))
	if len(f.Tokens) != 2 || !f.Tokens[1].EOF || f.Tokens[1].Start != 1 {
		t.Errorf("text with a NUL: %+v", elems(f))
	}
}

func TestComments(t *testing.T) {
	checkElems(t, "a ' note\nb { x { y } z } c {{ } }} d", []elem{
		{und, 0, "A", 0, 1},
		{end, 0, "", 2, 9},
		{und, 0, "B", 9, 10},
		{und, 0, "C", 25, 26},
		{und, 0, "D", 35, 36},
		{end, 0, "", 36, 36},
	})
	// A ' comment that runs into the end of the file is the end of the file.
	checkElems(t, "a 'x", []elem{
		{und, 0, "A", 0, 1},
		{end, 0, "", 2, 4},
	})
	// A brace comment that spans lines makes no end of line.
	checkElems(t, "a{\n\n}b", []elem{
		{und, 0, "A", 0, 1},
		{und, 0, "B", 5, 6},
		{end, 0, "", 6, 6},
	})
}

func TestDocComments(t *testing.T) {
	f := lex("a '' one\nb {{\ntwo } {x}\n}} c ' plain\nd {plain}")
	if !f.DocComments {
		t.Error("DocComments not set")
	}
	if got, want := f.Doc(1), " one\r"; got != want {
		t.Errorf("Doc(1) = %q, want %q", got, want)
	}
	// The "\r" after {{ and the lone } are not kept; a { is.
	if got, want := f.Doc(3), "two  {x\r"; got != want {
		t.Errorf("Doc(3) = %q, want %q", got, want)
	}
	for _, i := range []int{0, 2, 4, 5} {
		if got := f.Doc(i); got != "" {
			t.Errorf("Doc(%d) = %q, want none", i, got)
		}
	}
	if lex("a ' plain {x}").DocComments {
		t.Error("DocComments set with no doc comment")
	}
}

// A comment after a doc comment in the same element is read as a doc comment
// of its own kind: a ' comment keeps its text, and a { comment ends at "}}"
// alone. A doc comment with no text is still one.
func TestDocModeLastsToTheEndOfTheElement(t *testing.T) {
	f := lex("{{a}} 'b\nx")
	if got, want := f.Doc(0), "ab\r"; got != want {
		t.Errorf("Doc(0) = %q, want %q", got, want)
	}
	if got := f.Doc(1); got != "" || f.HasDoc(1) {
		t.Errorf("the element after has a doc comment %q", got)
	}
	g := lex("{{a}} {b} c}} d")
	if got, want := g.Doc(0), "ab c"; got != want {
		t.Errorf("Doc(0) = %q, want %q", got, want)
	}
	h := lex("{{}} x")
	if !h.HasDoc(0) || h.Doc(0) != "" || !h.DocComments {
		t.Errorf("an empty doc comment: HasDoc=%v Doc=%q DocComments=%v", h.HasDoc(0), h.Doc(0), h.DocComments)
	}
}

func TestSymbolLength(t *testing.T) {
	for _, n := range []int{29, 30} {
		name := strings.Repeat("a", n)
		f := lex(name + " x")
		if f.Err != nil || len(f.Tokens[0].Name) != n {
			t.Errorf("name of %d characters: %+v, error %v", n, elems(f)[0], f.Err)
		}
	}
	// The 31st character is an error, which blames the 31 characters.
	f := lex(" " + strings.Repeat("b", 40) + " x")
	if f.Err == nil || f.Err.Msg != errtext.SymbolTooLong {
		t.Fatalf("name of 40 characters: error %v, want %q", f.Err, errtext.SymbolTooLong)
	}
	if f.Err.Start != 1 || f.Err.End != 1+31 {
		t.Errorf("span %d..%d, want 1..32", f.Err.Start, f.Err.End)
	}
	f = lex(" " + strings.Repeat("b", 31) + " x")
	if f.Err == nil || f.Err.Msg != errtext.SymbolTooLong || f.Err.End != 1+31 {
		t.Errorf("name of 31 characters: %+v", f.Err)
	}
	// At the end of the text the span stops at the end.
	f = lex(strings.Repeat("c", 31))
	if f.Err == nil || f.Err.End != 31 {
		t.Errorf("name of 31 characters at the end: %+v", f.Err)
	}
}

func TestColumns(t *testing.T) {
	f := lex("x\n  y\n\tz\n\t\tw\n \t v\nab\t\tq")
	want := map[string]token.Pos{
		"X": {Line: 1, Col: 1},
		"Y": {Line: 2, Col: 3},
		"Z": {Line: 3, Col: 9},
		"W": {Line: 4, Col: 17},
		"V": {Line: 5, Col: 10},
		"Q": {Line: 6, Col: 17},
	}
	for _, tok := range f.Tokens {
		if p, ok := want[tok.Name]; ok && tok.Pos != p {
			t.Errorf("%s at %+v, want %+v", tok.Name, tok.Pos, p)
		}
		if tok.Type == end && !tok.EOF && tok.Pos.Col != 1 {
			t.Errorf("end of line %d at column %d, want 1", tok.Pos.Line, tok.Pos.Col)
		}
	}
}

// Line 1's columns are counted as every other line's, from its first byte, so
// a block designator after one space is in column 2 (ledger entry 32).
func TestColumnsLine1(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want int
	}{
		{"x", 1},
		{" x", 2},
		{"  CON", 3},
		{"\tx", 9},
		{"\t\tx", 17},
		{" \tx", 9},
		{"ab x", 4},
		{"\nx", 1},
		{"\n  x", 3},
	} {
		f := lex(tc.src)
		var got token.Pos
		for _, tok := range f.Tokens {
			if tok.Name == "X" || tok.Name == "CON" {
				got = tok.Pos
			}
		}
		if got.Col != tc.want {
			t.Errorf("%q: column %d, want %d", tc.src, got.Col, tc.want)
		}
	}
}

func TestPositionAgreesWithTokens(t *testing.T) {
	f := lex(" a\tb\n\t c  'x\n{\n}d \"ef\"\n\n  g {{\n}}h")
	for i, tok := range f.Tokens {
		if p := f.Position(tok.Start); p != tok.Pos {
			t.Errorf("token %d: Position(%d) = %+v, token says %+v", i, tok.Start, p, tok.Pos)
		}
	}
}

func TestLineBounds(t *testing.T) {
	f := lex("ab\ncd ef\n")
	for _, tc := range []struct{ off, start, end int }{
		{0, 0, 2}, {1, 0, 2}, {2, 0, 2}, {3, 3, 8}, {6, 3, 8}, {8, 3, 8}, {9, 9, 9},
	} {
		s, e := f.LineBounds(tc.off)
		if s != tc.start || e != tc.end {
			t.Errorf("LineBounds(%d) = %d, %d; want %d, %d", tc.off, s, e, tc.start, tc.end)
		}
	}
}

func TestLexicalErrors(t *testing.T) {
	for _, tc := range []struct {
		src        string
		msg        errtext.Error
		start, end int
		typ        symbols.Type
	}{
		{"x `", errtext.UnrecognizedChar, 2, 3, und},
		{"x \xC3\xA9", errtext.UnrecognizedChar, 2, 3, und},
		{"x }", errtext.StrayClosingBrace, 2, 3, und},
		{"x { {}", errtext.NoClosingBrace, 6, 6, und},
		{"x {{ }", errtext.NoClosingDocBrace, 6, 6, und},
		{`x ""`, errtext.EmptyString, 2, 4, und},
		{"x \"\nab", errtext.NoClosingQuote, 2, 4, und},
		{"x \"a\nb", errtext.NoClosingQuote, 4, 5, und},
		{`x "`, errtext.NoClosingQuote, 2, 3, und},
		{`x "ab`, errtext.NoClosingQuote, 5, 5, und},
		{"x %2", errtext.BadBinary, 2, 4, und}, // OpenSpin: Invalid double-binary number
		{"x %", errtext.BadBinary, 2, 3, und},
		{"x %%4", errtext.BadDoubleBinary, 2, 5, und},
		{"x 4294967300", errtext.ConstantTooBig, 2, 12, con},
		{"x $1_0000_0000", errtext.ConstantTooBig, 2, 14, con},
		// A carry out of the last digit's add: OpenSpin wraps these to 0 and 3.
		{"x 4294967296", errtext.ConstantTooBig, 2, 12, con},
		{"x 4294967299", errtext.ConstantTooBig, 2, 12, con},
		{"x 4_294_967_296", errtext.ConstantTooBig, 2, 15, con},
		{"x 42949672960", errtext.ConstantTooBig, 2, 13, con},
		{"x 1e999", errtext.FloatOutOfRange, 2, 7, und},
		{"x 1e39", errtext.FloatOutOfRange, 2, 6, und},
		{"x 3.5e38", errtext.FloatOutOfRange, 2, 8, und},
		{"x 3.4028238e38", errtext.FloatOutOfRange, 2, 14, und},
		{"x 340282356779733661637539395458142568448.0", errtext.FloatOutOfRange, 2, 43, und},
		// An exponent past 255 is refused, whatever the number.
		{"x 1e-310", errtext.FloatOutOfRange, 2, 8, und},
		{"x 1e-400 y", errtext.FloatOutOfRange, 2, 9, und},
		{"x 1e-307", errtext.FloatOutOfRange, 2, 8, und}, // OpenSpin: 0
		{"x 0e-400", errtext.FloatOutOfRange, 2, 8, und}, // OpenSpin: 0
		{"x 1e256", errtext.FloatOutOfRange, 2, 7, und},
		{"x %101e", errtext.FloatOutOfRange, 2, 3, und},
	} {
		f := lex(tc.src)
		if f.Err == nil {
			t.Errorf("%q: no error, tokens %+v", tc.src, elems(f))
			continue
		}
		last := f.Tokens[len(f.Tokens)-1]
		if f.Err.Msg != tc.msg || f.Err.Start != tc.start || f.Err.End != tc.end || last.Type != tc.typ {
			t.Errorf("%q: %q at %d..%d type %d, want %q at %d..%d type %d",
				tc.src, f.Err.Msg, f.Err.Start, f.Err.End, last.Type, tc.msg, tc.start, tc.end, tc.typ)
		}
		if last.Start != f.Err.Start || last.End != f.Err.End || last.Pos != f.Err.Pos {
			t.Errorf("%q: the last token %+v is not the element in error %+v", tc.src, last, f.Err)
		}
	}
}

// A comment that is never closed is blamed at the end of the text, and a string
// at the end of its line or after its last character. The cause is the brace or
// quote that opens it: the outermost of comments that nest, and never one of a
// comment or string before it that was closed. Any other lexical error is where
// its cause is, and has none.
func TestUnclosedCause(t *testing.T) {
	for _, tc := range []struct {
		src        string
		start, end int
	}{
		{"x { a", 2, 3},
		{"x { a { b }", 2, 3},
		{"{ a } y { b\nc\n", 8, 9},
		{"x {{ a }\n b", 2, 4},
		{"{{ a }} {{", 8, 10},
		{"x \"\nab", 2, 3},
		{"x \"a\nb", 2, 3},
		{`x "ab`, 2, 3},
		{`x "a", "b`, 7, 8},
	} {
		src := token.FromUTF8(tc.src)
		for name, err := range map[string]*token.Error{"Lex": token.Lex("t", src).Err, "LexAll": token.LexAll("t", src).Errs[0]} {
			if want := (token.Span{Start: tc.start, End: tc.end}); err == nil || err.Cause == nil || *err.Cause != want {
				t.Errorf("%s(%q): error %+v, want its cause at %+v", name, tc.src, err, want)
			}
		}
	}
	if err := lex("x { a } }").Err; err == nil || err.Cause != nil {
		t.Errorf("a brace that closes nothing: %+v, want an error with no cause of its own", err)
	}
}

// A float literal of 127 characters, not counting "_", is out of range; one of
// 126 is read.
func TestFloatLength(t *testing.T) {
	digits126 := "1." + strings.Repeat("0", 124)
	if f := lex(digits126); f.Err != nil || uint32(f.Tokens[0].Value) != 0x3F800000 {
		t.Errorf("126 characters: %+v, %v", elems(f), f.Err)
	}
	if f := lex(digits126 + "0"); f.Err == nil || f.Err.Msg != errtext.FloatOutOfRange {
		t.Errorf("127 characters: error %v", f.Err)
	}
	if f := lex(strings.ReplaceAll(digits126, "0", "0_")); f.Err != nil {
		t.Errorf("126 characters with underscores: error %v", f.Err)
	}
}

func TestNumbers(t *testing.T) {
	// Each float is the bits Parallax's compiler reads the literal as; where
	// OpenSpin's listing shows others, they are noted.
	for _, tc := range []struct {
		src  string
		typ  symbols.Type
		bits uint32
		next string // the text of the element after the literal, if any
	}{
		{"16777217.0", symbols.ConFloat, 0x4B800001, ""},                   // a tie goes away from zero; OpenSpin 4B800000
		{"1.00000017881393432617187499", symbols.ConFloat, 0x3F800001, ""}, // nine digits are read; OpenSpin 3F800002
		{"16777219.0", symbols.ConFloat, 0x4B800002, ""},
		{"16777221.0", symbols.ConFloat, 0x4B800003, ""}, // a tie the even rule takes down
		{"1.5", symbols.ConFloat, 0x3FC00000, ""},
		{"0.0", symbols.ConFloat, 0, ""},
		{"9.4", symbols.ConFloat, 0x41166667, ""},            // 94 times the float of 0.1; OpenSpin 41166666
		{"3.4028237e38", symbols.ConFloat, 0x7F7FFFFF, ""},   // its float rounds down to the largest float
		{"1.17549435e-38", symbols.ConFloat, 0x007FFFFF, ""}, // the product falls below the normal range, truncated; OpenSpin 00800000
		{"1.0e-40", symbols.ConFloat, 0x000116C2, ""},
		{"3.4e38", symbols.ConFloat, 0x7F7FC99E, ""},
		{"3.4028235e38", symbols.ConFloat, 0x7F7FFFFF, ""},
		{"1e-46", symbols.ConFloat, 0, ""},
		{"3.0e-45", symbols.ConFloat, 2, ""},
		{"1e-40", symbols.ConFloat, 0x000116C2, ""},
		{"1.0e-45", symbols.ConFloat, 0, ""}, // OpenSpin 1
		{"1e-255", symbols.ConFloat, 0, ""},
		{"0e255", symbols.ConFloat, 0, ""},
		{"4294967295", con, 0xFFFFFFFF, ""},
		{"1e", symbols.ConFloat, 0x3F800000, ""},
		{"1.5e+", symbols.ConFloat, 0x3FC00000, ""},
		{"1e5-3", symbols.ConFloat, 0x47C35000, ""},
		{"1e5.3", symbols.ConFloat, 0x47C35000, ""},
		{"$FFFF_FFFF", con, 0xFFFFFFFF, ""},
		{"$ffff_ffff", con, 0xFFFFFFFF, ""},
		{"%%3210", con, 0xE4, ""},
		{"%1010_1", con, 0x15, ""},
		{"1_000_", con, 1000, ""},
		{"0.1", symbols.ConFloat, 0x3DCCCCCD, ""},
		{"1_2.5_0e1_0", symbols.ConFloat, 0x51E8D4A5, ""},
		{"1.x", con, 1, "."},
		{"1..2", con, 1, ".."},
		{"$1e", con, 0x1E, ""},
	} {
		f := lex(tc.src)
		if f.Err != nil {
			t.Errorf("%q: error %v", tc.src, f.Err)
			continue
		}
		got := f.Tokens[0]
		if got.Type != tc.typ || uint32(got.Value) != tc.bits {
			t.Errorf("%q = type %d %08X, want type %d %08X", tc.src, got.Type, uint32(got.Value), tc.typ, tc.bits)
		}
		if tc.next == "" && len(f.Tokens) != 2 {
			t.Errorf("%q: %d tokens %+v, want the literal and the end", tc.src, len(f.Tokens), elems(f))
		}
		if tc.next != "" && f.Tokens[1].Name != tc.next {
			t.Errorf("%q: next element %+v, want %q", tc.src, f.Tokens[1], tc.next)
		}
	}
	if math.Float32frombits(0x7F800000) != float32(math.Inf(1)) {
		t.Fatal("0x7F800000 is not infinity")
	}
}

func TestCursor(t *testing.T) {
	f := lex("a b")
	c := f.Cursor()
	read := func() string {
		tok, err := c.Next()
		if err != nil {
			t.Fatalf("Next: %v", err)
		}
		if tok.EOF {
			return "EOF"
		}
		return tok.Name
	}
	if got := read() + read() + read() + read(); got != "ABEOFEOF" {
		t.Errorf("reads = %s", got)
	}
	c.Backup()
	c.Backup()
	if got := read(); got != "EOF" {
		t.Errorf("after two backups at the end: %s, want EOF", got)
	}
	c.Backup()
	c.Backup()
	if got := read(); got != "B" {
		t.Errorf("after backing up over the end: %s, want B", got)
	}
	m := c.Mark()
	read()
	c.Seek(m)
	if got := read(); got != "EOF" {
		t.Errorf("after Seek: %s, want EOF", got)
	}
	c.Seek(0)
	if got := read(); got != "A" {
		t.Errorf("after Seek(0): %s, want A", got)
	}
}

func TestCursorMeetsError(t *testing.T) {
	f := lex("a ` b")
	c := f.Cursor()
	if _, err := c.Next(); err != nil {
		t.Fatalf("first token: %v", err)
	}
	for range 2 {
		tok, err := c.Next()
		if err == nil || err.Error() != string(errtext.UnrecognizedChar) || tok.Start != 2 {
			t.Errorf("Next = %+v, %v; want the element at 2 and %q", tok, err, errtext.UnrecognizedChar)
		}
	}
	// Each read of the error counts, so three steps back reach the first
	// token.
	c.Backup()
	c.Backup()
	c.Backup()
	if tok, err := c.Next(); err != nil || tok.Name != "A" {
		t.Errorf("after backing up: %+v, %v", tok, err)
	}
}

// Characters are bytes from 0 to 255 on every host (ledger entry 29): a byte
// above 127 outside a string is an unrecognized character, and inside a
// string it is a character of its own value, never a negative one.
func TestHighBytesAreUnsigned(t *testing.T) {
	for b := 0x80; b <= 0xFF; b++ {
		c := string([]byte{byte(b)})
		f := token.Lex("top.spin", []byte("CON\r  x = "+c+"\r"))
		if f.Err == nil || f.Err.Msg != errtext.UnrecognizedChar || f.Err.Pos != (token.Pos{Line: 2, Col: 7}) {
			t.Errorf("byte %02X outside a string: %+v", b, f.Err)
		}
		f = token.Lex("top.spin", []byte("CON\r  x = \""+c+"\"\r"))
		if f.Err != nil {
			t.Fatalf("byte %02X in a string: %+v", b, f.Err)
		}
		if !slices.ContainsFunc(f.Tokens, func(tok token.Token) bool { return tok.Type == symbols.Con && tok.Value == int32(b) }) {
			t.Errorf("byte %02X in a string is not the character %d", b, b)
		}
	}
}

// A lexical error later in the text than a parse error is the error reported.
// The second "a = 2" is an error only a later stage finds; the lexer reads the
// whole text, whatever its grammar, and the first stage, which reads every
// token, meets the lexical error on the last token before any later stage
// runs. OpenSpin reports this text's backtick (EXCEPT/lex_error_wins).
func TestLexicalErrorAfterParseError(t *testing.T) {
	f := lex("CON\n  a = 1\n  a = 2\n\nPUB main\n  return `\n")
	if f.Err == nil || f.Err.Msg != errtext.UnrecognizedChar || f.Err.Pos != (token.Pos{Line: 6, Col: 10}) {
		t.Fatalf("error %+v, want %q at 6:10", f.Err, errtext.UnrecognizedChar)
	}
	c := f.Cursor()
	n := 0
	for {
		_, err := c.Next()
		if err != nil {
			break
		}
		n++
	}
	if n != len(f.Tokens)-1 {
		t.Errorf("a walk read %d tokens before the error, want %d", n, len(f.Tokens)-1)
	}
}

// The one exception: an error the first stage finds itself, earlier in the
// text than the lexical error, comes first. Here the first stage meets the
// indented DEV on line 3, and reports "Block designator must be in first
// column" there, as OpenSpin does, before it reads as far as the backtick on
// line 6. Every token up to the last reads without the error.
func TestFirstStageErrorBeforeLexicalError(t *testing.T) {
	f := lex("CON\n  x = 1\n  DEV\n\nPUB main\n  return `\n")
	if f.Err == nil || f.Err.Msg != errtext.UnrecognizedChar || f.Err.Pos != (token.Pos{Line: 6, Col: 10}) {
		t.Fatalf("error %+v, want %q at 6:10", f.Err, errtext.UnrecognizedChar)
	}
	c := f.Cursor()
	for {
		tok, err := c.Next()
		if err != nil {
			t.Fatalf("met the lexical error before DEV: %v", err)
		}
		if tok.Type == symbols.Block && tok.Value == symbols.BlockDev {
			if tok.Pos != (token.Pos{Line: 3, Col: 3}) {
				t.Errorf("DEV at %+v, want 3:3", tok.Pos)
			}
			if tok.Start >= f.Err.Start {
				t.Errorf("DEV at %d is not before the lexical error at %d", tok.Start, f.Err.Start)
			}
			return
		}
	}
}

// A stage that requires the end of a line and meets the lexical error reports
// "Expected end of line" at the span of the element the error was found in
// (EXCEPT/dev_lex_error_overwritten: 2:21, the backtick). The span and place
// the stage needs are the lexical error's.
func TestLexicalErrorSpanForExpect(t *testing.T) {
	f := lex("DEV\n  PRECOMPILE \"pre1\" `\n\nPUB main\n  return 0\n")
	if f.Err == nil || f.Err.Msg != errtext.UnrecognizedChar {
		t.Fatalf("error %+v, want %q", f.Err, errtext.UnrecognizedChar)
	}
	if f.Err.Pos != (token.Pos{Line: 2, Col: 21}) || string(f.Src[f.Err.Start:f.Err.End]) != "`" {
		t.Errorf("error at %+v, item %q; want 2:21 and the backtick", f.Err.Pos, f.Src[f.Err.Start:f.Err.End])
	}
	last := f.Tokens[len(f.Tokens)-1]
	if last.Start != f.Err.Start || last.End != f.Err.End || last.Type == symbols.End {
		t.Errorf("last token %+v; want the backtick's element, not an end of line", last)
	}
}

// The lexer records each line that begins inside a brace comment: a { }
// comment with how deep it nests there, or a {{ }} comment, in which a lone
// brace is text, including the line after a {{ that ends its line.
func TestCommentLines(t *testing.T) {
	f := lex("{ a { b\nc } d\ne }\nx\n{{ doc { }\ny }}\n{{\nz }}\nw\n")
	if f.Err != nil {
		t.Fatalf("lex error %+v", f.Err)
	}
	want := []token.CommentLine{
		{Line: 2, Depth: 2}, {Line: 3, Depth: 1}, {Line: 6, Doc: true, Depth: 1}, {Line: 8, Doc: true, Depth: 1},
	}
	if !slices.Equal(f.Comments, want) {
		t.Errorf("comment lines %+v, want %+v", f.Comments, want)
	}
}

// Code is a line as the lexer reads it, from its first element to its last,
// its comments left out: a quote inside a string is not a comment, a brace
// comment between two elements leaves one space, and blanks between elements
// stay as written.
func TestCode(t *testing.T) {
	for _, c := range []struct{ line, want string }{
		{`  QUOTE_CHAR = "'"   ' the quote`, `QUOTE_CHAR = "'"`},
		{"WIDTH = 4 { pixels }", "WIDTH = 4"},
		{"HEIGHT = 2 { rows } + 1  ' note", "HEIGHT = 2 + 1"},
		{"A = 1{{ doc }}+2", "A = 1 +2"},
		{string(rune(0xFEFF)) + "B = 3 ' first line", "B = 3"},
		{"' all comment", ""},
	} {
		if got := token.Code(c.line); got != c.want {
			t.Errorf("Code(%q) = %q, want %q", c.line, got, c.want)
		}
	}
}

// The text after a brace comment closes on a line that begins inside it is
// the text after the brace that closes it, as the lexer reads it: { } comments
// nest, a {{ }} comment ends at the first "}}", and a comment that runs past
// the line leaves nothing after it.
func TestAfterComment(t *testing.T) {
	plain := func(depth int) source.BlockComment {
		return source.BlockComment{Kind: source.PlainComment, Depth: depth}
	}
	doc := source.BlockComment{Kind: source.DocComment, Depth: 1}
	mark := string(rune(0xFEFF))
	for _, c := range []struct {
		line   string
		in     source.BlockComment
		rest   string
		closes bool
	}{
		{"  that ends here } AFTER_CLOSE = 9   ' note", plain(1), " AFTER_CLOSE = 9   ' note", true},
		{"ends { here } } X = 1", plain(1), " X = 1", true},
		{"ends here } } X = 1", plain(2), " X = 1", true},
		{"still open } more", plain(2), "", false},
		{"a { inside }} Y = 2", doc, " Y = 2", true},
		{"a } inside", doc, "", false},
		{"ends here }", plain(1), "", true},
		{"é" + mark + "} Z = 3", plain(1), " Z = 3", true},
		{"PUB go", source.BlockComment{}, "PUB go", true},
	} {
		rest, closes := token.AfterComment(c.line, c.in)
		if rest != c.rest || closes != c.closes {
			t.Errorf("AfterComment(%q, %+v) = %q, %v, want %q, %v", c.line, c.in, rest, closes, c.rest, c.closes)
		}
	}
}

// markerString is a marker as a test compares it: its kind, line and column,
// and the number of tokens before it.
func markerString(m token.Marker) string {
	kind := map[source.KeepKind]string{source.KeepOne: "keep", source.KeepBegin: "begin", source.KeepEnd: "end"}[m.Kind]
	return fmt.Sprintf("%s %d:%d after %d", kind, m.Pos.Line, m.Pos.Col, m.At)
}

// A comment whose whole text is a marker word, in either case, on one line, is
// a marker: a { } comment, or a comment of two apostrophes, which is then no
// doc comment. No token changes.
func TestMarkers(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		want      []string
	}{
		{"brace", "PUB go {Spin2_Keep}\n  return\n", []string{"keep 1:8 after 2"}},
		{"brace, case and space", "{  sPIN2_keep_BEGIN\t}\nDAT\n", []string{"begin 1:1 after 0"}},
		{"brace, capitals", "{SPIN2_KEEP}\n", []string{"keep 1:1 after 0"}},
		{"quote form", "PUB go\n'' Spin2_Keep\n  return\n", []string{"keep 2:1 after 3"}},
		{"quote form, case and space", "'' \tSPIN2_KEEP_end  \n", []string{"end 1:1 after 0"}},
		{"two on a line", "{Spin2_Keep_End}{Spin2_Keep_Begin}\n", []string{"end 1:1 after 0", "begin 1:17 after 0"}},
		{"after a blank line", "VAR\n\n  {Spin2_Keep}\n  long a\n", []string{"keep 3:3 after 3"}},
		{"in a string", "DAT\n  b byte \"{Spin2_Keep}\", 0\n", nil},
		{"in a ' comment", "PUB go ' {Spin2_Keep}\n' Spin2_Keep\n", nil},
		{"more on the quote line", "'' Spin2_Keep and more\n", nil},
		{"more in the braces", "{Spin2_Keep and more}\n{Spin2_Keeps}\n", nil},
		{"doc brace comment", "{{Spin2_Keep}}\n", nil},
		{"nested comment", "{ {Spin2_Keep} }\n", nil},
		{"over two lines", "{\nSpin2_Keep\n}\n", nil},
		{"after a doc comment of the element", "{{doc}} '' Spin2_Keep\n", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := lex(tc.src)
			if f.Err != nil {
				t.Fatalf("error %v", f.Err)
			}
			var got []string
			for _, m := range f.Markers {
				got = append(got, markerString(m))
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("markers %q, want %q", got, tc.want)
			}
		})
	}
}

// A marker of two apostrophes is read as a ' comment: it makes no doc comment,
// as a ' comment makes none, and the elements are those the same text with a '
// comment in its place gives.
func TestMarkerIsNoDocComment(t *testing.T) {
	f := lex("PUB go\n'' Spin2_Keep\n  return\n")
	for i := range f.Tokens {
		if f.HasDoc(i) {
			t.Errorf("token %d has a doc comment", i)
		}
	}
	if f.DocComments {
		t.Errorf("DocComments set by a marker")
	}
	g := lex("PUB go\n' Spin2_Keep\n  return\n")
	kinds := func(f *token.File) (out []elem) {
		for _, e := range elems(f) {
			out = append(out, elem{typ: e.typ, value: e.value, name: e.name})
		}
		return out
	}
	if !slices.Equal(kinds(f), kinds(g)) {
		t.Errorf("tokens %v, want %v", kinds(f), kinds(g))
	}
}
