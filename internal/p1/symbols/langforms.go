package symbols

import (
	"maps"
	"slices"
	"strconv"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/isa"
)

// The forms of Spin and PASM are the ways of writing an element that the
// compiler treats apart, or that give the program another structure. Two choices
// are combined in one form only where the same code, or one table, decides them
// together: what any instruction may have, as an effect, is listed once and not
// with each instruction.

// The forms of a PASM instruction, by the operands it takes. D is always a
// register.
const (
	DRegister   = "D register"
	SRegister   = "S register"
	SImmediate  = "S #"
	CallAddress = "#label"
)

// InstructionForms are the forms of the instruction with the given code, none
// for one that takes no operand.
func InstructionForms(code uint8) []string {
	switch isa.FormOf(code) {
	case isa.HubOp:
		return []string{DRegister}
	case isa.Call:
		return []string{CallAddress}
	case isa.Ret:
		return nil
	}
	return []string{SRegister, SImmediate}
}

// The forms of an effect: where it is in an instruction's list of effects, and
// which instructions it changes otherwise than by its own bit.
const (
	EffectFirst     = "first or only"
	EffectLater     = "after another"
	EffectOnWriter  = "of an instruction that writes its result"
	EffectOnReader  = "of an instruction that does not write its result"
	EffectOnHubData = "of an instruction that reads or writes hub memory"
)

// What an operand of PASM, or a constant expression of a method, names: the names
// of the kind langform.Operand.
const (
	OperandTerm = "term"

	TermRegister   = "register"
	TermHere       = "$"
	TermLabel      = "label"
	TermLocalLabel = "local label"
	TermMethod     = "label, in a constant expression of a method"
)

// The forms of the directives, and of the data of a DAT block.
const (
	NoOperand   = "no operand"
	WithOperand = "with an operand"

	DataValue    = "DAT, value"
	DataNone     = "DAT, no value"
	DataOverride = "DAT, size of one value"
	DataCount    = "DAT, repeat count"
	DataFloat    = "DAT, float"
	DataPadded   = "DAT, with padding"
)

// The forms of an operator. One that works on integers and on floats is folded
// as either, by the expression it is in.
const (
	OpRunTime       = "run time"
	OpFolded        = "folded"
	OpFoldedInteger = "folded integer"
	OpFoldedFloat   = "folded float"
)

// The forms of what changes a variable: alone as a statement, or as a term of an
// expression, and, for ++ and the like, before or after the variable.
const (
	AsStatement     = "statement"
	AsTerm          = "in an expression"
	BeforeStatement = "before, statement"
	BeforeTerm      = "before, in an expression"
	AfterStatement  = "after, statement"
	AfterTerm       = "after, in an expression"

	AssignOpStatement = "assigned, statement"
	AssignOpTerm      = "assigned, in an expression"
	// UnaryStatement is a unary operator that changes the variable after it, as
	// the statement -x does.
	UnaryStatement = "before a variable, statement"
)

// The forms of @.
const (
	AtVariable = "variable"
	AtLabel    = "DAT symbol, in a constant expression"
)

// Spelling is how an operator is written. A negation is a - with an x after it.
func Spelling(op Operator) string { return operators[op].name }

// operators are how each operator is written and whether it has one operand, by
// the table of the built-in names.
var operators = func() (all [OpLogNot + 1]struct {
	name  string
	unary bool
}) {
	for _, e := range builtins {
		if e.Type == Unary || e.Type == Binary {
			all[e.Op].name, all[e.Op].unary = e.Name, e.Type == Unary
		}
	}
	all[OpNeg].name, all[OpNeg].unary = "-x", true // the symbol is the binary one's
	return all
}()

// FoldForm is the form of an operator folded in an expression of integers, or of
// floats.
func FoldForm(op Operator, float bool) string {
	switch {
	case op.IntegerOnly():
		return OpFolded
	case float:
		return OpFoldedFloat
	}
	return OpFoldedInteger
}

// The bits of the bytecode that names an operation on a variable.
const (
	changePush   = 0x80 // the variable's value is left on the stack
	changeMath   = 0x40 // the operation is the Operator in the low bits
	changeSizes  = 0x06 // the size, of ++ and --
	changeIncDec = 0x20
)

// changes are the operations on a variable that are no operator of two operands,
// by the bytecode that makes each as a statement, without the size of ++ and --.
var changes = map[byte]struct {
	name  string
	after bool
}{
	0x08: {name: "?"},
	0x0C: {name: "?", after: true},
	0x10: {name: "~"},
	0x14: {name: "~~"},
	0x18: {name: "~", after: true},
	0x1C: {name: "~~", after: true},
	0x20: {name: "++"},
	0x28: {name: "++", after: true},
	0x30: {name: "--"},
	0x38: {name: "--", after: true},
}

// ChangeForm is the operator and the form of the operation on a variable that the
// bytecode b makes. It is "" for the step of a REPEAT, which no operator writes.
func ChangeForm(b byte) (name, form string) {
	term, op := b&changePush != 0, b&^changePush
	pick := func(statement, inTerm string) string {
		if term {
			return inTerm
		}
		return statement
	}
	if op&changeMath != 0 {
		math := operators[op&^changeMath]
		if math.unary {
			return math.name, UnaryStatement
		}
		return math.name, pick(AssignOpStatement, AssignOpTerm)
	}
	if op == 0 && term {
		return ":=", AsTerm
	}
	if op&changeIncDec != 0 {
		op &^= changeSizes
	}
	c, ok := changes[op]
	switch {
	case !ok:
		return "", ""
	case c.after:
		return c.name, pick(AfterStatement, AfterTerm)
	}
	return c.name, pick(BeforeStatement, BeforeTerm)
}

// The ways the code reaches a variable, as the names of the kind
// langform.Variable, and the parts of an access that all the ways share.
const (
	VarHolder      = "VAR"
	DatHolder      = "DAT"
	LocalHolder    = "local"
	MemoryHolder   = "BYTE[address]" // and WORD and LONG
	SprHolder      = "SPR[number]"
	RegisterHolder = "register"

	AccessSize    = "access-size"
	AccessOffset  = "offset"
	SizeOverride  = "size-override"
	IncrementSize = "increment-size" // the size in the bytecode of ++ and --
)

// The ways a variable is set up, the start of its form.
const (
	First8         = "first 8 longs"
	AtOffset       = "offset"
	OffsetAndIndex = "offset and index"
	Unindexed      = "alone"
	Indexed        = "with an index"
	WholeRegister  = "whole"
	RegisterBit    = "one bit"
	RegisterBits   = "range of bits"
)

// accesses are what is done to a variable, the end of its form, each at the index
// of the operation in the bytecode.
var accesses = [...]string{"read", "written", "modified", "address"}

// VariableForm is the form of a variable set up one way, with the operation op on
// it: 0 to 3 for reading it, writing it, changing it and taking its address.
func VariableForm(way string, op byte) string { return way + ", " + accesses[op] }

// SizeNames are the names of the sizes SizeByte to SizeLong.
var SizeNames = [...]string{SizeByte: "BYTE", SizeWord: "WORD", SizeLong: "LONG"}

// SizeBits is the form of IncrementSize for the bits of a register.
const SizeBits = "bits of a register"

// The ways a method of a program is reached, as names of the kind
// langform.Method.
const (
	OwnMethod     = "method"
	ObjectMethod  = "object.method"
	IndexedMethod = "object[index].method"
)

// CallStart is the form of a method that COGNEW or COGINIT starts.
const CallStart = "started by COGNEW or COGINIT"

// callForms are the forms of a call, each at the index of the bytecode that
// begins it.
var callForms = [...]string{AsTerm, AsStatement, `with \, in an expression`, `with \, statement`}

// CallForm is the form of a call that the bytecode anchor begins, 0 to 3.
func CallForm(anchor byte) string { return callForms[anchor] }

// The forms of COGNEW and COGINIT, by what they start, and of the values LOOKUP
// and its like take.
const (
	StartsMethod = "Spin method"
	StartsCode   = "PASM at an address"

	LookValue = "value"
	LookRange = "range"
)

// The forms of REPEAT.
const (
	RepeatForever   = "endless"
	RepeatWhile     = "WHILE before the block"
	RepeatUntil     = "UNTIL before the block"
	RepeatThenWhile = "WHILE after the block"
	RepeatThenUntil = "UNTIL after the block"
	RepeatCounted   = "count"
	RepeatFrom      = "variable FROM TO"
	RepeatStep      = "variable FROM TO STEP"
)

// The forms of IF and IFNOT, by what comes after the first block.
const (
	IfAlone      = "alone"
	IfElse       = "with ELSE"
	IfElseIf     = "with ELSEIF or ELSEIFNOT"
	IfElseIfElse = "with ELSEIF or ELSEIFNOT, and ELSE"
)

// IfForm is the form of an IF or IFNOT that has an ELSEIF or ELSEIFNOT, or an
// ELSE, or both.
func IfForm(hasElseIf, hasElse bool) string {
	switch {
	case hasElseIf && hasElse:
		return IfElseIfElse
	case hasElseIf:
		return IfElseIf
	case hasElse:
		return IfElse
	}
	return IfAlone
}

// The forms of CASE, of NEXT and QUIT, and of RETURN and ABORT.
const (
	CaseValue   = "value"
	CaseRange   = "range"
	CaseSeveral = "several in one case"
	CaseOther   = "with OTHER"

	LoopOfRepeat  = "of REPEAT"
	LoopOfCount   = "of REPEAT with a count"
	LoopFromACase = "leaving CASE"

	NoValue   = "no value"
	WithValue = "with a value"
)

// The names of the kind langform.Literal beside the numbers: strings, a negative
// number in an expression that runs, the bytecode that pushes a constant with the
// constants at its limits, and what the code of a method holds that the source has
// no number for.
const (
	String         = "string"
	Negative       = "negative"
	ConstantCode   = "constant-bytecode"
	ConstantEdge   = "constant-limit"
	BranchDistance = "branch-distance"
	BlockAddress   = "block-address"
)

// The forms of those, and of a child object's constant.
const (
	StringOne     = "one character"
	StringSeveral = "several characters"

	IntegerFolded  = "integer, in a constant expression"
	FloatFolded    = "float, in a constant expression"
	IntegerRunTime = "integer, in an expression that runs"
	FloatRunTime   = "float, in an expression that runs"

	ConstantInCode    = "in the bytecode"
	ConstantOneBit    = "one bit"
	ConstantLowBits   = "low bits"
	ConstantNotOneBit = "one bit, inverted"
	ConstantNotLow    = "low bits, inverted"
	ConstantNotByte   = "1 byte, inverted"
	ConstantNotWord   = "2 bytes, inverted"
)

// constantEdges are the constants either side of which another bytecode pushes
// them, powers of two and their like aside.
var constantEdges = [...]int32{1, 5, 254, 257, 65534, 65537, 1<<24 - 2, 1<<24 + 1, -1, -6, -255, -258, -65535, -65538}

// ConstantEdgeForm is the form of a constant at the limit of its bytecode, and
// false for any other.
func ConstantEdgeForm(v int32) (string, bool) {
	if slices.Contains(constantEdges[:], v) {
		return strconv.Itoa(int(v)), true
	}
	return "", false
}

// ObjectConstant is the name, of the kind langform.Constant, of a constant of a
// child object.
const ObjectConstant = "object#constant"

// What a program declares, as the names of the kind langform.Declaration.
const (
	ConDeclaration    = "CON"
	VarDeclaration    = "VAR"
	ObjDeclaration    = "OBJ"
	LabelDeclaration  = "DAT-label"
	MethodDeclaration = "method"
)

// The forms of those.
const (
	ConInteger    = "integer value"
	ConFloatValue = "float value"
	ConEnumerated = "enumerated"
	ConFromStart  = "enumerated from #start"
	ConAfterStep  = "enumerated, after a [step]"
	ConSecondPass = "value found by the second pass"

	WithCount = "with a count"

	ObjOne       = "one"
	ObjArray     = "array"
	ObjExtension = "file name with its extension"
	ObjSameFile  = "file of a line before"

	LabelGlobal = "of a line"
	LabelLocal  = "local"
	LabelAlone  = "alone on its line"
	LabelOfRes  = "of RES"

	MethodParameters = "parameters"
	MethodResult     = "result with a name"
	MethodLocals     = "locals"
)

// The forms of the constants a program sets its clock and its stack with.
const (
	ClockNotSet     = "not set"
	ClockRCFast     = "RCFAST"
	ClockRCSlow     = "RCSLOW"
	ClockCrystal    = "crystal"
	ClockCrystalPLL = "crystal and PLL"

	// SettingSet is the form of a constant that only has to be there.
	SettingSet = "set"
)

// ClockModeForm is the form of a _CLKMODE with the value mode, which the clock's
// rules accept.
func ClockModeForm(mode int32) string {
	const multipliers = 0x7C0
	switch {
	case mode == 1:
		return ClockRCFast
	case mode == 2:
		return ClockRCSlow
	case mode&multipliers != 0:
		return ClockCrystalPLL
	}
	return ClockCrystal
}

// nameForms are forms of one name.
type nameForms struct {
	kind  langform.Kind
	name  string
	forms []string
}

// assemblyForms are the forms of PASM and of DAT blocks that are of no one
// instruction.
var assemblyForms = []nameForms{
	{langform.Effect, "WZ", []string{EffectFirst, EffectLater, EffectOnHubData}},
	{langform.Effect, "WC", []string{EffectFirst, EffectLater, EffectOnHubData}},
	{langform.Effect, "WR", []string{EffectFirst, EffectLater, EffectOnWriter, EffectOnReader}},
	{langform.Effect, "NR", []string{EffectFirst, EffectLater, EffectOnWriter, EffectOnReader}},

	{langform.Operand, OperandTerm, []string{TermRegister, TermHere, TermLabel, TermLocalLabel, TermMethod}},
	{langform.Operator, "@", []string{AtVariable, AtLabel}},

	{langform.Directive, "ORG", []string{NoOperand, WithOperand}},
	{langform.Directive, "RES", []string{NoOperand, WithOperand}},
	{langform.Directive, "FIT", []string{NoOperand, WithOperand}},

	{langform.Keyword, "BYTE", []string{DataValue, DataNone, DataOverride, DataCount}},
	{langform.Keyword, "WORD", []string{DataValue, DataNone, DataOverride, DataCount, DataPadded}},
	{langform.Keyword, "LONG", []string{DataValue, DataNone, DataOverride, DataCount, DataPadded, DataFloat}},
}

// statementForms are the forms of the statements, the calls and the built-in
// methods.
var statementForms = []nameForms{
	{langform.Keyword, "REPEAT", []string{RepeatForever, RepeatWhile, RepeatUntil, RepeatThenWhile, RepeatThenUntil,
		RepeatCounted, RepeatFrom, RepeatStep}},
	{langform.Keyword, "IF", []string{IfAlone, IfElse, IfElseIf, IfElseIfElse}},
	{langform.Keyword, "IFNOT", []string{IfAlone, IfElse, IfElseIf, IfElseIfElse}},
	{langform.Keyword, "CASE", []string{CaseValue, CaseRange, CaseSeveral, CaseOther}},
	{langform.Keyword, "NEXT", []string{LoopOfRepeat, LoopFromACase}},
	{langform.Keyword, "QUIT", []string{LoopOfRepeat, LoopOfCount, LoopFromACase}},
	{langform.Keyword, "RETURN", []string{NoValue, WithValue}},
	{langform.Keyword, "ABORT", []string{NoValue, WithValue}},

	{langform.Method, OwnMethod, callForms[:]},
	{langform.Method, OwnMethod, []string{CallStart}},
	{langform.Method, ObjectMethod, callForms[:]},
	{langform.Method, IndexedMethod, callForms[:]},
	{langform.Method, "COGNEW", []string{AsStatement, AsTerm, StartsMethod, StartsCode}},
	{langform.Method, "COGINIT", []string{StartsMethod, StartsCode}},
	{langform.Operator, ":=", []string{AsStatement}},
}

// literalForms are the forms of the numbers and strings, and of what a method's
// code pushes and jumps to.
func literalForms() []nameForms {
	var edges []string
	for _, v := range constantEdges {
		edges = append(edges, strconv.Itoa(int(v)))
	}
	all := []nameForms{
		{langform.Literal, String, []string{StringOne, StringSeveral}},
		{langform.Literal, Negative, []string{IntegerRunTime, FloatRunTime}},
		{langform.Literal, ConstantCode, []string{ConstantInCode, ConstantOneBit, ConstantLowBits,
			ConstantNotOneBit, ConstantNotLow, ConstantNotByte, ConstantNotWord}},
		{langform.Literal, ConstantCode, langform.ByteCounts[1:]},
		{langform.Literal, ConstantEdge, edges},
		{langform.Literal, BranchDistance, langform.ByteCounts[1:3]},
		{langform.Literal, BlockAddress, langform.ByteCounts[1:3]},
	}
	for name, forms := range langform.Numbers() {
		all = append(all, nameForms{langform.Literal, name, forms})
	}
	return all
}

// declarationForms are the forms of the declarations and of the constants that
// make a program's settings.
var declarationForms = []nameForms{
	{langform.Declaration, ConDeclaration, []string{ConInteger, ConFloatValue, ConEnumerated, ConFromStart, ConAfterStep, ConSecondPass}},
	{langform.Declaration, VarDeclaration, SizeNames[:]},
	{langform.Declaration, VarDeclaration, []string{WithCount}},
	{langform.Declaration, ObjDeclaration, []string{ObjOne, ObjArray, ObjExtension, ObjSameFile}},
	{langform.Declaration, LabelDeclaration, []string{LabelGlobal, LabelLocal, LabelAlone, LabelOfRes}},
	{langform.Declaration, MethodDeclaration, []string{MethodParameters, MethodResult, MethodLocals, WithCount}},

	{langform.Constant, ObjectConstant, []string{IntegerFolded, FloatFolded, IntegerRunTime, FloatRunTime}},
	{langform.Constant, "_CLKMODE", []string{ClockNotSet, ClockRCFast, ClockRCSlow, ClockCrystal, ClockCrystalPLL}},
	{langform.Constant, "_CLKFREQ", []string{SettingSet}},
	{langform.Constant, "_XINFREQ", []string{SettingSet}},
	{langform.Constant, "_STACK", []string{SettingSet}},
	{langform.Constant, "_FREE", []string{SettingSet}},
}

// tableForms are the forms of the instructions and the operators, by the table of
// the built-in names.
func tableForms(names []Entry) []nameForms {
	var all []nameForms
	operator := func(op Operator, assigned ...string) {
		forms := []string{OpRunTime, FoldForm(op, false)}
		if !op.IntegerOnly() {
			forms = append(forms, FoldForm(op, true))
		}
		all = append(all, nameForms{langform.Operator, Spelling(op), append(forms, assigned...)})
	}
	for _, e := range names {
		switch {
		case e.Type == AsmInst:
			all = append(all, nameForms{langform.Instruction, e.Name, InstructionForms(uint8(e.Value))})
		case e.HasAsm():
			all = append(all, nameForms{langform.Instruction, e.Name, InstructionForms(e.Asm)})
		}
		switch e.Type {
		case Binary:
			operator(e.Op, AssignOpStatement, AssignOpTerm)
		case Unary:
			operator(e.Op, UnaryStatement)
		case Look:
			all = append(all, nameForms{langform.Method, e.Name, []string{LookValue, LookRange}})
		case MayReturn:
			all = append(all, nameForms{langform.Method, e.Name, []string{AsStatement, AsTerm}})
		}
	}
	operator(OpNeg, UnaryStatement)
	return all
}

// changeForms are the forms of what changes a variable.
func changeForms() []nameForms {
	var all []nameForms
	for _, b := range append(slices.Collect(maps.Keys(changes)), 0) {
		for _, b := range []byte{b, b | changePush} {
			if name, form := ChangeForm(b); name != "" {
				all = append(all, nameForms{langform.Operator, name, []string{form}})
			}
		}
	}
	return all
}

// variableForms are the forms of the variables: each way the code reaches one
// with each thing done to it.
func variableForms() []nameForms {
	var all []nameForms
	add := func(name string, ops int, ways ...string) {
		var forms []string
		for _, way := range ways {
			for op := range ops {
				forms = append(forms, VariableForm(way, byte(op)))
			}
		}
		all = append(all, nameForms{langform.Variable, name, forms})
	}
	const noAddress = len(accesses) - 1 // a register has no address
	add(VarHolder, len(accesses), First8, AtOffset, OffsetAndIndex)
	add(DatHolder, len(accesses), AtOffset, OffsetAndIndex)
	add(LocalHolder, len(accesses), First8, AtOffset, OffsetAndIndex)
	add(MemoryHolder, len(accesses), Unindexed, Indexed)
	add(SprHolder, noAddress, Unindexed)
	add(RegisterHolder, noAddress, WholeRegister, RegisterBit, RegisterBits)
	return append(all,
		nameForms{langform.Variable, AccessSize, SizeNames[:]},
		nameForms{langform.Variable, AccessOffset, langform.ByteCounts[1:3]},
		nameForms{langform.Variable, SizeOverride, SizeNames[:]},
		nameForms{langform.Variable, IncrementSize, append(SizeNames[:], SizeBits)},
	)
}

// LanguageForms are the forms of the language: a key for every form a compile
// that records forms can record, in order.
func LanguageForms() []langform.Key { return languageForms(builtins[:]) }

func languageForms(names []Entry) []langform.Key {
	var keys []langform.Key
	for _, n := range slices.Concat(tableForms(names), assemblyForms, changeForms(), variableForms(),
		statementForms, literalForms(), declarationForms) {
		for _, form := range n.forms {
			keys = append(keys, langform.Key{Chip: langform.P1, Kind: n.kind, Name: n.name, Form: form})
		}
	}
	slices.SortFunc(keys, langform.Compare)
	return keys
}
