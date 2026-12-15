package expr

import (
	"math"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
)

// f is the bits of the float32 x.
func f(x float32) uint32 { return math.Float32bits(x) }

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

// TRUNC of a float beyond the range of an int32 is refused, as Parallax's
// compiler refuses it (ledger entry 28); NaN gives 0.
func TestFloatToInt(t *testing.T) {
	bits := math.Float32frombits
	for _, tc := range []struct {
		in   float32
		want int32
	}{
		{0, 0},
		{bits(0x80000000), 0}, // -0.0
		{0.9, 0},
		{-0.9, 0},
		{1.9, 1},
		{-1.9, -1},
		{3000, 3000},
		{-3000, -3000},
		{bits(0x4EFFFFFF), 2147483520},    // the largest float32 below 2**31
		{bits(0xCF000000), math.MinInt32}, // -2**31
		{bits(0xCEFFFFFF), -2147483520},
		{bits(0x7FC00000), 0}, // NaN
		{bits(0xFFC00000), 0},
		{bits(0x7F800001), 0}, // a NaN with a payload
		{bits(0xFFFFFFFF), 0},
	} {
		if got, ok := floatToInt(tc.in); !ok || got != tc.want {
			t.Errorf("floatToInt(%#08x) = %d, %v; want %d", math.Float32bits(tc.in), got, ok, tc.want)
		}
	}
	for _, in := range []float32{
		bits(0x4F000000), // 2**31
		3.0e9,
		1.0e20,
		bits(0x7F7FFFFF),
		bits(0x7F800000), // +Inf
		bits(0xCF000001), // the float32 below -2**31
		-3.0e9,
		-1.0e20,
		bits(0xFF7FFFFF),
		bits(0xFF800000), // -Inf
	} {
		if got, ok := floatToInt(in); ok {
			t.Errorf("floatToInt(%#08x) = %d, want out of range", math.Float32bits(in), got)
		}
	}
}

// FLOAT of an integer rounds to the nearer float32, and a tie away from zero,
// as Parallax's compiler converts it (ledger entry 49).
func TestIntToFloat(t *testing.T) {
	for _, tc := range []struct {
		in   uint32
		want uint32
	}{
		{0, 0},
		{3, 0x40400000},
		{0xFFFFFFFD, 0xC0400000}, // -3
		{0x00FFFFFF, 0x4B7FFFFF},
		{0x01000000, 0x4B800000},
		{0x01000001, 0x4B800001}, // Parallax: float($1000001); the even float is 4B800000
		{0x01000003, 0x4B800002}, // a tie both rules take up
		{0x01000005, 0x4B800003}, // a tie the even rule takes down
		{0xFEFFFFFF, 0xCB800001}, // -$1000001: away from zero, downward
		{0x7FFFFFFF, 0x4F000000},
		{0x80000000, 0xCF000000},
		{0x80000001, 0xCF000000},
		{0xFFFFFF01, 0xC37F0000}, // -255
		{0x7FFFFF40, 0x4EFFFFFF}, // a tie the even rule takes down, to 4EFFFFFE
		{0x7FFFFFC0, 0x4F000000}, // a tie at the top: away is 2**31
		{0x7FFFFFBF, 0x4EFFFFFF},
	} {
		if got := intToFloat(int32(tc.in)); got != tc.want {
			t.Errorf("intToFloat(%#08x) = %#08x, want %#08x", tc.in, got, tc.want)
		}
	}
}

// Every NaN that arithmetic makes is the one quiet NaN with no sign and no
// payload, and nothing else changes (ledger entry 28).
func TestFloatBits(t *testing.T) {
	for _, nan := range []uint32{0x7FC00000, 0xFFC00000, 0x7F800001, 0xFF800001, 0x7FFFFFFF, 0xFFFFFFFF, 0x7FC00001} {
		if got := floatBits(math.Float32frombits(nan)); got != 0x7FC00000 {
			t.Errorf("floatBits(NaN %#08x) = %#08x, want 0x7FC00000", nan, got)
		}
	}
	for _, bits := range []uint32{0, 0x80000000, 1, 0x80000001, 0x3F800000, 0x7F7FFFFF, 0x7F800000, 0xFF800000} {
		if got := floatBits(math.Float32frombits(bits)); got != bits {
			t.Errorf("floatBits(%#08x) = %#08x, want the same", bits, got)
		}
	}
	// 0.0 / 0.0 and infinity less infinity are the NaN of the listing.
	zero, inf := f(0), f(float32(math.Inf(1)))
	for _, tc := range []struct {
		op   symbols.Operator
		a, b uint32
	}{
		{symbols.OpDiv, zero, zero},
		{symbols.OpSub, inf, inf},
		{symbols.OpMul, zero, inf},
		{symbols.OpAdd, f(float32(math.Inf(-1))), inf},
		{symbols.OpAdd, 0xFFC00000, f(1)},
		{symbols.OpMul, 0x7F800001, f(2)},
	} {
		if got, err := foldFloat(tc.op, tc.a, tc.b); err != "" || got != 0x7FC00000 {
			t.Errorf("foldFloat(%d, %#08x, %#08x) = %#08x, %q; want 0x7FC00000", tc.op, tc.a, tc.b, got, err)
		}
	}
}

// ROUND adds a half to the magnitude in single precision and truncates, so a
// half goes away from zero; the negative cases are Parallax's (ledger entry
// 51). Beyond the range of an int32 it is refused (ledger entry 28).
func TestRoundHalfAway(t *testing.T) {
	bits := math.Float32frombits
	for _, tc := range []struct {
		in   float32
		want int32
	}{
		{1.4, 1},
		{1.5, 2},
		{2.5, 3},
		{0.5, 1},
		{0, 0},
		{bits(0x80000000), 0}, // -0.0
		{-0.4, 0},
		{-0.5, -1},
		{-0.6, -1}, // Parallax; OpenSpin 0
		{-1.5, -2},
		{-1.6, -2}, // Parallax; OpenSpin -1
		{-2.5, -3}, // Parallax; OpenSpin -2
		{-3.5, -4},
		{bits(0x3EFFFFFF), 1},  // just under a half: the sum rounds to 1.0
		{bits(0xBEFFFFFF), -1}, // and its negative
		{bits(0x4EFFFFFF), 2147483520},
		{bits(0xCF000000), math.MinInt32}, // -2**31: the sum is 2**31 again
		{bits(0x7FC00000), 0},
	} {
		if got, ok := roundHalfAway(tc.in); !ok || got != tc.want {
			t.Errorf("roundHalfAway(%#08x) = %d, %v; want %d", math.Float32bits(tc.in), got, ok, tc.want)
		}
	}
	for _, in := range []float32{bits(0x4F000000), 3.0e9, -3.0e9, bits(0xCF000001), bits(0x7F800000), bits(0xFF800000)} {
		if got, ok := roundHalfAway(in); ok {
			t.Errorf("roundHalfAway(%#08x) = %d, want out of range", math.Float32bits(in), got)
		}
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

// Every operator that is not for integers only is folded over floats.
func TestFoldFloat(t *testing.T) {
	nan := uint32(0x7FC00000)
	inf := f(float32(math.Inf(1)))
	cases := []struct {
		op   symbols.Operator
		a, b uint32
		want uint32
	}{
		{symbols.OpMin, f(1.5), f(2.5), f(2.5)},
		{symbols.OpMin, f(2.5), f(1.5), f(2.5)},
		{symbols.OpMin, f(1), nan, f(1)},
		{symbols.OpMin, nan, f(1), nan},
		{symbols.OpMax, f(1.5), f(2.5), f(1.5)},
		{symbols.OpMax, f(2.5), f(1.5), f(1.5)},
		{symbols.OpMax, f(1), nan, f(1)},
		{symbols.OpMax, nan, f(1), nan},
		{symbols.OpNeg, f(1.5), 0, f(-1.5)},
		{symbols.OpNeg, 0, 0, 0x80000000},
		{symbols.OpNeg, nan, 0, 0xFFC00000},
		{symbols.OpAbs, f(-1.5), 0, f(1.5)},
		{symbols.OpAbs, 0x80000000, 0, 0},
		{symbols.OpAbs, 0xFFC00000, 0, 0x7FC00000},
		{symbols.OpAdd, f(1.5), f(2.25), 0x40700000},
		{symbols.OpAdd, f(16777216), f(1), f(16777216)}, // single precision
		{symbols.OpSub, f(1.5), f(2.5), f(-1)},
		{symbols.OpMul, f(1.5), f(2), f(3)},
		{symbols.OpMul, f(3.4e38), f(10), inf},
		{symbols.OpMul, f(-3.4e38), f(10), 0xFF800000},
		{symbols.OpDiv, f(3), f(2), f(1.5)},
		{symbols.OpDiv, f(1), 0, inf},
		{symbols.OpDiv, f(-1), 0, 0xFF800000},
		{symbols.OpDiv, 0, 0, nan},
		{symbols.OpDiv, 0x00000001, f(2), 0}, // 1.0e-45 / 2.0 rounds to even
		{symbols.OpSqr, f(2), 0, 0x3FB504F3},
		{symbols.OpSqr, 0, 0, 0},
		{symbols.OpSqr, 0x80000000, 0, 0x80000000},
		{symbols.OpSqr, inf, 0, inf},
		{symbols.OpLogAnd, f(1.5), f(2.5), f(1)},
		{symbols.OpLogAnd, f(1.5), 0, 0},
		{symbols.OpLogAnd, 0x80000000, f(1), f(1)}, // -0.0 is a bit pattern, not zero
		{symbols.OpLogOr, 0, 0, 0},
		{symbols.OpLogOr, 0, f(2), f(1)},
		{symbols.OpLogNot, f(1.5), 0, 0},
		{symbols.OpLogNot, 0, 0, f(1)},
		{symbols.OpLogNot, 0x80000000, 0, 0},
		{symbols.OpLogNot, nan, 0, 0},
		{symbols.OpCmpB, f(1.5), f(2.5), f(1)},
		{symbols.OpCmpB, f(2.5), f(1.5), 0},
		{symbols.OpCmpA, f(2.5), f(1.5), f(1)},
		{symbols.OpCmpNe, f(2.5), f(2.5), 0},
		{symbols.OpCmpNe, f(2.5), f(1.5), f(1)},
		{symbols.OpCmpE, f(1.5), f(1.5), f(1)},
		{symbols.OpCmpBe, f(1.5), f(1.5), f(1)},
		{symbols.OpCmpAe, f(1.5), f(2.5), 0},
		// A NaN compares as equal to everything.
		{symbols.OpCmpE, nan, nan, f(1)},
		{symbols.OpCmpB, nan, f(1), 0},
		{symbols.OpCmpB, f(1), nan, 0},
		{symbols.OpCmpNe, nan, f(1), 0},
		{symbols.OpCmpBe, nan, f(1), f(1)},
		{symbols.OpCmpAe, f(1), nan, f(1)},
	}
	seen := map[symbols.Operator]bool{}
	for _, tc := range cases {
		seen[tc.op] = true
		if got, err := foldFloat(tc.op, tc.a, tc.b); err != "" || got != tc.want {
			t.Errorf("foldFloat(%d, %#08x, %#08x) = %#08x, %q; want %#08x", tc.op, tc.a, tc.b, got, err, tc.want)
		}
	}
	for op := symbols.OpRor; op <= symbols.OpLogNot; op++ {
		if !intOnly(op) && !seen[op] {
			t.Errorf("no case folds operator %d over floats", op)
		}
		if intOnly(op) && seen[op] {
			t.Errorf("operator %d is for integers only, and has a float case", op)
		}
	}
	if _, err := foldFloat(symbols.OpSqr, f(-1), 0); err != errtext.SqrtOfNegative {
		t.Errorf("the square root of -1.0: error %q", err)
	}
}

// The operators of integers only are those OpenSpin's check lists.
func TestIntOnly(t *testing.T) {
	want := map[symbols.Operator]bool{
		symbols.OpRor: true, symbols.OpRol: true, symbols.OpShr: true, symbols.OpShl: true,
		symbols.OpNot: true, symbols.OpAnd: true, symbols.OpOr: true, symbols.OpXor: true,
		symbols.OpSar: true, symbols.OpRev: true, symbols.OpNcd: true, symbols.OpDcd: true,
		symbols.OpScl: true, symbols.OpRem: true,
	}
	for op := symbols.OpRor; op <= symbols.OpLogNot; op++ {
		if intOnly(op) != want[op] {
			t.Errorf("intOnly(%d) = %v", op, intOnly(op))
		}
	}
}
