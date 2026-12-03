package token

import (
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
)

const (
	undef  = spin2.TypeUndefined
	tick   = spin2.TypeTick
	left   = spin2.TypeLeft
	right  = spin2.TypeRight
	comma  = spin2.TypeComma
	debugT = spin2.TypeDebug
)

// undefinedNames returns the names of the TypeUndefined tokens.
func undefinedNames(toks []Token) []string {
	var out []string
	for _, t := range toks {
		if t.Type == undef {
			out = append(out, t.Name)
		}
	}
	return out
}

// Names are upper-cased; one no built-in table holds is a TypeUndefined
// carrying its name, and built-in ones are found in any case.
func TestNames(t *testing.T) {
	got := lex(t, "  abc_1 Foo pinWrite _ _RET_ con")
	check(t, got, []tok{
		{1, 2, undef, 0, 3, 5, false},
		{1, 8, undef, 0, 9, 3, false},
		{1, 12, spin2.TypeIFlex, int64(symbols.FcPinwrite.Value()), 13, 8, false},
		{1, 21, spin2.TypeUnder, 0, 22, 1, false},
		{1, 23, spin2.TypeAsmCond, int64(spin2.IfRet), 24, 5, false},
		{1, 29, spin2.TypeBlock, int64(spin2.BlockCon), 30, 3, false},
		{1, 32, end, 0, 34, 0, false},
		{1, 32, endFile, 0, 33, 0, false},
	})
	if names := undefinedNames(got); strings.Join(names, ",") != "ABC_1,FOO" {
		t.Errorf("names %q, want ABC_1, FOO", names)
	}
	// A built-in name carries its text too, as a DAT local label may be
	// spelt with one (.byte).
	for i, want := range []string{"PINWRITE", "_", "_RET_", "CON", "", ""} {
		if tk := got[2+i]; tk.Name != want {
			t.Errorf("built-in %s carries the name %q, want %q", tk.Type, tk.Name, want)
		}
	}
}

// A number or an operator carries its source text, upper-cased, as a DAT
// local label may be spelt with one (.5); $, $$, % alone and the ends of
// line and file carry none.
func TestNumberAndOperatorText(t *testing.T) {
	got := lex(t, `  12 $1f %%13 %0_1 1.5e2 %"ab" += $ $$ %`) // += is + and =
	want := []string{"12", "$1F", "%%13", "%0_1", "1.5E2", `%"AB"`, "+", "=", "", "", "", "", ""}
	if len(got) != len(want) {
		t.Fatalf("%d tokens, want %d", len(got), len(want))
	}
	for i, w := range want {
		if got[i].Name != w || (w != "" && got[i].Len != len(w)) {
			t.Errorf("token %d (%s): name %q, length %d; want %q", i, got[i].Type, got[i].Name, got[i].Len, w)
		}
	}
}

// A name is at most 30 characters.
func TestNameLength(t *testing.T) {
	long := "a" + strings.Repeat("_9", 14) + "z"
	if got := lex(t, "  "+long); got[0].Type != undef || got[0].Len != 30 {
		t.Errorf("30 characters: %+v", got[0])
	}
	e := lexErr(t, "", "  "+long+"x")
	if e.Msg != "Symbol exceeds 30 characters" || e.Line != 2 {
		t.Errorf("31 characters: %+v", *e)
	}
}

// Built-in values are signed 32-bit numbers: those with bit 31 set are
// negative, as pnut-ts 1.55.12 reports them in its element report:
//
//	(4) -- Ln#2(6) type_con_int, (-1)(0x-1) COL(7-10) [TRUE]
//	(6) -- Ln#2(13) type_con_int, (-2147483648)(0x-80000000) COL(14-17) [NEGX]
func TestSignedBuiltins(t *testing.T) {
	got := lex(t, "  TRUE NEGX POSX P_INVERT_A X_RFBYTE_RGB8 PI")
	want := []int64{-1, -0x80000000, 0x7FFFFFFF, -0x80000000, int64(int32(-0x4FFC0000)), 0x40490FDB}
	for i, w := range want {
		if got[i].Value != w {
			t.Errorf("token %d = %d, want %d", i, got[i].Value, w)
		}
	}
	if got := lexV(t, 47, "  NEWTASK THISTASK"); got[0].Value != -1 || got[1].Value != -1 {
		t.Errorf("NEWTASK, THISTASK = %d, %d; want -1, -1", got[0].Value, got[1].Value)
	}
}

func lexV(t *testing.T, version int, lines ...string) []Token {
	t.Helper()
	toks, err := Lex(docV(version, lines...))
	if err != nil {
		t.Fatalf("Lex: %v", err)
	}
	return toks
}

// A name a later language version adds is an ordinary name before it.
func TestVersionedNames(t *testing.T) {
	for _, tt := range []struct {
		name  string
		since int
		typ   spin2.ElementType
	}{
		{"BYTESWAP", 44, spin2.TypeIFlex},
		{"SIZEOF", 45, spin2.TypeSizeof},
		{"TASKHLT", 47, spin2.TypeRegister},
		{"POW", 51, spin2.TypeOp},
		{"OFFSETOF", 53, spin2.TypeOffsetof},
	} {
		if got := lexV(t, tt.since-1, "  "+tt.name)[0]; got.Type != undef || got.Name != tt.name {
			t.Errorf("%s at version %d: %s %q, want an undefined name", tt.name, tt.since-1, got.Type, got.Name)
		}
		b, _ := symbols.Lookup(tt.name, tt.since)
		if got := lexV(t, tt.since, "  "+tt.name)[0]; got.Type != tt.typ || got.Value != int64(int32(b.Value)) {
			t.Errorf("%s at version %d: %s %#x, want %s %#x", tt.name, tt.since, got.Type, got.Value, tt.typ, b.Value)
		}
	}
}

// The string-quote shift, measured on pnut-ts 1.55.12 for the line
// `  B = "x<TAB>yz"` (--regression element):
//
//	(10) -- Ln#3(6) type_con_int, "x" COL(7)
//	(12) -- Ln#3(7) type_con_int, "	" COL(8)
//	(14) -- Ln#3(8) type_con_int, "y" COL(9)
//	(16) -- Ln#3(9) type_con_int, "z" COL(17)
//	(17) -- Ln#3(12) type_end COL(19)
//
// Each character is one offset left of where it is, so the tab is reported
// at column 8 and z at column 17, the column y is truly in.
func TestStringShift(t *testing.T) {
	got := lex(t, "CON", "  A = TRUE + NEGX", "  B = \"x\tyz\"", "")
	check(t, got, []tok{
		{1, 0, spin2.TypeBlock, int64(spin2.BlockCon), 1, 3, false},
		{1, 3, end, 0, 5, 0, false},
		{2, 2, undef, 0, 3, 1, false},
		{2, 4, spin2.TypeEqual, 0, 5, 1, false},
		{2, 6, conInt, -1, 7, 4, false},
		{2, 11, op, 0x1A8A0628, 12, 1, false},
		{2, 13, conInt, -0x80000000, 14, 4, false},
		{2, 17, end, 0, 19, 0, false},
		{3, 2, undef, 0, 3, 1, false},
		{3, 4, spin2.TypeEqual, 0, 5, 1, false},
		{3, 6, conInt, 'x', 7, 0, false},
		{3, 6, comma, 0, 7, 0, true},
		{3, 7, conInt, '\t', 8, 0, false},
		{3, 7, comma, 0, 8, 0, true},
		{3, 8, conInt, 'y', 9, 0, false},
		{3, 8, comma, 0, 9, 0, true},
		{3, 9, conInt, 'z', 17, 0, false},
		{3, 12, end, 0, 19, 0, false},
		{4, 0, endFile, 0, 1, 0, false},
	})
}

// A one-character string is the one character, with no comma. pnut-ts
// 1.55.12 on `  x "a"`:
//
//	(25) -- Ln#4(4) type_con_int, "a" COL(5)
//	(26) -- Ln#4(7) type_end COL(7)
func TestOneCharacterString(t *testing.T) {
	check(t, lex(t, `  "a"`), []tok{
		{1, 2, conInt, 'a', 3, 0, false},
		{1, 5, end, 0, 5, 0, false},
		{1, 5, endFile, 0, 6, 0, false},
	})
}

// A {{ right after a { } comment is read inside the { } comment loop, as a
// { comment that nests, not as a {{ }} comment. Measured on pnut-ts
// 1.55.12: `  A = 1 {{ a } b }}` compiles, and on the next line
// `  B = 2 {c}{{ a } b }}` gives
//
//	q5a.spin2:3:error:"}" must be preceeded by "{" to form a comment
func TestDocCommentAfterComment(t *testing.T) {
	lex(t, "CON", "  A = 1 {{ a } b }}", "")
	e := lexErr(t, "CON", "  A = 1 {{ a } b }}", "  B = 2 {c}{{ a } b }}", "")
	if e.Line != 3 || e.Msg != `"}" must be preceeded by "{" to form a comment` {
		t.Errorf("%+v", *e)
	}
}

// S13 in planning/studies/pnut-suspicions.md, reproduced: a {{ }} comment
// that ends a line leaves its text as the unread tail, which the next scan
// reads again as a { comment. pnut-ts 1.55.12 on these lines:
//
//	:5:error:Expected "}"
func TestSuspicionS13StaleTailRescan(t *testing.T) {
	e := lexErr(t, "CON", "  A = 1 {{{a{{b}}", "  B = 2", "PUB main()", "")
	if e.Line != 5 || e.Msg != `Expected "}"` {
		t.Errorf("%+v", *e)
	}
}

// S14 in planning/studies/pnut-suspicions.md, reproduced: a '...' is a
// continuation only where a scan starts, so after a mid-line { } comment it
// is '..' and '.'. The tokens are at their true offsets.
func TestSuspicionS14ContinuationAfterComment(t *testing.T) {
	check(t, lex(t, "  A {c} ...", "  B", ""), []tok{
		{1, 2, undef, 0, 3, 1, false},
		{1, 8, spin2.TypeDotdot, 0, 9, 2, false},
		{1, 10, spin2.TypeDot, 0, 11, 1, false},
		{1, 11, end, 0, 13, 0, false},
		{2, 2, undef, 0, 3, 1, false},
		{2, 3, end, 0, 5, 0, false},
		{3, 0, endFile, 0, 1, 0, false},
	})
}
