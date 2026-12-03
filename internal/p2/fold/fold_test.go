package fold

import (
	"errors"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/pfloat"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// conSource is a CON block whose constants exercise counts of 32 and above
// and the float forms; pnut-ts writes a listing only for a program with a
// DAT block or a method, hence the DAT. The rows marked con:NAME below hold
// the values of these CON symbol lines of the listing pnut-ts 1.55.12 writes
// for it (pnut-ts -l):
//
//	TYPE: CON_INT           VALUE: C0000000          NAME: SAR33
//	TYPE: CON_INT           VALUE: 80000000          NAME: SAR32
//	TYPE: CON_INT           VALUE: C3B2A190          NAME: ROR33
//	TYPE: CON_INT           VALUE: 87654321          NAME: ROR32
//	TYPE: CON_INT           VALUE: 76543218          NAME: ROL36
//	TYPE: CON_INT           VALUE: 00FFFF00          NAME: SHR40
//	TYPE: CON_INT           VALUE: 00000002          NAME: SHL33
//	TYPE: CON_INT           VALUE: 0000000A          NAME: REV35
//	TYPE: CON_INT           VALUE: FFFFFFFF          NAME: ZX63
//	TYPE: CON_INT           VALUE: FFFFFF80          NAME: SX39
//	TYPE: CON_INT           VALUE: 00000001          NAME: DECOD32
//	TYPE: CON_INT           VALUE: 00000003          NAME: BMASK33
//	TYPE: CON_INT           VALUE: FFFFFFFD          NAME: NEG7DIV2
//	TYPE: CON_INT           VALUE: 80000000          NAME: MINDIV
//	TYPE: CON_INT           VALUE: FFFFFFFF          NAME: REMNEG
//	TYPE: CON_INT           VALUE: FFFFFFFF          NAME: SCASN
//	TYPE: CON_INT           VALUE: 55555555          NAME: FRAC13
//	TYPE: CON_FLOAT         VALUE: 3F800000          NAME: FLT_LT
//	TYPE: CON_FLOAT         VALUE: BF800000          NAME: FLT_CMP
//	TYPE: CON_FLOAT         VALUE: FFFFFFFF          NAME: FLT_FLT
//	TYPE: CON_INT           VALUE: 00000003          NAME: FADDINT
//	TYPE: CON_FLOAT         VALUE: 3FC00000          NAME: ABSF
const conSource = `CON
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

DAT
  long 0
`

const (
	one   = 0x3F800000 // 1.0
	two   = 0x40000000 // 2.0
	m1p5  = 0xBFC00000 // -1.5
	flt   = true
	noFlt = false
)

type row struct {
	src   string // where the expected value comes from
	op    spin2.Op
	a, b  uint32
	float bool
	want  uint32
}

// rows marked resolv:N are line [N] of the resolver report pnut-ts writes,
// testdata/p2/SHORT/resolverTESTs/dumpTables.resolv.GOLD.
var rows = []row{
	{"resolv:001", spin2.OpBitnot, 0x00000000, 0, noFlt, 0xFFFFFFFF},
	{"resolv:004", spin2.OpNeg, 0x3F800000, 0, flt, 0xBF800000},
	{"resolv:007", spin2.OpNeg, 0x00000001, 0, noFlt, 0xFFFFFFFF},
	{"resolv:008", spin2.OpNeg, 0x80000000, 0, noFlt, 0x80000000},
	{"resolv:009", spin2.OpFneg, 0x3F800000, 0, noFlt, 0xBF800000},
	{"resolv:012", spin2.OpAbs, 0xBF800000, 0, flt, 0x3F800000},
	{"resolv:013", spin2.OpAbs, 0xFFFFFFFF, 0, noFlt, 0x00000001},
	{"resolv:015", spin2.OpAbs, 0x80000000, 0, noFlt, 0x80000000},
	{"resolv:017", spin2.OpFabs, 0xBF800000, 0, flt, 0x3F800000},
	{"resolv:018", spin2.OpEncod, 0x00000000, 0, noFlt, 0x00000000},
	{"resolv:020", spin2.OpEncod, 0x00010000, 0, noFlt, 0x00000010},
	{"resolv:021", spin2.OpEncod, 0x80000000, 0, noFlt, 0x0000001F},
	{"resolv:022", spin2.OpDecod, 0xF0000000, 0, noFlt, 0x00000001},
	{"resolv:023", spin2.OpDecod, 0x0FFFFFEC, 0, noFlt, 0x00001000},
	{"resolv:025", spin2.OpBmask, 0x00000000, 0, noFlt, 0x00000001},
	{"resolv:027", spin2.OpBmask, 0xF00000FF, 0, noFlt, 0xFFFFFFFF},
	{"resolv:030", spin2.OpOnes, 0x12345678, 0, noFlt, 0x0000000D},
	{"resolv:032", spin2.OpSqrt, 0x12345678, 0, noFlt, 0x00004444},
	{"resolv:033", spin2.OpSqrt, 0xFFFFFFFF, 0, noFlt, 0x0000FFFF},
	{"resolv:034", spin2.OpFsqrt, 0x49742400, 0, noFlt, 0x447A0000},
	{"resolv:038", spin2.OpQlog, 0x0001E5E0, 0, noFlt, 0x87654187},
	{"resolv:041", spin2.OpQexp, 0x87654321, 0, noFlt, 0x0001E5E0},

	// Counts and bit numbers above 31 use their low five bits.
	{"resolv:044", spin2.OpShr, 0xFFFFFFFF, 0xFFFFFFFF, noFlt, 0x00000001},
	{"resolv:045", spin2.OpShl, 0xFFFFFFFF, 0xFFFFFFFF, noFlt, 0x80000000},
	{"resolv:046", spin2.OpShl, 0x00000001, 0x000F0010, noFlt, 0x00010000},
	{"resolv:047", spin2.OpSar, 0x80000000, 0xFFFFFFFF, noFlt, 0xFFFFFFFF},
	{"resolv:048", spin2.OpSar, 0x7FFFFFFF, 0xF000000F, noFlt, 0x0000FFFF},
	{"resolv:049", spin2.OpRor, 0x87654321, 0xFFFFFFFF, noFlt, 0x0ECA8643},
	{"resolv:050", spin2.OpRor, 0x87654321, 0x80000010, noFlt, 0x43218765},
	{"resolv:051", spin2.OpRol, 0x87654321, 0xFFFFFFFF, noFlt, 0xC3B2A190},
	{"resolv:052", spin2.OpRol, 0x87654321, 0x80000008, noFlt, 0x65432187},
	{"resolv:053", spin2.OpRev, 0x87654321, 0xFFFFFFF0, noFlt, 0x00010985},
	{"resolv:054", spin2.OpRev, 0x0000000F, 0x00000000, noFlt, 0x00000001},
	{"resolv:055", spin2.OpZerox, 0x87654321, 0x00F00010, noFlt, 0x00014321},
	{"resolv:057", spin2.OpSignx, 0x87654321, 0x00F00010, noFlt, 0xFFFF4321},
	{"resolv:058", spin2.OpSignx, 0x0000000A, 0xFFFFFFE3, noFlt, 0xFFFFFFFA},
	{"resolv:059", spin2.OpSignx, 0x00000007, 0xFFFFFFE3, noFlt, 0x00000007},
	{"con:SAR33", spin2.OpSar, 0x80000000, 33, noFlt, 0xC0000000},
	{"con:SAR32", spin2.OpSar, 0x80000000, 32, noFlt, 0x80000000},
	{"con:ROR33", spin2.OpRor, 0x87654321, 33, noFlt, 0xC3B2A190},
	{"con:ROR32", spin2.OpRor, 0x87654321, 32, noFlt, 0x87654321},
	{"con:ROL36", spin2.OpRol, 0x87654321, 36, noFlt, 0x76543218},
	{"con:SHR40", spin2.OpShr, 0xFFFF0000, 40, noFlt, 0x00FFFF00},
	{"con:SHL33", spin2.OpShl, 1, 33, noFlt, 0x00000002},
	{"con:REV35", spin2.OpRev, 5, 35, noFlt, 0x0000000A},
	{"con:ZX63", spin2.OpZerox, 0xFFFFFFFF, 63, noFlt, 0xFFFFFFFF},
	{"con:SX39", spin2.OpSignx, 0x80, 39, noFlt, 0xFFFFFF80},
	{"con:DECOD32", spin2.OpDecod, 32, 0, noFlt, 0x00000001},
	{"con:BMASK33", spin2.OpBmask, 33, 0, noFlt, 0x00000003},

	{"resolv:060", spin2.OpBitand, 0xF000F000, 0x87654321, noFlt, 0x80004000},
	{"resolv:062", spin2.OpBitxor, 0xF000FF00, 0x87654321, noFlt, 0x7765BC21},
	{"resolv:065", spin2.OpBitor, 0x87654321, 0xF0F0F0F0, noFlt, 0xF7F5F3F1},
	{"resolv:066", spin2.OpMul, 0x788DBF9A, 0x3F800000, flt, 0x788DBF9A},
	{"resolv:068", spin2.OpMul, 0x12345678, 0x87654321, noFlt, 0x70B88D78},
	{"resolv:069", spin2.OpFmul, 0x7DCCA14B, 0xC1200000, noFlt, 0xFF7FC99E},
	{"resolv:070", spin2.OpDiv, 0x7DCCA14B, 0xBDCCCCCD, flt, 0xFF7FC99E},
	{"resolv:072", spin2.OpDiv, 0x40000000, 0x00010000, noFlt, 0x00004000},
	{"resolv:073", spin2.OpFdiv, 0xC1C80000, 0x40E00000, noFlt, 0xC0649249},
	{"con:NEG7DIV2", spin2.OpDiv, 0xFFFFFFF9, 2, noFlt, 0xFFFFFFFD},
	{"con:MINDIV", spin2.OpDiv, 0x80000000, 0xFFFFFFFF, noFlt, 0x80000000},
	{"resolv:074", spin2.OpDivu, 0xF8000000, 0x00000003, noFlt, 0x52AAAAAA},
	{"resolv:076", spin2.OpRem, 0x40000000, 0x0000000D, noFlt, 0x0000000C},
	{"con:REMNEG", spin2.OpRem, 0xFFFFFFF9, 2, noFlt, 0xFFFFFFFF},
	{"resolv:079", spin2.OpRemu, 0xFFFFFFFE, 0xFFFFFFFF, noFlt, 0xFFFFFFFE},
	{"resolv:080", spin2.OpSca, 0x80000000, 0xFFFFFFFF, noFlt, 0x7FFFFFFF},
	{"resolv:082", spin2.OpScas, 0x12345678, 0x87654321, noFlt, 0xDDB1DA35},
	{"con:SCASN", spin2.OpScas, 3, 0xFFFFFFFC, noFlt, 0xFFFFFFFF},
	{"resolv:084", spin2.OpFrac, 0x80000000, 0x90000000, noFlt, 0xE38E38E3},
	{"con:FRAC13", spin2.OpFrac, 1, 3, noFlt, 0x55555555},
	{"resolv:088", spin2.OpAdd, 0xFFFFFFFC, 0x00000010, noFlt, 0x0000000C},
	{"resolv:089", spin2.OpFadd, 0x3F800000, 0x3F800000, noFlt, 0x40000000},
	{"con:FADDINT", spin2.OpFadd, 1, 2, noFlt, 0x00000003},
	{"resolv:090", spin2.OpSub, 0x42C80000, 0x42C60000, flt, 0x3F800000},
	{"resolv:092", spin2.OpSub, 0xFFFFFFF8, 0xFFFFFFF0, noFlt, 0x00000008},
	{"resolv:093", spin2.OpFsub, 0x49742400, 0x4479C000, noFlt, 0x4973E590},
	{"resolv:094", spin2.OpFge, 0x4479C000, 0x49742400, flt, 0x49742400},
	{"resolv:096", spin2.OpFge, 0xFFFFFFF0, 0x00000004, noFlt, 0x00000004},
	{"resolv:098", spin2.OpFle, 0x41A00000, 0x41200000, flt, 0x41200000},
	{"resolv:101", spin2.OpFle, 0xFF000000, 0xFFFFFF00, noFlt, 0xFF000000},
	{"resolv:102", spin2.OpAddbits, 0xFFFFFFF1, 0xFFFFFFF1, noFlt, 0x00000231},
	{"resolv:104", spin2.OpAddpins, 0xFFFFFFE1, 0xFFFFFFF1, noFlt, 0x00000461},

	// Comparisons: as integers true is -1, as floats 1.0; the float-only
	// forms give -1.
	{"resolv:107", spin2.OpLt, one, two, flt, one},
	{"con:FLT_LT", spin2.OpLt, one, two, flt, one},
	{"resolv:110", spin2.OpLt, 1, 2, noFlt, 0xFFFFFFFF},
	{"resolv:113", spin2.OpFlt, one, two, noFlt, 0xFFFFFFFF},
	{"con:FLT_FLT", spin2.OpFlt, one, two, flt, 0xFFFFFFFF},
	{"resolv:116", spin2.OpLtu, 0x00000000, 0x80000000, noFlt, 0xFFFFFFFF},
	{"resolv:118", spin2.OpLte, one, one, flt, one},
	{"resolv:125", spin2.OpFlte, one, two, noFlt, 0xFFFFFFFF},
	{"resolv:128", spin2.OpLteu, 0xF0000000, 0xFF000000, noFlt, 0xFFFFFFFF},
	{"resolv:130", spin2.OpE, one, one, flt, one},
	{"resolv:133", spin2.OpE, 1, 1, noFlt, 0xFFFFFFFF},
	{"resolv:136", spin2.OpFe, one, one, noFlt, 0xFFFFFFFF},
	{"resolv:140", spin2.OpNe, one, two, flt, one},
	{"resolv:143", spin2.OpNe, 1, 2, noFlt, 0xFFFFFFFF},
	{"resolv:147", spin2.OpFne, two, one, noFlt, 0xFFFFFFFF},
	{"resolv:150", spin2.OpGte, two, one, flt, one},
	{"resolv:152", spin2.OpGte, 1, 2, noFlt, 0x00000000},
	{"resolv:156", spin2.OpFgte, two, one, noFlt, 0xFFFFFFFF},
	{"resolv:158", spin2.OpGteu, 0x80000000, 0x00000000, noFlt, 0xFFFFFFFF},
	{"resolv:162", spin2.OpGt, two, one, flt, one},
	{"resolv:165", spin2.OpGt, 2, 1, noFlt, 0xFFFFFFFF},
	{"resolv:168", spin2.OpFgt, two, one, noFlt, 0xFFFFFFFF},
	{"resolv:171", spin2.OpGtu, 0x80000000, 0x7FFFFFFF, noFlt, 0xFFFFFFFF},
	{"resolv:172", spin2.OpLtegt, 0xBF800000, one, flt, 0xBF800000},
	{"resolv:173", spin2.OpLtegt, one, one, flt, 0x00000000},
	{"resolv:174", spin2.OpLtegt, one, 0xBF800000, flt, one},
	{"con:FLT_CMP", spin2.OpLtegt, one, two, flt, 0xBF800000},
	{"resolv:175", spin2.OpLtegt, 0xFFFFFFFF, 1, noFlt, 0xFFFFFFFF},
	{"resolv:176", spin2.OpLtegt, 1, 1, noFlt, 0x00000000},
	{"resolv:177", spin2.OpLtegt, 1, 0xFFFFFFFF, noFlt, 0x00000001},
	{"con:ABSF", spin2.OpAbs, m1p5, 0, flt, 0x3FC00000},

	{"resolv:178", spin2.OpLognot, 1, 0, noFlt, 0x00000000},
	{"resolv:179", spin2.OpLognot, 0, 0, noFlt, 0xFFFFFFFF},
	{"resolv:180", spin2.OpLogand, 1, 0, noFlt, 0x00000000},
	{"resolv:181", spin2.OpLogand, 1, 1, noFlt, 0xFFFFFFFF},
	{"resolv:182", spin2.OpLogxor, 1, 1, noFlt, 0x00000000},
	{"resolv:183", spin2.OpLogxor, 0, 1, noFlt, 0xFFFFFFFF},
	{"resolv:184", spin2.OpLogor, 0, 0, noFlt, 0x00000000},
	{"resolv:185", spin2.OpLogor, 0, 1, noFlt, 0xFFFFFFFF},
}

func TestFold(t *testing.T) {
	for _, r := range rows {
		if name, ok := strings.CutPrefix(r.src, "con:"); ok && !strings.Contains(conSource, "\n  "+name+" = ") {
			t.Errorf("%s: conSource defines no %s", r.src, name)
		}
		got, err := Fold(r.op, r.a, r.b, r.float)
		if err != nil || got != r.want {
			t.Errorf("%s: Fold(%v, %#08x, %#08x, %v) = %#08x, %v; want %#08x",
				r.src, r.op, r.a, r.b, r.float, got, err, r.want)
		}
	}
}

// floatBits is a float literal's bits as the compiler scans them.
func floatBits(t *testing.T, text string) uint32 {
	t.Helper()
	v, _, err := pfloat.Scan(text)
	if err != nil {
		t.Fatalf("pfloat.Scan(%q): %v", text, err)
	}
	return v
}

// TestFoldErrors pins the error each failing operation gives. Each case is
// a CON line pnut-ts 1.55.12 reports with the text given here, the (mNNN)
// suffix included; the cases named gen_err_* are EXCEPT-tests sources.
// The last is the one operation the folder has no rule for.
func TestFoldErrors(t *testing.T) {
	big := floatBits(t, "3.0e38")
	e30 := floatBits(t, "1.0e30")
	e38 := floatBits(t, "1.0e38")
	for _, c := range []struct {
		src   string
		op    spin2.Op
		a, b  uint32
		float bool
		want  error
	}{
		{"gen_err_c_dbz_m145: 1 / 0", spin2.OpDiv, 1, 0, noFlt, errtext.DivideByZeroDiv},
		{"gen_err_c_dbz_m141: 1 +/ 0", spin2.OpDivu, 1, 0, noFlt, errtext.DivideByZeroDivu},
		{"gen_err_c_dbz_m142: 1 // 0", spin2.OpRem, 1, 0, noFlt, errtext.DivideByZeroRem},
		{"gen_err_c_dbz_m143: 1 +// 0", spin2.OpRemu, 1, 0, noFlt, errtext.DivideByZeroRemu},
		{"gen_err_c_dbz_m144: 1 FRAC 0", spin2.OpFrac, 1, 0, noFlt, errtext.DivideByZeroFrac},
		{"gen_err_c_divo: 5 FRAC 3", spin2.OpFrac, 5, 3, noFlt, errtext.DivisionOverflow},
		{"gen_err_c_fpo_m342: 1.0e30 *. 1.0e30", spin2.OpFmul, e30, e30, noFlt, errtext.FloatOverflowResult},
		{"float 1.0 / 0.0", spin2.OpDiv, one, 0, flt, errtext.FloatOverflowResult},
		{"gen_err_c_fpo_fge: 3.0e38 #> -3.0e38", spin2.OpFge, big, big | 0x80000000, flt, errtext.FloatOverflowResult},
		{"gen_err_c_fpo_m343: 3.0e38 >. -3.0e38", spin2.OpFgt, big, big | 0x80000000, noFlt, errtext.FloatOverflowCompare},
		{"float 3.0e38 == -3.0e38", spin2.OpE, big, big | 0x80000000, flt, errtext.FloatOverflowCompare},
		{"float 3.0e38 <=> -3.0e38", spin2.OpLtegt, big, big | 0x80000000, flt, errtext.FloatOverflowCompare},
		{"gen_err_c_fpo_pow: 1.0e30 POW 1.0e38", spin2.OpPow, e30, e38, noFlt, pfloat.ErrOverflow},
		{"gen_err_c_fpcmbp_sqrt: FSQRT -1.0", spin2.OpFsqrt, one | 0x80000000, 0, noFlt, pfloat.ErrNotPositive},
		{"? : is not the folder's", spin2.OpTernary, 1, 2, noFlt, errtext.OperationNotImplemented},
	} {
		_, err := Fold(c.op, c.a, c.b, c.float)
		if !errors.Is(err, c.want) || err.Error() != c.want.Error() {
			t.Errorf("%s: error %v, want %q", c.src, err, c.want)
		}
	}
}
