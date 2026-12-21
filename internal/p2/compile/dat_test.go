package compile

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// assembleWith compiles a PASM-only source, as a build with the options
// does, and returns its object file, which is the bytes of its DAT blocks.
func assembleWith(t *testing.T, src string, opts Options) ([]byte, error) {
	t.Helper()
	s := NewSession()
	s.Configure(opts)
	res, err := s.Compile(lexV(t, spin2.MaxVersion, src))
	if err != nil {
		return nil, err
	}
	return res.Object(), nil
}

func assemble(t *testing.T, src string) ([]byte, error) {
	t.Helper()
	return assembleWith(t, src, Options{})
}

// longs returns the longs of an object, least significant byte first.
func longs(b []byte) []uint32 {
	var out []uint32
	for i := 0; i+4 <= len(b); i += 4 {
		out = append(out, uint32(b[i])|uint32(b[i+1])<<8|uint32(b[i+2])<<16|uint32(b[i+3])<<24)
	}
	return out
}

// Data lines enter their values least significant byte first, each of the
// size the line gives or its own size overrides, repeated by a count, and a
// label is where the line starts.
func TestDataLines(t *testing.T) {
	for _, c := range []struct {
		src  string
		want []byte
	}{
		{"DAT\n  byte 1, 2, 3\n", []byte{1, 2, 3}},
		{"DAT\n  word $1234, $FFFF\n", []byte{0x34, 0x12, 0xFF, 0xFF}},
		{"DAT\n  long $12345678\n", []byte{0x78, 0x56, 0x34, 0x12}},
		{"DAT\n  byte 7[3]\n", []byte{7, 7, 7}},
		{"DAT\n  long 1, word 2, byte 3\n", []byte{1, 0, 0, 0, 2, 0, 3}},
		{"DAT\n  byte 0[0], 5\n", []byte{5}},
		{"DAT\n  long 1.5\n", []byte{0, 0, 0xC0, 0x3F}},
		{"DAT\n  byte \"AB\", 0\n", []byte{'A', 'B', 0}},
		{"DAT\n  bytefit -128, 255\n", []byte{0x80, 0xFF}},
		{"DAT\n  wordfit -$8000, $FFFF\n", []byte{0x00, 0x80, 0xFF, 0xFF}},
		{"DAT\n  byte 1\n  alignl\n  byte 2\n  alignw\n  byte 3\n", []byte{1, 0, 0, 0, 2, 0, 3}},
		{"DAT\n  alignw\n  alignl\n  byte 1\n", []byte{1}},
	} {
		got, err := assemble(t, c.src)
		if err != nil || !bytes.Equal(got, c.want) {
			t.Errorf("%q = % x, %v; want % x", c.src, got, err, c.want)
		}
	}
}

// FVAR and FVARS enter the shortest of 1 to 4 bytes of 7 bits each, the top
// bit set on each but the last, the fourth taking a whole byte.
func TestVariableLengthNumbers(t *testing.T) {
	for _, c := range []struct {
		src  string
		want []byte
	}{
		{"DAT\n  byte fvar 0\n", []byte{0}},
		{"DAT\n  byte fvar $7F\n", []byte{0x7F}},
		{"DAT\n  byte fvar $80\n", []byte{0x80, 0x01}},
		{"DAT\n  byte fvar $3FFF\n", []byte{0xFF, 0x7F}},
		{"DAT\n  byte fvar $4000\n", []byte{0x80, 0x80, 0x01}},
		{"DAT\n  byte fvar $1FFFFFFF\n", []byte{0xFF, 0xFF, 0xFF, 0xFF}},
		{"DAT\n  byte fvars -1\n", []byte{0x7F}},
		{"DAT\n  byte fvars 63\n", []byte{0x3F}},
		{"DAT\n  byte fvars 64\n", []byte{0xC0, 0x00}},
		{"DAT\n  byte fvars -65\n", []byte{0xBF, 0x7F}},
	} {
		got, err := assemble(t, c.src)
		if err != nil || !bytes.Equal(got, c.want) {
			t.Errorf("%q = % x, %v; want % x", c.src, got, err, c.want)
		}
	}
}

// Byte and word data are integers, so a float in one is an error, whether the
// size is the line's or an override inside long data; long data may be a float,
// which is its bits (measured on pnut-ts 1.55.13: `byte 1.5` and
// `word 2.0` give "Floating-point not allowed in integer expression", as does
// `long byte 2.0`, while `long 1.5` compiles to 00 00 C0 3F).
func TestFloatInByteAndWordIsAnError(t *testing.T) {
	got, err := assemble(t, "DAT\n  long 1.5\n")
	if err != nil || !bytes.Equal(got, []byte{0, 0, 0xC0, 0x3F}) {
		t.Errorf("long 1.5 = % x, %v; want 00 00 c0 3f", got, err)
	}
	for _, c := range []struct {
		what, src string
		line      int
	}{
		{"byte data", "DAT\n  b byte 1.5\n  l long 1.5\n", 2},
		{"word data", "DAT\n  l long 1.5, word 7\n  w word 2.0\n", 3},
		{"a byte override in long data", "DAT\n  l long byte 2.0\n", 2},
		{"a word override in long data", "DAT\n  l long 1, word 2.0\n", 2},
		{"a float constant in byte data", "CON\n  F = 1.5\nDAT\n  byte F\n", 4},
		{"a float operation in word data", "DAT\n  word 1 + 2.0\n", 2},
	} {
		_, err := assemble(t, c.src)
		wantError(t, c.what, err, errtext.FloatInInt, c.line)
	}
}

// A DAT structure symbol is entered in the first pass, as every DAT symbol
// is, so a second declaration of the name is an error at once, whether it is
// another structure or data (measured on pnut-ts 1.55.13: `{Spin2_v52}`,
// CON STRUCT pt(long a), DAT orgh, `p pt`, then `p pt` or `p long 0` gives
// "error:Symbol is already defined").
func TestDatStructSymbolIsDefinedInTheFirstPass(t *testing.T) {
	for _, c := range []struct {
		what, line string
	}{
		{"a second line starting with the symbol", "p pt\n"},
		{"a label of the same name", "p long 0\n"},
	} {
		src := "{Spin2_v52}\nCON\n  STRUCT pt(long a)\nDAT\n  orgh\np pt\n  long 1\n" + c.line
		_, err := NewSession().Compile(lexV(t, 52, src))
		wantError(t, c.what, err, errtext.DatSymbolDefined, 8)
	}
}

// The STRUCT keyword starting a DAT line is not a DAT symbol, so the line is
// not one (measured on pnut-ts 1.55.13).
func TestStructKeywordStartsNoDatLine(t *testing.T) {
	src := "{Spin2_v52}\nPUB main()\nDAT\n  orgh\n  struct q(long a)\n"
	_, err := NewSession().Compile(lexV(t, 52, src))
	wantError(t, "STRUCT starting a DAT line", err, errtext.ExpectedDatLineStart, 5)
}

// A DAT structure symbol is listed where it is declared among the other
// symbols, since the first pass enters it.
func TestDatStructSymbolIsInSourceOrder(t *testing.T) {
	src := "{Spin2_v52}\nCON\n  STRUCT pt(long a)\nDAT\n  orgh\nfirst long 1\np pt\nlast long 2\n"
	s := NewSession()
	res, err := s.Compile(lexV(t, 52, src))
	if err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, sym := range res.Listing.Symbols {
		if name := strings.ToLower(sym.Name); name == "first" || name == "p" || name == "last" {
			order = append(order, name)
		}
	}
	if got := strings.Join(order, " "); got != "first p last" {
		t.Errorf("symbols of the program in the listing are %q, want first p last", got)
	}
}

// Labels are the places of the image: the cog address in longs for cog code
// and the hub address for hub code, used before or after their line, and a
// label alone on a line takes the size of the line before.
func TestLabels(t *testing.T) {
	src := `DAT
  org
start
  jmp #target
  long target, @target
target
  long 5
`
	got, err := assemble(t, src)
	if err != nil {
		t.Fatal(err)
	}
	l := longs(got)
	if len(l) != 4 {
		t.Fatalf("%d longs: % x", len(l), got)
	}
	// JMP #target at long 0, to long 3: 2 longs past the next instruction,
	// the distance in bytes.
	if l[0] != 0xFD900008 {
		t.Errorf("JMP #target = %#x, want %#x", l[0], uint32(0xFD900008))
	}
	if l[1] != 3 || l[2] != 0xC || l[3] != 5 {
		t.Errorf("target = %#x (cog long), @target = %#x (image offset); want 3 and $C", l[1], l[2])
	}
}

// A local label, written .name or :name, belongs to the scope that the last
// label without a dot opened, so two scopes may reuse the name.
func TestLocalLabels(t *testing.T) {
	src := `DAT
  org
first
.loop
  djnz $1F0, #.loop
second
.loop
  djnz $1F0, #.loop
`
	got, err := assemble(t, src)
	if err != nil {
		t.Fatal(err)
	}
	l := longs(got)
	// DJNZ D,#S with S the relative address: back to itself is -1 long.
	if len(l) != 2 || l[0]&0x1FF != 0x1FF || l[1]&0x1FF != 0x1FF {
		t.Errorf("longs %#x, want two DJNZs that loop to themselves", l)
	}
	_, err = assemble(t, "DAT\n  org\nx\n.a\n  nop\n.a\n  nop\n")
	wantError(t, "a local label defined twice in its scope", err, errtext.DatSymbolDefined, 6)
	_, err = assemble(t, "DAT\n  .\n")
	wantError(t, "a dot with no name", err, errtext.ExpectedLocalSymbol, 2)
}

// A local label may be spelt like a built-in name.
func TestLocalLabelNamedLikeABuiltin(t *testing.T) {
	got, err := assemble(t, "DAT\n  org\nx\n.byte\n  jmp #.byte\n")
	if err != nil || len(got) != 4 {
		t.Fatalf("% x, %v", got, err)
	}
}

// A local label's name is the text of whatever token follows the dot, a
// number among them. Measured on pnut-ts 1.55.13 with "pnut-ts -q -O":
//
//	DAT / orgh / .5  long 1 / jmp #.5            -> 01 00 00 00 00 00 80 fd
//	DAT / orgh / lab / .5  long 1 / long .5      -> 01 00 00 00 00 00 00 00
//
// The jump goes back over the long it follows, and lab opens a new scope
// whose .5 is the long at hub address 0. A dot before a number is still no
// term of an expression: "X = .5" in CON gives `Expected a constant, unary
// operator, or "("` and "x := .5" in a method `Expected an expression
// term (m172)`, each at line 2.
func TestNumericLocalLabel(t *testing.T) {
	for _, c := range []struct {
		src  string
		want []byte
	}{
		{"DAT\n  orgh\n.5  long 1\n  jmp #.5\n", []byte{0x01, 0, 0, 0, 0, 0, 0x80, 0xfd}},
		{"DAT\n  orgh\nlab\n.5  long 1\n  long .5\n", []byte{0x01, 0, 0, 0, 0, 0, 0, 0}},
	} {
		got, err := assemble(t, c.src)
		if err != nil || !bytes.Equal(got, c.want) {
			t.Errorf("%q: % x, %v; want % x", c.src, got, err, c.want)
		}
	}
	_, err := assemble(t, "CON\n  X = .5\n")
	wantError(t, "a dot before a number in CON", err, errtext.ExpectedTerm, 2)
	_, err = assemble(t, "PUB main() | x\n  x := .5\n")
	wantError(t, "a dot before a number in a method", err, errtext.ExpectedTerm172, 2)
}

// $ is the cog address in longs in cog code and the hub address in hub
// code, and $$ is the number of the DITTO repetition.
func TestDollarAndDitto(t *testing.T) {
	got, err := assemble(t, "DAT\n  org $10\n  long $, $+1\n  orgh $20\n  long $\n")
	if err != nil {
		t.Fatal(err)
	}
	// Cog code at $10 reads $ as $10, then $11 once the first long is in; ORGH
	// fills to $20 and $ is then the hub address.
	if l := longs(got); len(l) != 9 || l[0] != 0x10 || l[1] != 0x12 || l[8] != 0x20 {
		t.Errorf("longs %#x", l)
	}
	got, err = assemble(t, "DAT\n  ditto 3\n  byte $$, $$ * 2\n  ditto end\n  byte 9\n")
	if err != nil || !bytes.Equal(got, []byte{0, 0, 1, 2, 2, 4, 9}) {
		t.Errorf("DITTO 3: % x, %v", got, err)
	}
	// DITTO 0 assembles the block once for its symbols and enters nothing.
	got, err = assemble(t, "DAT\n  ditto 0\n  byte 1, 2\n  ditto end\n  byte 9\n")
	if err != nil || !bytes.Equal(got, []byte{9}) {
		t.Errorf("DITTO 0: % x, %v", got, err)
	}
	_, err = assemble(t, "DAT\n  ditto 2\n  byte 1\n")
	wantError(t, "a DITTO with no END at the end of the file", err, errtext.ExpectedDittoEndFile, 4)
	_, err = assemble(t, "DAT\n  byte $$\n")
	wantError(t, "$$ outside a DITTO", err, errtext.DittoIndexOnlyInDitto, 2)
}

// instructions are lines of PASM2 and the long each assembles to, derived
// by hand from the encodings of the P2 knowledge base entry named.
var instructions = []struct {
	src  string
	want uint32
	p2kb string
}{
	{"add 1, 2", 0xF1000202, "p2kbPasm2Add: EEEE 0001000 CZI D S"},
	{"add 1, #2 wc", 0xF1140202, "p2kbPasm2Add: C is bit 20"},
	{"if_z add 1, #2 wcz", 0xA11C0202, "p2kbPasm2Add: WCZ is both effect bits"},
	{"_ret_ add 1, 2", 0x01000202, "p2kbPasm2Add: the _RET_ condition is 0"},
	{"add 1, ##$12345678", 0xF1040278, "p2kbPasm2Augs: the instruction follows its AUGS"},
	{"jmp #\\$400", 0xFD800400, "p2kbPasm2Jmp: EEEE 1101100 RAA ..., R clear"},
	{"jmp 5", 0xFD600A2C, "p2kbPasm2Jmp: EEEE 1101011 CZ0 D 000101100"},
	{"setnib 1, 2, #3", 0xF8180202, "p2kbPasm2Setnib: EEEE 100000N NNI D S"},
	{"testb 1, #2 wc", 0xF4140202, "p2kbPasm2Testb: EEEE 0100000 CZI D S"},
	{"testb 1, #2 andc", 0xF4540202, "p2kbPasm2Testb: 0100010 is ANDC"},
	{"testb 1, #2 xorz", 0xF4CC0202, "p2kbPasm2Testb: 0100110 is XORC and XORZ"},
	{"rep #5, #6", 0xFCDC0A06, "p2kbPasm2Rep: EEEE 1100110 1LI D S"},
	{"rdlong 1, ptra++", 0xFB040361, "p2kbPasm2Rdlong: %1SUPNNNNN"},
	{"rdlong 1, --ptrb", 0xFB0403DF, "p2kbPasm2Rdlong: %1SUPNNNNN"},
	{"rdlong 1, ptra[3]", 0xFB040303, "p2kbPasm2Rdlong: 5-bit scaled index"},
	{"rdlong 1, ptra[##$1234]", 0xFB040234, "p2kbPasm2Rdlong: ##index20 invokes AUGS"},
	{"rdlong 1, #$12", 0xFB040212, "p2kbPasm2Rdlong: an 8-bit immediate address"},
	{"calld pa, #\\$12345", 0xFE012345, "p2kbPasm2Calld: syntax 1, R clear"},
	{"loc ptrb, #\\$1234", 0xFEE01234, "p2kbPasm2Loc: EEEE 11101WW RAA ..."},
	{"augs #$1234", 0xFF000009, "p2kbPasm2Augs: EEEE 11110nn nnn ..."},
	{"nop", 0, "the NOP instruction is the long of zero"},
	{"ret", 0xFD64002D, "p2kbPasm2InstructionEncodingKey: RET is JMP-like"},
}

func TestInstructionEncodings(t *testing.T) {
	for _, c := range instructions {
		got, err := assemble(t, "DAT\n  org\n  "+c.src+"\n")
		if err != nil {
			t.Errorf("%s: %v", c.src, err)
			continue
		}
		l := longs(got)
		if len(l) == 0 || l[len(l)-1] != c.want {
			t.Errorf("%s = %#x (%s); want %#x", c.src, l, c.p2kb, c.want)
		}
	}
}

// The ORG limits: the cog code runs below $1F8 longs unless the ORG gives a
// limit, and the longs of a block reserved with RES count against it too.
func TestOrgBoundaries(t *testing.T) {
	for _, c := range []struct {
		what string
		src  string
		want errtext.Error // empty when it compiles
		line int
	}{
		{"data to the limit", "DAT\n  org $100, $101\n  long 0\n", "", 0},
		{"data past the limit", "DAT\n  org $100, $101\n  long 0, 0\n", errtext.CogLimitData, 3},
		{"limit at the start", "DAT\n  org $100, $100\n  long 0\n", errtext.CogLimitData, 3},
		{"no data at the limit", "DAT\n  org $100, $100\n", "", 0},
		{"start past the limit", "DAT\n  org $101, $100\n", errtext.CogLimitOrgLimit, 2},
		{"limit past $400", "DAT\n  org $100, $401\n", errtext.CogCeilingOrgEnd, 2},
		{"start past $400", "DAT\n  org $401\n", errtext.CogCeilingOrg, 2},
		{"the last cog long", "DAT\n  org $1FF\n  long 0\n", "", 0},
		{"past the last cog long", "DAT\n  org $1FF\n  long 0, 0\n", errtext.CogLimitData, 3},
		{"RES to the limit", "DAT\n  org $1F0\nx res $10\n", "", 0},
		{"RES past the limit", "DAT\n  org $1F0\nx res $11\n", errtext.CogLimitRes, 3},
		{"RES count past $400", "DAT\n  org\nx res $401\n", errtext.CogLimitResCount, 3},
		{"RES in hub mode", "DAT\n  res 1\n", errtext.ResInHub, 2},
		{"ORGF to the limit", "DAT\n  org\n  orgf $1F8\n", "", 0},
		{"ORGF past the limit", "DAT\n  org\n  orgf $1F9\n", errtext.CogLimitOrgf, 3},
		{"ORGF behind", "DAT\n  org\n  long 0, 0\n  orgf 1\n", errtext.OrgfBehind, 4},
		{"FIT at the end", "DAT\n  org\n  long 0\n  fit 1\n", "", 0},
		{"FIT behind", "DAT\n  org\n  long 0, 0\n  fit 1\n", errtext.CogFit, 4},
	} {
		_, err := assemble(t, c.src)
		if c.want == "" {
			if err != nil {
				t.Errorf("%s: %v", c.what, err)
			}
			continue
		}
		wantError(t, c.what, err, c.want, c.line)
	}
}

// inlineAssemble assembles the inline block src, which ends with an END, in
// cog code from cogOrg below limit, both in longs.
func inlineAssemble(t *testing.T, cogOrg, limit uint32, src string) ([]byte, error) {
	t.Helper()
	o, err := newObject(NewSession(), lexV(t, spin2.MinVersion, src))
	if err != nil {
		t.Fatal(err)
	}
	for pass := range 2 {
		d := newInlinePass(&o.s.loc, pass, datStart{imageOffset: o.image.offset()}, cogOrg<<2, limit<<2)
		o.dat = d
		o.s.loc.hubMode = false
		o.image.setOffset(0)
		o.cur.reset(0)
		if err := o.datBlocks(d); err != nil {
			return nil, o.cur.at(err)
		}
	}
	return o.image.bytes(), nil
}

// An inline block runs in cog RAM below $120 longs, and its END adds a RET,
// so a block that starts at $11F has room for the RET alone (measured on
// pnut-ts 1.55.13: `org $11F` with only END compiles, `org $11F` and one
// instruction fails with "Cog address exceeds limit (m113)" at the END, as
// does `org $120`; `org $121` fails the method compiler's own check with
// "Inline cog address exceeds $11F limit (m380)").
func TestInlineBlockBoundariesS2(t *testing.T) {
	const limit = 0x120
	if got, err := inlineAssemble(t, 0x11F, limit, "  end\n"); err != nil || len(got) != 4 {
		t.Errorf("org $11F, END: % x, %v", got, err)
	}
	_, err := inlineAssemble(t, 0x11F, limit, "  mov 1, #1\n  end\n")
	wantError(t, "org $11F, one instruction", err, errtext.CogLimitData, 2)
	_, err = inlineAssemble(t, 0x120, limit, "  end\n")
	wantError(t, "org $120", err, errtext.CogLimitData, 1)
	got, err := inlineAssemble(t, 0x100, limit, "  mov 1, #1\n  end\n")
	if err != nil || len(longs(got)) != 2 || longs(got)[1] != 0xFD64002D {
		t.Errorf("a block with room: %#x, %v", longs(got), err)
	}
	// The limit is the block's own: two longs of room take two instructions.
	if _, err := inlineAssemble(t, 0x100, 0x102, "  mov 1, #1\n  end\n"); err != nil {
		t.Errorf("room for two longs: %v", err)
	}
	_, err = inlineAssemble(t, 0x100, 0x102, "  mov 1, #1\n  mov 1, #2\n  end\n")
	wantError(t, "three longs in room for two", err, errtext.CogLimitData, 3)
	_, err = inlineAssemble(t, 0x100, limit, "  org $100\n  end\n")
	wantError(t, "ORG inside inline", err, errtext.OrgInInline, 1)
	_, err = inlineAssemble(t, 0x100, limit, "  orgh\n  end\n")
	wantError(t, "ORGH inside inline", err, errtext.OrghInInline, 1)
	_, err = inlineAssemble(t, 0x100, limit, "  alignl\n  end\n")
	wantError(t, "ALIGNL inside inline", err, errtext.AlignInInline, 1)
	_, err = inlineAssemble(t, 0x100, limit, "  byte 1\n")
	wantError(t, "no END", err, errtext.ExpectedEndInline, 2)
	_, err = inlineAssemble(t, 0x100, limit, "  5\n  end\n")
	wantError(t, "a line that is none of the forms", err, errtext.ExpectedInlineLine, 1)
}

// ORGH in a PASM-only object fills with zeros up to its address, and its
// limit is the hub ceiling.
func TestOrghBoundaries(t *testing.T) {
	got, err := assemble(t, "DAT\n  byte 1\n  orgh $10\n  byte 2\n")
	if err != nil || len(got) != 0x11 || got[0] != 1 || got[0x10] != 2 {
		t.Errorf("fill: %d bytes, %v", len(got), err)
	}
	for _, c := range []struct {
		what string
		src  string
		want errtext.Error
		line int
	}{
		{"back", "DAT\n  byte 1,2,3\n  orgh 1\n", errtext.HubDecrease, 3},
		{"limit before the address", "DAT\n  orgh $20, $10\n", errtext.HubLimitOrgh, 2},
		{"limit over the ceiling", "DAT\n  orgh $20, $100001\n", errtext.HubCeilingOrghEnd, 2},
		{"address over the ceiling", "DAT\n  orgh $100001\n", errtext.HubCeilingOrgh, 2},
		{"data over the limit", "DAT\n  orgh $10, $12\n  long 0\n", errtext.HubLimitData, 3},
		{"FIT behind", "DAT\n  long 0, 0\n  fit 4\n", errtext.HubFit, 3},
		{"a label on ORGH", "DAT\nx orgh\n", errtext.DirectiveNoSymbol, 2},
		{"ORG in a DITTO block", "DAT\n  ditto 1\n  org\n  ditto end\n", errtext.OrgInDitto, 3},
		{"ORGF in hub mode", "DAT\n  orgf 4\n", errtext.OrgfInHub, 2},
		{"BYTEFIT", "DAT\n  bytefit 256\n", errtext.ByteFit, 2},
		{"WORDFIT", "DAT\n  wordfit -$8001\n", errtext.WordFit, 2},
		{"FVAR too big", "DAT\n  byte fvar $20000000\n", errtext.FvarTooBig, 2},
		{"FVARS too big", "DAT\n  byte fvars $10000000\n", errtext.FvarTooBigSigned, 2},
		{"a negative DITTO count", "DAT\n  ditto -1\n", errtext.DittoCount, 2},
		{"a cog symbol off a long", "DAT\n  org\n  byte 1\nx byte 2\n", errtext.CogSymbolAligned, 4},
	} {
		_, err := assemble(t, c.src)
		wantError(t, c.what, err, c.want, c.line)
	}
}

// fileOf is the data file finder of a test, giving the files named bytes.
func fileOf(files map[string][]byte) func(string) (DataFile, error) {
	return func(name string) (DataFile, error) {
		data, ok := files[name]
		if !ok {
			return DataFile{}, source.ErrNotFound
		}
		return DataFile{Path: "/data/" + name, Data: data, Readable: true}, nil
	}
}

// FILE places the bytes of a data file in the image, and counts them against
// the hub or cog limit as data.
func TestFile(t *testing.T) {
	opts := Options{DataFile: fileOf(map[string][]byte{"a.bin": {1, 2, 3}, "empty.bin": {}})}
	got, err := assembleWith(t, "DAT\nx file \"a.bin\"\n  byte 9\n", opts)
	if err != nil || !bytes.Equal(got, []byte{1, 2, 3, 9}) {
		t.Errorf("FILE: % x, %v", got, err)
	}
	got, err = assembleWith(t, "DAT\n  file \"empty.bin\"\n  byte 9\n", opts)
	if err != nil || !bytes.Equal(got, []byte{9}) {
		t.Errorf("an empty file: % x, %v", got, err)
	}
	_, err = assembleWith(t, "DAT\n  byte 1\n  file \"missing.bin\"\n", opts)
	wantError(t, "a file that is not there is found before the first pass", err,
		errtext.DatFileNotFound("missing.bin", true), 3)
	_, err = assembleWith(t, "DAT\n  file a\n", opts)
	wantError(t, "a name that is not quoted", err, errtext.InvalidFilename, 2)
	_, err = assembleWith(t, "DAT\n  file \"a?b\"\n", opts)
	wantError(t, "a character no file name has", err, errtext.InvalidFilenameCharacter, 2)
	opts.Defined = []string{"FNAME"}
	_, err = assembleWith(t, "DAT\n  file FNAME\n", opts)
	wantError(t, "a preprocessor symbol", err, errtext.InvalidFilenameDefined("FNAME"), 2)
}

// A FILE at the hub limit: the hub address after the data may be the limit,
// not past it, and in cog code the cog limit applies.
func TestFileLimits(t *testing.T) {
	data := bytes.Repeat([]byte{0xAA}, 8)
	opts := Options{DataFile: fileOf(map[string][]byte{"d": data})}
	// The image would not fit the hub RAM, which the program's composition
	// refuses, so only the DAT blocks are assembled.
	assembleDat := func(src string) error {
		s := NewSession()
		s.Configure(opts)
		o, err := newObject(s, lexV(t, spin2.MaxVersion, src))
		if err != nil {
			t.Fatal(err)
		}
		o.determinePasmMode()
		if err := o.compileCon(); err != nil {
			t.Fatal(err)
		}
		if err := o.preloadFiles(); err != nil {
			t.Fatal(err)
		}
		return o.compileDat()
	}
	if err := assembleDat("DAT\n  orgh $FFFF8\n  file \"d\"\n"); err != nil {
		t.Errorf("up to the hub limit: %v", err)
	}
	wantError(t, "past the hub limit", assembleDat("DAT\n  orgh $FFFF9\n  file \"d\"\n"), errtext.HubLimitFile, 3)
	if err := assembleDat("DAT\n  org $1FE\n  file \"d\"\n"); err != nil {
		t.Errorf("up to the cog limit: %v", err)
	}
	err := assembleDat("DAT\n  org $1FF\n  file \"d\"\n")
	wantError(t, "past the cog limit", err, errtext.CogLimitFile, 3)
}

// A relative CALLD to a label in hub code, 512 longs on, is out of the reach
// of the 9-bit form and is encoded in the 20-bit one. Known issue K1: PNut
// v55 writes the distance in longs, $1FF, where the chip reads bytes (see
// isa.TestCalldFarHubEncodesLongsK1). The test pins the long PNut v55
// writes, so a change of that encoding in PNut, when it is rolled in,
// changes this test deliberately.
func TestCalldFarInHubCodeK1(t *testing.T) {
	src := "DAT\n  orgh $400\n  calld pa, #far\n  byte 0[$7FC]\nfar\n  nop\n"
	got, err := assemble(t, src)
	if err != nil {
		t.Fatal(err)
	}
	if l := longs(got[0x400:]); l[0] != 0xFE1001FF {
		t.Errorf("far CALLD = %#x, want %#x", l[0], uint32(0xFE1001FF))
	}
}

// The errors of the instruction operands, each at the line it is found at.
func TestOperandErrors(t *testing.T) {
	for _, c := range []struct {
		src  string
		want errtext.Error
	}{
		{"  add $200, 1", errtext.RegisterTooBig},
		{"  add 1, #$200", errtext.ConstantTooBig},
		{"  add 1 2", errtext.ExpectedComma},
		{"  setnib 1, 2, #8", errtext.SelectorTo7Set},
		{"  getnib 1, 2, #8", errtext.SelectorTo7Get},
		{"  setbyte 1, 2, #4", errtext.SelectorTo3Set},
		{"  getbyte 1, 2, #4", errtext.SelectorTo3Get},
		{"  setword 1, 2, #2", errtext.SelectorTo1Set},
		{"  getword 1, 2, #2", errtext.SelectorTo1Get},
		{"  setnib 1, 2, 3", errtext.ExpectedPound},
		{"  rdlong 1, #$100", errtext.ConstantTooBigPtr},
		{"  rdlong 1, ptra[32]", errtext.PtrIndexRange6},
		{"  rdlong 1, ptra++[17]", errtext.PtrIndexRange16},
		{"  testb 1, 2", errtext.ExpectedLogicEffect},
		{"  getbrk 1", errtext.ExpectedWcWzWcz},
		{"  nop wc", errtext.EffectNotAllowed},
		{"  add 1, 2 wcz ", ""},
		{"  jmp 5 wc", ""},
		{"  jmp 5 foo", errtext.ExpectedEffectOrEnd},
		{"  if_z", errtext.ExpectedAsmInstruction},
		{"  if_z 5", errtext.ExpectedAsmInstruction},
		{"  if_z nop", errtext.NopCondition},
		{"  calld 5, #$100000", errtext.AddressTooBigBr},
		{"  loc pa, #\\$100000", errtext.AddressTooBigLoc},
		{"  calld 5, #\\$400", errtext.CalldRegisterAbsolute},
		{"  loc 5, #\\$400", errtext.LocRegister},
		{"  djnz 1, #$400", errtext.RelativeCrossing},
		{"  add 1, 2 wc, 3", errtext.ExpectedEndOfLine},
	} {
		_, err := assemble(t, "DAT\n  org\n"+c.src+"\n")
		if c.want == "" {
			// An instruction that takes the effect is no error. nop WC is the
			// one refused, above.
			if err != nil {
				t.Errorf("%q: %v", c.src, err)
			}
			continue
		}
		wantError(t, strings.TrimSpace(c.src), err, c.want, 3)
	}
}

// The 61 ORG-and-instruction errors come with the corpus, each raised by a
// source that the harness compares. These are the checks of errors with no
// corpus source of their own.
func TestErrorTexts(t *testing.T) {
	for _, c := range []struct {
		src  string
		want errtext.Error
		line int
	}{
		{"DAT\n  org\n  long 0\nx\nx long 1\n", errtext.DatSymbolDefined, 5},
		{"CON\n  X = 1\nDAT\nX byte 1\n", errtext.ExpectedDatLineStart, 4},
		{"DAT\n  foo bar\n", errtext.ExpectedDatLineStart, 2},
		{"DAT\n  long sizeof(5)\n", errtext.ExpectedStructure, 2},
		{"VAR\n  ^5\n", errtext.ExpectedVarPointerType, 2},
		{"VAR\n  long 5\n", errtext.ExpectedVarName, 2},
		{"VAR\n  long x[2], x\n", errtext.ExpectedVarStart, 2},
	} {
		_, err := assemble(t, c.src)
		wantError(t, strings.ReplaceAll(c.src, "\n", "|"), err, c.want, c.line)
	}
}

// The limit of 9999 local-label scopes.
func TestLabelScopeLimit(t *testing.T) {
	var b strings.Builder
	b.WriteString("DAT\n")
	for i := range 10000 {
		b.WriteString("l" + strconv.Itoa(i) + " byte 0\n")
	}
	_, err := assemble(t, b.String())
	wantError(t, "10000 scopes", err, errtext.TooManyDatSymbols, 10001)
	b.Reset()
	b.WriteString("DAT\n")
	for i := range 9999 {
		b.WriteString("l" + strconv.Itoa(i) + " byte 0\n")
	}
	if _, err := assemble(t, b.String()); err != nil {
		t.Errorf("9999 scopes: %v", err)
	}
}

// The VAR blocks lay out variables from 4, and end at a long.
func TestVarBlocks(t *testing.T) {
	o, err := newObject(NewSession(), lexV(t, spin2.MinVersion, "VAR\n  byte a, b[3]\n  word c\n  alignl\n  long d\n  long e[2]\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := o.varBlocks(); err != nil {
		t.Fatal(err)
	}
	if o.varSize != 4+1+3+2+2+4+8 {
		t.Errorf("variable size %d, want %d", o.varSize, 4+1+3+2+2+4+8)
	}
	o, err = newObject(NewSession(), lexV(t, spin2.MinVersion, "VAR\n  byte a\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := o.varBlocks(); err != nil || o.varSize != 8 {
		t.Errorf("one byte: size %d, %v; want 8 (aligned to a long)", o.varSize, err)
	}
}
