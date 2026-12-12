package expr

import (
	"math"
	"math/bits"

	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
)

// The folding of one operator over constants. An integer constant is an int32
// and a float constant is the bits of a float32, and neither form depends on
// the host: every operation Go leaves to the machine goes through one of the
// functions below that gives it one result.

// intOnly reports whether op is defined over integers only. Such an operator
// turns an expression to integer mode, and is an error in a float one.
func intOnly(op symbols.Operator) bool {
	switch op {
	case symbols.OpRor, symbols.OpRol, symbols.OpShr, symbols.OpShl,
		symbols.OpNot, symbols.OpAnd, symbols.OpOr, symbols.OpXor,
		symbols.OpSar, symbols.OpRev, symbols.OpNcd, symbols.OpDcd,
		symbols.OpScl, symbols.OpRem:
		return true
	}
	return false
}

// foldInt applies op to the integers a and b; a unary operator ignores b. The
// only error is a division by zero.
func foldInt(op symbols.Operator, a, b int32) (int32, errtext.Error) {
	switch op {
	case symbols.OpRor:
		return int32(bits.RotateLeft32(uint32(a), -int(shiftCount(b)))), ""
	case symbols.OpRol:
		return int32(bits.RotateLeft32(uint32(a), int(shiftCount(b)))), ""
	case symbols.OpShr:
		return int32(uint32(a) >> shiftCount(b)), ""
	case symbols.OpShl:
		return int32(uint32(a) << shiftCount(b)), ""
	case symbols.OpSar:
		return a >> shiftCount(b), ""
	case symbols.OpDcd:
		return int32(uint32(1) << shiftCount(a)), ""
	case symbols.OpMin: // #> limits the minimum: the result is at least b
		return max(a, b), ""
	case symbols.OpMax: // <# limits the maximum: the result is at most b
		return min(a, b), ""
	case symbols.OpNeg:
		return -a, ""
	case symbols.OpNot:
		return ^a, ""
	case symbols.OpAnd:
		return a & b, ""
	case symbols.OpAbs:
		if a < 0 {
			return -a, ""
		}
		return a, ""
	case symbols.OpOr:
		return a | b, ""
	case symbols.OpXor:
		return a ^ b, ""
	case symbols.OpAdd:
		return a + b, ""
	case symbols.OpSub:
		return a - b, ""
	case symbols.OpRev:
		return reverse(a, b), ""
	case symbols.OpLogAnd:
		return truth(a) & truth(b), ""
	case symbols.OpLogOr:
		return truth(a) | truth(b), ""
	case symbols.OpNcd:
		return int32(bits.Len32(uint32(a))), ""
	case symbols.OpMul:
		return a * b, ""
	case symbols.OpScl:
		return scale(a, b), ""
	case symbols.OpDiv:
		return quotient(a, b)
	case symbols.OpRem:
		return remainder(a, b)
	case symbols.OpSqr:
		return isqrt(a), ""
	case symbols.OpCmpB, symbols.OpCmpA, symbols.OpCmpNe, symbols.OpCmpE, symbols.OpCmpBe, symbols.OpCmpAe:
		if compare(op, a < b, a > b) {
			return -1, ""
		}
		return 0, ""
	case symbols.OpLogNot:
		if a == 0 {
			return -1, ""
		}
		return 0, ""
	}
	return 0, ""
}

// foldFloat applies op to the float32 bit patterns a and b; a unary operator
// ignores b. The result is a bit pattern, with a NaN that arithmetic makes
// the one floatBits gives. The only error is the square root of a negative number. An operator
// that is defined over integers only never reaches it.
func foldFloat(op symbols.Operator, a, b uint32) (uint32, errtext.Error) {
	x, y := math.Float32frombits(a), math.Float32frombits(b)
	var r float32
	switch op {
	case symbols.OpMin:
		r = x
		if x < y {
			r = y
		}
	case symbols.OpMax:
		r = x
		if x > y {
			r = y
		}
	case symbols.OpNeg:
		// Negation and absolute value act on the sign bit alone, whatever the
		// bits are.
		return a ^ signBit, ""
	case symbols.OpAbs:
		return a &^ signBit, ""
	case symbols.OpAdd:
		r = x + y
	case symbols.OpSub:
		r = x - y
	case symbols.OpMul:
		r = x * y
	case symbols.OpDiv:
		r = x / y
	case symbols.OpSqr:
		if x < 0 {
			return 0, errtext.SqrtOfNegative
		}
		r = float32(math.Sqrt(float64(x)))
	case symbols.OpLogAnd:
		return flag(a != 0 && b != 0), ""
	case symbols.OpLogOr:
		return flag(a != 0 || b != 0), ""
	case symbols.OpLogNot:
		return flag(a == 0), ""
	case symbols.OpCmpB, symbols.OpCmpA, symbols.OpCmpNe, symbols.OpCmpE, symbols.OpCmpBe, symbols.OpCmpAe:
		// A NaN is neither less nor greater than anything, so it is equal.
		return flag(compare(op, x < y, x > y)), ""
	}
	return floatBits(r), ""
}

const (
	signBit  = 0x80000000
	nanBits  = 0x7FC00000
	floatOne = 0x3F800000
	// intLow is the least int32. Its magnitude, 2**31, is exact as a float32.
	intLow = -(1 << 31)
)

// compare reports whether the comparison op holds, given whether the left
// operand is less than the right and whether it is greater. When it is neither
// the operands are equal.
func compare(op symbols.Operator, less, greater bool) bool {
	switch op {
	case symbols.OpCmpB:
		return less
	case symbols.OpCmpA:
		return greater
	case symbols.OpCmpNe:
		return less || greater
	case symbols.OpCmpE:
		return !less && !greater
	case symbols.OpCmpBe:
		return !greater
	case symbols.OpCmpAe:
		return !less
	}
	return false
}

// truth is -1 for a non-zero integer and 0 for zero.
func truth(v int32) int32 {
	if v != 0 {
		return -1
	}
	return 0
}

// flag is the float constant a float comparison or logical operator gives:
// 1.0 for true and 0.0 for false.
func flag(b bool) uint32 {
	if b {
		return floatOne
	}
	return 0
}

// shiftCount is the number of places a shift, a rotate or DCD moves: its
// count modulo 32, which is how the Propeller itself takes a count. OpenSpin
// takes the low 8 bits of the count and leaves the rest to the host's shift
// instruction, and a count of 32 or more is undefined in C++ (ledger entry 27);
// the hosts it was built for agree with the modulus.
func shiftCount(count int32) uint { return uint(count) & 31 }

// floatToInt is TRUNC of the float32 f: f truncated toward zero. It is false
// when the result is beyond the range of an int32, infinity included, which
// is the error "Floating-point overflow", as Parallax's compiler reports it
// (ledger entry 28). NaN gives 0. Go leaves an out-of-range conversion to the
// machine, and so does OpenSpin's C++, so no such conversion is made here.
func floatToInt(f float32) (int32, bool) {
	switch {
	case f != f:
		return 0, true
	case f >= -intLow, f < intLow:
		return 0, false
	}
	return int32(f), true
}

// intToFloat is FLOAT of the integer v: the float32 nearest to it, and of two
// equally near, the one farther from zero, as Parallax's compiler rounds
// (ledger entry 49). Go's conversion, and OpenSpin's, take the even one.
func intToFloat(v int32) uint32 {
	m := uint32(v)
	if v < 0 {
		m = -m // the magnitude; that of the least int32, 2**31, is exact
	}
	if n := bits.Len32(m); n > floatPrecision {
		shift := uint(n - floatPrecision)
		half := uint32(1) << (shift - 1)
		rounded := m >> shift
		if m&(half<<1-1) >= half {
			rounded++
		}
		m = rounded << shift // at most 2**31, and exact as a float32
	}
	r := math.Float32bits(float32(m))
	if v < 0 {
		r |= signBit
	}
	return r
}

// floatPrecision is the number of significant bits of a float32.
const floatPrecision = 24

// bitsToFloat is the float32 whose bits are those of the constant v.
func bitsToFloat(v int32) float32 { return math.Float32frombits(uint32(v)) }

// floatBits returns the bits of f, with every NaN given as one: the quiet NaN
// with no sign and no payload. A NaN's sign and payload are what a host's
// arithmetic happens to make of it, and OpenSpin's listing shows 7FC00000 for
// 0.0 / 0.0 (ledger entry 28).
func floatBits(f float32) uint32 {
	if f != f {
		return nanBits
	}
	return math.Float32bits(f)
}

// roundHalfAway is ROUND of the float32 f: its magnitude plus 0.5 in single
// precision, truncated, with the sign of f. A half goes away from zero, as in
// Parallax's compiler (ledger entry 51): -2.5 gives -3, -0.6 gives -1 and
// -1.6 gives -2. It is false when the result is beyond the range of an int32,
// as floatToInt is.
func roundHalfAway(f float32) (int32, bool) {
	if f < 0 {
		m := -f + 0.5
		if m > -intLow {
			return 0, false
		}
		return int32(-int64(m)), true
	}
	return floatToInt(f + 0.5)
}

// quotient is a / b, truncated. A divisor of 0 is the error, where OpenSpin's
// C++ leaves the result undefined and has the error it never raises (ledger
// entry 25). The most negative integer divided by -1 is itself.
func quotient(a, b int32) (int32, errtext.Error) {
	if b == 0 {
		return 0, errtext.DivideByZero
	}
	return a / b, ""
}

// remainder is a // b, with the sign of a. A divisor of 0 is the error. The
// most negative integer // -1 is 0.
func remainder(a, b int32) (int32, errtext.Error) {
	if b == 0 {
		return 0, errtext.DivideByZero
	}
	return a % b, ""
}

// reverse is a >< count: the low count (modulo 256) bits of a reversed, in the
// low bits of the result. A count beyond 32 goes on past the end of a: the
// bits it reads there are copies of a's sign, and the 32 bits already read are
// shifted up out of the result.
func reverse(a, count int32) int32 {
	var r uint32
	for i := count & 0xFF; i > 0; i-- {
		r = r<<1 | uint32(a&1)
		a >>= 1
	}
	return int32(r)
}

// scale is a ** b: the high 32 bits of the signed 64-bit product, as
// Parallax's compiler folds it (ledger entry 26). OpenSpin builds the product
// from 16-bit halves, reads it unsigned and loses the carry out of the sum of
// the cross products.
func scale(a, b int32) int32 { return int32((int64(a) * int64(b)) >> 32) }

// isqrt is ^^a for an integer: the square root of a read as an unsigned 32-bit
// number, rounded down, as Parallax's compiler folds it (ledger entry 48):
// ^^-1 is $FFFF. OpenSpin reads a as signed, and gives 0 for a negative a.
func isqrt(a int32) int32 {
	u := uint64(uint32(a))
	r := uint64(math.Sqrt(float64(u)))
	for r*r > u {
		r--
	}
	for (r+1)*(r+1) <= u {
		r++
	}
	return int32(r)
}
