package compile

import (
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
)

// exprObject returns an object whose tokens are expr, a line of a source
// of the given language version, being compiled in the given block.
func exprObject(t *testing.T, version int, block blockKind, expr string) *object {
	t.Helper()
	o, err := newObject(NewSession(), lexV(t, version, expr))
	if err != nil {
		t.Fatal(err)
	}
	o.block = block
	return o
}

// atLineEnd requires the cursor to be at the end of the expression's line.
func atLineEnd(t *testing.T, what string, o *object) {
	t.Helper()
	if typ := o.cur.peek(); typ != spin2.TypeEnd {
		t.Errorf("%s: the expression ends before a %v, want the end of the line", what, typ)
	}
}

// The values and types of the constant expressions the pnut-ts research
// confirmed with pnut-ts 1.55.12, and the corners of the grammar: CON
// constants unless marked Spin2, a method's expression tried as a
// constant.
func TestConstantExpressions(t *testing.T) {
	const (
		intT   = spin2.TypeConInt
		floatT = spin2.TypeConFloat
	)
	for _, c := range []struct {
		expr    string
		version int
		want    uint32
		typ     spin2.ElementType
	}{
		{"1.0 < 2.0", 41, 0x3F800000, floatT},
		{"1.0 <=> 2.0", 41, 0xBF800000, floatT},
		{"1.0 <. 2.0", 41, 0xFFFFFFFF, floatT},
		{"3 SCAS -4", 41, 0xFFFFFFFF, intT},
		{"-7 / 2", 41, 0xFFFFFFFD, intT},
		{"$80000000 / -1", 41, 0x80000000, intT},
		{"$80 SIGNX 7", 41, 0xFFFFFF80, intT},
		{"1 FRAC 3", 41, 0x55555555, intT},
		{"ROUND(2.5)", 41, 3, intT},
		{"TRUNC(-2.5)", 41, 0xFFFFFFFE, intT},
		{"FLOAT(-3)", 41, 0xC0400000, floatT},
		{"SQRT $FFFFFFFF", 41, 0xFFFF, intT},
		{"ENCOD 0", 41, 0, intT},
		// POW folds as a float operation on the integers' bit patterns,
		// and leaves the expression an integer one.
		{"2 POW 3", 51, 0x3F7FF662, intT},
		{"1 +. 2", 41, 3, intT},
		{"-(1.5)", 41, 0xBFC00000, floatT},
		// Binary operators of one precedence are left-associative.
		{"10-3-2", 41, 5, intT},
		{"100/10/5", 41, 2, intT},
		// Any non-zero decision is true, -0.0 included; ? : takes the rest
		// of the expression as its true and its false value.
		{"-0.0 ? 5.0 : 6.0", 41, 0x40A00000, floatT},
		{"0 ? 1 : 0 ? 2 : 3", 41, 3, intT},
		{"1 ? 0 ? 5 : 6 : 7", 41, 6, intT},
		{"1 + 2 ? 3 : 4", 41, 3, intT},
		// Counts of 32 and above are taken modulo 32.
		{"$8000_0000 SAR 33", 41, 0xC0000000, intT},
		{"1 << 33", 41, 2, intT},
		{"$8765_4321 ROL 36", 41, 0x76543218, intT},
		{"DECOD 32", 41, 1, intT},
		{"+ +. 5", 41, 5, intT},
		{"- -5", 41, 5, intT},
		{"NOT 0", 41, 0xFFFFFFFF, intT},
		{"PA", 41, 0x1F6, intT},
		{"TRUE", 41, 0xFFFFFFFF, intT},
		{`"A"`, 41, 0x41, intT},
	} {
		o := exprObject(t, c.version, inConBlock, c.expr)
		v, err := o.getValue(exprIntOrFloat, resolveMust)
		if err != nil {
			t.Errorf("%s: %v", c.expr, err)
			continue
		}
		if got := conSymbol(v); got != (symbol{Type: c.typ, Value: c.want}) || !v.resolved {
			t.Errorf("%s = %v %#08x (resolved %v), want %v %#08x", c.expr, got.Type, got.Value, v.resolved, c.typ, c.want)
		}
		atLineEnd(t, c.expr, o)
	}
}

// Without {Spin2_v51} POW is a name, and ends the expression before it.
func TestPowBeforeVersion51(t *testing.T) {
	_, err := compileConV(t, 50, "CON\n  X = 2 POW 3\n")
	wantError(t, "POW at v50", err, errtext.ExpectedCommaOrEnd, 2)
}

// A method's expression is tried as a constant: its integer form folds
// every operator, it takes no names, and one that is not a constant leaves
// the cursor where it was.
func TestTrySpin2(t *testing.T) {
	for _, c := range []struct {
		expr string
		want uint32
	}{
		{"1.0 + 2.0", 0x7F800000},
		{"1.0 < 2.0", 0xFFFFFFFF},
		{"-(1.5)", 0xC0400000},
		{"-1.5", 0xBFC00000},
		{"-5", 0xFFFFFFFB},
		{"#PA", 0x1F6},
		{"2 + 3 * 4", 14},
		{"TRUE", 0xFFFFFFFF},
	} {
		o := assignment(t, c.expr)
		v, ok, err := o.trySpin2()
		if err != nil || !ok || v != c.want {
			t.Errorf("%s = %#08x, %v, %v; want %#08x", c.expr, v, ok, err, c.want)
		}
		atLineEnd(t, c.expr, o)
	}
	for _, expr := range []string{"X + 1", "1 + X", "-X", "FLOAT(1)", "-(X)"} {
		o := assignment(t, expr)
		if _, ok, err := o.trySpin2(); ok || err != nil {
			t.Errorf("%s: constant %v, error %v; want not a constant", expr, ok, err)
		}
		if o.cur.mark() != 2 {
			t.Errorf("%s: cursor at %d after the try, want 2", expr, o.cur.mark())
		}
	}
	_, _, err := assignment(t, "1/0").trySpin2()
	wantError(t, "1/0 in a method", err, errtext.DivideByZeroDiv, 1)
}

// assignment returns an object whose tokens are x := expr, a line of a
// method, with the cursor at expr.
func assignment(t *testing.T, expr string) *object {
	t.Helper()
	o := exprObject(t, 51, inOtherBlock, "  x := "+expr)
	o.cur.get()
	o.cur.get()
	return o
}

// A name not yet defined leaves the expression unresolved, with no error
// from any operation after it, the branches of ? : included.
func TestUnresolvedExpressions(t *testing.T) {
	for _, expr := range []string{"U + (1/0)", "U ? 1/0 : 2", "-U", "U.V * 2", "@U"} {
		o := exprObject(t, 41, inConBlock, expr)
		v, err := o.getValue(exprIntOrFloat, resolveTry)
		if err != nil || v.resolved {
			t.Errorf("%s: resolved %v, error %v; want unresolved", expr, v.resolved, err)
		}
		atLineEnd(t, expr, o)
	}
	o := exprObject(t, 41, inConBlock, "(1/0) + U")
	_, err := o.getValue(exprIntOrFloat, resolveTry)
	wantError(t, "(1/0) + U", err, errtext.DivideByZeroDiv, 1)
}

// A child object's constant is read as one constant at the object name's
// position, and stepped back over as one token.
func TestObjectConstant(t *testing.T) {
	o := exprObject(t, 41, inConBlock, "C.K + 1")
	o.main.Add("C", symbols.Own, symbol{Type: spin2.TypeObj, Value: 2 << 24})
	o.main.Add("K", 2, symbol{Type: spin2.TypeObjConInt, Value: 41})
	v, err := o.getValue(exprIntOrFloat, resolveMust)
	if err != nil || v.v != 42 {
		t.Errorf("C.K + 1 = %d, %v; want 42", v.v, err)
	}
	o = exprObject(t, 41, inConBlock, "1 + C.K")
	o.main.Add("C", symbols.Own, symbol{Type: spin2.TypeObj, Value: 2 << 24})
	o.main.Add("K", 2, symbol{Type: spin2.TypeObjConFloat, Value: 0x3F800000})
	o.cur.get()
	o.cur.get()
	if tok, err := o.getObj(); err != nil || tok.Type != spin2.TypeConFloat || tok.Pos.Offset != 4 {
		t.Errorf("C.K read as %v at offset %d, %v; want a float constant at C", tok.Type, tok.Pos.Offset, err)
	}
	o.cur.back()
	if o.cur.mark() != 2 || o.cur.cur.Type != spin2.TypeOp {
		t.Errorf("back over C.K: next %d, current %v; want next 2, current the +", o.cur.mark(), o.cur.cur.Type)
	}
	o = exprObject(t, 41, inConBlock, "C.J")
	o.main.Add("C", symbols.Own, symbol{Type: spin2.TypeObj, Value: 2 << 24})
	_, err = o.getValue(exprIntOrFloat, resolveMust)
	wantError(t, "C.J, J not in C", err, errtext.ExpectedObjectMember, 1)
}

// errorReach is where each error text of the constant evaluator and the
// CON block compiler is raised by a test: U is TestErrorReach or another
// test of this package, E an EXCEPT case of the regression corpus that
// raises it in a CON block. A text whose EXCEPT cases raise it in a block
// compiled later has those cases named under "later".
//
//	text                                         reach  EXCEPT cases
//	Expected a constant, unary operator, or "("  U      later: exception_test_008, _009
//	Integer operator not allowed in floating-.   U E    gen_err_c_ionaifpe
//	Floating-point not allowed in integer ...    U E    gen_err_c_fpnaiie
//	Integer not allowed in floating-point ...    U E    gen_err_c_inaifpe
//	Floating-point overflow (m344)               U E    gen_err_c_fpo_m344
//	Expected a register symbol                   U      later: gen_err_c_eregsym
//	SIZEOF() is only allowed in DAT, VAR, ...    U E    gen_err_c_soioa
//	OFFSETOF() is only allowed in DAT, VAR, ...  U E    gen_err_c_ooioa
//	"$" (DAT origin) is only allowed in DAT ...  U E    gen_err_c_dioa
//	"$$" (DITTO index) is only allowed ...       U E    gen_err_c_diioa
//	Register is not allowed here                 U      later: gen_err_c_register_in_array_size
//	Expected a DAT symbol                        U      later: gen_err_c_eads
//	Expected a structure name (m201)             U E    gen_err_b_easn_m201 (dat_test.go)
//	Expected a local symbol                      U E    gen_err_d_eals (dat_test.go)
//	Expected "#"                                 U      dat_test.go TestOperandErrors
//	Expected an object constant, structure, .    U      the OBJ stage's cases
//	Expected a constant name (m081)              U E    gen_err_c_eacn
//	Undefined symbol                             U E    gen_err_c_us
//	Expected "("                                 U      later: gen_err_c_eleft
//	Expected ")" (m301)                          U      later: gen_err_c_eright_m301
//	Expected "]" (m311)                          U      later: gen_err_c_erightb_m311
//	Expected ":"                                 U      later: gen_err_c_ecolon_ternary
//	Expected "," or end of line                  U      later: gen_err_c_ecoeol
//	Expected a unique constant name ... (m210)   U E    gen_err_b_eaucnpos_m210, _dup
//	Expected a unique constant name ... (m211)   U E    gen_err_b_eaucnpos_m211
//	Expected "=", "[" ",", or end of line        U E    gen_err_b_eelcoeol
//	"NAME" requires {Spin2_vNN} or later         U E    gen_err_b_requires_version
//	Expected a unique STRUCT name                U E    gen_err_b_eausn
//	Expected "(" or "="                          U E    gen_err_b_eloe
//	Expected ")" (m300)                          U
//	Symbol is already defined (m541)             U E    gen_err_b_siad_m541
//	Block designator must be in first column     U      later: gen_err_b_bdmbifc (a PUB)
//	Divide by zero (m141-m145)                   U E    gen_err_c_dbz_m141 to _m145
//	Division overflow                            U E    gen_err_c_divo
//	Floating-point overflow (m342), (m343)       U E    gen_err_c_fpo_m342, _m343, _fge, _fle
//
// The folder's texts are reached by package fold's tests, m145 here too.
// m450 and m451 (inline PASM2 locals) are raised by the evaluator but
// reached with the method compiler; m200, a method's SIZEOF of a name that
// is not a structure, with it too.
type errorReach struct {
	text    errtext.Error
	version int
	src     string // a CON block, or with block set an expression
	line    int
	block   blockKind
	mode    exprMode
	spin2   bool // the expression is a method's
}

func TestErrorReach(t *testing.T) {
	for _, c := range []errorReach{
		{text: errtext.ExpectedTerm, src: "CON\n  X = ,\n", line: 2},
		{text: errtext.IntOperatorInFloat, src: "CON\n  X = 1.0 & 1\n", line: 2},
		{text: errtext.FloatInInt, src: "CON\n  X = 1 + 1.0\n", line: 2},
		{text: errtext.FloatInInt, src: "CON\n  #1.0\n", line: 2},
		{text: errtext.IntInFloat, src: "CON\n  X = 1.0 + 1\n", line: 2},
		{text: errtext.IntInFloat, src: "CON\n  X = 1.0 + ROUND(1.0)\n", line: 2},
		{text: errtext.FloatOverflowConvert, src: "CON\n  X = ROUND(3.0e38)\n", line: 2},
		{text: errtext.SizeofOnlyIn, version: 45, src: "CON\n  X = SIZEOF(S)\n", line: 2},
		{text: errtext.OffsetofOnlyIn, version: 53, src: "CON\n  X = OFFSETOF(S.A)\n", line: 2},
		{text: errtext.DollarOnlyInDat, src: "CON\n  X = $\n", line: 2},
		{text: errtext.DittoIndexOnlyInDitto, src: "CON\n  X = $$\n", line: 2},
		{text: errtext.ExpectedDatSymbol, src: "CON\n  X = @5\n", line: 2},
		{text: errtext.ExpectedConstantName, src: "CON\n  X = U.\n", line: 2},
		{text: errtext.UndefinedSymbol, src: "CON\n  X = U\n", line: 2},
		{text: errtext.ExpectedLeftParen, src: "CON\n  X = FLOAT 1\n", line: 2},
		{text: errtext.ExpectedRightParen, src: "CON\n  X = (1\n", line: 2},
		{text: errtext.ExpectedRightBrack, src: "CON\n  #0[1\n", line: 2},
		{text: errtext.ExpectedRightBrack, src: "CON\n  X[1\n", line: 2},
		{text: errtext.ExpectedColon, src: "CON\n  X = 1 ? 2 3\n", line: 2},
		{text: errtext.ExpectedCommaOrEnd, src: "CON\n  X = 1 2\n", line: 2},
		{text: errtext.ConstantDefined, src: "CON\n  X = 1\n  X = 2\n", line: 3},
		{text: errtext.ExpectedConstantItem, src: "CON\n  (\n", line: 2},
		{text: errtext.ExpectedAfterName, src: "CON\n  X 5\n", line: 2},
		{text: errtext.RequiresVersion("OFFSETOF", 53), version: 52, src: "CON\n  offsetof 5\n", line: 2},
		{text: errtext.ExpectedStructName, version: 50, src: "CON\n  STRUCT 5\n", line: 2},
		{text: errtext.ExpectedStructBody, version: 50, src: "CON\n  STRUCT S 5\n", line: 2},
		{text: errtext.StructUnclosed, version: 50, src: "CON\n  STRUCT S(LONG A\n", line: 2},
		{text: errtext.SymbolDefined, src: "CON\n  X = Y\n  X = 2\n  Y = 1\n", line: 2},
		{text: errtext.BlockNotInFirstColumn, src: "CON\n  X = 1\n CON\n", line: 3},
		{text: errtext.DivideByZeroDiv, src: "CON\n  X = 1 / 0\n", line: 2},
		{text: errtext.RegisterNotAllowed, src: "PA", line: 1, block: inOtherBlock},
		{text: errtext.ExpectedRegister, src: "#5", line: 1, block: inOtherBlock, spin2: true},
		{text: errtext.ExpectedRegister, src: "#X", line: 1, block: inOtherBlock, spin2: true},
	} {
		version := c.version
		if version == 0 {
			version = spin2.MinVersion
		}
		what := string(c.text) + ": " + c.src
		var err error
		switch {
		case c.spin2:
			_, _, err = exprObject(t, version, c.block, c.src).trySpin2()
		case !strings.HasPrefix(c.src, "CON"):
			_, err = exprObject(t, version, c.block, c.src).getValue(c.mode, resolveMust)
		default:
			_, err = compileConV(t, version, c.src)
		}
		wantError(t, what, err, c.text, c.line)
	}
}

// $$ is the DITTO index in a PASM2 operand inside a DITTO block, and a
// register is allowed in an operand.
func TestOperandTerms(t *testing.T) {
	o := exprObject(t, 50, inOtherBlock, "$$ + PA")
	o.dat = &datAssembler{inDitto: true, dittoIndex: 3}
	v, err := o.getValue(exprOperandInt, resolveMust)
	if err != nil || v.v != 3+0x1F6 {
		t.Errorf("$$ + PA = %#x, %v; want %#x", v.v, err, 3+0x1F6)
	}
}
