package compile

import (
	"errors"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
)

func TestNewSession(t *testing.T) {
	s := NewSession()
	if s.downloadBaud != 2_000_000 {
		t.Errorf("DOWNLOAD_BAUD = %d before any object defines it, want 2_000_000", s.downloadBaud)
	}
	if s.loc.dollar() != 0 {
		t.Errorf("$ = %d before any DAT pass, want 0", s.loc.dollar())
	}
}

// An object's names are numbered in one sequence with every other
// object's of the compile, and the cursor finds them main first, then the
// method's, then the inline block's.
func TestObjectSymbols(t *testing.T) {
	s := NewSession()
	child, err := newObject(s, toks(spin2.TypeEndFile))
	if err != nil {
		t.Fatal(err)
	}
	child.main.Add("C", symbols.Own, symbol{Type: spin2.TypeConInt, Value: 1})

	ts := named(named(toks(spin2.TypeUndefined, spin2.TypeUndefined, spin2.TypeEndFile), 0, "X"), 1, "Y")
	o, err := newObject(s, ts)
	if err != nil {
		t.Fatal(err)
	}
	o.inline.Add("X", symbols.Own, symbol{Type: spin2.TypeDatLong, Value: 3})
	o.local.Add("X", symbols.Own, symbol{Type: spin2.TypeLocLong, Value: 2})
	o.main.Add("Y", symbols.Own, symbol{Type: spin2.TypeConInt, Value: 4})

	if got := o.cur.get(); got.Type != spin2.TypeLocLong {
		t.Errorf("X read as %v, want the method's local before the inline label", got.Type)
	}
	if got := o.cur.get(); got.Type != spin2.TypeConInt || got.Bits() != 4 {
		t.Errorf("Y read as %v %d, want the main table's constant 4", got.Type, got.Bits())
	}

	c, _ := child.main.Lookup("C", symbols.Own)
	y, _ := o.main.Lookup("Y", symbols.Own)
	x, _ := o.local.Lookup("X", symbols.Own)
	if c.Seq >= x.Seq || x.Seq >= y.Seq {
		t.Errorf("sequence numbers C %d, X %d, Y %d: want them in definition order across objects", c.Seq, x.Seq, y.Seq)
	}
}

// A $ outside DAT reads the location counter the last assembler pass of
// the compile left, even another object's. pnut-ts 1.55.13 compiles
//
//	OBJ c : "child"            ' child.spin2: PUB start() / DAT long 0[10]
//	VAR long x[$+1]
//	PUB go() / x[0] := 1 / c.start()
//
// with "VAR bytes: 4_268": 4 for the object pointer, 4 for the child's VAR
// and 4 * $429 for x, so $ is $428, the child's hub address after its 40
// DAT bytes. Alone, with no child, the same VAR gives "VAR bytes: 8".
func TestDollarOutsideDat(t *testing.T) {
	s := NewSession()
	parent, err := newObject(s, toks(spin2.TypeEndFile))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := parent.dollar(); err != nil || got != 0 {
		t.Errorf("$ before any DAT pass = %#x, %v; want 0", got, err)
	}

	child, err := newObject(s, toks(spin2.TypeEndFile))
	if err != nil {
		t.Fatal(err)
	}
	child.datPass(1, datStart{imageOffset: 8})
	child.dat.loc.hubOrg += 40 // the pass assembles ten longs

	parent.block = inOtherBlock
	if got, err := parent.dollar(); err != nil || got != 0x428 {
		t.Errorf("$ in VAR after the child's DAT = %#x, %v; want $428", got, err)
	}
	for _, b := range []blockKind{inConBlock, inObjBlock} {
		parent.block = b
		_, err := parent.dollar()
		if e, ok := errors.AsType[*Error](err); !ok || e.Msg != string(errtext.DollarOnlyInDat) {
			t.Errorf("$ in block kind %d: %v, want %q", b, err, errtext.DollarOnlyInDat)
		}
	}
}

func TestDatPassStart(t *testing.T) {
	at := datStart{imageOffset: 0x30, asmLocal: 7}
	for _, c := range []struct {
		name        string
		pass        int
		pasm        bool
		wantHub     uint32
		wantResolve resolveMode
	}{
		{"Spin object, pass 0", 0, false, 0x400, resolveTry},
		{"Spin object, pass 1", 1, false, 0x400, resolveMust},
		{"PASM object, pass 0", 0, true, 0x30, resolveTry},
	} {
		loc := location{hubMode: false, hubOrg: 0x999, cogOrg: 0x10}
		d := newDatPass(&loc, c.pass, at, c.pasm)
		switch {
		case d.resolve != c.wantResolve:
			t.Errorf("%s: resolve mode %d, want %d", c.name, d.resolve, c.wantResolve)
		case !loc.hubMode || loc.hubOrg != c.wantHub || loc.cogOrg != 0:
			t.Errorf("%s: location %+v, want hub mode at %#x, cog 0", c.name, loc, c.wantHub)
		case d.orghOffset != int(c.wantHub)-0x30:
			t.Errorf("%s: ORGH offset %#x, want %#x", c.name, d.orghOffset, int(c.wantHub)-0x30)
		case d.hubOrgLimit != 0x100000 || d.cogOrgLimit != 0x1F8<<2:
			t.Errorf("%s: limits hub %#x cog %#x", c.name, d.hubOrgLimit, d.cogOrgLimit)
		case d.wordSize != sizeByte || d.asmLocal != 7 || d.inline || d.inDitto || d.label != "" || d.orghSymbol:
			t.Errorf("%s: pass starts with %+v", c.name, *d)
		}
	}
}

func TestInlinePassStart(t *testing.T) {
	// The method compiler has set ORGH; the pass keeps the hub mode.
	loc := location{hubMode: true}
	d := newInlinePass(&loc, 1, datStart{imageOffset: 0x500, asmLocal: 2}, 0x40<<2, 0x120<<2)
	if !d.inline || d.resolve != resolveMust || d.cogOrgLimit != 0x120<<2 || d.asmLocal != 2 {
		t.Errorf("inline pass starts with %+v", *d)
	}
	if !loc.hubMode || loc.hubOrg != 0x400 || loc.cogOrg != 0x40<<2 || d.orghOffset != 0x400-0x500 {
		t.Errorf("inline pass location %+v, ORGH offset %d", loc, d.orghOffset)
	}
	if loc.dollar() != 0x400 {
		t.Errorf("$ = %#x in hub mode, want the hub address", loc.dollar())
	}
	loc.hubMode = false
	if loc.dollar() != 0x40 {
		t.Errorf("$ = %#x in cog mode, want the cog address in longs", loc.dollar())
	}
}
