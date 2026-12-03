// Package fold is the arithmetic of the Spin2 constant folder: one operation
// of a constant expression applied to 32-bit operands, with the result and the
// error PNut gives for it.
//
// An operand is a 32-bit pattern: an integer, read as signed or unsigned as
// the operation reads it, or the bits of a float. The operation's float form
// is chosen by the caller, which knows whether the expression is a float
// expression; the operations that are always float (FSQRT, *., <. and the
// rest) ignore the choice.
//
// Shift and rotate counts, and the bit numbers of DECOD, BMASK, REV, ZEROX
// and SIGNX, use the low five bits of the operand, as PNut's x86 shifts do,
// so a count of 33 is a count of 1.
package fold

import (
	"errors"
	"math/bits"

	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/pfloat"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

const (
	allOnes  = 0xFFFFFFFF // the integer comparisons' true
	signBit  = 0x80000000
	floatOne = 0x3F800000 // 1.0, the float comparisons' true
)

// Fold applies op to a and b, and to a alone when op is unary (b is then
// unused). float selects the float form of the operations that have one.
//
// The error is PNut's for the operation: an errtext.Error for a division
// by zero, a FRAC overflow or a float overflow the folder detects, or the
// pfloat.Error of a float routine that reports its own (a square root or
// logarithm of a negative number, an exponential or power that overflows).
func Fold(op spin2.Op, a, b uint32, float bool) (uint32, error) {
	n := b & 31 // the count of a shift, rotate or bit operation
	switch op {
	case spin2.OpBitnot:
		return ^a, nil
	case spin2.OpNeg:
		if float {
			return a ^ signBit, nil
		}
		return -a, nil
	case spin2.OpFneg:
		return a ^ signBit, nil
	case spin2.OpAbs:
		if float {
			return a &^ signBit, nil
		}
		if int32(a) < 0 {
			return -a, nil // $80000000 stays $80000000
		}
		return a, nil
	case spin2.OpFabs:
		return a &^ signBit, nil
	case spin2.OpEncod:
		if a == 0 {
			return 0, nil
		}
		return uint32(bits.Len32(a) - 1), nil
	case spin2.OpDecod:
		return 1 << (a & 31), nil
	case spin2.OpBmask:
		return allOnes >> (31 - a&31), nil
	case spin2.OpOnes:
		return uint32(bits.OnesCount32(a)), nil
	case spin2.OpSqrt:
		return isqrt(a), nil
	case spin2.OpFsqrt:
		return pfloat.Sqrt(a)
	case spin2.OpQlog:
		return pfloat.QLog(a), nil
	case spin2.OpQexp:
		return pfloat.QExp(a), nil
	case spin2.OpLog2:
		return pfloat.Log2(a)
	case spin2.OpLog10:
		return pfloat.Log10(a)
	case spin2.OpLog:
		return pfloat.Log(a)
	case spin2.OpExp2:
		return pfloat.Exp2(a)
	case spin2.OpExp10:
		return pfloat.Exp10(a)
	case spin2.OpExp:
		return pfloat.Exp(a)

	case spin2.OpShr:
		return a >> n, nil
	case spin2.OpShl:
		return a << n, nil
	case spin2.OpSar:
		return uint32(int32(a) >> n), nil
	case spin2.OpRor:
		return a>>n | a<<(32-n), nil // a count of 0 leaves a: a<<32 is 0
	case spin2.OpRol:
		return a<<n | a>>(32-n), nil
	case spin2.OpRev:
		return bits.Reverse32(a) >> (31 - n), nil // the low n+1 bits, reversed
	case spin2.OpZerox:
		return a & (allOnes >> (31 - n)), nil
	case spin2.OpSignx:
		low := a & (allOnes >> (31 - n))
		if a>>n&1 != 0 {
			return low | 0xFFFFFFFE<<n, nil
		}
		return low, nil

	case spin2.OpBitand:
		return a & b, nil
	case spin2.OpBitxor:
		return a ^ b, nil
	case spin2.OpBitor:
		return a | b, nil

	case spin2.OpMul:
		if float {
			return floatResult(pfloat.Mul(a, b))
		}
		return a * b, nil
	case spin2.OpFmul:
		return floatResult(pfloat.Mul(a, b))
	case spin2.OpDiv:
		if float {
			return floatResult(pfloat.Div(a, b))
		}
		if b == 0 {
			return 0, errtext.DivideByZeroDiv
		}
		// In 64 bits, so that $80000000 / -1 is $80000000 rather than a
		// Go overflow.
		return uint32(int64(int32(a)) / int64(int32(b))), nil
	case spin2.OpFdiv:
		return floatResult(pfloat.Div(a, b))
	case spin2.OpDivu:
		if b == 0 {
			return 0, errtext.DivideByZeroDivu
		}
		return a / b, nil
	case spin2.OpRem:
		if b == 0 {
			return 0, errtext.DivideByZeroRem
		}
		return uint32(int64(int32(a)) % int64(int32(b))), nil // the sign of a
	case spin2.OpRemu:
		if b == 0 {
			return 0, errtext.DivideByZeroRemu
		}
		return a % b, nil
	case spin2.OpSca:
		return uint32(uint64(a) * uint64(b) >> 32), nil
	case spin2.OpScas:
		return uint32(int64(int32(a)) * int64(int32(b)) >> 30), nil
	case spin2.OpFrac:
		if b == 0 {
			return 0, errtext.DivideByZeroFrac
		}
		q := uint64(a) << 32 / uint64(b)
		if q>>32 != 0 {
			return 0, errtext.DivisionOverflow
		}
		return uint32(q), nil

	case spin2.OpAdd:
		if float {
			return floatResult(pfloat.Add(a, b))
		}
		return a + b, nil
	case spin2.OpFadd:
		return floatResult(pfloat.Add(a, b))
	case spin2.OpSub:
		if float {
			return floatResult(pfloat.Sub(a, b))
		}
		return a - b, nil
	case spin2.OpFsub:
		return floatResult(pfloat.Sub(a, b))
	case spin2.OpPow:
		return pfloat.Pow(a, b)
	case spin2.OpFge:
		if float {
			return floatResult(pfloat.Fge(a, b))
		}
		if int32(a) < int32(b) {
			return b, nil
		}
		return a, nil
	case spin2.OpFle:
		if float {
			return floatResult(pfloat.Fle(a, b))
		}
		if int32(a) > int32(b) {
			return b, nil
		}
		return a, nil
	case spin2.OpAddbits:
		return a&31 | (b&31)<<5, nil
	case spin2.OpAddpins:
		return a&63 | (b&31)<<6, nil

	case spin2.OpLt, spin2.OpLte, spin2.OpE, spin2.OpNe, spin2.OpGte, spin2.OpGt:
		return compare(op, a, b, float)
	case spin2.OpFlt, spin2.OpFlte, spin2.OpFe, spin2.OpFne, spin2.OpFgte, spin2.OpFgt:
		d, err := floatCompare(a, b)
		if err != nil {
			return 0, err
		}
		return truth(holds(op, d), allOnes), nil
	case spin2.OpLtu:
		return truth(a < b, allOnes), nil
	case spin2.OpLteu:
		return truth(a <= b, allOnes), nil
	case spin2.OpGteu:
		return truth(a >= b, allOnes), nil
	case spin2.OpGtu:
		return truth(a > b, allOnes), nil
	case spin2.OpLtegt:
		return threeWay(a, b, float)

	case spin2.OpLognot:
		return truth(a == 0, allOnes), nil
	case spin2.OpLogand:
		return truth(a != 0 && b != 0, allOnes), nil
	case spin2.OpLogxor:
		return truth((a != 0) != (b != 0), allOnes), nil
	case spin2.OpLogor:
		return truth(a != 0 || b != 0, allOnes), nil
	}
	return 0, errtext.OperationNotImplemented
}

// isqrt is the integer square root of a, found a bit at a time from bit 15
// down.
func isqrt(a uint32) uint32 {
	var root uint64
	for bit := 15; bit >= 0; bit-- {
		root |= 1 << bit
		if root*root > uint64(a) {
			root ^= 1 << bit
		}
	}
	return uint32(root)
}

// floatResult is the result of a float routine that reports overflow by
// carry, which PNut raises as m342.
func floatResult(v uint32, err error) (uint32, error) {
	if errors.Is(err, pfloat.ErrOverflow) {
		return 0, errtext.FloatOverflowResult
	}
	return v, err
}

// floatCompare is the sign of a - b as floats. An overflow of the
// difference is PNut's m343.
func floatCompare(a, b uint32) (int32, error) {
	d, err := pfloat.Cmp(a, b)
	if errors.Is(err, pfloat.ErrOverflow) {
		return 0, errtext.FloatOverflowCompare
	}
	return d, err
}

// compare folds <, <=, ==, <>, >= and >. As integers, the order ones
// compare signed and == and <> compare the bits, giving -1 for true. As
// floats, all compare the float values and give 1.0 for true.
func compare(op spin2.Op, a, b uint32, float bool) (uint32, error) {
	if float {
		d, err := floatCompare(a, b)
		if err != nil {
			return 0, err
		}
		return truth(holds(op, d), floatOne), nil
	}
	var d int32
	switch {
	case op == spin2.OpE || op == spin2.OpNe:
		if a != b {
			d = 1
		}
	case int32(a) < int32(b):
		d = -1
	case int32(a) > int32(b):
		d = 1
	}
	return truth(holds(op, d), allOnes), nil
}

// holds reports whether the comparison op is true of operands whose
// difference has the sign of d.
func holds(op spin2.Op, d int32) bool {
	switch op {
	case spin2.OpLt, spin2.OpFlt:
		return d < 0
	case spin2.OpLte, spin2.OpFlte:
		return d <= 0
	case spin2.OpE, spin2.OpFe:
		return d == 0
	case spin2.OpNe, spin2.OpFne:
		return d != 0
	case spin2.OpGte, spin2.OpFgte:
		return d >= 0
	default: // OpGt, OpFgt
		return d > 0
	}
}

// threeWay folds <=>: 0 when a equals b, else -1 when a is less and 1 when
// it is greater; as floats, 0, -1.0 and 1.0.
func threeWay(a, b uint32, float bool) (uint32, error) {
	if float {
		d, err := floatCompare(a, b)
		switch {
		case err != nil:
			return 0, err
		case d == 0:
			return 0, nil
		case d < 0:
			return floatOne | signBit, nil
		}
		return floatOne, nil
	}
	switch {
	case int32(a) == int32(b):
		return 0, nil
	case int32(a) < int32(b):
		return allOnes, nil
	}
	return 1, nil
}

// truth is t when cond holds, else 0.
func truth(cond bool, t uint32) uint32 {
	if cond {
		return t
	}
	return 0
}
