package isa_test

import (
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/isa"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
)

// code returns the instruction code of the built-in instruction name.
func code(t *testing.T, name string) uint8 {
	t.Helper()
	e, ok := symbols.Builtin(name)
	if !ok {
		t.Fatalf("no built-in %s", name)
	}
	if e.HasAsm() {
		return e.Asm
	}
	if e.Type != symbols.AsmInst {
		t.Fatalf("%s is no instruction", name)
	}
	return uint8(e.Value)
}

// Registers of the expected longs: a and b are the longs 20 and 21 of the
// cog, subr the long 11, as in the DAT-PASM corpus case encodings.
const (
	regA = 0x14
	regB = 0x15
	subr = 0x0B
	par  = 0x1F0
)

// Each instruction form, with each kind of code, assembles to the long the
// reference assembler wrote for the same line (DAT-PASM/encodings,
// top.binary.GOLD, the 20 instructions in order).
func TestForms(t *testing.T) {
	always := uint8(symbols.CondAlways)
	ds := func(name string, cond uint8, d, s int32, imm bool, effects ...isa.Effect) uint32 {
		w := isa.Word(code(t, name), cond)
		if imm {
			w |= isa.Immediate
		}
		w = isa.SetS(isa.SetD(w, d), s)
		for _, e := range effects {
			w = isa.Apply(w, e)
		}
		return w
	}
	hubop := func(name string, d int32, effects ...isa.Effect) uint32 {
		w := isa.SetD(isa.Word(code(t, name), always), d)
		for _, e := range effects {
			w = isa.Apply(w, e)
		}
		return w
	}
	for _, tc := range []struct {
		line string
		got  uint32
		want uint32
	}{
		{"mov a, b", ds("MOV", always, regA, regB, false), 0xA0BC2815},
		{"if_z mov a, #5 wz,wc", ds("MOV", symbols.CondZ, regA, 5, true, isa.WZ, isa.WC), 0xA3E82805},
		{"and a, b", ds("AND", always, regA, regB, false), 0x60BC2815},
		{"or a, b nr", ds("OR", always, regA, regB, false, isa.NR), 0x683C2815},
		{"waitcnt a, #1", ds("WAITCNT", always, regA, 1, true), 0xF8FC2801},
		{"cogid a", hubop("COGID", regA), 0x0CFC2801},
		{"cogstop a wc", hubop("COGSTOP", regA, isa.WC), 0x0D7C2803},
		{"clkset a", hubop("CLKSET", regA), 0x0C7C2800},
		{"jmp a", isa.SetS(isa.Word(code(t, "JMP"), always), regA), 0x5C3C0014},
		{"jmp #subr", isa.SetS(isa.Word(code(t, "JMP"), always)|isa.Immediate, subr), 0x5C7C000B},
		{"call #subr", isa.CallFields(isa.Word(code(t, "CALL"), always), subr<<2, 0x0C<<2), 0x5CFC180B},
		{"add a, b wr,nr", ds("ADD", always, regA, regB, false, isa.WR, isa.NR), 0x803C2815},
		{"ret wz", isa.Apply(isa.Word(code(t, "RET"), always), isa.WZ), 0x5E7C0000},
		{"rdlong a, b", ds("RDLONG", always, regA, regB, false), 0x08BC2815},
		{"wrbyte a, #3", ds("WRBYTE", always, regA, 3, true), 0x007C2803},
		{"hubop a, #4", ds("HUBOP", always, regA, 4, true), 0x0C7C2804},
		{"mov a, par", ds("MOV", always, regA, par, false), 0xA0BC29F0},
		{"mov a, #$", ds("MOV", always, regA, 0x11, true), 0xA0FC2811},
		{"mov a, $", ds("MOV", always, regA, 0x12, false), 0xA0BC2812},
		{"if_never mov a, b", ds("MOV", symbols.CondNever, regA, regB, false), 0xA0802815},
	} {
		if tc.got != tc.want {
			t.Errorf("%s = $%08X, want $%08X", tc.line, tc.got, tc.want)
		}
	}
}

// Each code's form: the hub operations by their flag, and the three forms of
// JMPRET by their codes. JMPRET itself, whose instruction field is JMP's, is
// an instruction of two operands.
func TestFormOf(t *testing.T) {
	for _, tc := range []struct {
		name string
		want isa.Form
	}{
		{"CLKSET", isa.HubOp}, {"COGID", isa.HubOp}, {"COGINIT", isa.HubOp}, {"COGSTOP", isa.HubOp},
		{"LOCKNEW", isa.HubOp}, {"LOCKRET", isa.HubOp}, {"LOCKSET", isa.HubOp}, {"LOCKCLR", isa.HubOp},
		{"CALL", isa.Call}, {"RET", isa.Ret}, {"JMP", isa.Jmp},
		{"JMPRET", isa.DestSource}, {"HUBOP", isa.DestSource}, {"MOV", isa.DestSource},
		{"WAITCNT", isa.DestSource}, {"AND", isa.DestSource}, {"TEST", isa.DestSource},
	} {
		if got := isa.FormOf(code(t, tc.name)); got != tc.want {
			t.Errorf("FormOf(%s) = %d, want %d", tc.name, got, tc.want)
		}
	}
}

// The flags above the instruction field are shifted out of the long: a
// default write is the R bit, and WAITCNT's code, $3E with the write flag,
// leaves the field $3E. Each hub operation is HUBOP with its operation as an
// immediate source.
func TestWordWrap(t *testing.T) {
	always := uint8(symbols.CondAlways)
	if got := isa.Word(0x3E+isa.WritesResult, always); got != 0xF8BC0000 {
		t.Errorf("WAITCNT = $%08X, want $F8BC0000", got)
	}
	for op := range uint8(8) {
		got := isa.Word(isa.System|op, always)
		if got>>26 != 0x03 || got&isa.Immediate == 0 || got&0x1FF != uint32(op) {
			t.Errorf("hub operation %d = $%08X", op, got)
		}
	}
	// CALL, RET and JMP share JMPRET's field; only CALL writes.
	for _, name := range []string{"CALL", "RET", "JMP", "JMPRET"} {
		if got := isa.Word(code(t, name), always) >> 26; got != 0x17 {
			t.Errorf("%s field $%02X, want $17", name, got)
		}
	}
}

// A negative operand, which the assembler refuses before it gets here (ledger
// entry 21), is ORed in with its sign bits: #-1 sets every bit of the long,
// #-2 every bit but the lowest.
func TestNegativeOperands(t *testing.T) {
	base := isa.SetD(isa.Word(code(t, "MOV"), symbols.CondAlways)|isa.Immediate, 2)
	if got := isa.SetS(base, -1); got != 0xFFFFFFFF {
		t.Errorf("mov $2, #-1 = $%08X, want $FFFFFFFF", got)
	}
	if got := isa.SetS(base, -2); got != 0xFFFFFFFE {
		t.Errorf("mov $2, #-2 = $%08X, want $FFFFFFFE", got)
	}
	if got := isa.SetD(0, -1); got != 0xFFFFFE00 {
		t.Errorf("destination -1 = $%08X, want $FFFFFE00", got)
	}
}

// Of WR and NR the later wins; WZ and WC only set their bits. The memory
// instructions are the six of fields 0 to 2.
func TestEffects(t *testing.T) {
	w := isa.Word(code(t, "TEST"), symbols.CondAlways)
	if isa.Apply(isa.Apply(w, isa.WR), isa.NR)&(1<<23) != 0 {
		t.Error("wr, nr writes")
	}
	if isa.Apply(isa.Apply(w, isa.NR), isa.WR)&(1<<23) == 0 {
		t.Error("nr, wr does not write")
	}
	if got := isa.Apply(isa.Apply(w, isa.WZ), isa.WC) &^ w; got != 3<<24 {
		t.Errorf("wz, wc set $%08X, want $03000000", got)
	}
	for _, tc := range []struct {
		name   string
		memory bool
	}{
		{"WRBYTE", true}, {"RDBYTE", true}, {"WRWORD", true}, {"RDWORD", true}, {"WRLONG", true}, {"RDLONG", true},
		{"HUBOP", false}, {"COGID", false}, {"MOV", false},
	} {
		if got := isa.IsMemory(isa.Word(code(t, tc.name), symbols.CondAlways)); got != tc.memory {
			t.Errorf("IsMemory(%s) = %v", tc.name, got)
		}
	}
	if !isa.WR.SetsWrite() || !isa.NR.SetsWrite() || isa.WZ.SetsWrite() || isa.WC.SetsWrite() {
		t.Error("SetsWrite")
	}
}

// A CALL keeps the low 11 bits of each byte address.
func TestCallFields(t *testing.T) {
	if got := isa.CallFields(0, 0x800+0x10, 0x14); got != 0x5<<9|0x4 {
		t.Errorf("CallFields = $%08X", got)
	}
}
