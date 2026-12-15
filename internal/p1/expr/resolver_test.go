package expr

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// lexSrc lexes s, written with "\n" line ends, as the compiler does.
func lexSrc(s string) *token.File {
	return token.Lex("top.spin", token.FromUTF8(s))
}

// conValue defines a constant a as expr in the first pass of a CON block, and
// returns it.
func conValue(t *testing.T, expr string) Constant {
	t.Helper()
	got, err := Constants(lexSrc("CON\n  a = "+expr+"\n"), symbols.NewTable(), FirstPass)
	if err != nil {
		t.Fatalf("%s: error %q at %d:%d", expr, err.Msg, err.Pos.Line, err.Pos.Col)
	}
	if len(got) != 1 {
		t.Fatalf("%s: %d constants defined", expr, len(got))
	}
	return got[0]
}

// Integer expressions fold to the values OpenSpin's compiler gave for them,
// except where Parallax's compiler gave others, which are noted.
func TestIntegerExpressions(t *testing.T) {
	for _, tc := range []struct {
		expr string
		want int32
	}{
		// precedence and association
		{"2 + 3 * 4", 14},
		{"(2 + 3) * 4", 20},
		{"2 + 3 * 4 << 1", 26}, // the shifts and rotates bind tighter than *
		{"1 << 2 + 1", 5},
		{"10 - 3 - 2", 5},
		{"100 / 5 / 2", 10},
		{"7 << 4 + 1", 0x71},
		{"8 >> 1 + 1", 5},
		{"1 < 2 == 3", 0},
		{"1 + - 2", -1},
		{"1 - - 2", 3},
		{"+5", 5},
		{"+ +5", 5},
		{"7 + + + 2", 9},
		{"-2147483648", math.MinInt32},
		{"2147483648", math.MinInt32},
		// division and remainder
		{"-7 / 2", -3},
		{"-7 // 2", -1},
		{"7 // -2", 1},
		{"7 / -2", -3},
		{"7 // 5", 2},
		{"$80000000 / -1", math.MinInt32},
		{"$80000000 // -1", 0},
		// limits
		{"5 #> 9", 9},
		{"5 <# 9", 5},
		// shifts and rotates
		{"-5 ~> 1", -3},
		{"$F0F0F0F0 ~> 4", -0x00F0F0F1},
		{"$F0F0F0F0 >> 4", 0x0F0F0F0F},
		{"5 >> 0", 5},
		{"1 << 32", 1},
		{"1 << 33", 2},
		{"1 <- 0", 1},
		{"1 -> 0", 1},
		{"1 -> 32", 1},
		{"$12345678 -> 8", 0x78123456},
		{"$12345678 <- 8", 0x34567812},
		{"$12345678 >< 8", 0x1E},
		{"$12345678 >< 32", 0x1E6A2C48},
		{"$12345678 >< 40", 0x6A2C4800},
		{"$12345678 >< 0", 0},
		// comparisons and logic
		{"3 < 4", -1},
		{"4 < 3", 0},
		{"3 <> 3", 0},
		{"3 == 3", -1},
		{"3 =< 3", -1},
		{"3 => 4", 0},
		{"3 > 2", -1},
		{"3 AND 0", 0},
		{"3 AND 5", -1},
		{"0 OR 0", 0},
		{"2 OR 0", -1},
		{"NOT 0", -1},
		{"NOT 7", 0},
		{"$FF & $0F", 15},
		{"$F0 | $0F", 255},
		{"$FF ^ $0F", 240},
		// unary operators
		{"!0", -1},
		{"!$FFFF", -0x10000},
		{"-(-5)", 5},
		{"||-5", 5},
		{"||$80000000", math.MinInt32},
		{"-$80000000", math.MinInt32},
		{">|$80000000", 32},
		{">|1", 1},
		{">|255", 8},
		{">| 0", 0},
		{"|<5", 32},
		{"|< 32", 1},
		{"|< 31", math.MinInt32},
		{"|< 33", 2},
		{"^^100", 10},
		{"^^ 17", 4},
		// the square root reads its operand unsigned (Parallax, ledger entry 48)
		{"^^-1", 0xFFFF},
		{"^^(-1)", 0xFFFF},
		{"^^$FFFFFFFF", 0xFFFF},
		{"^^$7FFFFFFF", 0xB504},
		// the products: the high word of the signed product (Parallax, ledger
		// entry 26)
		{"$ffff0000 ** $ffff0000", 1},
		{"$12345678 ** $9abcdef0", -0x07336C2A}, // $F8CC93D6
		{"-1 ** -1", 0},
		{"$80000000 ** 2", -1},
		{"$ffffffff ** $ffffffff", 0},
		{"$0000ffff ** $0001ffff", 1},
		{"$7fffffff ** $7fffffff", 0x3FFFFFFF},
		{"7 ** 3", 0},
		{"$80000000 ** $80000000", 0x40000000},
		// conversions of floats; a negative half goes away from zero
		// (Parallax, ledger entry 51)
		{"round(1.4)", 1},
		{"round(1.5)", 2},
		{"round(2.5)", 3},
		{"round(0.5)", 1},
		{"round(-0.5)", -1},
		{"round(-0.6)", -1},
		{"round(-1.5)", -2},
		{"round(-1.6)", -2},
		{"round(-2.5)", -3},
		{"round(-2147483648.0)", math.MinInt32},
		{"round(0.49999997)", 1},
		{"round(2147483520.0)", 0x7FFFFF80},
		{"trunc(1.9)", 1},
		{"trunc(-1.9)", -1},
		{"round(2.0e0 * 2.5)", 5},
		{"round(1.5) + 1", 3},
		{"3 + round(1.5)", 5},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			got := conValue(t, tc.expr)
			if got.Float || got.Value != tc.want {
				t.Errorf("%s = %#x (float %v), want %#x", tc.expr, uint32(got.Value), got.Float, uint32(tc.want))
			}
		})
	}
}

// Float expressions fold in single precision to the bits OpenSpin's compiler
// gave for them, except where Parallax's compiler gave others, which are
// noted.
func TestFloatExpressions(t *testing.T) {
	for _, tc := range []struct {
		expr string
		want uint32
	}{
		{"1.5 + 2.25", 0x40700000},
		{"1.5 * 2.0", 0x40400000},
		{"3.0 / 2.0", 0x3FC00000},
		{"1.5 - 2.5", 0xBF800000},
		{"1.5 #> 2.5", 0x40200000},
		{"1.5 <# 2.5", 0x3FC00000},
		{"1.5 < 2.5", 0x3F800000},
		{"1.5 == 1.5", 0x3F800000},
		{"2.5 <> 2.5", 0},
		{"||-1.5", 0x3FC00000},
		{"-(1.5)", 0xBFC00000},
		{"-0.0", 0x80000000},
		{"^^2.0", 0x3FB504F3},
		{"^^0.0", 0},
		{"1.5 AND 2.5", 0x3F800000},
		{"0.0 OR 0.0", 0},
		{"NOT 1.5", 0},
		{"NOT -0.0", 0},
		{"-0.0 AND 1.0", 0x3F800000},
		{"float(3)", 0x40400000},
		{"float(-3) * 0.5", 0xBFC00000},
		{"float(round(2.5))", 0x40400000},
		{"float($7FFFFFFF)", 0x4F000000},
		{"float($80000001)", 0xCF000000},
		{"float(-1)", 0xBF800000},
		{"1.5e0 + 1e0", 0x40200000},
		{"1_0.5_0", 0x41280000},
		{"5e-1", 0x3F000000},
		{"3.4e38", 0x7F7FC99E},
		{"1.0e-45", 1},
		{"1.0e-46", 0},
		{"3.4e38 * 10.0", 0x7F800000},
		{"-3.4e38 * 10.0", 0xFF800000},
		{"1.0e-45 / 2.0", 0},
		{"1.0e-45 * 0.5", 0},
		// A tie rounds away from zero (Parallax, ledger entry 49).
		{"16777217.0", 0x4B800001},
		{"16777219.0", 0x4B800002},
		{"16777221.0", 0x4B800003},
		{"float($1000001)", 0x4B800001},
		{"float($1000005)", 0x4B800003},
		{"float(-$1000001)", 0xCB800001},
		{"1.0 / 0.0", 0x7F800000},
		{"-1.0 / 0.0", 0xFF800000},
		// NaN, which every host makes differently, is always the same.
		{"0.0 / 0.0", 0x7FC00000},
		{"0.0 / 0.0 * 0.0", 0x7FC00000},
		{"(0.0 / 0.0) + 1.0", 0x7FC00000},
		{"-1.0 / 0.0 + 1.0 / 0.0", 0x7FC00000},
		{"||(0.0 / 0.0)", 0x7FC00000},
		{"-(0.0 / 0.0)", 0xFFC00000},
		{"(0.0 / 0.0) == (0.0 / 0.0)", 0x3F800000},
		{"(0.0 / 0.0) < 1.0", 0},
		{"1.0 < (0.0 / 0.0)", 0},
		{"1.0 #> (0.0 / 0.0)", 0x3F800000},
		{"(0.0 / 0.0) #> 1.0", 0x7FC00000},
		{"(0.0 / 0.0) <# 1.0", 0x7FC00000},
		{"1.0 <# (0.0 / 0.0)", 0x3F800000},
		{"NOT (0.0 / 0.0)", 0},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			got := conValue(t, tc.expr)
			if !got.Float || uint32(got.Value) != tc.want {
				t.Errorf("%s = %#08x (float %v), want %#08x", tc.expr, uint32(got.Value), got.Float, tc.want)
			}
		})
	}
}

// ROUND and TRUNC of a float beyond the range of an int32 are the error
// "Floating-point overflow", which blames the ROUND or TRUNC, as Parallax's
// compiler refuses them (ledger entry 28). NaN gives 0 on every host.
func TestFloatToIntegerExpressions(t *testing.T) {
	for _, tc := range []struct {
		expr string
		want int32
	}{
		{"round(2147483520.0)", 2147483520},
		{"trunc(2147483520.0)", 2147483520},
		{"trunc(-2147483648.0)", math.MinInt32},
		{"round(-2147483648.0)", math.MinInt32},
		{"round(0.0 / 0.0)", 0},
		{"trunc(0.0 / 0.0)", 0},
		{"trunc(-(0.0 / 0.0))", 0},
		{"round(3.0e3)", 3000},
		{"trunc(-3.0e3)", -3000},
	} {
		if got := conValue(t, tc.expr); got.Float || got.Value != tc.want {
			t.Errorf("%s = %#x (float %v), want %#x", tc.expr, uint32(got.Value), got.Float, uint32(tc.want))
		}
	}
	for _, tc := range []struct {
		expr string
		at   string // the element the error blames
	}{
		{"round(3.0e9)", "round"},
		{"round(-3.0e9)", "round"},
		{"trunc(3.0e9)", "trunc"},
		{"trunc(-3.0e9)", "trunc"},
		{"trunc(1.0e20)", "trunc"},
		{"trunc(-1.0e20)", "trunc"},
		{"trunc(2147483648.0)", "trunc"},
		{"round(2147483648.0)", "round"},
		{"round(1.0 / 0.0)", "round"},
		{"trunc(-1.0 / 0.0)", "trunc"},
		{"1 + round(3.0e9)", "round"},
	} {
		src := "CON\n  a = " + tc.expr + "\n"
		_, err := Constants(lexSrc(src), symbols.NewTable(), FirstPass)
		if err == nil || err.Msg != errtext.FloatOverflow {
			t.Errorf("%s: error %v, want %q", tc.expr, err, errtext.FloatOverflow)
			continue
		}
		if got := src[err.Start:err.End]; got != tc.at {
			t.Errorf("%s: blames %q, want %q", tc.expr, got, tc.at)
		}
	}
	// A value with a name not yet defined is not known on the first pass, and is
	// not refused there.
	if got, err := Constants(lexSrc("CON\n  a = b + round(3.0e9)\n"), symbols.NewTable(), FirstPass); err != nil || len(got) != 0 {
		t.Errorf("an undefined name with an overflow on the first pass: %v, %v", got, err)
	}
}

// A literal is rounded once, from its exact value: a literal just under
// halfway between two floats goes to the float below, and one exactly halfway
// goes away from zero (Parallax, ledger entries 49 and 50). OpenSpin rounds it
// to a double first, which takes the first up to the halfway double, and then
// to the even float, 3F800002.
func TestLiteralRoundedOnce(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want uint32
	}{
		{"1.00000017881393432617187499", 0x3F800001}, // Parallax
		{"1.000000178813934326171875", 0x3F800002},   // the tie, 1 + 1.5 * 2**-23
		{"1.000000119209289550781250", 0x3F800001},   // exactly 1 + 2**-23
		{"1.0000000596046447753906250", 0x3F800001},  // the tie 1 + 2**-24: away from zero
		{"1.0000000596046447753906249", 0x3F800000},
	} {
		if got := conValue(t, tc.src); !got.Float || uint32(got.Value) != tc.want {
			t.Errorf("%s = %#08x, want %#08x", tc.src, uint32(got.Value), tc.want)
		}
	}
	// OpenSpin's two roundings, which the first literal does not take.
	twice, err := strconv.ParseFloat("1.00000017881393432617187499", 64)
	if err != nil || math.Float32bits(float32(twice)) != 0x3F800002 {
		t.Fatalf("a double then a float: %#08x, %v", math.Float32bits(float32(twice)), err)
	}
}

// Float arithmetic is single precision at every step: the sum below is not
// the double sum rounded once.
func TestSinglePrecision(t *testing.T) {
	if got := conValue(t, "16777216.0 + 1.0 + 1.0"); uint32(got.Value) != 0x4B800000 {
		t.Errorf("16777216.0 + 1.0 + 1.0 = %#08x, want 0x4B800000", uint32(got.Value))
	}
}

// An expression holds sixteen values at most while it is read; the seventeenth
// is an error, and the error is blamed on the last closing parenthesis, where
// the levels left behind end.
func TestPendingValues(t *testing.T) {
	// nested(k) holds k+2 values at its deepest: the 1s of 1+(1+(...(1+1)...)).
	nested := func(k int) string { return strings.Repeat("1+(", k) + "1+1" + strings.Repeat(")", k) }
	if got := conValue(t, nested(14)); got.Value != 16 {
		t.Errorf("sixteen pending values: %d, want 16", got.Value)
	}
	src := "CON\n  a = " + nested(15) + "\n"
	_, err := Constants(lexSrc(src), symbols.NewTable(), FirstPass)
	if err == nil || err.Msg != errtext.ExpressionTooComplex {
		t.Fatalf("seventeen pending values: error %v", err)
	}
	// The error is found when the seventeenth value is read, and the resolver
	// goes on reading to the closing parenthesis of each level it leaves.
	if last := strings.LastIndex(src, ")"); err.Start != last || err.End != last+1 {
		t.Errorf("blames %d..%d, want the last parenthesis, %d", err.Start, err.End, last)
	}

	// Values that have been used are not pending: a long chain holds two.
	long := strings.TrimSuffix(strings.Repeat("1+", 200), "+")
	if got := conValue(t, long); got.Value != 200 {
		t.Errorf("a chain of 200 terms: %d", got.Value)
	}
	// So does a run of operators on one term.
	if got := conValue(t, strings.Repeat("- ", 31)+"5"); got.Value != -5 {
		t.Errorf("thirty-one negations of 5: %d", got.Value)
	}
}

// An expression holds 32 operators at most while their operands are read; the
// thirty-third is an error that blames it, wherever it is, as Parallax's
// compiler refuses a longer run (ledger entry 40).
func TestPendingOperators(t *testing.T) {
	neg := func(k int) string { return strings.Repeat("- ", k) }
	not := func(k int) string { return strings.Repeat("!", k) }
	// nots(k) is k NOTs of 5, each with its own parentheses.
	nots := func(k int) string { return strings.Repeat("!(", k) + "5" + strings.Repeat(")", k) }

	for _, tc := range []struct {
		name string
		expr string
		want int32
	}{
		{"32 NOTs", not(32) + "5", 5},
		{"32 negations", neg(32) + "5", 5},
		{"a binary operator and 31 negations", "1 + " + neg(31) + "5", -4},
		{"31 negations of a sum", neg(31) + "(1 + 2)", -3},
		{"32 NOTs in parentheses", nots(32), 5},
		{"32 negations, 12 in ROUND", neg(20) + "round(" + neg(12) + "5.0)", 5},
		// Operators that do not wait together are not counted together: 41
		// operators, of which 21 wait at most.
		{"two runs of 20 negations", neg(20) + "5 + " + neg(20) + "5", 10},
	} {
		if got := conValue(t, tc.expr); got.Value != tc.want {
			t.Errorf("%s: %d, want %d", tc.name, got.Value, tc.want)
		}
	}

	for _, tc := range []struct {
		name string
		expr string
		at   int // the byte of the expression the error blames
		col  int // its column in the source line, from 1
	}{
		{"33 NOTs", not(33) + "5", 32, 39},
		{"33 negations", neg(33) + "5", 64, 71},
		{"a binary operator and 32 negations", "1 + " + neg(32) + "5", 66, 73},
		{"32 negations, then a binary operator", neg(32) + "(1 + 2)", 67, 74},
		{"33 NOTs in parentheses", nots(33), 64, 71},
		{"33 negations, 13 in ROUND", neg(20) + "round(" + neg(13) + "5.0)", 70, 77},
	} {
		src := "CON\n  a = " + tc.expr + "\n"
		_, err := Constants(lexSrc(src), symbols.NewTable(), FirstPass)
		if err == nil || err.Msg != errtext.ExpressionTooComplex {
			t.Errorf("%s: error %v, want %q", tc.name, err, errtext.ExpressionTooComplex)
			continue
		}
		at := len("CON\n  a = ") + tc.at
		if err.Start != at || err.End != at+1 {
			t.Errorf("%s: blames %q at %d, want %q at %d", tc.name, src[err.Start:err.End], err.Start, src[at:at+1], at)
		}
		if err.Pos.Line != 2 || err.Pos.Col != tc.col {
			t.Errorf("%s: at %d:%d, want 2:%d", tc.name, err.Pos.Line, err.Pos.Col, tc.col)
		}
	}

	// A binary operator also holds a value, so a sum nested to 16 values is
	// accepted and to 17 is refused.
	right := func(k int) string { return strings.Repeat("1+(", k-1) + "1" + strings.Repeat(")", k-1) }
	if got := conValue(t, right(16)); got.Value != 16 {
		t.Errorf("a sum nested to 16 values: %d, want 16", got.Value)
	}
	src := "CON\n  a = " + right(17) + "\n"
	if _, err := Constants(lexSrc(src), symbols.NewTable(), FirstPass); err == nil || err.Msg != errtext.ExpressionTooComplex {
		t.Errorf("a sum nested to 17 values: error %v, want %q", err, errtext.ExpressionTooComplex)
	}
}

// A constant of the other kind than the expression's first is an error at that
// constant, and the message is Parallax's one for every mix, whichever kind
// came first (ledger entry 23). An integer operator in a float expression
// keeps its own message.
func TestKindMixing(t *testing.T) {
	for _, tc := range []struct {
		expr string
		msg  errtext.Error
		at   string // the element the error blames
	}{
		{"1 + 2.0", errtext.FloatInInteger, "2.0"},
		{"1.5 + 2", errtext.FloatInInteger, "2"},
		{"1 + float(2)", errtext.FloatInInteger, "float"},
		{"1.5 + round(2.0)", errtext.FloatInInteger, "round"},
		{"1.5 + trunc(2.0)", errtext.FloatInInteger, "trunc"},
		{"1.5 << 2", errtext.IntegerOperatorInFloat, "<<"},
		{"1.5 + !2.0", errtext.IntegerOperatorInFloat, "!"},
		{"1 + !2.0", errtext.FloatInInteger, "2.0"},
		{"1.5 // 2.0", errtext.IntegerOperatorInFloat, "//"},
		{"1 + 1.5", errtext.FloatInInteger, "1.5"},
		// An error inside the parentheses is left standing when the next
		// element is the closing one, and the closing one is then blamed; any
		// other element is the error.
		{"round(1)", errtext.FloatInInteger, ")"},
		{"float(1.5)", errtext.FloatInInteger, ")"},
		{"float(1.5 + 2)", errtext.ExpectedRightParen, "+"},
		{"trunc(1 + 2.0)", errtext.ExpectedRightParen, "+"},
		{"^^ -1.0", errtext.SqrtOfNegative, "^^"},
	} {
		src := "CON\n  a = " + tc.expr + "\n"
		_, err := Constants(lexSrc(src), symbols.NewTable(), FirstPass)
		if err == nil || err.Msg != tc.msg {
			t.Errorf("%s: error %v, want %q", tc.expr, err, tc.msg)
			continue
		}
		if got := src[err.Start:err.End]; got != tc.at {
			t.Errorf("%s: blames %q, want %q", tc.expr, got, tc.at)
		}
	}
}

// A division by zero in a constant is an error at the operator, in integer
// mode, however the zero comes: a float division is not one.
func TestDivideByZeroIsAnError(t *testing.T) {
	for _, tc := range []struct{ expr, op string }{
		{"1 / 0", "/"},
		{"1 // 0", "//"},
		{"-7 / 0", "/"},
		{"0 // 0", "//"},
		{"5 / (3 - 3)", "/"},
		{"$80000000 // (1 - 1)", "//"},
	} {
		src := "CON\n  a = " + tc.expr + "\n"
		_, err := Constants(lexSrc(src), symbols.NewTable(), FirstPass)
		if err == nil || err.Msg != errtext.DivideByZero {
			t.Errorf("%s: error %v, want %q", tc.expr, err, errtext.DivideByZero)
			continue
		}
		if got := src[err.Start:err.End]; got != tc.op {
			t.Errorf("%s: blames %q, want %q", tc.expr, got, tc.op)
		}
	}
	// With a name not yet defined the division is not made, so a constant may
	// divide by one defined later.
	src := "CON\n  a = 1 / z\n  z = 0\n"
	if _, err := Constants(lexSrc(src), symbols.NewTable(), FirstPass); err != nil {
		t.Errorf("1 / z with z undefined: %v", err)
	}
	tab := symbols.NewTable()
	if _, err := Constants(lexSrc(src), tab, FirstPass); err != nil {
		t.Fatal(err)
	}
	if _, err := Constants(lexSrc(src), tab, SecondPass); err == nil || err.Msg != errtext.DivideByZero {
		t.Errorf("1 / z with z = 0, on the second pass: error %v", err)
	}
}

// The resolver leaves the cursor on the element that ended the expression, and
// resolves one expression at a time.
func TestResolveStopsAtTheEnd(t *testing.T) {
	f := lexSrc("1 + 2 , 3 * 4 ]\n")
	cur := f.Cursor()
	r := NewResolver(f, cur, symbols.NewTable())
	for i, want := range []struct {
		value int32
		next  symbols.Type
	}{{3, symbols.Comma}, {12, symbols.RightB}} {
		res, err := r.Resolve(Options{MustResolve: true})
		if err != nil || res.Value != want.value || res.Float || res.Undefined {
			t.Fatalf("expression %d: %+v, %v; want %d", i, res, err, want.value)
		}
		if tok, _ := cur.Next(); tok.Type != want.next {
			t.Fatalf("expression %d ends before %v, want %v", i, tok.Type, want.next)
		}
	}
}

// A name no table has is undefined: 0 and flagged without MustResolve, and an
// error with it, at the name.
func TestUndefinedNames(t *testing.T) {
	tab := symbols.NewTable()
	tab.Add("K", symbols.Con, 7, 0)
	for _, tc := range []struct {
		src       string
		undefined bool
		value     int32
	}{
		{"k + 1", false, 8},
		{"nothere + 1", true, 0},
		{"1 + nothere * 2", true, 0},
		{"-nothere", true, 0},
		{"child#thing + 1", true, 0},
	} {
		f := lexSrc(tc.src + "\n")
		res, err := NewResolver(f, f.Cursor(), tab).Resolve(Options{})
		if err != nil || res.Undefined != tc.undefined || (!res.Undefined && res.Value != tc.value) {
			t.Errorf("%s: %+v, %v", tc.src, res, err)
		}
		if tc.undefined {
			f = lexSrc(tc.src + "\n")
			_, err = NewResolver(f, f.Cursor(), tab).Resolve(Options{MustResolve: true})
			if err == nil || err.Msg != errtext.UndefinedSymbol {
				t.Errorf("%s, resolved: error %v", tc.src, err)
			}
		}
	}
}

// A name defined after the expression is read is not found by it, and one
// defined before is.
func TestResolverSeesTheTable(t *testing.T) {
	f := lexSrc("k\nk\n")
	tab := symbols.NewTable()
	cur := f.Cursor()
	r := NewResolver(f, cur, tab)
	if res, err := r.Resolve(Options{}); err != nil || !res.Undefined {
		t.Fatalf("before the definition: %+v, %v", res, err)
	}
	if _, err := cur.Next(); err != nil { // the end of the line
		t.Fatal(err)
	}
	tab.Add("K", symbols.Con, 9, 0)
	if res, err := r.Resolve(Options{}); err != nil || res.Undefined || res.Value != 9 {
		t.Fatalf("after the definition: %+v, %v", res, err)
	}
}

// A constant of an object is read as OBJ#NAME, from the symbols kept under the
// object's file number.
func TestObjectConstants(t *testing.T) {
	tab := symbols.NewTable()
	tab.Add("O", symbols.Obj, 1<<8|3, 0)
	tab.Add(symbols.ObjectName("SIZE", 1), symbols.ObjCon, 5, 0)
	tab.Add(symbols.ObjectName("SCALE", 1), symbols.ObjConFloat, int32(math.Float32bits(1.5)), 0)
	tab.Add(symbols.ObjectName("SIZE", 0), symbols.ObjCon, 99, 0)
	for _, tc := range []struct {
		src   string
		want  int32
		float bool
		err   errtext.Error
	}{
		{"o#size * 2", 10, false, ""},
		{"o#scale * 2.0", int32(math.Float32bits(3)), true, ""},
		{"o#nothere", 0, false, errtext.ExpectedConstantName},
		{"o#", 0, false, errtext.ExpectedConstantName},
		{"o#5", 0, false, errtext.ExpectedConstantName},
		{"o + 1", 0, false, errtext.ExpectedPound},
	} {
		f := lexSrc(tc.src + "\n")
		res, err := NewResolver(f, f.Cursor(), tab).Resolve(Options{MustResolve: true})
		switch {
		case tc.err != "" && (err == nil || err.Msg != tc.err):
			t.Errorf("%s: error %v, want %q", tc.src, err, tc.err)
		case tc.err == "" && (err != nil || res.Value != tc.want || res.Float != tc.float):
			t.Errorf("%s: %+v, %v; want %#x", tc.src, res, err, tc.want)
		}
	}
}

// An element in lexical error is the error wherever the expression reads it:
// as its first element, after "@", after ":" in an operand, and after the "#"
// of a constant of an object, of a known object or of a name not yet defined.
func TestLexicalErrorsInAnExpression(t *testing.T) {
	tab := symbols.NewTable()
	tab.Add("O", symbols.Obj, 1<<8|3, 0)
	for _, tc := range []struct {
		src     string
		operand *Operand
	}{
		{"`", nil},
		{"1 + `", nil},
		{"@`", &Operand{}},
		{":`", &Operand{}},
		{"o#`", nil},
		{"later#`", nil},
	} {
		src := tc.src + "\n"
		f := lexSrc(src)
		_, err := NewResolver(f, f.Cursor(), tab).Resolve(Options{Operand: tc.operand})
		if err == nil || err.Msg != errtext.UnrecognizedChar || src[err.Start:err.End] != "`" {
			t.Errorf("%s: error %v", tc.src, err)
		}
	}
}

// In a DAT operand a register, "$", a DAT symbol and "@" are terms.
func TestOperands(t *testing.T) {
	tab := symbols.NewTable()
	tab.Add("LBL", symbols.DatLong, 0x44, 0x40)
	tab.Add("BYT", symbols.DatByte, 0x45, 0x41)
	tab.Add("FAR", symbols.DatLong, 0x44, 0x7C4)
	tab.Add("SPACE", symbols.DatLongRes, 0x48, 0x50)
	tab.Add(symbols.LocalLabel("HERE", 7), symbols.DatLong, 0x4C, 0x60)
	op := &Operand{Org: 0x40, LocalCounter: 7}
	for _, tc := range []struct {
		src     string
		operand *Operand
		want    int32
		err     errtext.Error
		at      string
	}{
		{"lbl", op, 0x10, "", ""},
		{"lbl + 1", op, 0x11, "", ""},
		{"space", op, 0x14, "", ""},
		{"lbl", nil, 0x44, "", ""},
		{"@lbl", nil, 0x44, "", ""},
		{"@byt + 1", op, 0x46, "", ""},
		{"$", op, 0x10, "", ""},
		{"$ + 2", op, 0x12, "", ""},
		{"par", op, 0x1F0, "", ""},
		{"par + 1", op, 0x1F1, "", ""},
		{":here", op, 0x18, "", ""},
		{":lbl", op, 0x10, "", ""}, // no local label of the name: the element stays the name's
		{"byt", op, 0, errtext.AddressNotLong, "byt"},
		{"far", op, 0, errtext.AddressOutOfRange, "far"},
		{"$", nil, 0, errtext.DollarNotAllowed, "$"},
		{"par", nil, 0, errtext.RegisterNotAllowed, "par"},
		{"1.5 + par", op, 0, errtext.FloatInInteger, "par"},
		{"1.5 + lbl", op, 0, errtext.FloatInInteger, "lbl"},
		{"1.5 + @lbl", op, 0, errtext.FloatInInteger, "@"},
		{"@1", op, 0, errtext.ExpectedDatSymbol, "1"},
		{"@par", op, 0, errtext.ExpectedDatSymbol, "par"},
		{":", op, 0, errtext.ExpectedLocalSymbol, ":"},
		{":zzz", op, 0, errtext.UndefinedSymbol, ":zzz"},
	} {
		src := tc.src + "\n"
		f := lexSrc(src)
		res, err := NewResolver(f, f.Cursor(), tab).Resolve(Options{MustResolve: true, Operand: tc.operand})
		switch {
		case tc.err != "":
			if err == nil || err.Msg != tc.err || strings.TrimRight(src[err.Start:err.End], "\n") != tc.at {
				t.Errorf("%s: error %v, want %q at %q", tc.src, err, tc.err, tc.at)
			}
		case err != nil || res.Value != tc.want || res.Float:
			t.Errorf("%s: %+v, %v; want %#x", tc.src, res, err, tc.want)
		}
	}
}
