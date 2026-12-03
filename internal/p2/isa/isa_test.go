package isa_test

import (
	"errors"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/isa"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
)

// row is the instruction long of the table row ac, under the condition
// _ALWAYS_, with no operands.
func row(ac symbols.Asmcode) isa.Image { return isa.New(spin2.IfAlways, ac.Info()) }

func want(t *testing.T, what string, got uint32, want uint32) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %#010x, want %#010x", what, got, want)
	}
}

// ADD is the ALU family: EEEE 0001000 CZI DDDDDDDDD SSSSSSSSS
// (p2kbPasm2Add). WC is bit 20, WZ bit 19 and the immediate bit 18.
func TestAluFamily(t *testing.T) {
	want(t, "ADD", row(symbols.AcAdd).Long(), 0xF1000000)
	img := row(symbols.AcAdd).WithD(1).WithS(2)
	want(t, "ADD 1,2", img.Long(), 0xF1000202)
	img = img.With(isa.ImmS).WithEffects(0b10)
	want(t, "ADD 1,#2 WC", img.Long(), 0xF1140202)
	img, err := row(symbols.AcAdd).ApplyEffects(0b11, 0b11)
	if err != nil {
		t.Fatal(err)
	}
	want(t, "ADD WCZ", img.Long(), 0xF1180000)
	want(t, "IF_Z ADD", isa.New(spin2.IfZ, symbols.AcAdd.Info()).Long(), 0xA1000000)
}

// A condition on _RET_ is the field 0, and an AUGS under it is always
// executed (p2kbPasm2Augs: EEEE 11110nn nnn nnnnnnnnn nnnnnnnnn).
func TestAugment(t *testing.T) {
	want(t, "AUGS", isa.Aug(isa.AugS, spin2.IfAlways, 0x12345678), 0xFF091A2B)
	want(t, "AUGD", isa.Aug(isa.AugD, spin2.IfAlways, 0x12345678), 0xFF891A2B)
	want(t, "AUGS under _RET_", isa.Aug(isa.AugS, spin2.IfRet, 0x12345678), 0xFF091A2B)
	want(t, "AUGS under IF_Z", isa.Aug(isa.AugS, spin2.IfZ, 0xFFFFFFFF), 0xAF7FFFFF)
}

// JMP D is EEEE 1101011 CZ0 DDDDDDDDD 000101100 and JMP #A is
// EEEE 1101100 RAA AAAAAAAAA AAAAAAAAA (p2kbPasm2Jmp), with R set for a
// relative address.
func TestJump(t *testing.T) {
	jmp := row(symbols.AcJmp)
	want(t, "JMP 5", jmp.JmpRegister().WithD(5).Long(), 0xFD600A2C)
	want(t, "JMP #\\$400", jmp.With(isa.Branch20(isa.Place{Hub: true, Addr: 0}, 0x400, false)).Long(), 0xFD800400)
	// Hub code at $400 jumping to $500: 256 bytes past the next instruction less 4.
	rel := jmp.With(isa.Branch20(isa.Place{Hub: true, Addr: 0x400}, 0x500, true))
	want(t, "JMP #$500 at $400", rel.Long(), 0xFD9000FC)
	// Cog code counts longs: at long $10, to long $20.
	rel = jmp.With(isa.Branch20(isa.Place{Addr: 0x10 << 2}, 0x20, true))
	// The distance of a relative JMP in cog code is in bytes, as PNut writes
	// it: 15 longs after the next instruction is 0x3C.
	want(t, "JMP #$20 at $10", rel.Long(), 0xFD90003C)
	if !isa.IsRelative(isa.Place{}, 0x20, false) || isa.IsRelative(isa.Place{}, 0x20, true) ||
		isa.IsRelative(isa.Place{}, 0x400, false) || !isa.IsRelative(isa.Place{Hub: true}, 0x400, false) {
		t.Error("relative: an address in the space of the code is relative unless forced absolute")
	}
}

// SETNIB is EEEE 100000N NNI DDDDDDDDD SSSSSSSSS, the selector N above the
// immediate bit, and with one operand the same with D and N clear
// (p2kbPasm2Setnib).
func TestSelector(t *testing.T) {
	img := row(symbols.AcSetnib).WithD(1).WithS(2).WithSelector(3)
	want(t, "SETNIB 1,2,#3", img.Long(), 0xF8180202)
	// SETNIB 4 names its one operand as S; with a comma it was D.
	one := row(symbols.AcSetnib).WithS(4)
	want(t, "SETNIB 4,2,#3", one.MoveSToD().WithS(2).WithSelector(3).Long(), 0xF8180802)
	if err := isa.CheckSelector(7, 7, errtext.SelectorTo7Set); err != nil {
		t.Errorf("selector 7: %v", err)
	}
	if err := isa.CheckSelector(8, 7, errtext.SelectorTo7Set); !errors.Is(err, errtext.SelectorTo7Set) {
		t.Errorf("selector 8: %v", err)
	}
}

// TESTB is EEEE 0100000 CZI ..., and the logic function of ANDC, ORC and
// XORC (and the Z forms) is in bits 22 and 21's field above it
// (p2kbPasm2Testb: 0100010 for AND, 0100100 for OR, 0100110 for XOR).
func TestLogicEffects(t *testing.T) {
	base := row(symbols.AcTestb).WithD(1).WithS(2).With(isa.ImmS)
	want(t, "TESTB 1,#2 WC", base.WithEffects(0b10).Long(), 0xF4140202)
	for fn, word := range []uint32{0xF4140202, 0xF4540202, 0xF4940202, 0xF4D40202} {
		img := base.WithEffects(0b10).WithLogic(uint32(fn), 22)
		want(t, "TESTB 1,#2 with function", img.Long(), word)
	}
}

// REP is EEEE 1100110 1LI DDDDDDDDD SSSSSSSSS (p2kbPasm2Rep): L makes D an
// immediate. REP @end,count puts the instruction count in D.
func TestRep(t *testing.T) {
	img := row(symbols.AcRep).With(isa.ImmD).WithD(5).With(isa.ImmS).WithS(6)
	want(t, "REP #5,#6", img.Long(), 0xFCDC0A06)
	p := isa.Place{Addr: 0x10 << 2}
	n, err := isa.RepEnd(p, 0x13)
	if err != nil || n != 2 {
		t.Errorf("REP at long $10 ending at long $13: %d, %v; want 2, nil", n, err)
	}
	if _, err := isa.RepEnd(isa.Place{Hub: true, Addr: 0x400}, 0x40A); !errors.Is(err, errtext.RepAlignment) {
		t.Errorf("hub end 2 bytes into a long: %v", err)
	}
	if _, err := isa.RepEnd(p, 0x10+0x201); !errors.Is(err, errtext.RepRange) {
		t.Errorf("512 instructions: %v", err)
	}
	if _, err := isa.RepEnd(p, 0x10); !errors.Is(err, errtext.RepRange) {
		t.Errorf("end at the REP itself: %v", err)
	}
}

// RDLONG is EEEE 1011000 CZI D S and its S is %1SUPNNNNN for PTRx
// (p2kbPasm2Rdlong): S is PTRB, U updates, P is after, NNNNN the index.
func TestPointerOperands(t *testing.T) {
	rd := row(symbols.AcRdlong).WithD(1)
	for _, c := range []struct {
		what string
		ptr  isa.Pointer
		want uint32
	}{
		{"RDLONG 1,PTRA", isa.NewPointer(false, isa.PtrPlain), 0xFB040300},
		{"RDLONG 1,PTRB", isa.NewPointer(true, isa.PtrPlain), 0xFB040380},
		{"RDLONG 1,PTRA++", isa.NewPointer(false, isa.PtrPostInc), 0xFB040361},
		{"RDLONG 1,--PTRA", isa.NewPointer(false, isa.PtrPreDec), 0xFB04035F},
		{"RDLONG 1,++PTRB", isa.NewPointer(true, isa.PtrPreInc), 0xFB0403C1},
		{"RDLONG 1,PTRB--", isa.NewPointer(true, isa.PtrPostDec), 0xFB0403FF},
	} {
		want(t, c.what, rd.With(c.ptr.S()).Long(), c.want)
	}
}

func TestPointerIndex(t *testing.T) {
	plain := isa.NewPointer(false, isa.PtrPlain)
	s, err := plain.WithIndex(-32)
	if err != nil || s != 0x40000|0x100|0x20 {
		t.Errorf("PTRA[-32] = %#x, %v", uint32(s), err)
	}
	if s, err = plain.WithIndex(31); err != nil || s != 0x40000|0x100|0x1F {
		t.Errorf("PTRA[31] = %#x, %v", uint32(s), err)
	}
	if _, err = plain.WithIndex(32); !errors.Is(err, errtext.PtrIndexRange6) {
		t.Errorf("PTRA[32]: %v", err)
	}
	inc := isa.NewPointer(false, isa.PtrPostInc)
	if s, err = inc.WithIndex(16); err != nil || s != 0x40000|0x100|0x40|0x20 {
		t.Errorf("PTRA++[16] = %#x, %v", uint32(s), err)
	}
	if _, err = inc.WithIndex(17); !errors.Is(err, errtext.PtrIndexRange16) {
		t.Errorf("PTRA++[17]: %v", err)
	}
	if _, err = inc.WithIndex(0); !errors.Is(err, errtext.PtrIndexRange16) {
		t.Errorf("PTRA++[0]: %v", err)
	}
	dec := isa.NewPointer(true, isa.PtrPreDec)
	if s, err = dec.WithIndex(3); err != nil || s != 0x40000|0x100|0x80|0x40|0x1D {
		t.Errorf("--PTRB[3] = %#x, %v", uint32(s), err)
	}
	// ##index: 20 bits of index, and the pointer's bits above, in the AUGS.
	aug, s := plain.WithLargeIndex(-1)
	if aug != 0x100<<15|0xFFFFF || s != 0x40000|0x1FF {
		t.Errorf("PTRA[##-1] = %#x, %#x", aug, uint32(s))
	}
	aug, _ = dec.WithLargeIndex(3)
	if aug != (0x100|0xC0)<<15|0xFFFFD {
		t.Errorf("--PTRB[##3] augment %#x: a decrement negates the index", aug)
	}
}

// The register forms that stand for other instructions
// (p2kbPasm2InstructionEncodingKey).
func TestAliases(t *testing.T) {
	push, imm := isa.PushPop(isa.New(spin2.IfAlways, symbols.AcPusha.Info()))
	want(t, "PUSHA", push.Long(), 0xFC640161)
	if !imm {
		t.Error("PUSHA takes an immediate")
	}
	pop, imm := isa.PushPop(isa.New(spin2.IfNz, symbols.AcPopb.Info()))
	want(t, "IF_NZ POPB", pop.Long(), 0x5B0401DF)
	if imm {
		t.Error("POPB takes a register")
	}
	ret, ok := isa.Translated(row(symbols.AcRet))
	want(t, "RET", ret.Long(), 0xFD64002D)
	if !ok {
		t.Error("RET is translated")
	}
	reti, _ := isa.Translated(row(symbols.AcReti0))
	want(t, "RETI0", reti.Long(), 0xFB3BFFFF)
	xstop, _ := isa.Translated(row(symbols.AcXstop))
	want(t, "XSTOP", xstop.Long(), 0xFCAC0000)
	want(t, "AKPIN", isa.Akpin(row(symbols.AcAkpin)).Long(), 0xFC080200)
	// POLLATN is EEEE 1101011 CZ0 000001110 000100100 (p2kbPasm2Pollatn): the
	// event number in D and $024 in S.
	want(t, "POLLATN", isa.PollWait(row(symbols.AcPollatn)).Long(), 0xFD601C24)
	want(t, "RET constant", isa.Ret, 0xFD64002D)
}

// MODCZ takes the flag source nibbles in the D field.
func TestModcz(t *testing.T) {
	img := isa.Modcz(row(symbols.AcModcz), 0b1010, 0b0101, true, true)
	if img.DField() != 0xA<<4|0x5 || !img.Has(isa.ImmS) {
		t.Errorf("MODCZ _CLR... D field %#x, immediate %v", img.DField(), img.Has(isa.ImmS))
	}
}

func TestRegisterLimits(t *testing.T) {
	if isa.CheckRegister(0x1FF) != nil || !errors.Is(isa.CheckRegister(0x200), errtext.RegisterTooBig) {
		t.Error("a register is at most $1FF")
	}
	if isa.CheckImmediate(0x1FF) != nil || !errors.Is(isa.CheckImmediate(0x200), errtext.ConstantTooBig) {
		t.Error("an immediate is at most $1FF")
	}
	if _, err := isa.ConstantPtrForm(0xFF); err != nil {
		t.Errorf("255: %v", err)
	}
	if _, err := isa.ConstantPtrForm(0x100); !errors.Is(err, errtext.ConstantTooBigPtr) {
		t.Errorf("256: %v", err)
	}
}

// The relative address of a branch counts instructions after the next one:
// longs in the cog and bytes, a multiple of four, in the hub. It must be
// from -256 to 255 instructions.
func TestRelative9(t *testing.T) {
	hub := isa.Place{Hub: true, Addr: 0x1000}
	for _, c := range []struct {
		target uint32
		want   uint32
		err    error
	}{
		{0x1004 + 0xFF*4, 0xFF, nil},
		{0x1004 + 0x100*4, 0, errtext.RelativeRange},
		{0x1004 - 0x100*4, 0x100, nil},
		{0x1004 - 0x101*4, 0, errtext.RelativeRange},
		{0x1002, 0, errtext.RelativeAligned},
		{0x3FC, 0, errtext.RelativeCrossing},
	} {
		got, err := isa.Rel9(hub, c.target)
		if got != c.want || !errors.Is(err, c.err) {
			t.Errorf("hub $500 to %#x = %#x, %v; want %#x, %v", c.target, got, err, c.want, c.err)
		}
	}
	cog := isa.Place{Addr: 0x10 << 2}
	if got, err := isa.Rel9(cog, 0x11+0xFF); err != nil || got != 0xFF {
		t.Errorf("cog long $10 forward 255: %#x, %v", got, err)
	}
	if _, err := isa.Rel9(cog, 0x11+0x100); !errors.Is(err, errtext.RelativeRange) {
		t.Errorf("cog forward 256: %v", err)
	}
	if _, err := isa.Rel9(cog, 0x400); !errors.Is(err, errtext.RelativeCrossing) {
		t.Errorf("cog to hub: %v", err)
	}
	aug, err := isa.Rel20Aug(cog, 0x20)
	if err != nil || aug != 0x20-0x12 {
		t.Errorf("## from cog long $10 to $20: %#x, %v", aug, err)
	}
	if _, err := isa.Rel20Aug(isa.Place{Hub: true, Addr: 0x1000}, 0x1102); !errors.Is(err, errtext.RelativeAlignedLng) {
		t.Errorf("## to an unaligned hub address: %v", err)
	}
}

// LOC is EEEE 11101WW RAA AAAAAAAAA AAAAAAAAA (p2kbPasm2Loc): R makes the
// address relative to PC, in longs in the cog and bytes in the hub, and a
// backslash forces R = 0.
func TestLoc(t *testing.T) {
	loc := row(symbols.AcLoc)
	img, err := isa.LocRegister(loc, 0x1F9) // PTRB
	if err != nil {
		t.Fatal(err)
	}
	want(t, "LOC PTRB", img.Long(), 0xFEE00000)
	if _, err := isa.LocRegister(loc, 0x1F5); !errors.Is(err, errtext.LocRegister) {
		t.Errorf("LOC INB: %v", err)
	}
	cog := isa.Place{Addr: 0x10 << 2}
	want(t, "LOC PA,#$20 at long $10", isa.LocAddress(loc, cog, 0x20, false, false).Long(), 0xFE90000F)
	want(t, "LOC PA,#\\$20", isa.LocAddress(loc, cog, 0x20, true, false).Long(), 0xFE800020)
	hub := isa.Place{Hub: true, Addr: 0x500}
	want(t, "LOC PA,#$600 at hub $500", isa.LocAddress(loc, hub, 0x600, false, false).Long(), 0xFE9000FC)
	// An address in the other space than the code is absolute.
	want(t, "LOC PA,#$600 at cog", isa.LocAddress(loc, cog, 0x600, false, false).Long(), 0xFE800600)
	want(t, "LOC PA,#hubsymbol in cog code", isa.LocAddress(loc, cog, 0x20, false, true).Long(), 0xFE800020)
}

// CALLD to a label has two forms (p2kbPasm2Calld): CALLD D,#S with a 9-bit
// relative S, and for PA, PB, PTRA and PTRB one with a 20-bit address,
// relative or absolute.
func TestCalldForms(t *testing.T) {
	calld := row(symbols.AcCalld)
	hub := isa.Place{Hub: true, Addr: 0x400}
	got, err := isa.CalldAddress(calld, hub, 0x1F6, 0x404+8, true)
	if err != nil || !got.Effects {
		t.Fatalf("near: %v, effects %v", err, got.Effects)
	}
	want(t, "CALLD PA,#+2 longs", got.Image.Long(), 0xFB27EC02)
	for _, c := range []struct {
		d    uint32
		want uint32
	}{{0x1F6, 0xFE012345}, {0x1F7, 0xFE212345}, {0x1F8, 0xFE412345}, {0x1F9, 0xFE612345}} {
		got, err = isa.CalldAddress(calld, hub, c.d, 0x12345, false)
		if err != nil || got.Effects {
			t.Fatalf("absolute: %v, effects %v", err, got.Effects)
		}
		want(t, "CALLD reg,#\\$12345", got.Image.Long(), c.want)
	}
	want(t, "CALLD 5,6", isa.CalldRegisters(calld, 5, 6).Long(), 0xFB200A06)
}

// The 9-bit relative CALLD reaches -256 to +255 instructions after the next
// one; beyond that the 20-bit form is used, in hub and in cog code.
func TestCalldRelativeBoundary(t *testing.T) {
	calld := row(symbols.AcCalld)
	hub := isa.Place{Hub: true, Addr: 0x1000}
	cog := isa.Place{Addr: 0x200 << 2}
	for _, c := range []struct {
		what    string
		p       isa.Place
		address uint32
		near    bool
		field   uint32 // the S field of the near form, else the 20-bit field
	}{
		{"hub +255", hub, 0x1004 + 0xFF*4, true, 0xFF},
		{"hub +256", hub, 0x1004 + 0x100*4, false, 0x100},
		{"hub -256", hub, 0x1004 - 0x100*4, true, 0x100},
		{"hub -257", hub, 0x1004 - 0x101*4, false, 0xFFEFF},
		{"cog +255", cog, 0x201 + 0xFF, true, 0xFF},
		{"cog +256", cog, 0x201 + 0x100, false, 0x100},
		{"cog -256", cog, 0x201 - 0x100, true, 0x100},
		{"cog -257", cog, 0x201 - 0x101, false, 0xFFEFF},
	} {
		got, err := isa.CalldAddress(calld, c.p, 0x1F6, c.address, true)
		if err != nil {
			t.Errorf("%s: %v", c.what, err)
			continue
		}
		l := got.Image.Long()
		if c.near && (!got.Effects || l != 0xFB27EC00|c.field&0x1FF) {
			t.Errorf("%s: %#010x, effects %v; want the near form with S %#x", c.what, l, got.Effects, c.field&0x1FF)
		}
		if !c.near && (got.Effects || l != 0xFE100000|c.field) {
			t.Errorf("%s: %#010x, effects %v; want the 20-bit form with %#x", c.what, l, got.Effects, c.field)
		}
	}
}

// Erratum E1: a far relative CALLD PA|PB|PTRA|PTRB,#label in hub code,
// whose distance is a whole number of longs, is encoded by PNut v55 (and
// pnut-ts) with the distance in longs, though the chip reads the 20-bit
// field of that form as bytes (p2kbPasm2Calld, the anti-pattern; planning
// PNUT-DEFECTS.md section 1). This pins the v55 encoding so that rolling
// the PNut fix in changes this test deliberately: the field would then be
// the byte distance, 0x800 here.
func TestCalldFarHubEncodesLongsE1(t *testing.T) {
	calld := row(symbols.AcCalld)
	p := isa.Place{Hub: true, Addr: 0x400}
	got, err := isa.CalldAddress(calld, p, 0x1F6, 0x404+0x800, true)
	if err != nil {
		t.Fatal(err)
	}
	want(t, "far CALLD PA,#label 512 longs on", got.Image.Long(), 0xFE100200)
	// A distance that is not a whole number of longs is in bytes.
	got, err = isa.CalldAddress(calld, p, 0x1F6, 0x404+0x802, true)
	if err != nil {
		t.Fatal(err)
	}
	want(t, "far CALLD PA,#label 0x802 bytes on", got.Image.Long(), 0xFE100802)
}

// A far or absolute CALLD can only name PA, PB, PTRA and PTRB, whichever
// site finds it.
func TestCalldRegisterErrors(t *testing.T) {
	calld := row(symbols.AcCalld)
	hub := isa.Place{Hub: true, Addr: 0x400}
	cog := isa.Place{Addr: 0x40 << 2}
	for _, c := range []struct {
		what    string
		p       isa.Place
		address uint32
		rel     bool
		want    errtext.Error
	}{
		{"hub, unaligned distance", hub, 0x404 + 2, true, errtext.CalldRegisterHub},
		{"hub, far", hub, 0x404 + 0x800, true, errtext.CalldRegisterHubFar},
		{"cog, far", cog, 0x41 + 0x200, true, errtext.CalldRegisterCog},
		{"absolute", hub, 0x1234, false, errtext.CalldRegisterAbsolute},
	} {
		_, err := isa.CalldAddress(calld, c.p, 0x1F5, c.address, c.rel)
		if !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %q", c.what, err, c.want)
		}
	}
	if _, err := isa.CalldAddress(calld, hub, 0x1F5, 0x404+8, true); err != nil {
		t.Errorf("a near CALLD names any register: %v", err)
	}
}

// ASMCLK is one HUBSET for the RC clocks, and for a PLL clock the three
// HUBSETs, each with its AUGD, that start the PLL, wait and switch to it.
func TestAsmclk(t *testing.T) {
	rc := isa.AsmClk(row(symbols.AcAsmclk), 1)
	if len(rc) != 1 || rc[0] != 0xFD640200 {
		t.Errorf("ASMCLK for RCSLOW = %#x", rc)
	}
	pll := isa.AsmClk(isa.New(spin2.IfRet, symbols.AcAsmclk.Info()), 0x010007FB)
	if len(pll) != 6 {
		t.Fatalf("ASMCLK for a PLL clock is %d longs, want 6", len(pll))
	}
	// Under _RET_ the first two instructions and their AUGDs are always
	// executed and the last is the one that returns.
	if pll[1]>>28 != 0xF || pll[3]>>28 != 0xF || pll[5]>>28 != 0 || pll[4]>>28 != 0xF {
		t.Errorf("conditions of ASMCLK under _RET_: %#x", pll)
	}
}
