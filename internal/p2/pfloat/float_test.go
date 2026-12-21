package pfloat

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"
)

func hex(v uint32) string { return fmt.Sprintf("$%08X", v) }

// lit scans a literal that must be valid and complete.
func lit(t *testing.T, text string) uint32 {
	t.Helper()
	bits, _, err := Scan(text)
	if err != nil {
		t.Fatalf("Scan(%q): %v", text, err)
	}
	return bits
}

func neg(v uint32) uint32 { return v ^ 0x80000000 }

// ieeeSingle is the correctly rounded single-precision value of a decimal.
func ieeeSingle(t *testing.T, text string) uint32 {
	t.Helper()
	f, err := strconv.ParseFloat(strings.ReplaceAll(text, "_", ""), 32)
	if err != nil {
		t.Fatal(err)
	}
	return math.Float32bits(float32(f))
}

func TestScanLiterals(t *testing.T) {
	cases := []struct {
		text string
		want uint32
	}{
		{"6.6", 0x40d33333},
		{"6.28318530718", 0x40c90fda},
		{"2.718281825", 0x402df855},
		{"1.0", 0x3f800000},
		{"3.3219281", 0x40549a79},
		{"1.4426950409", 0x3fb8aa3b},
		{"0.6931472", 0x3f317218},
		{"1.570_796_3268", 0x3fc90fda},
		{"1e9", 0x4e6e6b28},
		{"1e-6", 0x358637bd},
		{"1_0e6", 0x4b189680},
		{"3.55", 0x40633333},
		{"10.0", 0x41200000},
		{"3.14159", 0x40490fcf},
		{"25.4", 0x41cb3333},
		{"0.03937", 0x3d214270},
		{"0.00328084", 0x3b57035c},
		{"0.0036", 0x3b6bedfa},
		{"0.681818", 0x3f2e8ba0},
	}
	for _, c := range cases {
		t.Run(c.text, func(t *testing.T) {
			if got := lit(t, c.text); got != c.want {
				t.Errorf("Scan(%q) = %s, want %s", c.text, hex(got), hex(c.want))
			}
		})
	}
}

// PNut's literal scanner does not round the way IEEE does.
func TestScanIsNotIEEERounded(t *testing.T) {
	for _, text := range []string{"6.28318530718", "1.570_796_3268", "3.14159", "2.718281825", "3.3219281", "0.00328084"} {
		t.Run(text, func(t *testing.T) {
			if got, ieee := lit(t, text), ieeeSingle(t, text); got == ieee {
				t.Errorf("Scan(%q) = %s, equal to the IEEE single", text, hex(got))
			}
		})
	}
}

func TestScanBehaviour(t *testing.T) {
	t.Run("invalid constants fail", func(t *testing.T) {
		for _, text := range []string{"1e39", "1e256", "1.5e"} {
			if _, _, err := Scan(text); !errors.Is(err, ErrLiteralRange) {
				t.Errorf("Scan(%q) error = %v, want %v", text, err, ErrLiteralRange)
			}
		}
		if _, _, err := Scan("3.4e38"); err != nil {
			t.Errorf("Scan(3.4e38) error = %v", err)
		}
	})
	t.Run("length stops where PNut stops scanning", func(t *testing.T) {
		for _, c := range []struct {
			text string
			want int
		}{
			{"1.5.3", 3},        // the second point
			{"1.5e3.2", 5},      // a non-digit after the exponent
			{"1_000.0_ + 2", 8}, // underscores are consumed
			{"2.5", 3},          // the end of the text
		} {
			if _, got, _ := Scan(c.text); got != c.want {
				t.Errorf("Scan(%q) length = %d, want %d", c.text, got, c.want)
			}
		}
	})
	t.Run("zero and underflow give 0.0", func(t *testing.T) {
		for _, c := range []struct {
			text string
			want int
		}{{"0.0", 3}, {"1e-46", 5}} {
			bits, length, err := Scan(c.text)
			if bits != 0 || length != c.want || err != nil {
				t.Errorf("Scan(%q) = %s, %d, %v; want 0, %d, nil", c.text, hex(bits), length, err, c.want)
			}
		}
	})
}

// TestScanForms checks the literal forms at the scanner's own interface: the
// value or the error, and the characters consumed. Whether a form reaches the
// scanner at all is the lexer's decision.
func TestScanForms(t *testing.T) {
	cases := []struct {
		form   string
		bits   uint32
		err    error
		length int
	}{
		{"1e5", 0x47c35000, nil, 3},
		{"1.5E5", 0x48127c00, nil, 5},
		{"1.5e+5", 0x48127c00, nil, 6},
		{"1e-6", 0x358637bd, nil, 4},
		{"1_0e6", 0x4b189680, nil, 5},
		{"1_000.0", 0x447a0000, nil, 7},
		{"1.5_", 0x3fc00000, nil, 4},
		{"1.5e5_", 0x48127c00, nil, 6},
		{"1.5e", 0, ErrLiteralRange, -1},
		{"1e", 0, ErrLiteralRange, -1},
		{"1.5e+", 0, ErrLiteralRange, -1},
		{"1.5e-", 0, ErrLiteralRange, -1},
		{"1e+_5", 0, ErrLiteralRange, -1},
		{"1ex", 0, ErrLiteralRange, -1},
		{"1e39", 0, ErrLiteralRange, -1},
		// PNut's get_float consumes these as far as it can; the lexer, not
		// the scanner, turns the leftovers into "Expected , or end of line".
		{"1.", 0x3f800000, nil, 2},
		{"1._5", 0x3fc00000, nil, 4},
		{"1.5.3", 0x3fc00000, nil, 3},
	}
	for _, c := range cases {
		t.Run(c.form, func(t *testing.T) {
			bits, length, err := Scan(c.form)
			if !errors.Is(err, c.err) || bits != c.bits {
				t.Fatalf("Scan(%q) = %s, %v; want %s, %v", c.form, hex(bits), err, hex(c.bits), c.err)
			}
			if c.length >= 0 && length != c.length {
				t.Errorf("Scan(%q) consumed %d characters, want %d", c.form, length, c.length)
			}
		})
	}
}

func TestOperators(t *testing.T) {
	unary := func(f func(uint32) (uint32, error), text string) func(*testing.T) (uint32, error) {
		return func(t *testing.T) (uint32, error) { return f(lit(t, text)) }
	}
	unaryNeg := func(f func(uint32) (uint32, error), text string) func(*testing.T) (uint32, error) {
		return func(t *testing.T) (uint32, error) { return f(neg(lit(t, text))) }
	}
	pow := func(a, b string, negateB bool) func(*testing.T) (uint32, error) {
		return func(t *testing.T) (uint32, error) {
			y := lit(t, b)
			if negateB {
				y = neg(y)
			}
			return Pow(lit(t, a), y)
		}
	}
	cases := []struct {
		name    string
		compute func(*testing.T) (uint32, error)
		want    uint32
	}{
		{"LOG2(1.0)", unary(Log2, "1.0"), 0x00000000},
		{"LOG2(2.0)", unary(Log2, "2.0"), 0x3f800000},
		{"LOG2(4.0)", unary(Log2, "4.0"), 0x40000000},
		{"LOG2(8.0)", unary(Log2, "8.0"), 0x40400000},
		{"LOG2(0.5)", unary(Log2, "0.5"), 0xbf800000},
		{"LOG2(0.25)", unary(Log2, "0.25"), 0xc0000000},
		{"LOG10(1.0)", unary(Log10, "1.0"), 0x00000000},
		{"LOG10(10.0)", unary(Log10, "10.0"), 0x3f800000},
		{"LOG10(100.0)", unary(Log10, "100.0"), 0x40000000},
		{"LOG10(1000.0)", unary(Log10, "1000.0"), 0x40400000},
		{"LOG10(0.1)", unary(Log10, "0.1"), 0xbf800000},
		{"LOG10(0.01)", unary(Log10, "0.01"), 0xc0000000},
		{"LOG(1.0)", unary(Log, "1.0"), 0x00000000},
		{"LOG(2.718281828)", unary(Log, "2.718281828"), 0x3f800000},
		{"EXP2(0.0)", unary(Exp2, "0.0"), 0x3f800000},
		{"EXP2(1.0)", unary(Exp2, "1.0"), 0x40000000},
		{"EXP2(2.0)", unary(Exp2, "2.0"), 0x40800000},
		{"EXP2(3.0)", unary(Exp2, "3.0"), 0x41000000},
		{"EXP2(-1.0)", unaryNeg(Exp2, "1.0"), 0x3f000000},
		{"EXP2(0.5)", unary(Exp2, "0.5"), 0x3fb504f3},
		{"EXP10(0.0)", unary(Exp10, "0.0"), 0x3f800000},
		{"EXP10(1.0)", unary(Exp10, "1.0"), 0x41200000},
		{"EXP10(2.0)", unary(Exp10, "2.0"), 0x42c80000},
		{"EXP10(-1.0)", unaryNeg(Exp10, "1.0"), 0x3dcccccd},
		{"EXP10(0.5)", unary(Exp10, "0.5"), 0x404a62c2},
		{"EXP(0.0)", unary(Exp, "0.0"), 0x3f800000},
		{"EXP(1.0)", unary(Exp, "1.0"), 0x402df854},
		{"EXP(-1.0)", unaryNeg(Exp, "1.0"), 0x3ebc5ab2},
		{"2.0 POW 3.0", pow("2.0", "3.0", false), 0x41000000},
		{"2.0 POW 0.0", pow("2.0", "0.0", false), 0x3f800000},
		{"10.0 POW 2.0", pow("10.0", "2.0", false), 0x42c7ffff},
		{"2.0 POW 0.5", pow("2.0", "0.5", false), 0x3fb504f3},
		{"2.0 POW -1.0", pow("2.0", "1.0", true), 0x3f000000},
		{"3.0 POW 4.0", pow("3.0", "4.0", false), 0x42a20000},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := c.compute(t)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("%s = %s, want %s", c.name, hex(got), hex(c.want))
			}
		})
	}
}

func TestDivRound(t *testing.T) {
	quarPi := func(t *testing.T) uint32 {
		got, err := Div(lit(t, "1.570_796_3268"), lit(t, "2.0"))
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	t.Run("QUARPI = HalfPi / 2.0", func(t *testing.T) {
		if got := quarPi(t); got != 0x3f490fda {
			t.Errorf("got %s, want $3F490FDA", hex(got))
		}
	})
	t.Run("ZZ = ROUND(4000.0 / QuarPi)", func(t *testing.T) {
		q, err := Div(lit(t, "4000.0"), quarPi(t))
		if err != nil {
			t.Fatal(err)
		}
		got, err := Round(q)
		if err != nil || got != 0x13e5 {
			t.Errorf("got %d, %v; want %d", got, err, 0x13e5)
		}
	})
}

func TestAddAlignment(t *testing.T) {
	big := func(t *testing.T) uint32 { return lit(t, "33554432.0") } // 2^25
	t.Run("2^25 - 1.5 drops the smaller operand", func(t *testing.T) {
		if ieee := ieeeSingle(t, "33554430.5"); ieee != 0x4bffffff {
			t.Fatalf("IEEE single is %s", hex(ieee))
		}
		got, err := Sub(big(t), lit(t, "1.5"))
		if err != nil || got != 0x4c000000 {
			t.Errorf("got %s, %v; want $4C000000", hex(got), err)
		}
	})
	t.Run("2^25 - 3.0 aligns by truncation", func(t *testing.T) {
		if ieee := ieeeSingle(t, "33554429"); ieee != 0x4bfffffe {
			t.Fatalf("IEEE single is %s", hex(ieee))
		}
		got, err := Sub(big(t), lit(t, "3.0"))
		if err != nil || got != 0x4bffffff {
			t.Errorf("got %s, %v; want $4BFFFFFF", hex(got), err)
		}
	})
	t.Run("Cmp inherits the drop and keeps the sign of the larger operand", func(t *testing.T) {
		diff, err := Cmp(big(t), lit(t, "1.5"))
		if err != nil || uint32(diff) != 0x4c000000 || diff <= 0 {
			t.Errorf("Cmp(2^25, 1.5) = %s, %v", hex(uint32(diff)), err)
		}
		if diff, _ := Cmp(lit(t, "1.5"), big(t)); diff >= 0 {
			t.Errorf("Cmp(1.5, 2^25) = %d, want negative", diff)
		}
		if diff, _ := Cmp(lit(t, "1.5"), lit(t, "1.5")); diff != 0 {
			t.Errorf("Cmp(1.5, 1.5) = %d, want 0", diff)
		}
	})
	t.Run("Cmp overflow", func(t *testing.T) {
		if _, err := Cmp(lit(t, "3e38"), neg(lit(t, "3e38"))); !errors.Is(err, ErrOverflow) {
			t.Errorf("error = %v, want %v", err, ErrOverflow)
		}
	})
	t.Run("Fge and Fle", func(t *testing.T) {
		one, two := lit(t, "1.0"), lit(t, "2.0")
		if got, _ := Fge(one, two); got != two {
			t.Errorf("Fge(1.0, 2.0) = %s, want %s", hex(got), hex(two))
		}
		if got, _ := Fle(one, two); got != one {
			t.Errorf("Fle(1.0, 2.0) = %s, want %s", hex(got), hex(one))
		}
	})
}

func TestErrorsAndRanges(t *testing.T) {
	t.Run("Div by zero reports carry", func(t *testing.T) {
		if _, err := Div(lit(t, "1.0"), 0); !errors.Is(err, ErrOverflow) {
			t.Errorf("error = %v, want %v", err, ErrOverflow)
		}
	})
	t.Run("Add and Mul overflow report carry", func(t *testing.T) {
		if _, err := Add(lit(t, "3e38"), lit(t, "3e38")); !errors.Is(err, ErrOverflow) {
			t.Errorf("Add error = %v, want %v", err, ErrOverflow)
		}
		if _, err := Mul(lit(t, "3e38"), lit(t, "10.0")); !errors.Is(err, ErrOverflow) {
			t.Errorf("Mul error = %v, want %v", err, ErrOverflow)
		}
	})
	t.Run("Sqrt and logarithms of a non-positive value", func(t *testing.T) {
		if _, err := Sqrt(neg(lit(t, "2.0"))); !errors.Is(err, ErrNotPositive) {
			t.Errorf("Sqrt error = %v, want %v", err, ErrNotPositive)
		}
		if _, err := Log2(0); !errors.Is(err, ErrNotPositive) {
			t.Errorf("Log2(0) error = %v, want %v", err, ErrNotPositive)
		}
		if _, err := Log(neg(lit(t, "2.0"))); !errors.Is(err, ErrNotPositive) {
			t.Errorf("Log error = %v, want %v", err, ErrNotPositive)
		}
		if got, err := Sqrt(0x80000000); got != 0 || err != nil { // -0.0 passes the sign test
			t.Errorf("Sqrt(-0.0) = %s, %v", hex(got), err)
		}
	})
	t.Run("Exp10 overflow", func(t *testing.T) {
		if _, err := Exp10(lit(t, "39.0")); !errors.Is(err, ErrOverflow) {
			t.Errorf("error = %v, want %v", err, ErrOverflow)
		}
	})
	t.Run("FromInt is signed", func(t *testing.T) {
		if got, want := FromInt(-5), neg(lit(t, "5.0")); got != want {
			t.Errorf("FromInt(-5) = %s, want %s", hex(got), hex(want))
		}
		if got := FromInt(math.MinInt32); got != 0xcf000000 {
			t.Errorf("FromInt(MinInt32) = %s, want $CF000000", hex(got))
		}
	})
	t.Run("Round and Trunc", func(t *testing.T) {
		for _, c := range []struct {
			name  string
			fn    func(uint32) (int32, error)
			input uint32
			want  int32
		}{
			{"Round(2.5)", Round, lit(t, "2.5"), 3},
			{"Trunc(2.5)", Trunc, lit(t, "2.5"), 2},
			{"Round(-2.5)", Round, neg(lit(t, "2.5")), -3},
			{"Round(0.5)", Round, lit(t, "0.5"), 1},
			{"Trunc(0.5)", Trunc, lit(t, "0.5"), 0},
		} {
			if got, err := c.fn(c.input); got != c.want || err != nil {
				t.Errorf("%s = %d, %v; want %d", c.name, got, err, c.want)
			}
		}
		if _, err := Trunc(lit(t, "2147483648.0")); !errors.Is(err, ErrOverflow) {
			t.Errorf("Trunc(2^31) error = %v, want %v", err, ErrOverflow)
		}
	})
}

// TestExpShiftDownMasksCount pins PNut v55's fold for a tiny exponent
// operand: EXP2 of 1e-20 folds to $3F91_7578, where single precision gives
// 1.0. The shift-down in fp_expn is a x86 shr by cl, and the hardware takes
// the count modulo 32, so a count of 66 shifts by 2. This is known issue K2
// (KnownIssues.md). The values are what PNut v55 and pnut-ts compute; when
// PNut changes this fold and the change is rolled in, these change
// deliberately and this test changes with them.
func TestExpShiftDownMasksCount(t *testing.T) {
	cases := []struct {
		name string
		fn   func(uint32) (uint32, error)
		text string
		neg  bool
		want uint32
	}{
		{"EXP2(1e-20)", Exp2, "1e-20", false, 0x3f917578},
		{"EXP10(1e-20)", Exp10, "1e-20", false, 0x3fc3bd30},
		{"EXP(1e-20)", Exp, "1e-20", false, 0x3f99ee12},
		{"EXP2(2.3e-10)", Exp2, "2.3e-10", false, 0x3ffdda0e},
		{"EXP2(-2.3e-10)", Exp2, "2.3e-10", true, 0x3f01154d},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			x := lit(t, c.text)
			if c.neg {
				x = neg(x)
			}
			got, err := c.fn(x)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("%s = %s, want %s", c.name, hex(got), hex(c.want))
			}
		})
	}
}
