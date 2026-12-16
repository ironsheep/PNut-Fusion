package token

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/p2/pfloat"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

const testFile = 3

// doc builds a document whose lines are numbered from 1, of the lowest
// language version.
func doc(lines ...string) *source.Document {
	return docV(spin2.MinVersion, lines...)
}

// docV builds a document of the given language version.
func docV(version int, lines ...string) *source.Document {
	d := &source.Document{ID: testFile, Version: version}
	for i, text := range lines {
		d.Lines = append(d.Lines, source.Line{Text: text, Num: i + 1, File: testFile})
	}
	return d
}

// tok is the part of a token a test checks.
type tok struct {
	line, off int
	typ       spin2.ElementType
	val       int64
	col, len  int
	mid       bool
}

func lex(t *testing.T, lines ...string) []Token {
	t.Helper()
	toks, err := Lex(doc(lines...))
	if err != nil {
		t.Fatalf("Lex: %v", err)
	}
	return toks
}

func check(t *testing.T, got []Token, want []tok) {
	t.Helper()
	n := min(len(got), len(want))
	for i := range n {
		g, w := got[i], want[i]
		gt := tok{g.Pos.Line, g.Pos.Offset, g.Type, g.Value, g.Pos.Col, g.Len, g.MidString}
		if gt != w {
			t.Errorf("token %d = %+v, want %+v", i, gt, w)
		}
		if g.Pos.File != testFile {
			t.Errorf("token %d: file %d, want %d", i, g.Pos.File, testFile)
		}
	}
	if len(got) != len(want) {
		t.Errorf("%d tokens, want %d; the extra ones start at %d", len(got), len(want), n)
	}
}

func lexErr(t *testing.T, lines ...string) *Error {
	t.Helper()
	toks, err := Lex(doc(lines...))
	if err == nil {
		t.Fatalf("Lex(%q) gave %d tokens and no error", lines, len(toks))
	}
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("Lex(%q) error %T, want *Error", lines, err)
	}
	return e
}

const (
	conInt   = spin2.TypeConInt
	conFloat = spin2.TypeConFloat
	end      = spin2.TypeEnd
	endFile  = spin2.TypeEndFile
	op       = spin2.TypeOp
)

// TestReferenceStream holds the lexer to pnut-ts 1.55.13's element report
// (--regression element) for the same lines, with the line before them a
// CON, which leaves the same state as the empty line here. Earlier releases
// reported the end of line 2 at offset 10 and the tokens after `{c}` on
// line 5 one column to the left; PNut-TS 1.55.13 reports both at their true
// offsets, as this lexer does. Where the report still differs from the true
// offsets, the difference is a PNut-TS defect, and the report's line is
// quoted:
//
//   - line 6, the string-quote shift: "a" is at offset 4 and "b" at 5,
//     reported at 3 and 4:
//     (12) -- Ln#6(3) type_con_int, "a" COL(4)
//     (14) -- Ln#6(4) type_con_int, "b" COL(5)
//
// Line 4 ends in a continuation in mid-line, so its "2" is dropped and the
// line has no end of its own; line 5's "..." follows a comment, where it is
// not a continuation but '..' and '.'.
func TestReferenceStream(t *testing.T) {
	got := lex(t,
		"",
		"  1 {{{}}",
		"  2 {{x}}",
		"  1...2",
		"  3 {c} ...",
		`  ("ab", 1)`,
		`  %0101 %%0123 $5[4] $$ $ % %"ab" 1.5 1e3 1_000 $FF_FF 4_294_967_295 1. 2.)`,
		"\t1\t+ 2  ' tabs",
		"  +// +/( + <=> :=: \\ `",
		`  %"a" %"abcd" %"~~~~" 0.0 1E+2 3e-1`,
		"",
		"  9 {{",
		"doc",
		"}} 8 { a { b } c",
		"} 7",
		"",
	)
	check(t, got, []tok{
		{2, 2, conInt, 1, 3, 1, false},
		{2, 11, end, 0, 5, 0, false},
		{3, 2, conInt, 2, 3, 1, false},
		{3, 9, end, 0, 5, 0, false},
		{4, 2, conInt, 1, 3, 1, false},
		{5, 2, conInt, 3, 3, 1, false},
		{5, 8, spin2.TypeDotdot, 0, 9, 2, false},
		{5, 10, spin2.TypeDot, 0, 11, 1, false},
		{5, 11, end, 0, 13, 0, false},
		{6, 2, spin2.TypeLeft, 0, 3, 1, false},
		{6, 3, conInt, 'a', 4, 0, false},
		{6, 3, spin2.TypeComma, 0, 4, 0, true},
		{6, 4, conInt, 'b', 5, 0, false},
		{6, 7, spin2.TypeComma, 0, 8, 1, false},
		{6, 9, conInt, 1, 10, 1, false},
		{6, 10, spin2.TypeRight, 0, 11, 1, false},
		{6, 11, end, 0, 13, 0, false},
		{7, 2, conInt, 5, 3, 5, false},
		{7, 8, conInt, 27, 9, 6, false},
		{7, 15, conInt, 5, 16, 2, false},
		{7, 17, spin2.TypeLeftb, 0, 18, 1, false},
		{7, 18, conInt, 4, 19, 1, false},
		{7, 19, spin2.TypeRightb, 0, 20, 1, false},
		{7, 21, spin2.TypeDollar2, 0, 22, 0, false},
		{7, 24, spin2.TypeDollar, 0, 25, 0, false},
		{7, 26, spin2.TypePercent, 0, 27, 0, false},
		{7, 28, conInt, 25185, 29, 5, false},
		{7, 34, conFloat, 0x3FC00000, 35, 3, false},
		{7, 38, conFloat, 0x447A0000, 39, 3, false},
		{7, 42, conInt, 1000, 43, 5, false},
		{7, 48, conInt, 65535, 49, 6, false},
		{7, 55, conInt, 4294967295, 56, 13, false},
		{7, 69, conInt, 1, 70, 1, false},
		{7, 70, spin2.TypeDot, 0, 71, 1, false},
		{7, 72, conInt, 2, 73, 1, false},
		{7, 73, spin2.TypeDot, 0, 74, 1, false},
		{7, 74, spin2.TypeRight, 0, 75, 1, false},
		{7, 75, end, 0, 77, 0, false},
		{8, 1, conInt, 1, 9, 1, false},
		{8, 3, op, 0x1A8A0628, 17, 1, false},
		{8, 5, conInt, 2, 19, 1, false},
		{8, 8, end, 0, 21, 0, false},
		{9, 2, op, 0x0A9A0524, 3, 3, false},
		{9, 6, op, 0x0A980522, 7, 2, false},
		{9, 8, spin2.TypeLeft, 0, 9, 1, false},
		{9, 10, op, 0x1A8A0628, 11, 1, false},
		{9, 12, op, 0x12760941, 13, 3, false},
		{9, 16, spin2.TypeSwap, 0, 17, 3, false},
		{9, 20, spin2.TypeBack, 0, 21, 1, false},
		{9, 22, spin2.TypeTick, 0, 23, 1, false},
		{9, 23, end, 0, 25, 0, false},
		{10, 2, conInt, 97, 3, 4, false},
		{10, 7, conInt, 1684234849, 8, 7, false},
		{10, 15, conInt, 2122219134, 16, 7, false},
		{10, 23, conFloat, 0, 24, 3, false},
		{10, 27, conFloat, 0x42C80000, 28, 4, false},
		{10, 32, conFloat, 0x3E99999A, 33, 4, false},
		{10, 36, end, 0, 38, 0, false},
		{12, 2, conInt, 9, 3, 1, false},
		{14, 3, conInt, 8, 4, 1, false},
		{15, 2, conInt, 7, 3, 1, false},
		{15, 3, end, 0, 5, 0, false},
		{16, 0, endFile, 0, 1, 0, false},
	})
}

// A {{ }} comment that ends in mid-line is skipped exactly; the text after
// it is kept. (Earlier PNut-TS releases dropped the two characters after the
// }}; PNut-TS 1.55.13 keeps them.)
func TestDocCommentMidLine(t *testing.T) {
	check(t, lex(t, "  1 {{d}}+2+4"), []tok{
		{1, 2, conInt, 1, 3, 1, false},
		{1, 9, op, 0x1A8A0628, 10, 1, false},
		{1, 10, conInt, 2, 11, 1, false},
		{1, 11, op, 0x1A8A0628, 12, 1, false},
		{1, 12, conInt, 4, 13, 1, false},
		{1, 13, end, 0, 15, 0, false},
		{1, 13, endFile, 0, 14, 0, false},
	})
}

// Tokens after a { } comment in mid-line are at their true offsets and
// columns, however the comments are nested or chained. (PNut-TS 1.55.13
// reports them at these offsets.)
func TestCommentOffsets(t *testing.T) {
	tests := []struct {
		line string
		off  int
	}{
		{"  {c} 1", 6},
		{"  {c}{d}1", 8},
		{"  {a{b}c}1", 9},
		{"  {a{b}c} {d} 1", 14},
		{"\t{c}1", 4},
	}
	for _, tt := range tests {
		got := lex(t, tt.line)
		col := tt.off + 1
		if tt.line[0] == '\t' {
			col = 8 + tt.off
		}
		check(t, got[:1], []tok{{1, tt.off, conInt, 1, col, 1, false}})
	}
}

// Offsets count UTF-16 code units, as PNut-TS's do: a character outside
// the Basic Multilingual Plane is two units, and in a string it is two
// characters.
func TestUTF16Offsets(t *testing.T) {
	check(t, lex(t, "  {\U0001F600} 1"), []tok{
		{1, 7, conInt, 1, 8, 1, false},
		{1, 8, end, 0, 10, 0, false},
		{1, 8, endFile, 0, 9, 0, false},
	})
	check(t, lex(t, "  \"\U0001F600\"")[:3], []tok{
		{1, 2, conInt, 0xD83D, 3, 0, false},
		{1, 2, spin2.TypeComma, 0, 3, 0, true},
		{1, 3, conInt, 0xDE00, 4, 0, false},
	})
}

// Whitespace is JavaScript's \s, which takes in no-break and other Unicode
// spaces, vertical tab and form feed. The end of the file is one offset
// past the end of the line: the trailing space is the stale tail, which is
// skipped a second time.
func TestJavaScriptSpace(t *testing.T) {
	check(t, lex(t, " 1\v+\f2　"), []tok{
		{1, 1, conInt, 1, 2, 1, false},
		{1, 3, op, 0x1A8A0628, 4, 1, false},
		{1, 5, conInt, 2, 6, 1, false},
		{1, 7, end, 0, 8, 0, false},
		{1, 8, endFile, 0, 9, 0, false},
	})
}

// A binary or quaternary number ends at '[', as at any other character
// that is not a digit. (Earlier PNut-TS releases took the '[' into the number; PNut-TS 1.55.13 does not.)
func TestBinaryBeforeBracket(t *testing.T) {
	check(t, lex(t, "  %0101[4] %%0123[2]")[:8], []tok{
		{1, 2, conInt, 5, 3, 5, false},
		{1, 7, spin2.TypeLeftb, 0, 8, 1, false},
		{1, 8, conInt, 4, 9, 1, false},
		{1, 9, spin2.TypeRightb, 0, 10, 1, false},
		{1, 11, conInt, 27, 12, 6, false},
		{1, 17, spin2.TypeLeftb, 0, 18, 1, false},
		{1, 18, conInt, 2, 19, 1, false},
		{1, 19, spin2.TypeRightb, 0, 20, 1, false},
	})
	check(t, lex(t, "  %[")[:2], []tok{
		{1, 2, spin2.TypePercent, 0, 3, 0, false},
		{1, 3, spin2.TypeLeftb, 0, 4, 1, false},
	})
	if e := lexErr(t, "  %%[1]"); e.Msg != "Invalid double-binary number" {
		t.Errorf("%%%%[: %q", e.Msg)
	}
}

// A number of any length that exceeds 32 bits gives PNut's message.
// (Earlier PNut-TS releases gave a JavaScript BigInt message for a long one;
// PNut-TS 1.55.13 gives PNut's message for it too.)
func TestConstantExceeds32Bits(t *testing.T) {
	for _, text := range []string{
		"4_294_967_296",
		strings.Repeat("9", 30),
		strings.Repeat("9", 400),
		"$1_0000_0000",
		"$" + strings.Repeat("F", 300),
		"%1" + strings.Repeat("0", 32),
		"%%1" + strings.Repeat("0", 16),
		"%%" + strings.Repeat("3", 400),
	} {
		e := lexErr(t, "", "  "+text)
		if e.Msg != "Constant exceeds 32 bits" || e.Line != 2 || e.File != testFile {
			t.Errorf("%.20s...: %+v", text, *e)
		}
	}
	// Leading zeros do not count.
	toks := lex(t, "  %%"+strings.Repeat("0", 400)+"1 $0000_0000_FFFF_FFFF")
	if toks[0].Value != 1 || toks[1].Value != 0xFFFFFFFF {
		t.Errorf("leading zeros: %d, %#x", toks[0].Value, toks[1].Value)
	}
}

// A float literal carries pfloat's bits, which differ from IEEE rounding
// for some literals.
func TestFloatBits(t *testing.T) {
	for _, text := range []string{"3.14159", "1_000.5e-3", "0.1", "6.02e23", "1e38"} {
		want, n, err := pfloat.Scan(text)
		if err != nil {
			t.Fatalf("pfloat.Scan(%q): %v", text, err)
		}
		got := lex(t, "  "+text)[0]
		if got.Type != conFloat || got.Bits() != want || got.Len != n {
			t.Errorf("%s: %s %#08x len %d, want float %#08x len %d", text, got.Type, got.Bits(), got.Len, want, n)
		}
	}
	// pnut-ts 1.55.13: lexnum.spin2:10:error:Floating-point constant must be within +/- 3.4e+38
	for _, text := range []string{"1e", "1e39", "9.9e99"} {
		if e := lexErr(t, "  "+text); e.Msg != "Floating-point constant must be within +/- 3.4e+38" {
			t.Errorf("%s: %q", text, e.Msg)
		}
	}
}

// Packed characters are shifted as 32-bit signed numbers, so the value is
// negative when a character reaches bit 31.
func TestPackedCharacters(t *testing.T) {
	tests := []struct {
		text string
		want int64
	}{
		{`%"a"`, 0x61},
		{`%"ab"`, 25185},
		{`%"abc` + "\u0080" + `"`, int64(int32(-0x7F9C9D9F))},
		{`%"` + "ÿÿÿÿ" + `"`, -1},
		{`%"a` + "￿" + `"`, 0xFFFF61},
	}
	for _, tt := range tests {
		got := lex(t, "  "+tt.text)[0]
		if got.Value != tt.want || got.Len != len([]rune(tt.text)) {
			t.Errorf("%s: %d len %d, want %d len %d", tt.text, got.Value, got.Len, tt.want, len([]rune(tt.text)))
		}
	}
	// %" with no closing quote is a % and then an unterminated string.
	if e := lexErr(t, `  %"ab`); e.Msg != "Expected a terminating quote" {
		t.Errorf(`%%"ab: %q`, e.Msg)
	}
}

// End-of-line tokens: one per line that has tokens, none at the start of
// the file or after a line with none, and a comment line ends the line it
// follows only.
func TestLineEnds(t *testing.T) {
	check(t, lex(t, "' head", "", "  1", "' c", "", "  2 ' x", "  {c}", "  3 + ...", "  4", ""), []tok{
		{3, 2, conInt, 1, 3, 1, false},
		{3, 3, end, 0, 5, 0, false},
		{6, 2, conInt, 2, 3, 1, false},
		{6, 4, end, 0, 5, 0, false},
		{8, 2, conInt, 3, 3, 1, false},
		{8, 4, op, 0x1A8A0628, 5, 1, false},
		{9, 2, conInt, 4, 3, 1, false},
		{9, 3, end, 0, 5, 0, false},
		{10, 0, endFile, 0, 1, 0, false},
	})
	// A document with no lines is only its end, on no line of no file.
	if got := lex(t); len(got) != 1 || got[0].Type != endFile || got[0].Pos != (Pos{File: -1, Line: -1, Col: 1}) {
		t.Errorf("empty document: %+v", got)
	}
}

// A '...' at the very end of the file ends it instead of waiting for a
// line that never comes. (Earlier PNut-TS releases looped forever on it; PNut-TS 1.55.13 returns.)
func TestContinuationAtEndOfFile(t *testing.T) {
	type result struct {
		toks []Token
		err  error
	}
	done := make(chan result, 1)
	go func() {
		toks, err := Lex(doc("  1 + ..."))
		done <- result{toks, err}
	}()
	select {
	case r := <-done:
		if r.err != nil {
			t.Fatalf("Lex: %v", r.err)
		}
		check(t, r.toks, []tok{
			{1, 2, conInt, 1, 3, 1, false},
			{1, 4, op, 0x1A8A0628, 5, 1, false},
			{1, 6, endFile, 0, 7, 0, false},
		})
	case <-time.After(5 * time.Second):
		t.Fatal("Lex did not return within 5 s")
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		lines []string
		line  int
		msg   string
	}{
		{[]string{`  "abc`}, 1, "Expected a terminating quote"},
		{[]string{`  ""`}, 1, "Empty string (m021)"},
		{[]string{`  %""`}, 1, "Empty string (m022)"},
		{[]string{`  %"abcde"`}, 1, "No more than 4 characters can be packed into a long"},
		{[]string{"", "  1 }"}, 2, `"}" must be preceeded by "{" to form a comment`},
		{[]string{"  1 ;"}, 1, "Unrecognized character"},
		{[]string{"  1 é"}, 1, "Unrecognized character"},
		{[]string{"  {{ open", "text", ""}, 3, `Expected "}}"`},
		{[]string{"  { open { }", "text"}, 2, `Expected "}"`},
		// The stale tail "{a{{b}}" of a {{ }} comment that ends the line is
		// read again as an open { comment. pnut-ts 1.55.13 gives the same,
		// on the last line of the file:
		// stale2.spin2:5:error:Expected "}"
		{[]string{"  1 {{{a{{b}}", "  2", ""}, 3, `Expected "}"`},
	}
	for _, tt := range tests {
		e := lexErr(t, tt.lines...)
		if e.Msg != tt.msg || e.Line != tt.line || e.File != testFile {
			t.Errorf("%q: %+v, want line %d %q", tt.lines, *e, tt.line, tt.msg)
		}
	}
}

// markerString is a marker as a test compares it: its kind, line and column,
// and the number of tokens before it that are not ends.
func markerString(m Marker) string {
	kind := map[source.KeepKind]string{source.KeepOne: "keep", source.KeepBegin: "begin", source.KeepEnd: "end"}[m.Kind]
	return fmt.Sprintf("%s %d:%d after %d", kind, m.Pos.Line, m.Pos.Col, m.At)
}

// A comment whose whole text is a marker word, in either case, on one line, is
// a marker: a { } comment, or a comment of two apostrophes. No token changes.
func TestMarkers(t *testing.T) {
	for _, tc := range []struct {
		name  string
		lines []string
		want  []string
	}{
		{"brace", []string{"PUB go() {Spin2_Keep}", "  return"}, []string{"keep 1:10 after 4"}},
		{"brace, case and space", []string{"{  sPIN2_keep_BEGIN\t}", "DAT"}, []string{"begin 1:1 after 0"}},
		{"brace, capitals", []string{"{SPIN2_KEEP}"}, []string{"keep 1:1 after 0"}},
		{"quote form", []string{"PUB go()", "'' Spin2_Keep", "  return"}, []string{"keep 2:1 after 4"}},
		{"quote form, case and space", []string{"'' \tSPIN2_KEEP_end  "}, []string{"end 1:1 after 0"}},
		{"two on a line", []string{"{Spin2_Keep_End}{Spin2_Keep_Begin}"}, []string{"end 1:1 after 0", "begin 1:17 after 0"}},
		{"after a blank line", []string{"VAR", "", "  {Spin2_Keep}", "  long a"}, []string{"keep 3:3 after 1"}},
		{"in a string", []string{"DAT", `  b byte "{Spin2_Keep}", 0`}, nil},
		{"in a ' comment", []string{"PUB go() ' {Spin2_Keep}", "' Spin2_Keep"}, nil},
		{"more on the quote line", []string{"'' Spin2_Keep and more"}, nil},
		{"more in the braces", []string{"{Spin2_Keep and more}", "{Spin2_Keeps}"}, nil},
		{"doc brace comment", []string{"{{Spin2_Keep}}"}, nil},
		{"nested comment", []string{"{ {Spin2_Keep} }"}, nil},
		{"over two lines", []string{"{", "Spin2_Keep", "}"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := doc(tc.lines...)
			if _, err := Lex(d); err != nil {
				t.Fatalf("Lex: %v", err)
			}
			var got []string
			for _, m := range Markers(d) {
				got = append(got, markerString(m))
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("markers %q, want %q", got, tc.want)
			}
		})
	}
}
