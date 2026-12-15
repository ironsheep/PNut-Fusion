package pfloat

import "testing"

// The literals below are those Parallax's Propeller Tool v2.9.3 compiled, with
// the bits it wrote for each.
func TestParseAsParallax(t *testing.T) {
	for _, tc := range []struct {
		lit  string
		want uint32
	}{
		{"1.5", 0x3FC00000},
		{"0.1", 0x3DCCCCCD},
		{"2.5", 0x40200000},
		{"100.0", 0x42C80000},
		{"1.0e10", 0x501502F9},
		{"6.02214076e23", 0x66FF0C2E},
		// Each below is one place from the nearest float: the nine digits are
		// scaled by the float of a power of ten, through Mul.
		{"9.4", 0x41166667},
		{"5.2", 0x40A66667},
		{"0.98", 0x3F7AE147},
		{"0.18", 0x3E3851EB},
		{"3.14159265", 0x40490FDA},
		{"20518719.0", 0x4B9C8B9F}, // the ".0" is a ninth digit, and drops the last
		{"0.663e-2", 0x3BD94078},
		{"8.8e26", 0x6C35FACF},
		{"901156.9660", 0x495C0251},
		{"33205.362898e-37", 0x0989EDFF},
		{"3647556667.2176", 0x4F59694D},
		{"0.587e33", 0x75E787DB},
		{"1e-255", 0},
		// Below the smallest normal float: rounded as a normal one, then shifted
		// into place, truncating.
		{"7.0e-45", 0x00000004},
		{"2.1e-45", 0x00000001},
		{"1.0e-39", 0x000AE397},
		{"1e-50", 0},
		{"1.0e-45", 0},
		{"1.0e-40", 0x000116C2},
		// Exactly halfway between 1.0 and the float above it: a tie goes up.
		{"1.000000059604644775390625", 0x3F800001},
		{"16777217.0", 0x4B800001},
		// Just below halfway: the ninth digit is the last read.
		{"1.00000017881393432617187499", 0x3F800001},
		{"3.4e38", 0x7F7FC99E},
		{"1_000.5", 0x447A2000},
		{"1e3", 0x447A0000},
		{"1E+3", 0x447A0000},
		{"5.0e-1", 0x3F000000},
	} {
		if got, ok := Parse(tc.lit); !ok || got != tc.want {
			t.Errorf("Parse(%q) = %#08x, %v; want %#08x", tc.lit, got, ok, tc.want)
		}
	}
}

// The reader's limits: a written exponent up to 255, a power of ten up to 38,
// and a value within a float's range. A zero is zero whatever its exponent.
func TestParseLimits(t *testing.T) {
	for _, tc := range []struct {
		lit  string
		want uint32
	}{
		{"0e255", 0},
		{"0.0e-255", 0},
		{"0e100", 0},
		{"1e-255", 0},
		{"1e-0255", 0},
		{"3.4028237e38", 0x7F7FFFFF}, // its float rounds down to the largest float
		{"1e38", 0x7E967699},
		{"1e-38", 0x006CE3EE},
		{"0.0000001e-37", 0x00000007},   // 1e-44: the power is reached in two steps
		{"123456789012e-3", 0x4CEB79A3}, // three digits past the ninth raise the power by 3
		{"123456789.987", 0x4CEB79A3},   // and after the point they are dropped
	} {
		if got, ok := Parse(tc.lit); !ok || got != tc.want {
			t.Errorf("Parse(%q) = %#08x, %v; want %#08x", tc.lit, got, ok, tc.want)
		}
	}
	for _, lit := range []string{
		"1e256", "1e-256", "0e256", "1e999", "0e-400", "1e-307", // the exponent past 255
		"1e39", "1000e36", "1e+255", // a power of ten past 38
		"3.5e38", "3.4028238e38", "340282356779733661637539395458142568448.0", // past the largest float
		"", ".", "_", "1e", "1e+", "1e_5", "1.5.3", "1e5.3", "e5", "1x", // not a literal
	} {
		if got, ok := Parse(lit); ok {
			t.Errorf("Parse(%q) = %#08x, want refused", lit, got)
		}
	}
}

// The operations below are those Parallax's Propeller Tool v2.9.3 folded, with
// the bits it wrote for each.
func TestArithmeticAsParallax(t *testing.T) {
	lit := func(s string) uint32 {
		t.Helper()
		v, ok := Parse(s)
		if !ok {
			t.Fatalf("Parse(%q) refused", s)
		}
		return v
	}
	ok := func(v uint32, ok bool) uint32 {
		t.Helper()
		if !ok {
			t.Fatal("an operation failed")
		}
		return v
	}
	for _, tc := range []struct {
		expr      string
		got, want uint32
	}{
		{"1.5 + 2.25", ok(Add(lit("1.5"), lit("2.25"))), 0x40700000},
		{"1.0 / 3.0", ok(Div(lit("1.0"), lit("3.0"))), 0x3EAAAAAB},
		{"float(1) / float(3)", ok(Div(FromInt(1), FromInt(3))), 0x3EAAAAAB},
		// The smaller operand is truncated as it is aligned.
		{"0.7 + 1.1", ok(Add(lit("0.7"), lit("1.1"))), 0x3FE66667},
		{"0.7 - 2.2", ok(Sub(lit("0.7"), lit("2.2"))), 0xBFC00001},
		{"0.7 - 1.7", ok(Sub(lit("0.7"), lit("1.7"))), 0xBF800001},
		{"1.1 - 3.3", ok(Sub(lit("1.1"), lit("3.3"))), 0xC00CCCCD},
		{"2.2 + 5.5", ok(Add(lit("2.2"), lit("5.5"))), 0x40F66667},
		{"2.0 * 3.0 + 1.0", ok(Add(ok(Mul(lit("2.0"), lit("3.0"))), lit("1.0"))), 0x40E00000},
		{"10.0 - 4.0 - 3.0", ok(Sub(ok(Sub(lit("10.0"), lit("4.0"))), lit("3.0"))), 0x40400000},
		{"0.1 + 0.2", ok(Add(lit("0.1"), lit("0.2"))), 0x3E99999A},
		{"100.0 / 7.0", ok(Div(lit("100.0"), lit("7.0"))), 0x41649249},
		{"1.0 + 1.0e-8 + 1.0e-8", ok(Add(ok(Add(lit("1.0"), lit("1.0e-8"))), lit("1.0e-8"))), 0x3F800000},
		{"PI * 2.0", ok(Mul(0x40490FDB, lit("2.0"))), 0x40C90FDB},
		{"0.0 - 0.0", ok(Sub(0, 0)), 0},
		{"^^2.0", ok(Sqrt(lit("2.0"))), 0x3FB504F3},
		{"float(3)", FromInt(3), 0x40400000},
		{"float(-3)", FromInt(-3), 0xC0400000},
		{"float($7fffffff)", FromInt(0x7FFFFFFF), 0x4F000000},
		{"float($1000001)", FromInt(0x1000001), 0x4B800001}, // a tie goes away from zero
		{"float($ffffff01)", FromInt(-0xFF), 0xC37F0000},
	} {
		if tc.got != tc.want {
			t.Errorf("%s = %#08x, want %#08x", tc.expr, tc.got, tc.want)
		}
	}

	for _, tc := range []struct {
		expr string
		f    func(uint32) (int32, bool)
		in   uint32
		want int32
	}{
		{"round(2.5)", Round, lit("2.5"), 3},
		{"round(-2.5)", Round, lit("2.5") | signBit, -3},
		{"round(-0.6)", Round, lit("0.6") | signBit, -1},
		{"round(-1.6)", Round, lit("1.6") | signBit, -2},
		{"round(1.4)", Round, lit("1.4"), 1},
		{"trunc(-2.7)", Trunc, lit("2.7") | signBit, -2},
		{"trunc(2.7)", Trunc, lit("2.7"), 2},
		// The magnitude is exact before it is rounded.
		{"round(float(8388609))", Round, FromInt(8388609), 8388609},
		{"round(float(8388611))", Round, FromInt(8388611), 8388611},
		{"round(float(16777215))", Round, FromInt(16777215), 16777215},
		{"round(float(-8388609))", Round, FromInt(-8388609), -8388609},
	} {
		if got, ok := tc.f(tc.in); !ok || got != tc.want {
			t.Errorf("%s = %d, %v; want %d", tc.expr, got, ok, tc.want)
		}
	}
}

// Comparison is by the sign of the difference, so it fails where the
// subtraction overflows.
func TestCompare(t *testing.T) {
	one, two := FromInt(1), FromInt(2)
	big, _ := Parse("3.0e38")
	for _, tc := range []struct {
		a, b uint32
		want int
	}{
		{one, two, -1},
		{two, one, 1},
		{one, one, 0},
		{0, signBit, 0}, // +0.0 and -0.0
		{two | signBit, one, -1},
		{big, one, 1},
		{1, 0, 1}, // the least subnormal
	} {
		if got, ok := Compare(tc.a, tc.b); !ok || got != tc.want {
			t.Errorf("Compare(%#08x, %#08x) = %d, %v; want %d", tc.a, tc.b, got, ok, tc.want)
		}
	}
	if got, ok := Compare(big, big|signBit); ok {
		t.Errorf("Compare(3.0e38, -3.0e38) = %d, want an overflow", got)
	}
}

// A result too large for a float is an overflow, never an infinity; so is
// every division by zero. The root of a value with its sign set is refused,
// -0.0 included.
func TestFailures(t *testing.T) {
	big, _ := Parse("3.0e38")
	ten := FromInt(10)
	for _, tc := range []struct {
		name string
		ok   bool
	}{
		{"3.0e38 * 10.0", second(Mul(big, ten))},
		{"-3.0e38 * 10.0", second(Mul(big|signBit, ten))},
		{"3.0e38 + 3.0e38", second(Add(big, big))},
		{"3.0e38 - -3.0e38", second(Sub(big, big|signBit))},
		{"1.0 / 0.0", second(Div(FromInt(1), 0))},
		{"1.0 / -0.0", second(Div(FromInt(1), signBit))},
		{"0.0 / 0.0", second(Div(0, 0))},
		{"3.0e38 / 1.0e-10", second(Div(big, 0x2EDBE6FF))},
		{"^^-0.0", second(Sqrt(signBit))},
		{"^^-1.0", second(Sqrt(FromInt(-1)))},
		{"round(2147483648.0)", second32(Round(0x4F000000))},
		{"trunc(-2147483648.0)", second32(Trunc(0xCF000000))},
		{"trunc(3.0e9)", second32(Trunc(0x4F32D05E))},
	} {
		if tc.ok {
			t.Errorf("%s did not fail", tc.name)
		}
	}
	for _, tc := range []struct {
		name      string
		got, want uint32
	}{
		{"^^0.0", first(Sqrt(0)), 0},
		{"^^1.0", first(Sqrt(0x3F800000)), 0x3F800000}, // an even power of two
		{"^^4.0", first(Sqrt(0x40800000)), 0x40000000},
		{"^^0.25", first(Sqrt(0x3E800000)), 0x3F000000},
		{"^^1.5", first(Sqrt(0x3FC00000)), 0x3F9CC471},
		{"^^2.25", first(Sqrt(0x40100000)), 0x3FC00000},
		{"^^ the largest float", first(Sqrt(0x7F7FFFFF)), 0x5F800000},
		{"^^ the least subnormal", first(Sqrt(1)), 0x1A3504F3},
		{"0.0 / 1.0", first(Div(0, FromInt(1))), 0},
		{"1e-45 / 2.0", first(Div(1, FromInt(2))), 0},
		{"1.0 - 1.0", first(Sub(FromInt(1), FromInt(1))), 0}, // +0.0
		// 2**24 + 1 is halfway: it goes up, and the next 1 again.
		{"16777216.0 + 1.0 + 1.0", first(Add(first(Add(0x4B800000, FromInt(1))), FromInt(1))), 0x4B800002},
	} {
		if tc.got != tc.want {
			t.Errorf("%s = %#08x, want %#08x", tc.name, tc.got, tc.want)
		}
	}
}

// A sum aligns the smaller operand by a shift that rounds toward minus
// infinity, and drops it when it lies more than 24 binary places below.
func TestAddAlignment(t *testing.T) {
	const one = 0x3F800000
	for _, tc := range []struct {
		name      string
		got, want uint32
	}{
		{"1.0 - 1.5 * 2**-24", first(Sub(one, 0x33C00000)), 0x3F7FFFFF}, // 24 places: aligned, a tie up
		{"1.0 + 2**-24", first(Add(one, 0x33800000)), 0x3F800001},       // 24 places: a tie up
		{"1.0 - 1.5 * 2**-25", first(Sub(one, 0x33400000)), one},        // 25 places: dropped
		{"1.0 + 1.5 * 2**-25", first(Add(one, 0x33400000)), one},
	} {
		if tc.got != tc.want {
			t.Errorf("%s = %#08x, want %#08x", tc.name, tc.got, tc.want)
		}
	}
}

// FromInt rounds the magnitude to 24 bits, a tie away from zero.
func TestFromInt(t *testing.T) {
	for _, tc := range []struct {
		in, want uint32
	}{
		{0, 0},
		{0x00FFFFFF, 0x4B7FFFFF},
		{0x01000000, 0x4B800000},
		{0x01000003, 0x4B800002}, // a tie, up
		{0x01000005, 0x4B800003}, // a tie, up again, where the even rule goes down
		{0xFEFFFFFF, 0xCB800001}, // -$1000001: away from zero
		{0x80000000, 0xCF000000},
		{0x80000001, 0xCF000000},
		{0x7FFFFF40, 0x4EFFFFFF},
		{0x7FFFFFC0, 0x4F000000}, // a tie at the top carries into 2**31
		{0x7FFFFFBF, 0x4EFFFFFF},
	} {
		if got := FromInt(int32(tc.in)); got != tc.want {
			t.Errorf("FromInt(%#08x) = %#08x, want %#08x", tc.in, got, tc.want)
		}
	}
}

// Round and Trunc are exact on the bits, and refuse a magnitude of 2**31 or
// more.
func TestToInt(t *testing.T) {
	for _, tc := range []struct {
		in           uint32
		round, trunc int32
	}{
		{0, 0, 0},
		{signBit, 0, 0},
		{0x3EFFFFFF, 0, 0},  // just under a half
		{0x3F000000, 1, 0},  // a half
		{0xBF000000, -1, 0}, // minus a half
		{0x3F7FFFFF, 1, 0},
		{0x4EFFFFFF, 2147483520, 2147483520}, // the largest float below 2**31
		{0xCEFFFFFF, -2147483520, -2147483520},
		{0x00000001, 0, 0},
	} {
		if got, ok := Round(tc.in); !ok || got != tc.round {
			t.Errorf("Round(%#08x) = %d, %v; want %d", tc.in, got, ok, tc.round)
		}
		if got, ok := Trunc(tc.in); !ok || got != tc.trunc {
			t.Errorf("Trunc(%#08x) = %d, %v; want %d", tc.in, got, ok, tc.trunc)
		}
	}
}

func first(v uint32, _ bool) uint32  { return v }
func second(_ uint32, ok bool) bool  { return ok }
func second32(_ int32, ok bool) bool { return ok }
