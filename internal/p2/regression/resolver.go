package regression

import (
	"fmt"
	"strings"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
	"github.com/ironsheep/PNut-Fusion/internal/p2/fold"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// failed is the result the resolver report shows for an operation that
// raised an error.
const failed = 0xDEADF00D

// ResolverReport is the resolver report: the result of each operation of a
// fixed list folded as a constant, one line each, under a header carrying
// the date of the run as MM/DD/YYYY. A line shows the operands, the
// operation, "flt" when it is folded in a float expression, and the result.
func ResolverReport(run time.Time) []byte {
	var b strings.Builder
	b.WriteString("' Report for resolver testing\n")
	b.WriteString("' Run: " + run.Format("01/02/2006") + "\n#\n")
	b.WriteString(rule)
	for i, v := range resolverVectors {
		r, err := fold.Fold(v.op, v.a, v.b, v.float)
		if err != nil {
			r = failed
		}
		mark := "     "
		if v.float {
			mark = " flt "
		}
		fmt.Fprintf(&b, "[%03d] 0x%08X, 0x%08X, %-13s%s = 0x%08X\n", i+1, v.a, v.b, v.op, mark, r)
	}
	b.WriteString(rule)
	return []byte(b.String())
}

// ResolverName is the name of the resolver report of the file called base
// in folder dir: the file's name without ".spin2", and ".resolv", in the
// same folder. Only a lower-case ".spin2" is removed.
func ResolverName(dir, base string) string {
	return jsstr.Join(dir, jsstr.Base(base, ".spin2")+".resolv")
}

// vector is an operation of the resolver report.
type vector struct {
	op    spin2.Op
	a, b  uint32
	float bool
}

const (
	flt = true
	nof = false
)

// resolverVectors are the operations of the resolver report, in its order.
var resolverVectors = []vector{
	{spin2.OpBitnot, 0x00000000, 0x00000000, nof},
	{spin2.OpBitnot, 0x12345678, 0x00000000, nof},
	{spin2.OpBitnot, 0xFFFFFFFF, 0x00000000, nof},
	{spin2.OpNeg, 0x3F800000, 0x00000000, flt},
	{spin2.OpNeg, 0xBF800000, 0x00000000, flt},
	{spin2.OpNeg, 0x00000000, 0x00000000, nof},
	{spin2.OpNeg, 0x00000001, 0x00000000, nof},
	{spin2.OpNeg, 0x80000000, 0x00000000, nof},
	{spin2.OpFneg, 0x3F800000, 0x00000000, nof},
	{spin2.OpFneg, 0xBF800000, 0x00000000, nof},
	{spin2.OpAbs, 0x3F800000, 0x00000000, flt},
	{spin2.OpAbs, 0xBF800000, 0x00000000, flt},
	{spin2.OpAbs, 0xFFFFFFFF, 0x00000000, nof},
	{spin2.OpAbs, 0x00000001, 0x00000000, nof},
	{spin2.OpAbs, 0x80000000, 0x00000000, nof},
	{spin2.OpFabs, 0x3F800000, 0x00000000, flt},
	{spin2.OpFabs, 0xBF800000, 0x00000000, flt},
	{spin2.OpEncod, 0x00000000, 0x00000000, nof},
	{spin2.OpEncod, 0x00000001, 0x00000000, nof},
	{spin2.OpEncod, 0x00010000, 0x00000000, nof},
	{spin2.OpEncod, 0x80000000, 0x00000000, nof},
	{spin2.OpDecod, 0xF0000000, 0x00000000, nof},
	{spin2.OpDecod, 0x0FFFFFEC, 0x00000000, nof},
	{spin2.OpDecod, 0x0000001F, 0x00000000, nof},
	{spin2.OpBmask, 0x00000000, 0x00000000, nof},
	{spin2.OpBmask, 0x0FFFFFEC, 0x00000000, nof},
	{spin2.OpBmask, 0xF00000FF, 0x00000000, nof},
	{spin2.OpOnes, 0x00000000, 0x00000000, nof},
	{spin2.OpOnes, 0x00100000, 0x00000000, nof},
	{spin2.OpOnes, 0x12345678, 0x00000000, nof},
	{spin2.OpSqrt, 0x00000000, 0x00000000, nof},
	{spin2.OpSqrt, 0x12345678, 0x00000000, nof},
	{spin2.OpSqrt, 0xFFFFFFFF, 0x00000000, nof},
	{spin2.OpFsqrt, 0x49742400, 0x00000000, nof},
	{spin2.OpFsqrt, 0x3F800000, 0x00000000, nof},
	{spin2.OpQlog, 0x00000000, 0x00000000, nof},
	{spin2.OpQlog, 0x00000001, 0x00000000, nof},
	{spin2.OpQlog, 0x0001E5E0, 0x00000000, nof},
	{spin2.OpQlog, 0xFFFFFFFF, 0x00000000, nof},
	{spin2.OpQexp, 0x00000000, 0x00000000, nof},
	{spin2.OpQexp, 0x87654321, 0x00000000, nof},
	{spin2.OpQexp, 0xEDCBA987, 0x00000000, nof},
	{spin2.OpShr, 0x0000ABCD, 0x00000008, nof},
	{spin2.OpShr, 0xFFFFFFFF, 0xFFFFFFFF, nof},
	{spin2.OpShl, 0xFFFFFFFF, 0xFFFFFFFF, nof},
	{spin2.OpShl, 0x00000001, 0x000F0010, nof},
	{spin2.OpSar, 0x80000000, 0xFFFFFFFF, nof},
	{spin2.OpSar, 0x7FFFFFFF, 0xF000000F, nof},
	{spin2.OpRor, 0x87654321, 0xFFFFFFFF, nof},
	{spin2.OpRor, 0x87654321, 0x80000010, nof},
	{spin2.OpRol, 0x87654321, 0xFFFFFFFF, nof},
	{spin2.OpRol, 0x87654321, 0x80000008, nof},
	{spin2.OpRev, 0x87654321, 0xFFFFFFF0, nof},
	{spin2.OpRev, 0x0000000F, 0x00000000, nof},
	{spin2.OpZerox, 0x87654321, 0x00F00010, nof},
	{spin2.OpZerox, 0x80000000, 0xF000001F, nof},
	{spin2.OpSignx, 0x87654321, 0x00F00010, nof},
	{spin2.OpSignx, 0x0000000A, 0xFFFFFFE3, nof},
	{spin2.OpSignx, 0x00000007, 0xFFFFFFE3, nof},
	{spin2.OpBitand, 0xF000F000, 0x87654321, nof},
	{spin2.OpBitand, 0xAAAAAAAA, 0x5555AAAA, nof},
	{spin2.OpBitxor, 0xF000FF00, 0x87654321, nof},
	{spin2.OpBitxor, 0xAAAAAAAA, 0x5555AAAA, nof},
	{spin2.OpBitor, 0xAAAAAAAA, 0x55555555, nof},
	{spin2.OpBitor, 0x87654321, 0xF0F0F0F0, nof},
	{spin2.OpMul, 0x788DBF9A, 0x3F800000, flt},
	{spin2.OpMul, 0xFFFFFFFE, 0x00000100, nof},
	{spin2.OpMul, 0x12345678, 0x87654321, nof},
	{spin2.OpFmul, 0x7DCCA14B, 0xC1200000, nof},
	{spin2.OpDiv, 0x7DCCA14B, 0xBDCCCCCD, flt},
	{spin2.OpDiv, 0x00000064, 0x0000000A, nof},
	{spin2.OpDiv, 0x40000000, 0x00010000, nof},
	{spin2.OpFdiv, 0xC1C80000, 0x40E00000, nof},
	{spin2.OpDivu, 0xF8000000, 0x00000003, nof},
	{spin2.OpDivu, 0xFFFFFFFF, 0x3FFFFFFF, nof},
	{spin2.OpRem, 0x40000000, 0x0000000D, nof},
	{spin2.OpRem, 0x00001000, 0x00000100, nof},
	{spin2.OpRemu, 0xF8000000, 0x00000003, nof},
	{spin2.OpRemu, 0xFFFFFFFE, 0xFFFFFFFF, nof},
	{spin2.OpSca, 0x80000000, 0xFFFFFFFF, nof},
	{spin2.OpSca, 0x12345678, 0x87654321, nof},
	{spin2.OpScas, 0x12345678, 0x87654321, nof},
	{spin2.OpScas, 0x40000000, 0x12345678, nof},
	{spin2.OpFrac, 0x80000000, 0x90000000, nof},
	{spin2.OpFrac, 0x00000001, 0x00000003, nof},
	{spin2.OpAdd, 0x00000000, 0x00000000, flt},
	{spin2.OpAdd, 0x00000003, 0x00000004, nof},
	{spin2.OpAdd, 0xFFFFFFFC, 0x00000010, nof},
	{spin2.OpFadd, 0x3F800000, 0x3F800000, nof},
	{spin2.OpSub, 0x42C80000, 0x42C60000, flt},
	{spin2.OpSub, 0x00000100, 0x00000001, nof},
	{spin2.OpSub, 0xFFFFFFF8, 0xFFFFFFF0, nof},
	{spin2.OpFsub, 0x49742400, 0x4479C000, nof},
	{spin2.OpFge, 0x4479C000, 0x49742400, flt},
	{spin2.OpFge, 0x49742400, 0x4479C000, flt},
	{spin2.OpFge, 0xFFFFFFF0, 0x00000004, nof},
	{spin2.OpFge, 0x00000080, 0xFFFFF000, nof},
	{spin2.OpFle, 0x41A00000, 0x41200000, flt},
	{spin2.OpFle, 0x41200000, 0x41A00000, flt},
	{spin2.OpFle, 0xFFFFFF00, 0xFF000000, nof},
	{spin2.OpFle, 0xFF000000, 0xFFFFFF00, nof},
	{spin2.OpAddbits, 0xFFFFFFF1, 0xFFFFFFF1, nof},
	{spin2.OpAddbits, 0x00000008, 0x00000003, nof},
	{spin2.OpAddpins, 0xFFFFFFE1, 0xFFFFFFF1, nof},
	{spin2.OpAddpins, 0x00000038, 0x00000010, nof},
	{spin2.OpLt, 0x3F800000, 0x3F800000, flt},
	{spin2.OpLt, 0x3F800000, 0x40000000, flt},
	{spin2.OpLt, 0x40000000, 0x3F800000, flt},
	{spin2.OpLt, 0x00000001, 0x00000001, nof},
	{spin2.OpLt, 0x00000001, 0x00000002, nof},
	{spin2.OpLt, 0x00000002, 0x00000001, nof},
	{spin2.OpFlt, 0x3F800000, 0x3F800000, nof},
	{spin2.OpFlt, 0x3F800000, 0x40000000, nof},
	{spin2.OpFlt, 0x40000000, 0x3F800000, nof},
	{spin2.OpLtu, 0xFFFFFFFF, 0xFFFFFFFE, nof},
	{spin2.OpLtu, 0x00000000, 0x80000000, nof},
	{spin2.OpLtu, 0x80000000, 0x00000000, nof},
	{spin2.OpLte, 0x3F800000, 0x3F800000, flt},
	{spin2.OpLte, 0x3F800000, 0x40000000, flt},
	{spin2.OpLte, 0x40000000, 0x3F800000, flt},
	{spin2.OpLte, 0x00000001, 0x00000001, nof},
	{spin2.OpLte, 0x00000001, 0x00000002, nof},
	{spin2.OpLte, 0x00000002, 0x00000001, nof},
	{spin2.OpFlte, 0x3F800000, 0x3F800000, nof},
	{spin2.OpFlte, 0x3F800000, 0x40000000, nof},
	{spin2.OpFlte, 0x40000000, 0x3F800000, nof},
	{spin2.OpLteu, 0xF0000000, 0xF0000000, nof},
	{spin2.OpLteu, 0xF0000000, 0xFF000000, nof},
	{spin2.OpLteu, 0xF0000000, 0x00000000, nof},
	{spin2.OpE, 0x3F800000, 0x3F800000, flt},
	{spin2.OpE, 0x3F800000, 0x40000000, flt},
	{spin2.OpE, 0x40000000, 0x3F800000, flt},
	{spin2.OpE, 0x00000001, 0x00000001, nof},
	{spin2.OpE, 0x00000001, 0x00000002, nof},
	{spin2.OpE, 0x00000002, 0x00000001, nof},
	{spin2.OpFe, 0x3F800000, 0x3F800000, nof},
	{spin2.OpFe, 0x3F800000, 0x40000000, nof},
	{spin2.OpFe, 0x40000000, 0x3F800000, nof},
	{spin2.OpNe, 0x3F800000, 0x3F800000, flt},
	{spin2.OpNe, 0x3F800000, 0x40000000, flt},
	{spin2.OpNe, 0x40000000, 0x3F800000, flt},
	{spin2.OpNe, 0x00000001, 0x00000001, nof},
	{spin2.OpNe, 0x00000001, 0x00000002, nof},
	{spin2.OpNe, 0x00000002, 0x00000001, nof},
	{spin2.OpFne, 0x3F800000, 0x3F800000, nof},
	{spin2.OpFne, 0x3F800000, 0x40000000, nof},
	{spin2.OpFne, 0x40000000, 0x3F800000, nof},
	{spin2.OpGte, 0x3F800000, 0x3F800000, flt},
	{spin2.OpGte, 0x3F800000, 0x40000000, flt},
	{spin2.OpGte, 0x40000000, 0x3F800000, flt},
	{spin2.OpGte, 0x00000001, 0x00000001, nof},
	{spin2.OpGte, 0x00000001, 0x00000002, nof},
	{spin2.OpGte, 0x00000002, 0x00000001, nof},
	{spin2.OpFgte, 0x3F800000, 0x3F800000, nof},
	{spin2.OpFgte, 0x3F800000, 0x40000000, nof},
	{spin2.OpFgte, 0x40000000, 0x3F800000, nof},
	{spin2.OpGteu, 0x80000000, 0x80000000, nof},
	{spin2.OpGteu, 0x80000000, 0x00000000, nof},
	{spin2.OpGteu, 0x00000000, 0x80000000, nof},
	{spin2.OpGt, 0x3F800000, 0x3F800000, flt},
	{spin2.OpGt, 0x3F800000, 0x40000000, flt},
	{spin2.OpGt, 0x40000000, 0x3F800000, flt},
	{spin2.OpGt, 0x00000001, 0x00000001, nof},
	{spin2.OpGt, 0x00000001, 0x00000002, nof},
	{spin2.OpGt, 0x00000002, 0x00000001, nof},
	{spin2.OpFgt, 0x3F800000, 0x3F800000, nof},
	{spin2.OpFgt, 0x3F800000, 0x40000000, nof},
	{spin2.OpFgt, 0x40000000, 0x3F800000, nof},
	{spin2.OpGtu, 0x80000000, 0x80000000, nof},
	{spin2.OpGtu, 0x7FFFFFFF, 0x80000000, nof},
	{spin2.OpGtu, 0x80000000, 0x7FFFFFFF, nof},
	{spin2.OpLtegt, 0xBF800000, 0x3F800000, flt},
	{spin2.OpLtegt, 0x3F800000, 0x3F800000, flt},
	{spin2.OpLtegt, 0x3F800000, 0xBF800000, flt},
	{spin2.OpLtegt, 0xFFFFFFFF, 0x00000001, nof},
	{spin2.OpLtegt, 0x00000001, 0x00000001, nof},
	{spin2.OpLtegt, 0x00000001, 0xFFFFFFFF, nof},
	{spin2.OpLognot, 0x00000001, 0x00000000, nof},
	{spin2.OpLognot, 0x00000000, 0x00000000, nof},
	{spin2.OpLogand, 0x00000001, 0x00000000, nof},
	{spin2.OpLogand, 0x00000001, 0x00000001, nof},
	{spin2.OpLogxor, 0x00000001, 0x00000001, nof},
	{spin2.OpLogxor, 0x00000000, 0x00000001, nof},
	{spin2.OpLogor, 0x00000000, 0x00000000, nof},
	{spin2.OpLogor, 0x00000000, 0x00000001, nof},
}
