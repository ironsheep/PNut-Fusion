package compile

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// compileNested compiles nestedBlocks in the session s and returns its
// object file.
func compileNested(t *testing.T, s *Session) ([]byte, error) {
	t.Helper()
	res, err := s.Compile(lexV(t, spin2.MaxVersion, nestedBlocks))
	if err != nil {
		return nil, err
	}
	return res.Object(), nil
}

// A # in a method's expression must name a register: a DAT label in hub
// code is no register, so #hubsym is refused, as PNut refuses it, at the
// line of the expression. A label of cog code is a register.
func TestHashOfAHubLabel(t *testing.T) {
	_, err := assemble(t, "PUB main() | x\n  x := #hubsym\nDAT\n  orgh\nhubsym long 0\n")
	wantError(t, "#hubsym", err, errtext.ExpectedRegister, 2)

	if _, err := assemble(t, "PUB main() | x\n  x := #cogsym\nDAT\n  org\ncogsym long 0\n"); err != nil {
		t.Errorf("#cogsym: %v", err)
	}
}

// An inline ORG's start and limit are at most $120 longs. Measured on
// pnut-ts 1.55.13: "PUB main() / org $121 / end" gives "2:error:Inline cog
// address exceeds $11F limit (m380)", and "org 0, $121" the same text with
// (m381).
func TestInlineOrgLimits(t *testing.T) {
	_, err := assemble(t, "PUB main()\n  org $121\n  end\n")
	wantError(t, "org $121", err, errtext.InlineOrgStart, 2)
	_, err = assemble(t, "PUB main()\n  org 0, $121\n  end\n")
	wantError(t, "org 0, $121", err, errtext.InlineOrgLimit, 2)
}

// A bitfield after a register or a sized index must open with "[".
// Measured on pnut-ts 1.55.13: "PUB main() | x / x := reg[1].x" and "x :=
// byte[1].x" each give `2:error:Expected "["`.
func TestBitfieldNeedsABracket(t *testing.T) {
	for _, src := range []string{"PUB main() | x\n  x := reg[1].x\n", "PUB main() | x\n  x := byte[1].x\n"} {
		_, err := assemble(t, src)
		wantError(t, src, err, errtext.ExpectedLeftBrack, 2)
	}
}

// A conversion needs a value. Measured on pnut-ts 1.55.13, which gives each the
// same error.
func TestConversionNeedsAValue(t *testing.T) {
	for _, name := range []string{"float", "round", "trunc"} {
		src := "PUB main() | x\n  x := " + name + "(n())\nPRI n()\n"
		_, err := assemble(t, src)
		wantError(t, src, err, errtext.MethodNoResults, 2)
	}
}

// Variable-length operands take the shortest form that holds the value:
// 7 bits a byte for RFVAR, the top bit of the field the sign for RFVARS.
func TestRfvarBoundaries(t *testing.T) {
	for _, c := range []struct {
		v    uint32
		want []byte
	}{
		{0x7F, []byte{0x7F}},
		{0x80, []byte{0x80, 0x01}},
		{0x3FFF, []byte{0xFF, 0x7F}},
		{0x4000, []byte{0x80, 0x80, 0x01}},
		{0x1FFFFF, []byte{0xFF, 0xFF, 0x7F}},
		{0x200000, []byte{0x80, 0x80, 0x80, 0x01}},
	} {
		if got := encodeRfvar(c.v); !bytes.Equal(got, c.want) {
			t.Errorf("RFVAR %#x = % x, want % x", c.v, got, c.want)
		}
	}
	for _, c := range []struct {
		v    int32
		want int
	}{
		{0x3F, 1}, {0x40, 2}, {-0x40, 1}, {-0x41, 2},
		{0x1FFF, 2}, {0x2000, 3}, {-0x2000, 2}, {-0x2001, 3},
		{0xFFFFF, 3}, {0x100000, 4}, {-0x100000, 3}, {-0x100001, 4},
	} {
		if got := encodeRfvars(uint32(c.v)); len(got) != c.want {
			t.Errorf("RFVARS %d takes %d bytes (% x), want %d", c.v, len(got), got, c.want)
		}
	}
}

// A block's address, written as a constant, takes a byte up to $FF, a
// word up to $FFFF, and a long beyond.
func TestBlockAddressForms(t *testing.T) {
	for _, c := range []struct {
		addr int
		want []byte
	}{
		{0xFF, []byte{byte(spin2.BcConRfbyte), 0xFF}},
		{0x100, []byte{byte(spin2.BcConRfword), 0x00, 0x01}},
		{0xFFFF, []byte{byte(spin2.BcConRfword), 0xFF, 0xFF}},
		{0x10000, []byte{byte(spin2.BcConRflong), 0x00, 0x00, 0x01, 0x00}},
	} {
		o, err := newObject(NewSession(), lexV(t, spin2.MaxVersion, ""))
		if err != nil {
			t.Fatal(err)
		}
		o.blocks.push(spin2.TypeCaseFast, 1)
		o.blocks.writeHere(0, c.addr)
		o.compileBlockAddress(0)
		if got := o.image.bytes(); !bytes.Equal(got, c.want) {
			t.Errorf("address %#x = % x, want % x", c.addr, got, c.want)
		}
	}
}

// nestedBlocks is a method whose IF is compiled once on each pass of the
// REPEAT around it, in the same state, so its second compile is a replay.
const nestedBlocks = "PUB main() | x\n  repeat\n    if x\n      x++\n    x--\n"

// With replays verified, a block met again in the same state is compiled
// for real as well as replayed, and the two agree; a kept compile altered
// after it was kept is caught as the internal error.
func TestReplayVerification(t *testing.T) {
	plain := NewSession()
	want, err := compileNested(t, plain)
	if err != nil {
		t.Fatal(err)
	}

	verified := NewSession()
	verified.verifyMemo = true
	got, err := compileNested(t, verified)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("verified: % x, %v; want % x", got, err, want)
	}
	if verified.blockCompiles <= plain.blockCompiles {
		t.Errorf("verified compile compiled %d blocks, the plain one %d: no replay was checked",
			verified.blockCompiles, plain.blockCompiles)
	}

	corrupt := NewSession()
	corrupt.verifyMemo = true
	corrupt.kept = func(e *memoEntry) {
		if len(e.bytes) > 0 {
			e.bytes[0] ^= 0xFF
		}
	}
	_, err = compileNested(t, corrupt)
	if e, ok := errors.AsType[*Error](err); !ok || e.Msg != string(errtext.InternalOptimizeBlockReplay) {
		t.Errorf("corrupted kept compile: %v, want %q", err, errtext.InternalOptimizeBlockReplay)
	}

	// Without verification the corrupted compile is replayed as kept: the
	// check is what catches it.
	unchecked := NewSession()
	unchecked.kept = corrupt.kept
	if got, err := compileNested(t, unchecked); err != nil || bytes.Equal(got, want) {
		t.Errorf("unverified corrupted replay: % x, %v; want bytes other than % x", got, err, want)
	}
}

// A block in which a statement failed and was passed over is not kept, nor
// is any block around it, so it is compiled again where a block that met no
// error would be replayed; its error, found again, is reported once.
func TestABlockThatPassedOverAStatementIsNotKept(t *testing.T) {
	for _, c := range []struct {
		src    string
		errors int
	}{
		{nestedBlocks, 0},
		{"PUB main() | x\n  repeat\n    if x\n      x := nosuch\n    x--\n", 1},
	} {
		s := NewSession()
		s.Configure(Options{Errors: &errlist.Policy{Max: 0}})
		kept := 0
		s.kept = func(*memoEntry) { kept++ }
		_, err := s.Compile(lexV(t, spin2.MaxVersion, c.src))
		if c.errors == 0 {
			if err != nil || kept == 0 {
				t.Errorf("control %q: %v, %d kept; want a block kept", c.src, err, kept)
			}
			continue
		}
		l, ok := errors.AsType[*errlist.List](err)
		if !ok || len(l.Errs) != c.errors || kept != 0 {
			t.Errorf("%q: %v, %d kept; want %d error and none kept", c.src, err, kept, c.errors)
		}
	}
}

// A statement that fails, having written part of its code, is passed over as
// if its line were blank: the object compiles to the bytes of the program with
// each failed statement taken out of its line, though each is in a block
// compiled more than once, and each error is recorded once.
func TestAFailedStatementCompilesAsABlankLine(t *testing.T) {
	const src = "VAR\n  long x, y\n\nPUB main()\n  repeat 3\n    if x\n      x := 1 + nosuch1\n    y++\n" +
		"  repeat y\n    x := y +\n  case x\n    1: y := 2 * nosuch2\n    2: y := 3\n  x := nosuch3 * 2\n  y := x\n"
	failed := []string{"x := 1 + nosuch1", "x := y +", "y := 2 * nosuch2", "x := nosuch3 * 2"}
	blank := src
	for _, s := range failed {
		blank = strings.Replace(blank, s, "", 1)
	}
	want, err := NewSession().Compile(lexV(t, spin2.MaxVersion, blank))
	if err != nil {
		t.Fatalf("the program with its failed statements blank: %v", err)
	}

	s := NewSession()
	s.errs = errlist.New(&errlist.Policy{})
	b, _, err := s.compileTree(lexV(t, spin2.MaxVersion, src))
	if !errors.Is(err, errlist.ErrRecorded) || b == nil {
		t.Fatalf("compileTree: %v, %v; want the object and ErrRecorded", b, err)
	}
	if !bytes.Equal(b.file, want.Object()) {
		t.Errorf("object\n got: % x\nwant: % x", b.file, want.Object())
	}
	if l, ok := errors.AsType[*errlist.List](s.errs.Err(err)); !ok || len(l.Errs) != len(failed) {
		t.Errorf("errors %v, want %d", s.errs.Err(err), len(failed))
	}
}

// blankLines is src with the lines of each span, numbered from 1 and
// inclusive, left empty, so the lines after them keep their numbers.
func blankLines(t *testing.T, src string, spans ...[2]int) string {
	t.Helper()
	lines := strings.Split(src, "\n")
	for _, s := range spans {
		if s[0] < 1 || s[1] < s[0] || s[1] > len(lines) {
			t.Fatalf("no lines %d to %d in a source of %d", s[0], s[1], len(lines))
		}
		for i := s[0] - 1; i < s[1]; i++ {
			lines[i] = ""
		}
	}
	return strings.Join(lines, "\n")
}

// debugSession is a session for a DEBUG build of src, whose lines it is given
// as the top object's text, as a DEBUG statement reads them.
func debugSession(t *testing.T, src string) (*Session, []token.Token) {
	t.Helper()
	d := &source.Document{ID: testFile, Version: spin2.MaxVersion}
	for i, text := range strings.Split(src, "\n") {
		d.Lines = append(d.Lines, source.Line{Text: text, Num: i + 1, File: testFile})
	}
	toks, err := token.Lex(d)
	if err != nil {
		t.Fatalf("Lex: %v", err)
	}
	s := NewSession()
	s.Configure(Options{Debug: true, Source: d})
	return s, toks
}

// failedConstructs is a method whose constructs fail, each after compiling
// part of itself, and the lines of each: a statement of an IF, then the IF's
// ELSEIF condition; a REPEAT count, with a NEXT and an error in its block; a
// CASE's second value, with an error in OTHER's block; an inline ORGH block,
// after which an inline ORG block starts at $; a DEBUG statement that fails
// once its record is entered; and a DEBUG statement whose string runs on to
// its next line.
// After them a DEBUG statement and a NEXT compile.
const failedConstructs = "PUB main() | x, y\n" + //  1
	"  if x\n" + //                                  2
	"    x := nosuch1\n" + //                        3
	"  elseif nosuch2\n" + //                        4
	"    y++\n" + //                                 5
	"  else\n" + //                                  6
	"    y--\n" + //                                 7
	"  repeat nosuch3\n" + //                        8
	"    next\n" + //                                9
	"    x := nosuch4\n" + //                       10
	"  case x\n" + //                               11
	"    1: y := 2\n" + //                          12
	"    nosuch5: y := 3\n" + //                    13
	"    other: y := nosuch6\n" + //                14
	"  orgh\n" + //                                 15
	"    mov x, #1\n" + //                          16
	"    add x, #1 +\n" + //                        17
	"  end\n" + //                                  18
	"  org $ & $FF\n" + //                          19
	"    nop\n" + //                                20
	"  end\n" + //                                  21
	"  debug(udec(x)) 5\n" + //                     22
	"  debug(`abc\n" + //                           23
	"  def`(nosuch8))\n" + //                       24
	"  debug(udec(y))\n" + //                       25
	"  repeat 2\n" + //                             26
	"    if y\n" + //                               27
	"      next\n" //                               28

// A construct that fails is passed over as if its lines were blank: an IF,
// a REPEAT or a CASE whose header fails with its whole block, an inline block
// to its END, a DEBUG statement to the last line its string runs on to. The
// object, and the DEBUG records, are those of the program with those lines
// blank: the location counter the inline block moved, the DEBUG records the
// failed statements entered, and the lines they opened are taken back.
func TestAFailedConstructCompilesAsBlankLines(t *testing.T) {
	spans := [][2]int{{3, 3}, {2, 7}, {8, 10}, {11, 14}, {15, 18}, {22, 22}, {23, 24}}
	blank := blankLines(t, failedConstructs, spans...)
	ws, wtoks := debugSession(t, blank)
	ws.opts.Lines = true
	want, _, err := ws.compileTree(wtoks)
	if err != nil {
		t.Fatalf("the program with its failed constructs blank: %v", err)
	}

	s, toks := debugSession(t, failedConstructs)
	s.opts.Lines = true
	s.errs = errlist.New(&errlist.Policy{})
	b, _, err := s.compileTree(toks)
	if !errors.Is(err, errlist.ErrRecorded) || b == nil {
		t.Fatalf("compileTree: %v, %v; want the object and ErrRecorded", b, err)
	}
	if !bytes.Equal(b.file, want.file) {
		t.Errorf("object\n got: % x\nwant: % x", b.file, want.file)
	}
	if got, want := s.debug.Collapse(), ws.debug.Collapse(); !bytes.Equal(got, want) {
		t.Errorf("DEBUG records\n got: % x\nwant: % x", got, want)
	}
	if len(want.lines) == 0 || !slices.Equal(b.lines, want.lines) {
		t.Errorf("line records\n got: %v\nwant: %v", b.lines, want.lines)
	}
	l, ok := errors.AsType[*errlist.List](s.errs.Err(err))
	if !ok || len(l.Errs) != len(spans) {
		t.Fatalf("errors %v, want %d", s.errs.Err(err), len(spans))
	}
	for i, e := range l.Errs {
		p, _ := errors.AsType[*Error](e)
		if p == nil || p.Pos.Line < spans[i][0] || p.Pos.Line > spans[i][1] {
			t.Errorf("error %d, %v, is not in lines %d to %d", i+1, e, spans[i][0], spans[i][1])
		}
	}
}

// settings runs the CON passes of src in the session s and reads its
// download and DEBUG settings.
func settings(t *testing.T, s *Session, src string) (*object, error) {
	t.Helper()
	o, err := newObject(s, lexV(t, spin2.MaxVersion, src))
	if err != nil {
		t.Fatal(err)
	}
	if err := o.compileCon(); err != nil {
		t.Fatal(err)
	}
	if err := o.bauds(); err != nil {
		return o, err
	}
	return o, o.debugEnables()
}

// DOWNLOAD_BAUD outlives the object that defines it: a later object of the
// compile that does not define it, and its DEBUG baud, take its value, as
// PNut keeps it in a global it never resets.
func TestDownloadBaudCarriesOver(t *testing.T) {
	s := NewSession()
	o, err := settings(t, s, "CON\n  DOWNLOAD_BAUD = 115_200\n")
	if err != nil || o.debug.baud != 115_200 {
		t.Fatalf("defining object: baud %d, %v", o.debug.baud, err)
	}
	o, err = settings(t, s, "CON\n  X = 1\n")
	if err != nil || o.debug.baud != 115_200 || s.downloadBaud != 115_200 {
		t.Errorf("later object: DEBUG baud %d, download baud %d, %v; want 115200", o.debug.baud, s.downloadBaud, err)
	}
	o, err = settings(t, NewSession(), "CON\n  DEBUG_BAUD = 9600\n  DEBUG_PIN_TX = 70\n")
	if err != nil || o.debug.baud != 9600 || o.debug.pinTx != 70&0x3F || o.debug.pinRx != 63 {
		t.Errorf("DEBUG settings: %+v, %v", o.debug, err)
	}
}

// Each setting must be an integer constant; the error is at the token the
// CON passes ended at.
func TestSettingsMustBeIntegers(t *testing.T) {
	for _, c := range []struct {
		name string
		msg  errtext.Error
	}{
		{"DOWNLOAD_BAUD", errtext.DownloadBaudNotInteger},
		{"DEBUG_PIN", errtext.DebugPinNotInteger},
		{"DEBUG_PIN_TX", errtext.DebugPinTxNotInteger},
		{"DEBUG_PIN_RX", errtext.DebugPinRxNotInteger},
		{"DEBUG_BAUD", errtext.DebugBaudNotInteger},
		{"DEBUG_DISABLE", errtext.DebugDisableNotInteger},
		{"DEBUG_MASK", errtext.DebugMaskNotInteger},
	} {
		_, err := settings(t, NewSession(), "CON\n  "+c.name+" = 1.5\nPUB main()\n")
		wantError(t, c.name, err, c.msg, 4)
	}
}
