// Package pfloat is the compile-time floating point of the Spin1 compiler: the
// arithmetic Parallax's compiler folds float constants with, and the way it
// reads a float literal, reproduced bit for bit.
//
// It is not IEEE 754 arithmetic, and must not be made so. Its results differ
// from IEEE's in the last place for many operands, and each of them is what a
// program compiled by Parallax's compiler holds. The rules:
//
//   - A value is a sign, an exponent and a mantissa whose leading 1 is
//     explicit. A float whose exponent field is 255 is an ordinary number to
//     these routines: there is no infinity and no NaN.
//   - An operation computes a mantissa wider than a float's, truncating what
//     it does not keep, and rounds it once, by adding a half at the last place
//     of the magnitude, so a tie goes away from zero. A result below the
//     smallest normal float is rounded as a normal one would be and then
//     shifted into place, which truncates. A result of zero is +0.0.
//   - Addition and subtraction align the operand of the smaller exponent by an
//     arithmetic shift of its signed mantissa, which truncates toward minus
//     infinity, and drop it when it is more than 24 places below the other.
//   - Multiplication keeps the high 32 bits of the mantissas' product,
//     division 30 quotient bits, and the square root the integer root of the
//     mantissa.
//   - A result too large for a float is an overflow, never an infinity, and so
//     is a division by zero, whatever the dividend.
//
// Parallax's Spin1 compiler and PNut share these routines but for the square
// root, so every other operation, and the reading of a literal, is the Spin2
// compiler's (package internal/p2/pfloat); the square root is the Spin1
// compiler's own, and is here.
//
// A float is the bits of an IEEE-754 single in a uint32. A function that can
// fail reports it with a false second result; each has one way to fail.
package pfloat

import (
	"math/bits"

	"github.com/ironsheep/PNut-Fusion/internal/p2/pfloat"
)

const (
	signBit = 0x80000000
	// bias is the exponent of 1.0.
	bias = 127
	// lead is the bit of a mantissa that holds its leading 1.
	lead = 29
)

// Add is a + b. It is false when the sum overflows.
func Add(a, b uint32) (uint32, bool) { return ok(pfloat.Add(a, b)) }

// Sub is a - b. It is false when the difference overflows.
func Sub(a, b uint32) (uint32, bool) { return ok(pfloat.Sub(a, b)) }

// Mul is a * b. It is false when the product overflows.
func Mul(a, b uint32) (uint32, bool) { return ok(pfloat.Mul(a, b)) }

// Div is a / b. It is false when b is zero, +0.0 or -0.0, and when the
// quotient overflows.
func Div(a, b uint32) (uint32, bool) { return ok(pfloat.Div(a, b)) }

// Compare compares a with b by the sign of a - b: it is -1 when a is less, 0
// when they are equal and 1 when a is greater. It is false when the
// subtraction overflows.
func Compare(a, b uint32) (int, bool) {
	d, fine := Sub(a, b)
	switch {
	case !fine:
		return 0, false
	case d == 0:
		return 0, true
	case d&signBit != 0:
		return -1, true
	}
	return 1, true
}

// FromInt is the integer v as a float, rounded half away from zero.
func FromInt(v int32) uint32 { return pfloat.FromInt(v) }

// Round is a rounded to an integer, a half away from zero. It is false when
// the magnitude of a is 2**31 or more.
func Round(a uint32) (int32, bool) { return ok(pfloat.Round(a)) }

// Trunc is a truncated toward zero to an integer. It is false when the
// magnitude of a is 2**31 or more.
func Trunc(a uint32) (int32, bool) { return ok(pfloat.Trunc(a)) }

// ok turns the Spin2 package's error into this package's false.
func ok[T any](v T, err error) (T, bool) { return v, err == nil }

// Sqrt is the square root of a. It is false when a has its sign bit set, -0.0
// included.
func Sqrt(a uint32) (uint32, bool) {
	if a == 0 {
		return 0, true
	}
	if a&signBit != 0 {
		return 0, false
	}
	x := split(a)
	exp := x.exp - bias
	odd := exp&1 != 0
	exp >>= 1 // rounded down: the odd bit stays with the mantissa
	m := x.mant
	if !odd {
		m <<= 1
	}
	// The largest root whose square's high word is at most m: the root of m
	// as a fraction of 2**32, in 32 bits.
	var root uint32
	for bit := uint32(1) << 31; bit != 0; bit >>= 1 {
		if high, _ := bits.Mul32(root|bit, root|bit); high <= m {
			root |= bit
		}
	}
	root >>= 1
	if !odd {
		root >>= 1
	}
	r, _ := number{exp: exp + bias, mant: root}.pack()
	return r, true
}

// number is a float taken apart.
type number struct {
	negative bool
	// exp is the exponent, biased by 127. A subnormal's is 0 or below: its
	// mantissa is normalized, and the exponent lowered to match.
	exp int32
	// mant is the mantissa, with its leading 1 at bit 29 once a value has been
	// taken apart. A result to be packed may hold it anywhere. It is 0 for
	// zero.
	mant uint32
}

// split takes the float f apart.
func split(f uint32) number {
	n := number{negative: f&signBit != 0, exp: int32(f >> 23 & 0xFF)}
	frac := f << 9 // the 23 fraction bits, at the top
	if n.exp == 0 {
		if frac == 0 {
			return n
		}
		// A subnormal: the first 1 of the fraction becomes the leading 1.
		shift := bits.LeadingZeros32(frac) + 1
		frac <<= shift
		n.exp = 1 - int32(shift)
	}
	n.mant = 1<<lead | frac>>(31-lead+1)
	return n
}

// pack rounds n to a float. It is false when the result is too large for one.
func (n number) pack() (uint32, bool) {
	if n.mant == 0 {
		return 0, true
	}
	// The bits after the leading 1, at the top; the exponent follows the
	// leading 1 to wherever it was.
	zeros := bits.LeadingZeros32(n.mant)
	exp := n.exp + (31 - lead) - int32(zeros)
	frac := n.mant << (zeros + 1)

	// A half at the last of the 23 fraction bits rounds the magnitude; a
	// carry out of the top is a step of the exponent.
	frac, carry := bits.Add32(frac, 1<<8, 0)
	exp += int32(carry)

	if exp <= 0 {
		// Below the normal range: the leading 1 goes back in, and the bits
		// are shifted down, dropping what falls off, to an exponent of 0.
		frac = 1<<31 | frac>>1
		frac >>= uint(-exp)
		exp = 0
	}
	f := frac>>9 | uint32(uint8(exp))<<23
	if n.negative {
		f |= signBit
	}
	return f, uint32(exp) < 0xFF
}
