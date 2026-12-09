package symbols

import (
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// opcodePacked is the oracle for the operator table: each row's value as
// PNut-TS 1.55.13 computes it (setOpcodeValue in src/classes/parseUtils.ts,
// evaluated over the reference's own table). pnut-ts --regression element
// reports the same values for every operator symbol, measured.
var opcodePacked = [...]struct {
	code Opcode
	want uint32
}{
	{OcBitnot, 0x0C780000},
	{OcNeg, 0x1C790001},
	{OcFneg, 0x54AE0002},
	{OcAbs, 0x1C7A0003},
	{OcFabs, 0x54B00004},
	{OcEncod, 0x0C7B0005},
	{OcDecod, 0x0C7C0006},
	{OcBmask, 0x0C7D0007},
	{OcOnes, 0x0C7E0008},
	{OcSqrt, 0x0C7F0009},
	{OcFsqrt, 0x54D4000A},
	{OcQlog, 0x0C80000B},
	{OcQexp, 0x0C81000C},
	{OcLog2, 0x54C8000D},
	{OcLog10, 0x54CA000E},
	{OcLog, 0x54CC000F},
	{OcExp2, 0x54CE0010},
	{OcExp10, 0x54D00011},
	{OcExp, 0x54D20012},
	{OcShr, 0x0A820113},
	{OcShl, 0x0A830114},
	{OcSar, 0x0A840115},
	{OcRor, 0x0A850116},
	{OcRol, 0x0A860117},
	{OcRev, 0x0A870118},
	{OcZerox, 0x0A880119},
	{OcSignx, 0x0A89011A},
	{OcBitand, 0x0A8F021B},
	{OcBitxor, 0x0A90031C},
	{OcBitor, 0x0A91041D},
	{OcMul, 0x1A96051E},
	{OcFmul, 0x52C2051F},
	{OcDiv, 0x1A970520},
	{OcFdiv, 0x52C40521},
	{OcDivu, 0x0A980522},
	{OcRem, 0x0A990523},
	{OcRemu, 0x0A9A0524},
	{OcSca, 0x0A9B0525},
	{OcScas, 0x0A9C0526},
	{OcFrac, 0x0A9D0527},
	{OcAdd, 0x1A8A0628},
	{OcFadd, 0x52BE0629},
	{OcSub, 0x1A8B062A},
	{OcFsub, 0x52C0062B},
	{OcPow, 0x52C6062C},
	{OcFge, 0x1A92072D},
	{OcFle, 0x1A93072E},
	{OcAddbits, 0x0A94082F},
	{OcAddpins, 0x0A950830},
	{OcLt, 0x126C0931},
	{OcFlt, 0x52B20932},
	{OcLtu, 0x026D0933},
	{OcLte, 0x126E0934},
	{OcFlte, 0x52BA0935},
	{OcLteu, 0x026F0936},
	{OcE, 0x12700937},
	{OcFe, 0x52B80938},
	{OcNe, 0x12710939},
	{OcFne, 0x52B6093A},
	{OcGte, 0x1272093B},
	{OcFgte, 0x52BC093C},
	{OcGteu, 0x0273093D},
	{OcGt, 0x1274093E},
	{OcFgt, 0x52B4093F},
	{OcGtu, 0x02750940},
	{OcLtegt, 0x12760941},
	{OcLognot, 0x2C770A42},
	{OcLognotName, 0x0C770A42},
	{OcLogand, 0x2A8C0B43},
	{OcLogandName, 0x0A8C0B43},
	{OcLogxor, 0x2A8D0C44},
	{OcLogxorName, 0x0A8D0C44},
	{OcLogor, 0x2A8E0D45},
	{OcLogorName, 0x0A8E0D45},
	{OcTernary, 0x09000E46},
}

// TestOpcodeValues recomputes every packed operator value from its fields
// and holds it to the oracle, and checks that the fields come back out of
// the packed value unchanged.
func TestOpcodeValues(t *testing.T) {
	if len(opcodePacked) != int(opcodeCount) {
		t.Fatalf("oracle has %d rows, the table %d", len(opcodePacked), opcodeCount)
	}
	for i, row := range opcodePacked {
		if row.code != Opcode(i) {
			t.Fatalf("oracle row %d is opcode %d: the rows must follow the table order", i, row.code)
		}
		if got := row.code.Value(); got != row.want {
			t.Errorf("opcode %d (%s) packs to %#08x, want %#08x", row.code, row.code.Info().Op, got, row.want)
		}
		if got := UnpackOp(row.want); got != row.code.Info() {
			t.Errorf("UnpackOp(%#08x) = %+v, want %+v", row.want, got, row.code.Info())
		}
	}
}

// TestPackFields moves each field alone, so a field packed into the wrong
// bits fails by name.
func TestPackFields(t *testing.T) {
	tests := []struct {
		name string
		info OpInfo
		want uint32
	}{
		{"op", OpInfo{Op: spin2.OpTernary}, 0x46},
		{"prec", OpInfo{Prec: 14}, 0x0E00},
		{"bytecode", OpInfo{ByteCode: 0xFF}, 0x00FF0000},
		{"ternary", OpInfo{Ternary: true}, 1 << 24},
		{"binary", OpInfo{Binary: true}, 1 << 25},
		{"unary", OpInfo{Unary: true}, 1 << 26},
		{"assign", OpInfo{Assign: true}, 1 << 27},
		{"float", OpInfo{Float: true}, 1 << 28},
		{"alias", OpInfo{Alias: true}, 1 << 29},
		{"hub", OpInfo{Hub: true}, 1 << 30},
	}
	for _, tt := range tests {
		if got := tt.info.Pack(); got != tt.want {
			t.Errorf("%s: Pack() = %#08x, want %#08x", tt.name, got, tt.want)
		}
		if got := UnpackOp(tt.want); got != tt.info {
			t.Errorf("%s: UnpackOp(%#08x) = %+v, want %+v", tt.name, tt.want, got, tt.info)
		}
	}
}
