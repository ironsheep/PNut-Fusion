package compile

import (
	"bytes"
	"errors"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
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
