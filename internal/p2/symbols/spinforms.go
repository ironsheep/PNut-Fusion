package symbols

import (
	"strconv"
	"strings"
	"sync"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// The forms of Spin2 are the ways of writing an expression, a variable or a
// number that the compiler treats apart. An operator is folded by other code
// than writes its bytecode, so its use in a constant and in an expression that
// runs are two forms; how far it binds is one table, and is none. A variable has
// a form for each way the code reaches it, with each thing done to it there.

// The forms of an operator. One that works on integers and on floats is folded
// as either, by the expression it is in.
const (
	OpRunTime       = "run time"
	OpFolded        = "folded"
	OpFoldedInteger = "folded integer"
	OpFoldedFloat   = "folded float"
	OpStructures    = "two structures"
)

// The forms of what changes a variable: alone as a statement, or as a term of
// an expression, and, for ++ and the like, before or after the variable.
const (
	AsStatement     = "statement"
	AsTerm          = "in an expression"
	BeforeStatement = "before, statement"
	BeforeTerm      = "before, in an expression"
	AfterStatement  = "after, statement"
	AfterTerm       = "after, in an expression"

	AssignSeveral   = "several variables"
	AssignStructure = "structure of more than 15 longs"
	ClearStructure  = "structure"
	SwapTerm        = "swap"
	SkipOne         = "one value"
	SkipSeveral     = "several values"
)

// AssignOpStatement and AssignOpTerm are the forms of an operator that is
// assigned, as += is.
const (
	AssignOpStatement = "assigned, statement"
	AssignOpTerm      = "assigned, in an expression"
)

// The forms of @, which gives the address of what follows it, and of a # in a
// method's expression.
const (
	AtString       = "string"
	AtEscapeString = `string with \ escapes`
	AtMethod       = "method"
	AtObjectMethod = "method of an object"
	AtIndexMethod  = "method of an object of an array"
	AtVariable     = "variable"

	PoundRegister = "register, in a method"
	PoundLabel    = "DAT symbol, in a method"
)

// The forms of the built-in methods that are compiled in more than one way, of
// the values LOOKUP and its like take, of a pin field, and of BYTE, WORD and
// LONG as data in an expression.
const (
	CallInMethod = "in a method"
	CallConstant = "in a constant expression"

	LookValue = "value"
	LookRange = "range"

	PinFieldConstant = "pin field, constant"
	PinFieldRunTime  = "pin field, run time"

	ExprValue    = "in an expression, value"
	ExprOverride = "in an expression, size of one value"
	ExprFloat    = "in an expression, float"
)

// The ways the code reaches a variable, as the names of the kind
// langform.Variable.
const (
	VarHolder      = "VAR"
	DatHolder      = "DAT"
	LocalHolder    = "local"
	TargetHolder   = "^pointer"       // what a pointer points to
	AddressHolder  = "BYTE[address]"  // and WORD, LONG and a structure's name
	FieldHolder    = "FIELD[pointer]" // a variable by its field pointer
	HubHolder      = "hub"            // a variable of the system's, as CLKFREQ
	RegisterHolder = "register"

	PointerValue     = "[pointer]" // the pointer's own value
	PointerUpdate    = "pointer-update"
	StructureIndexes = "structure-indexes"
	Bitfield         = "bitfield"
	SizeOverride     = "size-override"
)

// What is done to a variable, the end of its form.
const (
	Read     = "read"
	Written  = "written"
	Modified = "modified"
	Address  = "address"
)

// The ways a variable is set up, the start of its form.
const (
	First16        = "first 16 longs"
	AtOffset       = "offset"
	OffsetAndIndex = "offset and index"
	Unindexed      = "alone"
	Indexed        = "with an index"
	WholeStructure = "structure"
	IndexedMember  = "member at run-time indexes"
	Member         = "member of a structure"

	RegisterPR      = "PR0 to PR7"
	RegisterSpecial = "$1F8 to $1FF"
	RegisterNumber  = "number"
	// RegisterHigh is a number whose encoding is of its negative.
	RegisterHigh = "number from $100"
)

// VariableForm is the form of a variable set up one way, with what is done to
// it.
func VariableForm(way, done string) string { return way + ", " + done }

// The ways a bitfield is encoded, the start of its form, and two ways of writing
// one that have their own code.
const (
	BitfieldShort   = "constant of one byte"
	BitfieldLong    = "constant of more bytes"
	BitfieldRunTime = "run time"

	BitfieldRange  = "range known at run time"
	BitfieldMember = "name of a structure's"
)

// The forms of a step of a pointer's value, whose size is the size of what it
// points to, and of a pointer updated as it is used.
const (
	StepOne   = "step 1"
	StepShort = "step 2 to 33"
	StepLong  = "step over 33"

	UpdatePreInc  = "[++]pointer"
	UpdatePreDec  = "[--]pointer"
	UpdatePostInc = "pointer[++]"
	UpdatePostDec = "pointer[--]"
)

// IndexesForm is the form of a structure path with n run-time indexes, 1 to 3.
func IndexesForm(n int) string { return strconv.Itoa(n) + " at run time" }

// Numbers and strings, as the names of the kind langform.Literal, and how a
// constant is encoded in a method.
const (
	Decimal      = "decimal"
	Hexadecimal  = "hexadecimal"
	Binary       = "binary"
	Quaternary   = "quaternary"
	Float        = "float"
	Characters   = "characters"
	String       = "string"
	Negative     = "negative"
	ConstantCode = "constant-bytecode"
	ConstantEdge = "constant-limit"
)

// The forms of those.
const (
	Plain      = "plain"
	Underscore = "with _"

	FloatPoint         = "point"
	FloatExponent      = "exponent"
	FloatExponentPlus  = "exponent with +"
	FloatExponentMinus = "exponent with -"

	StringOne     = "one character"
	StringSeveral = "several characters"

	NegativeInteger        = "integer, in a constant expression"
	NegativeFloat          = "float, in a constant expression"
	NegativeIntegerRunTime = "integer, in an expression that runs"
	NegativeFloatRunTime   = "float, in an expression that runs"
)

// LiteralForms are the kind of number a token's text writes, and its forms. The
// text is upper case, as a token's is, and chars is how many characters are
// between the quotes of one like %"abcd".
func LiteralForms(text string, chars int) (name string, forms []string) {
	plainOr := func(digits string) []string {
		if strings.Contains(digits, "_") {
			return []string{Underscore}
		}
		return []string{Plain}
	}
	switch {
	case strings.HasPrefix(text, `%"`):
		return Characters, []string{strconv.Itoa(chars)}
	case strings.HasPrefix(text, "%%"):
		return Quaternary, plainOr(text)
	case strings.HasPrefix(text, "%"):
		return Binary, plainOr(text)
	case strings.HasPrefix(text, "$"):
		return Hexadecimal, plainOr(text)
	case !strings.ContainsAny(text, ".E"):
		return Decimal, plainOr(text)
	}
	if strings.Contains(text, ".") {
		forms = append(forms, FloatPoint)
	}
	switch _, exponent, ok := strings.Cut(text, "E"); {
	case !ok:
	case strings.HasPrefix(exponent, "+"):
		forms = append(forms, FloatExponentPlus)
	case strings.HasPrefix(exponent, "-"):
		forms = append(forms, FloatExponentMinus)
	default:
		forms = append(forms, FloatExponent)
	}
	if strings.Contains(text, "_") {
		forms = append(forms, Underscore)
	}
	return Float, forms
}

// constantCodes are the ways a constant is pushed by the code of a method, by
// the bytecode that pushes it.
var constantCodes = map[spin2.ByteCode]string{
	spin2.BcConRfbyte:         "byte",
	spin2.BcConRfbyteNot:      "byte, inverted",
	spin2.BcConRfword:         "word",
	spin2.BcConRfwordNot:      "word, inverted",
	spin2.BcConRflong:         "long",
	spin2.BcConRfbyteDecod:    "one bit",
	spin2.BcConRfbyteDecodNot: "one bit, inverted",
	spin2.BcConRfbyteBmask:    "low bits",
	spin2.BcConRfbyteBmaskNot: "low bits, inverted",
}

// constantOneByte is the way of a constant whose bytecode holds it.
const constantOneByte = "in the bytecode"

// ConstantForm is the form of a constant that the bytecode bc pushes.
func ConstantForm(bc spin2.ByteCode) string {
	if form, ok := constantCodes[bc]; ok {
		return form
	}
	return constantOneByte
}

// constantEdges are the constants either side of which another bytecode pushes
// them, powers of two and their like aside.
var constantEdges = [...]int32{-1, 14, 15, 255, 257, 65534, -2, -256, -258, -65535}

// ConstantEdgeForm is the form of a constant at the limit of its bytecode, and
// false for any other.
func ConstantEdgeForm(v int32) (string, bool) {
	for _, edge := range constantEdges {
		if v == edge {
			return strconv.Itoa(int(v)), true
		}
	}
	return "", false
}

// spellings are the operations' symbols or names, one for each: the name where
// an operation has both.
var spellings = sync.OnceValue(func() map[spin2.Op]string {
	// The lexer has no token for these two: a - is one of them by what follows.
	s := map[spin2.Op]string{spin2.OpNeg: "-x", spin2.OpFneg: "-.x"}
	for _, ops := range [][]Operator{operators3, operators2, operators1} {
		for _, o := range ops {
			if o.Type == spin2.TypeOp && !o.Code.Info().Alias {
				s[o.Code.Info().Op] = o.Text
			}
		}
	}
	for name, b := range builtins {
		if b.Type == spin2.TypeOp {
			s[UnpackOp(b.Value).Op] = name
		}
	}
	return s
})

// Spelling is how an operation is written: its symbol, or the name of one that
// has a name. A negation is a - or -. with an x after it.
func Spelling(op spin2.Op) string { return spellings()[op] }

// dualFold are the operations that are folded one way in an expression of
// integers and another way in one of floats.
var dualFold = map[spin2.Op]bool{
	spin2.OpNeg: true, spin2.OpAbs: true, spin2.OpMul: true, spin2.OpDiv: true, spin2.OpAdd: true, spin2.OpSub: true,
	spin2.OpFge: true, spin2.OpFle: true, spin2.OpLt: true, spin2.OpLte: true, spin2.OpE: true, spin2.OpNe: true,
	spin2.OpGte: true, spin2.OpGt: true, spin2.OpLtegt: true,
}

// FoldForm is the form of an operation folded in an expression of integers, or
// of floats.
func FoldForm(op spin2.Op, float bool) string {
	switch {
	case !dualFold[op]:
		return OpFolded
	case float:
		return OpFoldedFloat
	}
	return OpFoldedInteger
}

// assignments are the operations that are assigned, by the bytecode that does it
// as a statement; in an expression it is as far after BcLognotWritePush.
var assignments = sync.OnceValue(func() map[spin2.ByteCode]spin2.Op {
	ops := make(map[spin2.ByteCode]spin2.Op)
	for _, info := range opcodes {
		if info.Assign && !info.Ternary {
			ops[info.ByteCode-spin2.BcLognot+spin2.BcLognotWrite] = info.Op
		}
	}
	return ops
})

// changes are the bytecodes that change a variable other than by an operation,
// with the operator that writes each and whether it is a term.
var changes = map[spin2.ByteCode]struct {
	name   string
	term   bool
	before bool // it can stand before the variable
	after  bool // it can stand after it
}{
	spin2.BcVarInc:         {name: "++", before: true, after: true},
	spin2.BcVarDec:         {name: "--", before: true, after: true},
	spin2.BcVarPreincPush:  {name: "++", term: true, before: true},
	spin2.BcVarPredecPush:  {name: "--", term: true, before: true},
	spin2.BcVarPostincPush: {name: "++", term: true, after: true},
	spin2.BcVarPostdecPush: {name: "--", term: true, after: true},
	spin2.BcVarRnd:         {name: "??", before: true},
	spin2.BcVarRndPush:     {name: "??", term: true, before: true},
	spin2.BcVarLognot:      {name: "!!", after: true},
	spin2.BcVarLognotPush:  {name: "!!", term: true, after: true},
	spin2.BcVarBitnot:      {name: "!", after: true},
	spin2.BcVarBitnotPush:  {name: "!", term: true, after: true},
}

// ChangeForm is the operator and the form of a change to a variable that the
// bytecode bc makes, written before the variable or after it. It is "" for a
// bytecode that other than such an operator writes.
func ChangeForm(bc spin2.ByteCode, before bool) (name, form string) {
	if op, ok := assignments()[bc]; ok {
		return Spelling(op), AssignOpStatement
	}
	if op, ok := assignments()[bc-spin2.BcLognotWritePush+spin2.BcLognotWrite]; ok && bc >= spin2.BcLognotWritePush {
		return Spelling(op), AssignOpTerm
	}
	c, ok := changes[bc]
	switch {
	case !ok:
		return "", ""
	case before && c.term:
		form = BeforeTerm
	case before:
		form = BeforeStatement
	case c.term:
		form = AfterTerm
	default:
		form = AfterStatement
	}
	return c.name, form
}

// UpdateForm is the form of a pointer the bytecode bc updates as it is used.
func UpdateForm(bc spin2.ByteCode) string {
	switch bc {
	case spin2.BcVarPreincPush:
		return UpdatePreInc
	case spin2.BcVarPredecPush:
		return UpdatePreDec
	case spin2.BcVarPostincPush:
		return UpdatePostInc
	}
	return UpdatePostDec
}

// LookNames are LOOKUP and its like, each at the index of the value its name has.
var LookNames = [...]string{"LOOKUPZ", "LOOKUP", "LOOKDOWNZ", "LOOKDOWN"}

// SizeNames are the names of the sizes 0 to 2.
var SizeNames = [...]string{"BYTE", "WORD", "LONG"}

// operatorForms are the forms of the operators, by the operator table.
func operatorForms() []nameForms {
	var all []nameForms
	for _, info := range opcodes {
		if info.Alias {
			continue // the name has the forms of the operation
		}
		forms := []string{OpRunTime}
		if dualFold[info.Op] {
			forms = append(forms, OpFoldedInteger, OpFoldedFloat)
		} else {
			forms = append(forms, OpFolded)
		}
		if info.Assign && !info.Ternary {
			forms = append(forms, AssignOpStatement, AssignOpTerm)
		}
		if info.Op == spin2.OpE || info.Op == spin2.OpNe {
			forms = append(forms, OpStructures)
		}
		all = append(all, nameForms{langform.Operator, Spelling(info.Op), forms})
	}
	for bc, c := range changes {
		var forms []string
		for _, before := range []bool{true, false} {
			if before && c.before || !before && c.after {
				_, form := ChangeForm(bc, before)
				forms = append(forms, form)
			}
		}
		all = append(all, nameForms{langform.Operator, c.name, forms})
	}
	return all
}

// variableForms are the forms of the variables: each way the code reaches one
// with each thing done to it.
func variableForms() []nameForms {
	var all []nameForms
	add := func(name string, done []string, ways ...string) {
		var forms []string
		for _, way := range ways {
			for _, d := range done {
				forms = append(forms, VariableForm(way, d))
			}
		}
		all = append(all, nameForms{langform.Variable, name, forms})
	}
	accesses := []string{Read, Written, Modified}
	add(VarHolder, accesses, First16, AtOffset, OffsetAndIndex, IndexedMember)
	add(DatHolder, accesses, AtOffset, OffsetAndIndex, IndexedMember)
	add(LocalHolder, accesses, First16, AtOffset, OffsetAndIndex, IndexedMember)
	add(TargetHolder, accesses, Unindexed, Indexed, Member)
	add(AddressHolder, accesses, Unindexed, Indexed, Member)
	add(FieldHolder, accesses, Unindexed, Indexed)
	add(HubHolder, accesses, Unindexed, Indexed)
	add(RegisterHolder, accesses, RegisterPR, RegisterSpecial, RegisterNumber, Indexed)
	add(Bitfield, accesses, BitfieldShort, BitfieldLong, BitfieldRunTime)
	for _, holder := range []string{VarHolder, DatHolder, LocalHolder, TargetHolder, AddressHolder} {
		add(holder, []string{Read, Written, Address}, WholeStructure)
	}
	return append(all,
		nameForms{langform.Variable, RegisterHolder, []string{RegisterHigh}},
		nameForms{langform.Variable, Bitfield, []string{BitfieldRange, BitfieldMember}},
		nameForms{langform.Variable, PointerValue, []string{StepOne, StepShort, StepLong, Read, Written, Modified}},
		nameForms{langform.Variable, PointerUpdate, []string{UpdatePreInc, UpdatePreDec, UpdatePostInc, UpdatePostDec}},
		nameForms{langform.Variable, StructureIndexes, []string{IndexesForm(1), IndexesForm(2), IndexesForm(3)}},
		nameForms{langform.Variable, SizeOverride, SizeNames[:]},
	)
}

// literalForms are the forms of the numbers and strings, and of the constants a
// method pushes.
func literalForms() []nameForms {
	codes := []string{constantOneByte}
	for _, form := range constantCodes {
		codes = append(codes, form)
	}
	var edges []string
	for _, v := range constantEdges {
		edges = append(edges, strconv.Itoa(int(v)))
	}
	number := []string{Plain, Underscore}
	return []nameForms{
		{langform.Literal, Decimal, number},
		{langform.Literal, Hexadecimal, number},
		{langform.Literal, Binary, number},
		{langform.Literal, Quaternary, number},
		{langform.Literal, Float, []string{FloatPoint, FloatExponent, FloatExponentPlus, FloatExponentMinus, Underscore}},
		{langform.Literal, Characters, []string{"1", "2", "3", "4"}},
		{langform.Literal, String, []string{StringOne, StringSeveral}},
		{langform.Literal, Negative, []string{NegativeInteger, NegativeFloat, NegativeIntegerRunTime, NegativeFloatRunTime}},
		{langform.Literal, ConstantCode, codes},
		{langform.Literal, ConstantEdge, edges},
	}
}

// spinForms are the other forms of Spin2's expressions and assignments.
var spinForms = []nameForms{
	{langform.Operator, ":=", []string{AsStatement, AsTerm, AssignSeveral, AssignStructure}},
	{langform.Operator, "~", []string{AsStatement, AsTerm, ClearStructure}},
	{langform.Operator, "~~", []string{AsStatement, AsTerm, ClearStructure}},
	{langform.Operator, `\`, []string{SwapTerm}},
	{langform.Operator, "@", []string{AtString, AtEscapeString, AtMethod, AtObjectMethod, AtIndexMethod, AtVariable}},
	{langform.Separator, "#", []string{PoundRegister, PoundLabel}},
	{langform.Separator, "..", []string{PinFieldConstant, PinFieldRunTime}},

	{langform.Method, "COGINIT", []string{AsStatement, AsTerm}},
	{langform.Method, "COGSPIN", []string{AsStatement, AsTerm}},
	{langform.Method, "TASKSPIN", []string{AsStatement, AsTerm}},
	{langform.Method, "LOOKUP", []string{LookValue, LookRange}},
	{langform.Method, "LOOKUPZ", []string{LookValue, LookRange}},
	{langform.Method, "LOOKDOWN", []string{LookValue, LookRange}},
	{langform.Method, "LOOKDOWNZ", []string{LookValue, LookRange}},
	{langform.Method, "FLOAT", []string{CallInMethod, CallConstant}},
	{langform.Method, "ROUND", []string{CallInMethod, CallConstant}},
	{langform.Method, "TRUNC", []string{CallInMethod, CallConstant}},
	{langform.Method, "SIZEOF", []string{CallInMethod, CallConstant}},
	{langform.Method, "OFFSETOF", []string{CallInMethod, CallConstant}},

	{langform.Keyword, "_", []string{SkipOne, SkipSeveral}},
	{langform.Keyword, "BYTE", []string{ExprValue, ExprOverride}},
	{langform.Keyword, "WORD", []string{ExprValue, ExprOverride}},
	{langform.Keyword, "LONG", []string{ExprValue, ExprOverride, ExprFloat}},
}
