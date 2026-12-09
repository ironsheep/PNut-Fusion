package compile

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/listing"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// testFile is the document id of a test's source.
const testFile = 7

// lexV returns the tokens of src, a source of the given language version
// whose lines are numbered from 1.
func lexV(t *testing.T, version int, src string) []token.Token {
	t.Helper()
	d := &source.Document{ID: testFile, Version: version}
	for i, text := range strings.Split(src, "\n") {
		d.Lines = append(d.Lines, source.Line{Text: text, Num: i + 1, File: testFile})
	}
	ts, err := token.Lex(d)
	if err != nil {
		t.Fatalf("Lex: %v", err)
	}
	return ts
}

// compileConV runs the CON passes over src.
func compileConV(t *testing.T, version int, src string) (*object, error) {
	t.Helper()
	o, err := newObject(NewSession(), lexV(t, version, src))
	if err != nil {
		t.Fatal(err)
	}
	return o, o.compileCon()
}

func compileCon(t *testing.T, src string) (*object, error) {
	t.Helper()
	return compileConV(t, spin2.MinVersion, src)
}

// constant returns the constant name of an object whose CON passes ran.
func constant(t *testing.T, o *object, name string) symbol {
	t.Helper()
	s, ok := o.main.Lookup(name, symbols.Own)
	if !ok {
		t.Fatalf("%s is not defined", name)
	}
	return s.Value
}

// wantError requires err to be the compile error msg, at line.
func wantError(t *testing.T, what string, err error, msg errtext.Error, line int) {
	t.Helper()
	e, ok := errors.AsType[*Error](err)
	switch {
	case !ok:
		t.Errorf("%s: error %v, want %q at line %d", what, err, msg, line)
	case e.Msg != string(msg) || e.Pos.Line != line || e.Pos.File != testFile:
		t.Errorf("%s: error %q at file %d line %d, want %q at line %d", what, e.Msg, e.Pos.File, e.Pos.Line, msg, line)
	}
}

// lst1Source is a CON block with every kind of constant term and
// operator count, its constants resolved over two passes. pnut-ts writes a
// listing only for a program with a DAT block or a method, hence the DAT.
const lst1Source = `CON
  SAR33 = $8000_0000 SAR 33
  SAR32 = $8000_0000 SAR 32
  ROR33 = $8765_4321 ROR 33
  ROR32 = $8765_4321 ROR 32
  ROL36 = $8765_4321 ROL 36
  SHR40 = $FFFF_0000 >> 40
  SHL33 = 1 << 33
  REV35 = 5 REV 35
  ZX63 = $FFFF_FFFF ZEROX 63
  SX39 = $80 SIGNX 39
  DECOD32 = DECOD 32
  BMASK33 = BMASK 33
  NEG7DIV2 = -7 / 2
  MINDIV = $8000_0000 / -1
  REMNEG = -7 // 2
  SCASN = 3 SCAS -4
  FRAC13 = 1 FRAC 3
  FLT_LT = 1.0 < 2.0
  FLT_CMP = 1.0 <=> 2.0
  FLT_FLT = 1.0 <. 2.0
  FADDINT = 1 +. 2
  ABSF = ABS -1.5
  late = early + 1
  #late, enumA, enumB[2], enumC
  early = 4
  Tern = -0.0 ? 5.0 : 6.0
  Rnd = ROUND(2.5)
  Trn = TRUNC(-2.5)
  Flt = FLOAT(-3)

DAT
  long 0
`

// lst1Symbols are the symbol lines of the listing pnut-ts 1.55.13 writes for
// lst1Source (pnut-ts -l), up to the two the clock setting adds:
//
//	TYPE: CON_INT           VALUE: 00000000          NAME: CLKMODE_
//	TYPE: CON_INT           VALUE: 01312D00          NAME: CLKFREQ_
const lst1Symbols = `TYPE: CON_INT           VALUE: C0000000          NAME: SAR33
TYPE: CON_INT           VALUE: 80000000          NAME: SAR32
TYPE: CON_INT           VALUE: C3B2A190          NAME: ROR33
TYPE: CON_INT           VALUE: 87654321          NAME: ROR32
TYPE: CON_INT           VALUE: 76543218          NAME: ROL36
TYPE: CON_INT           VALUE: 00FFFF00          NAME: SHR40
TYPE: CON_INT           VALUE: 00000002          NAME: SHL33
TYPE: CON_INT           VALUE: 0000000A          NAME: REV35
TYPE: CON_INT           VALUE: FFFFFFFF          NAME: ZX63
TYPE: CON_INT           VALUE: FFFFFF80          NAME: SX39
TYPE: CON_INT           VALUE: 00000001          NAME: DECOD32
TYPE: CON_INT           VALUE: 00000003          NAME: BMASK33
TYPE: CON_INT           VALUE: FFFFFFFD          NAME: NEG7DIV2
TYPE: CON_INT           VALUE: 80000000          NAME: MINDIV
TYPE: CON_INT           VALUE: FFFFFFFF          NAME: REMNEG
TYPE: CON_INT           VALUE: FFFFFFFF          NAME: SCASN
TYPE: CON_INT           VALUE: 55555555          NAME: FRAC13
TYPE: CON_FLOAT         VALUE: 3F800000          NAME: FLT_LT
TYPE: CON_FLOAT         VALUE: BF800000          NAME: FLT_CMP
TYPE: CON_FLOAT         VALUE: FFFFFFFF          NAME: FLT_FLT
TYPE: CON_INT           VALUE: 00000003          NAME: FADDINT
TYPE: CON_FLOAT         VALUE: 3FC00000          NAME: ABSF
TYPE: CON_INT           VALUE: 00000004          NAME: EARLY
TYPE: CON_FLOAT         VALUE: 40A00000          NAME: TERN
TYPE: CON_INT           VALUE: 00000003          NAME: RND
TYPE: CON_INT           VALUE: FFFFFFFE          NAME: TRN
TYPE: CON_FLOAT         VALUE: C0400000          NAME: FLT
TYPE: CON_INT           VALUE: 00000005          NAME: LATE
TYPE: CON_INT           VALUE: 00000005          NAME: ENUMA
TYPE: CON_INT           VALUE: 00000006          NAME: ENUMB
TYPE: CON_INT           VALUE: 00000008          NAME: ENUMC
`

// The symbols the CON passes define, rendered by the listing, are pnut-ts's
// lines: their values, their types, and the order they were defined in.
func TestConListing(t *testing.T) {
	o, err := compileCon(t, lst1Source)
	if err != nil {
		t.Fatal(err)
	}
	got := string(listing.Render(listing.Listing{Symbols: o.listingSymbols(), Version: 41, PasmMode: true}))
	got, _, _ = strings.Cut(got, "\nSpin2_v41\n")
	if got != lst1Symbols {
		t.Errorf("symbol lines:\n%s\nwant:\n%s", got, lst1Symbols)
	}
}

// The interface lists constants in the order the passes resolved them:
// pnut-ts lists A = C, B = 1, C = B as B, C, A.
func TestInterfaceOrder(t *testing.T) {
	o, err := compileCon(t, "CON\n  A = C\n  B = 1\n  C = B\n")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range o.exports {
		names = append(names, e.name)
	}
	if want := []string{"B", "C", "A"}; !slices.Equal(names, want) {
		t.Errorf("interface %v, want %v", names, want)
	}
}

// An unresolved term makes the rest of its expression unresolved, and an
// operation after it is not folded, so it raises no error; one before it
// is. pnut-ts reports the divide by zero of line 3, not of line 2.
func TestUnresolvedSuppressesLaterErrors(t *testing.T) {
	_, err := compileCon(t, "CON\n  A = U + (1 / 0)\n  B = (1 / 0) + U\n  U = 1\n")
	wantError(t, "(1/0) after U, then before it", err, errtext.DivideByZeroDiv, 3)
}

// The CON lines of the pnut-ts probes of duplicate and re-evaluated
// constants: each compiles, or fails at the line pnut-ts 1.55.13 reports.
func TestConRedefinitions(t *testing.T) {
	for _, c := range []struct {
		what, src string
		msg       errtext.Error
		line      int
	}{
		{"equal value, first unresolved", "CON\n  A = B\n  A = 1\n  B = 1\n", "", 0},
		{"different value, first unresolved", "CON\n  A = B\n  A = 2\n  B = 1\n", errtext.SymbolDefined, 2},
		{"defined twice", "CON\n  A = 1\n  A = 1\n", errtext.ConstantDefined, 3},
		{"re-evaluated before its name is known", "CON\n  A = C\n  A = 1\n  C = D\n  D = 1\n", errtext.UndefinedSymbol, 2},
		{"enumeration seen again", "CON\n  #4, A, B[2], C\n  D = E\n  E = C\n", "", 0},
		{"float seen again", "CON\n  A = B\n  A = 1.0\n  B = 1.0\n", "", 0},
		{"float against integer", "CON\n  A = B\n  A = 1.0\n  B = $3F80_0000\n", errtext.SymbolDefined, 2},
	} {
		_, err := compileCon(t, c.src)
		if c.msg == "" {
			if err != nil {
				t.Errorf("%s: %v", c.what, err)
			}
			continue
		}
		wantError(t, c.what, err, c.msg, c.line)
	}
}

// A CON item that starts with a name a later version defines says which
// version to declare. The names version 44 adds are said to need version 45,
// the first that can be declared; every other name names its own version.
func TestConItemOfALaterVersionNamesTheVersion(t *testing.T) {
	for _, c := range []struct {
		src     string
		version int
	}{
		{"CON\n  byteswap 5\n", 45},
		{"CON\n  sizeof 5\n", 45},
		{"CON\n  offsetof 5\n", 53},
	} {
		_, err := compileCon(t, c.src)
		wantError(t, c.src, err, errtext.RequiresVersion(strings.ToUpper(strings.Fields(c.src)[1]), c.version), 2)
	}
}

// PNut compares a constant met again as 32 bits, so TRUE, -1 and
// $FFFF_FFFF are one value.
func TestRedefinitionComparesThirtyTwoBits(t *testing.T) {
	o, err := compileCon(t, "CON\n  A = B\n  A = TRUE\n  B = $FFFF_FFFF\n")
	if err != nil {
		t.Fatal(err)
	}
	if a := constant(t, o, "A"); a != (symbol{Type: spin2.TypeConInt, Value: 0xFFFFFFFF}) {
		t.Errorf("A = %v", a)
	}
}

// enum2Source has enumerations that wrap, step down and start from names
// defined after them, constants a later pass meets again, and CON blocks
// after a DAT block.
const enum2Source = `CON
  #$FFFF_FFFF, A, B, C
  D = B + 1
  #-1[-1], E, F
  #X[Y], G, H
  X = 10
  Y = 3
  #4, A2, B2[2], C2
  D2 = E2
  E2 = C2
  A3 = B3
  A3 = 1.0
  B3 = 1.0
DAT
  long 0
CON B4 = A3
CON
  C4 = B4
`

// enum2Symbols are the symbol lines of the listing pnut-ts 1.55.13 writes
// for enum2Source, up to the two the clock setting adds.
const enum2Symbols = `TYPE: CON_INT           VALUE: FFFFFFFF          NAME: A
TYPE: CON_INT           VALUE: 00000000          NAME: B
TYPE: CON_INT           VALUE: 00000001          NAME: C
TYPE: CON_INT           VALUE: 00000001          NAME: D
TYPE: CON_INT           VALUE: FFFFFFFF          NAME: E
TYPE: CON_INT           VALUE: FFFFFFFE          NAME: F
TYPE: CON_INT           VALUE: 0000000A          NAME: X
TYPE: CON_INT           VALUE: 00000003          NAME: Y
TYPE: CON_INT           VALUE: 00000004          NAME: A2
TYPE: CON_INT           VALUE: 00000005          NAME: B2
TYPE: CON_INT           VALUE: 00000007          NAME: C2
TYPE: CON_INT           VALUE: 00000007          NAME: E2
TYPE: CON_FLOAT         VALUE: 3F800000          NAME: A3
TYPE: CON_FLOAT         VALUE: 3F800000          NAME: B3
TYPE: CON_FLOAT         VALUE: 3F800000          NAME: B4
TYPE: CON_FLOAT         VALUE: 3F800000          NAME: C4
TYPE: CON_INT           VALUE: 0000000A          NAME: G
TYPE: CON_INT           VALUE: 0000000D          NAME: H
TYPE: CON_INT           VALUE: 00000007          NAME: D2
`

func TestConEnumerationsAndBlocks(t *testing.T) {
	o, err := compileCon(t, enum2Source)
	if err != nil {
		t.Fatal(err)
	}
	got := string(listing.Render(listing.Listing{Symbols: o.listingSymbols(), Version: 41, PasmMode: true}))
	got, _, _ = strings.Cut(got, "\nSpin2_v41\n")
	if got != enum2Symbols {
		t.Errorf("symbol lines:\n%s\nwant:\n%s", got, enum2Symbols)
	}
}

// A block keyword after the first must start its line.
func TestBlockNotInFirstColumn(t *testing.T) {
	_, err := compileCon(t, "CON\n  A = 1\n  CON\n  B = 2\n")
	wantError(t, "indented CON", err, errtext.BlockNotInFirstColumn, 3)
}

// STRUCT definitions are stepped over until the last pass, which defines
// them, numbered from 0, with the size and the member offsets they make.
func TestConStruct(t *testing.T) {
	o, err := compileConV(t, 50, "CON\n  STRUCT S(LONG A, BYTE B[3], W), B = 1\n  STRUCT T = S\n  STRUCT U(S P, LONG Z)\n")
	if err != nil {
		t.Fatal(err)
	}
	for name, id := range map[string]uint32{"S": 0, "T": 1, "U": 2} {
		if got := constant(t, o, name); got.Type != spin2.TypeConStruct || got.Value != id {
			t.Errorf("%s = %v %d, want a structure numbered %d", name, got.Type, got.Value, id)
		}
	}
	if s := o.structRecords[0]; s.size != 4+3+4 || s.members[1].offset != 4 || s.members[2].offset != 7 || s.members[2].name != "W" {
		t.Errorf("S = %+v", *s)
	}
	if o.structRecords[1] != o.structRecords[0] {
		t.Error("T = S is a copy of S's definition")
	}
	// The one member of a structure may have no name; any other must.
	if o, err = compileConV(t, 54, "CON\n  STRUCT V(LONG)\n"); err != nil || o.structRecords[0].members[0].name != "" {
		t.Errorf("nameless member: %v", err)
	}
	for _, c := range []struct {
		src  string
		want errtext.Error
	}{
		{"CON\n  STRUCT S(LONG A, LONG)\n", errtext.ExpectedMemberName},
		{"CON\n  STRUCT S(LONG A B)\n", errtext.ExpectedCommaOrRightParen},
		{"CON\n  STRUCT S = 5\n", errtext.ExpectedExistingStruct},
		{"CON\n  STRUCT S(LONG A[0])\n", errtext.InstanceCountLow},
		{"CON\n  STRUCT S(LONG A.b[32])\n", errtext.BitNumber},
		{"CON\n  STRUCT S(LONG A.b[2..3])\n", errtext.BitNumberOrder},
		{"CON\n  STRUCT S(BYTE A[$20000])\n", errtext.InstanceCountHigh},
	} {
		_, err := compileConV(t, 54, c.src)
		wantError(t, c.src, err, c.want, 2)
	}
}

// OFFSETOF finds a member's offset through nested structures and indexes,
// and SIZEOF the size, in a block after CON.
func TestStructOffsetsAndSizes(t *testing.T) {
	src := "CON\n  STRUCT P(LONG X, LONG Y)\n  STRUCT Q(BYTE T, P PT[4], WORD W)\nDAT\n" +
		"  long OFFSETOF(P.Y), OFFSETOF(Q.PT[2].Y), OFFSETOF(Q.W), SIZEOF(Q), OFFSETOF(Q[3])\n"
	got, err := assemble(t, src)
	want := []uint32{4, 1 + 16 + 4, 1 + 32, 1 + 32 + 2, 3 * 35}
	if l := longs(got); err != nil || !slices.Equal(l, want) {
		t.Errorf("= %v, %v; want %v", l, err, want)
	}
}
