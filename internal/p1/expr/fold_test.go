package expr

import (
	"math"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/pfloat"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
)

// f is the bits of the float32 x.
func f(x float32) uint32 { return math.Float32bits(x) }

// lit is the bits Parallax's compiler reads the float literal s as.
func lit(s string) uint32 {
	bits, ok := pfloat.Parse(s)
	if !ok {
		panic("not a float literal: " + s)
	}
	return bits
}

// The tests below call the folding functions with bit patterns and integers
// only, and compare bits, so no result depends on how a host converts or
// prints a float.

// A count of 32 or more is taken modulo 32, whatever the host's shift does.
func TestShiftCount(t *testing.T) {
	for count := int32(-600); count <= 600; count++ {
		if got, want := shiftCount(count), uint(count&31); got != want {
			t.Fatalf("shiftCount(%d) = %d, want %d", count, got, want)
		}
	}
	for _, tc := range []struct {
		count int32
		want  uint
	}{{0, 0}, {1, 1}, {31, 31}, {32, 0}, {33, 1}, {40, 8}, {255, 31}, {256, 0}, {257, 1}, {-1, 31}, {math.MinInt32, 0}} {
		if got := shiftCount(tc.count); got != tc.want {
			t.Errorf("shiftCount(%d) = %d, want %d", tc.count, got, tc.want)
		}
	}
}

// The shifts and rotates by 32 or more, with the values OpenSpin's listing
// shows for them on its reference host (ledger entry 27).
func TestShiftsBeyondWord(t *testing.T) {
	for _, tc := range []struct {
		op      symbols.Operator
		a, b    int32
		want    int32
		comment string
	}{
		{symbols.OpShl, 1, 32, 1, "1 << 32"},
		{symbols.OpShl, 1, 33, 2, "1 << 33"},
		{symbols.OpShl, 1, 255, math.MinInt32, "1 << 255"},
		{symbols.OpShl, 1, 256, 1, "1 << 256"},
		{symbols.OpShr, math.MinInt32, 32, math.MinInt32, "$80000000 >> 32"},
		{symbols.OpSar, math.MinInt32, 40, -0x00800000, "$80000000 ~> 40"},
		{symbols.OpRol, 1, 32, 1, "1 <- 32"},
		{symbols.OpRol, 1, 33, 2, "1 <- 33"},
		{symbols.OpRor, 0xF0, 256, 0xF0, "$F0 -> 256"},
		{symbols.OpRor, 0xF0, 36, 0x0F, "$F0 -> 36"},
		{symbols.OpRor, 0x12345678, 36, -0x7EDCBA99, "$12345678 -> 36"},
		{symbols.OpDcd, 32, 0, 1, "|< 32"},
		{symbols.OpDcd, 33, 0, 2, "|< 33"},
		{symbols.OpDcd, 31, 0, math.MinInt32, "|< 31"},
		{symbols.OpDcd, 0x120, 0, 1, "|< $120"},
	} {
		got, err := foldInt(tc.op, tc.a, tc.b)
		if err != "" || got != tc.want {
			t.Errorf("%s = %#x, %q; want %#x", tc.comment, uint32(got), err, uint32(tc.want))
		}
	}
}

// A float result too large for a float, every division by zero and a
// comparison whose difference is too large are an overflow; the root of a
// value with its sign set, -0.0 included, is refused (ledger entry 28).
func TestFoldFloatErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		op   symbols.Operator
		a, b uint32
		want errtext.Error
	}{
		{"1.0 / 0.0", symbols.OpDiv, f(1), 0, errtext.FloatOverflow},
		{"-1.0 / 0.0", symbols.OpDiv, f(-1), 0, errtext.FloatOverflow},
		{"1.0 / -0.0", symbols.OpDiv, f(1), signBit, errtext.FloatOverflow},
		{"0.0 / 0.0", symbols.OpDiv, 0, 0, errtext.FloatOverflow},
		{"3.4e38 * 10.0", symbols.OpMul, f(3.4e38), f(10), errtext.FloatOverflow},
		{"-3.4e38 * 10.0", symbols.OpMul, f(-3.4e38), f(10), errtext.FloatOverflow},
		{"3.4e38 + 3.4e38", symbols.OpAdd, f(3.4e38), f(3.4e38), errtext.FloatOverflow},
		{"3.4e38 - -3.4e38", symbols.OpSub, f(3.4e38), f(-3.4e38), errtext.FloatOverflow},
		{"3.4e38 > -3.4e38", symbols.OpCmpA, f(3.4e38), f(-3.4e38), errtext.FloatOverflow},
		{"3.4e38 == -3.4e38", symbols.OpCmpE, f(3.4e38), f(-3.4e38), errtext.FloatOverflow},
		{"3.4e38 #> -3.4e38", symbols.OpMin, f(3.4e38), f(-3.4e38), errtext.FloatOverflow},
		{"3.4e38 <# -3.4e38", symbols.OpMax, f(3.4e38), f(-3.4e38), errtext.FloatOverflow},
		{"^^-1.0", symbols.OpSqr, f(-1), 0, errtext.SqrtOfNegative},
		{"^^-0.0", symbols.OpSqr, signBit, 0, errtext.SqrtOfNegative},
	} {
		if got, err := foldFloat(tc.op, tc.a, tc.b); err != tc.want {
			t.Errorf("%s = %#08x, %q; want error %q", tc.name, got, err, tc.want)
		}
	}
	// A difference that is still a float compares.
	if got, err := foldFloat(symbols.OpCmpA, f(1e38), f(-1e38)); err != "" || got != floatOne {
		t.Errorf("1.0e38 > -1.0e38 = %#08x, %q; want 1.0", got, err)
	}
}

// A division by zero is the error, and the one quotient that overflows is the
// dividend (ledger entry 25).
func TestDivision(t *testing.T) {
	for _, a := range []int32{0, 1, -1, 7, -7, math.MinInt32, math.MaxInt32} {
		if q, err := quotient(a, 0); err != errtext.DivideByZero || q != 0 {
			t.Errorf("%d / 0 = %d, %q", a, q, err)
		}
		if r, err := remainder(a, 0); err != errtext.DivideByZero || r != 0 {
			t.Errorf("%d // 0 = %d, %q", a, r, err)
		}
	}
	for _, tc := range []struct{ a, b, q, r int32 }{
		{7, 2, 3, 1},
		{-7, 2, -3, -1},
		{7, -2, -3, 1},
		{-7, -2, 3, -1},
		{0, 5, 0, 0},
		{math.MinInt32, -1, math.MinInt32, 0},
		{math.MinInt32, 1, math.MinInt32, 0},
		{math.MaxInt32, -1, -math.MaxInt32, 0},
	} {
		if q, err := quotient(tc.a, tc.b); err != "" || q != tc.q {
			t.Errorf("%d / %d = %d, %q; want %d", tc.a, tc.b, q, err, tc.q)
		}
		if r, err := remainder(tc.a, tc.b); err != "" || r != tc.r {
			t.Errorf("%d // %d = %d, %q; want %d", tc.a, tc.b, r, err, tc.r)
		}
	}
}

// ** is the high word of the signed 64-bit product. The first seven products
// are those Parallax's compiler folded (ledger entry 26).
func TestScale(t *testing.T) {
	for _, tc := range []struct {
		a, b uint32
		want uint32
	}{
		{0xFFFF0000, 0xFFFF0000, 1},          // OpenSpin FFFE0001
		{0x12345678, 0x9ABCDEF0, 0xF8CC93D6}, // OpenSpin 0B00EA4E
		{0xFFFFFFFF, 0xFFFFFFFF, 0},          // -1 ** -1; OpenSpin FFFEFFFE
		{0x80000000, 2, 0xFFFFFFFF},          // OpenSpin 1
		{0x0000FFFF, 0x0001FFFF, 1},
		{0x7FFFFFFF, 0x7FFFFFFF, 0x3FFFFFFF},
		{0x80000000, 0x80000000, 0x40000000},
		{0x80000000, 0x7FFFFFFF, 0xC0000000},
		{0xFFFFFFFF, 1, 0xFFFFFFFF},
		{7, 3, 0},
		{0, 0xFFFFFFFF, 0},
	} {
		if got := uint32(scale(int32(tc.a), int32(tc.b))); got != tc.want {
			t.Errorf("%#x ** %#x = %#x, want %#x", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestReverse(t *testing.T) {
	for _, tc := range []struct {
		a, count int32
		want     uint32
	}{
		{0x12345678, 8, 0x1E},
		{0x12345678, 32, 0x1E6A2C48},
		{0x12345678, 40, 0x6A2C4800}, // the 8 bits read past the 32 are zeros: the reversal moves up 8
		{0x12345678, 0, 0},
		{0x12345678, 256, 0},
		{0x12345678, 264, 0x1E},
		{-1, 4, 0xF},
		// Bits past the 32 are zeros, never copies of the sign.
		{-1, 33, 0xFFFFFFFE},
		{-1, 40, 0xFFFFFF00},
		{-0x80000000, 40, 0x100},
		{1, 1, 1},
		{2, 1, 0},
	} {
		if got := uint32(reverse(tc.a, tc.count)); got != tc.want {
			t.Errorf("%#x >< %d = %#x, want %#x", uint32(tc.a), tc.count, got, tc.want)
		}
	}
}

// ^^ of an integer reads it unsigned: ^^-1 and ^^$FFFFFFFF are $FFFF, as
// Parallax's compiler folds them (ledger entry 48).
func TestIsqrt(t *testing.T) {
	for _, tc := range []struct{ a, want uint32 }{
		{0, 0}, {1, 1}, {2, 1}, {3, 1}, {4, 2}, {15, 3}, {17, 4}, {100, 10}, {99, 9},
		{0x7FFFFFFF, 0xB504},
		{0xFFFFFFFF, 0xFFFF}, // ^^(-1); OpenSpin 0
		{0x80000000, 0xB504},
		{0xFFFE0001, 0xFFFF}, // $FFFF squared
		{0xFFFE0000, 0xFFFE},
	} {
		if got := isqrt(int32(tc.a)); uint32(got) != tc.want {
			t.Errorf("^^%#x = %#x, want %#x", tc.a, uint32(got), tc.want)
		}
	}
	for a := uint64(0); a <= 1<<32-1; a += 0x10001 {
		r := uint64(uint32(isqrt(int32(uint32(a)))))
		if r*r > a || (r+1)*(r+1) <= a {
			t.Fatalf("^^%#x = %#x, not the square root rounded down", a, r)
		}
	}
}

// Every operator is folded over integers; the values are those OpenSpin's
// compiler gave for the same expressions, but for ** and ^^ of negative
// operands, which are Parallax's (ledger entries 26 and 48).
func TestFoldInt(t *testing.T) {
	cases := []struct {
		op   symbols.Operator
		a, b int32
		want int32
	}{
		{symbols.OpRor, 0x12345678, 8, 0x78123456},
		{symbols.OpRol, 0x12345678, 8, 0x34567812},
		{symbols.OpShr, -0x0F0F0F10, 4, 0x0F0F0F0F},
		{symbols.OpShl, 3, 4, 48},
		{symbols.OpMin, 5, 9, 9},
		{symbols.OpMin, 9, 5, 9},
		{symbols.OpMax, 5, 9, 5},
		{symbols.OpMax, 9, 5, 5},
		{symbols.OpNeg, 5, 0, -5},
		{symbols.OpNeg, math.MinInt32, 0, math.MinInt32},
		{symbols.OpNot, 0xFFFF, 0, -0x10000},
		{symbols.OpAnd, 0xFF, 0x0F, 0x0F},
		{symbols.OpAbs, -5, 0, 5},
		{symbols.OpAbs, 5, 0, 5},
		{symbols.OpAbs, math.MinInt32, 0, math.MinInt32},
		{symbols.OpOr, 0xF0, 0x0F, 0xFF},
		{symbols.OpXor, 0xFF, 0x0F, 0xF0},
		{symbols.OpAdd, math.MaxInt32, 1, math.MinInt32},
		{symbols.OpSub, math.MinInt32, 1, math.MaxInt32},
		{symbols.OpSar, -5, 1, -3},
		{symbols.OpSar, -0x0F0F0F10, 4, -0x00F0F0F1},
		{symbols.OpRev, 0x12345678, 8, 0x1E},
		{symbols.OpRev, 0x12345678, 32, 0x1E6A2C48},
		{symbols.OpLogAnd, 3, 0, 0},
		{symbols.OpLogAnd, 3, 5, -1},
		{symbols.OpLogOr, 0, 0, 0},
		{symbols.OpLogOr, 2, 0, -1},
		{symbols.OpNcd, math.MinInt32, 0, 32},
		{symbols.OpNcd, 1, 0, 1},
		{symbols.OpNcd, 255, 0, 8},
		{symbols.OpNcd, 0, 0, 0},
		{symbols.OpNcd, -1, 0, 32},
		{symbols.OpDcd, 5, 0, 32},
		{symbols.OpMul, 0x10000, 0x10000, 0},
		{symbols.OpMul, -3, 7, -21},
		{symbols.OpMul, math.MaxInt32, 2, -2},
		{symbols.OpScl, -1, -1, 0},
		{symbols.OpDiv, 100, 5, 20},
		{symbols.OpDiv, -7, 2, -3},
		{symbols.OpRem, -7, 2, -1},
		{symbols.OpRem, 7, -2, 1},
		{symbols.OpSqr, 100, 0, 10},
		{symbols.OpSqr, -1, 0, 0xFFFF},
		{symbols.OpCmpB, 3, 4, -1},
		{symbols.OpCmpB, 4, 3, 0},
		{symbols.OpCmpB, 3, 3, 0},
		{symbols.OpCmpA, 3, 2, -1},
		{symbols.OpCmpA, 3, 3, 0},
		{symbols.OpCmpNe, 3, 3, 0},
		{symbols.OpCmpNe, 3, 4, -1},
		{symbols.OpCmpE, 3, 3, -1},
		{symbols.OpCmpE, 3, 4, 0},
		{symbols.OpCmpBe, 3, 3, -1},
		{symbols.OpCmpBe, 4, 3, 0},
		{symbols.OpCmpAe, 3, 4, 0},
		{symbols.OpCmpAe, 3, 3, -1},
		{symbols.OpCmpB, -1, 1, -1}, // signed
		{symbols.OpLogNot, 0, 0, -1},
		{symbols.OpLogNot, 7, 0, 0},
	}
	seen := map[symbols.Operator]bool{}
	for _, tc := range cases {
		seen[tc.op] = true
		if got, err := foldInt(tc.op, tc.a, tc.b); err != "" || got != tc.want {
			t.Errorf("foldInt(%d, %d, %d) = %d, %q; want %d", tc.op, tc.a, tc.b, got, err, tc.want)
		}
	}
	for op := symbols.OpRor; op <= symbols.OpLogNot; op++ {
		if !seen[op] {
			t.Errorf("no case folds operator %d over integers", op)
		}
	}
}

// Every operator that is not for integers only is folded over floats. Where
// a value differs from OpenSpin's, it is Parallax's compiler's.
func TestFoldFloat(t *testing.T) {
	cases := []struct {
		op   symbols.Operator
		a, b uint32
		want uint32
	}{
		{symbols.OpMin, f(1.5), f(2.5), f(2.5)},
		{symbols.OpMin, f(2.5), f(1.5), f(2.5)},
		{symbols.OpMin, 0, signBit, 0}, // equal: the left operand
		{symbols.OpMin, signBit, 0, signBit},
		{symbols.OpMax, f(1.5), f(2.5), f(1.5)},
		{symbols.OpMax, f(2.5), f(1.5), f(1.5)},
		{symbols.OpMax, signBit, 0, signBit},
		{symbols.OpNeg, f(1.5), 0, f(-1.5)},
		{symbols.OpNeg, 0, 0, signBit},
		{symbols.OpAbs, f(-1.5), 0, f(1.5)},
		{symbols.OpAbs, signBit, 0, 0},
		{symbols.OpAdd, f(1.5), f(2.25), 0x40700000},
		{symbols.OpAdd, lit("0.7"), lit("1.1"), 0x3FE66667}, // OpenSpin 3FE66666
		{symbols.OpAdd, f(16777216), f(1), 0x4B800001},      // a tie goes up; OpenSpin 4B800000
		{symbols.OpSub, f(1.5), f(2.5), f(-1)},
		{symbols.OpSub, lit("0.7"), lit("1.7"), 0xBF800001}, // OpenSpin BF800000
		{symbols.OpSub, f(1), f(1), 0},
		{symbols.OpMul, f(1.5), f(2), f(3)},
		{symbols.OpDiv, f(3), f(2), f(1.5)},
		{symbols.OpDiv, f(1), f(3), 0x3EAAAAAB},
		{symbols.OpDiv, 0x00000001, f(2), 0}, // 1.0e-45 / 2.0 is truncated to 0
		{symbols.OpSqr, f(2), 0, 0x3FB504F3},
		{symbols.OpSqr, 0, 0, 0},
		{symbols.OpLogAnd, f(1.5), f(2.5), f(1)},
		{symbols.OpLogAnd, f(1.5), 0, 0},
		{symbols.OpLogAnd, 0x80000000, f(1), f(1)}, // -0.0 is a bit pattern, not zero
		{symbols.OpLogOr, 0, 0, 0},
		{symbols.OpLogOr, 0, f(2), f(1)},
		{symbols.OpLogNot, f(1.5), 0, 0},
		{symbols.OpLogNot, 0, 0, f(1)},
		{symbols.OpLogNot, 0x80000000, 0, 0},
		{symbols.OpCmpB, f(1.5), f(2.5), f(1)},
		{symbols.OpCmpB, f(2.5), f(1.5), 0},
		{symbols.OpCmpA, f(2.5), f(1.5), f(1)},
		{symbols.OpCmpNe, f(2.5), f(2.5), 0},
		{symbols.OpCmpNe, f(2.5), f(1.5), f(1)},
		{symbols.OpCmpE, f(1.5), f(1.5), f(1)},
		{symbols.OpCmpBe, f(1.5), f(1.5), f(1)},
		{symbols.OpCmpAe, f(1.5), f(2.5), 0},
		{symbols.OpCmpE, 0, signBit, f(1)}, // +0.0 and -0.0 are equal
		{symbols.OpCmpB, f(-2), f(1), f(1)},
	}
	seen := map[symbols.Operator]bool{}
	for _, tc := range cases {
		seen[tc.op] = true
		if got, err := foldFloat(tc.op, tc.a, tc.b); err != "" || got != tc.want {
			t.Errorf("foldFloat(%d, %#08x, %#08x) = %#08x, %q; want %#08x", tc.op, tc.a, tc.b, got, err, tc.want)
		}
	}
	for op := symbols.OpRor; op <= symbols.OpLogNot; op++ {
		if !op.IntegerOnly() && !seen[op] {
			t.Errorf("no case folds operator %d over floats", op)
		}
		if op.IntegerOnly() && seen[op] {
			t.Errorf("operator %d is for integers only, and has a float case", op)
		}
	}
}

// The operators of integers only are those OpenSpin's check lists.
func TestIntegerOnly(t *testing.T) {
	want := map[symbols.Operator]bool{
		symbols.OpRor: true, symbols.OpRol: true, symbols.OpShr: true, symbols.OpShl: true,
		symbols.OpNot: true, symbols.OpAnd: true, symbols.OpOr: true, symbols.OpXor: true,
		symbols.OpSar: true, symbols.OpRev: true, symbols.OpNcd: true, symbols.OpDcd: true,
		symbols.OpScl: true, symbols.OpRem: true,
	}
	for op := symbols.OpRor; op <= symbols.OpLogNot; op++ {
		if op.IntegerOnly() != want[op] {
			t.Errorf("%v: IntegerOnly is %v", op, op.IntegerOnly())
		}
	}
}
