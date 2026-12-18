package symbols

import (
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// The forms of Spin2's statements, calls, DEBUG lists and declarations. Each is
// a way of writing one that has its own code in the compiler.

// The forms of REPEAT.
const (
	RepeatForever   = "endless"
	RepeatWhile     = "WHILE before the block"
	RepeatUntil     = "UNTIL before the block"
	RepeatThenWhile = "WHILE after the block"
	RepeatThenUntil = "UNTIL after the block"
	RepeatConstant  = "constant count"
	RepeatZero      = "constant count of 0" // its block is left out
	RepeatRunTime   = "run-time count"
	RepeatWith      = "count WITH variable"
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

// The forms of CASE and CASE_FAST.
const (
	CaseValue    = "value"
	CaseRange    = "range"
	CaseReversed = "range, high value first"
	CaseSeveral  = "several in one case"
	CaseOther    = "with OTHER"
)

// The forms of RETURN, of ABORT and of SEND.
const (
	NoValue   = "no value"
	WithValue = "with a value"

	SendBytes  = "several constant bytes"
	SendValue  = "value"
	SendMethod = "method that returns none"
)

// loopBlocks are the blocks NEXT and QUIT treat apart, by what each is called.
var loopBlocks = []struct {
	kinds []spin2.ElementType
	name  string
	loop  bool
}{
	{[]spin2.ElementType{spin2.TypeRepeat}, "REPEAT", true},
	{[]spin2.ElementType{spin2.TypeRepeatCount}, "REPEAT with a count", true},
	{[]spin2.ElementType{spin2.TypeRepeatVar, spin2.TypeRepeatCountVar}, "REPEAT with a variable", true},
	{[]spin2.ElementType{spin2.TypeIf}, "IF", false},
	{[]spin2.ElementType{spin2.TypeCase}, "CASE", false},
	{[]spin2.ElementType{spin2.TypeCaseFast}, "CASE_FAST", false},
}

func loopBlock(kind spin2.ElementType) string {
	for _, b := range loopBlocks {
		if slices.Contains(b.kinds, kind) {
			return b.name
		}
	}
	return ""
}

// LoopOfForm is the form of a NEXT or QUIT of a REPEAT of the given kind.
func LoopOfForm(kind spin2.ElementType) string { return "of " + loopBlock(kind) }

// LoopThroughForm is the form of a NEXT or QUIT that leaves a block of the
// given kind inside the REPEAT it is of.
func LoopThroughForm(kind spin2.ElementType) string { return "leaving " + loopBlock(kind) }

// The ways a method of a program is reached, as names of the kind
// langform.Method.
const (
	OwnMethod     = "method"
	ObjectMethod  = "object.method"
	IndexedMethod = "object[index].method"
	PointerMethod = "method-pointer"
)

// The forms of a call, beside AsStatement and AsTerm.
const (
	CallSeveral       = "several results"
	CallTrapStatement = `with \, statement`
	CallTrapTerm      = `with \, in an expression`
	CallStart         = "started by COGSPIN or TASKSPIN"
)

// CallForm is the form of a call that the bytecode bc begins. several is
// whether it may give more than one result, as a parameter may.
func CallForm(bc spin2.ByteCode, several bool) string {
	switch {
	case bc == spin2.BcDropTrap:
		return CallTrapStatement
	case bc == spin2.BcDropTrapPush:
		return CallTrapTerm
	case bc == spin2.BcDrop:
		return AsStatement
	case several:
		return CallSeveral
	}
	return AsTerm
}

// The names, of the kind langform.Literal, of what the code of a method holds
// that the source has no number for: the distance of a branch, and the address
// of the end of a block or of its loop.
const (
	BranchDistance = "branch-distance"
	BlockAddress   = "block-address"
)

// byteCounts are the forms of those, each at the index of the bytes it takes.
var byteCounts = [...]string{1: "1 byte", 2: "2 bytes", 3: "3 bytes", 4: "4 bytes"}

// BytesForm is the form of a value that takes n bytes, which is 1 to 4.
func BytesForm(n int) string { return byteCounts[n] }

// The forms of a DEBUG with a list: what the list holds. A command's is the
// way its parameters are read, named for one that has it.
const (
	DebugEmpty          = "empty list"
	DebugValue          = "value with no command"
	DebugString         = "string"
	DebugIfFirst        = "IF or IFNOT first"
	DebugIfLater        = "IF or IFNOT after another item"
	DebugCommand        = "UDEC and its like"
	DebugCommandShort   = "UDEC_ and its like"
	DebugArray          = "UDEC_REG_ARRAY and its like"
	DebugArrayShort     = "UDEC_REG_ARRAY_ and its like"
	DebugLast           = "DLY, PC_KEY or PC_MOUSE"
	DebugAfter          = "value after another"
	DebugMask           = "[bit]"
	DebugTick           = "` string"
	DebugTickLines      = "` string of several lines"
	DebugTickCommand    = "`command(...)"
	DebugTickIf         = "`IF or `IFNOT"
	DebugTickBool       = "`?(...)"
	DebugTickFloat      = "`.(...)"
	DebugTickDecimal    = "`(...)"
	DebugTickHex        = "`$(...)"
	DebugTickBinary     = "`%(...)"
	DebugTickCharacters = "`#(...)"
	DebugTickText       = "string after a ` command"

	// Those only a method's DEBUG has.
	DebugFlags   = "C_Z"
	DebugResults = "parameter of several results"

	// Those only an instruction's has, whose record holds its operands.
	DebugRegister     = "register"
	DebugConstant     = "#constant of 14 bits"
	DebugLongConstant = "#constant of more bits"
)

// debugListForms are the forms the two kinds of DEBUG share.
var debugListForms = []string{
	DebugEmpty, DebugValue, DebugString, DebugIfFirst, DebugIfLater,
	DebugCommand, DebugCommandShort, DebugArray, DebugArrayShort, DebugLast, DebugAfter, DebugMask,
	DebugTick, DebugTickLines, DebugTickCommand, DebugTickIf, DebugTickBool, DebugTickFloat, DebugTickDecimal,
	DebugTickHex, DebugTickBinary, DebugTickCharacters, DebugTickText,
}

// DebugCommandForm is the form of the command with the value cmd: one of those
// that take a value, or an array's address and count, with or without the _
// that ends the name of one that shows no names.
func DebugCommandForm(cmd int) string {
	switch array, short := cmd&0x10 != 0, cmd&2 != 0; {
	case array && short:
		return DebugArrayShort
	case array:
		return DebugArray
	case short:
		return DebugCommandShort
	}
	return DebugCommand
}

// What a program declares, as the names of the kind langform.Declaration.
const (
	ConDeclaration       = "CON"
	StructDeclaration    = "STRUCT"
	VarDeclaration       = "VAR"
	ObjDeclaration       = "OBJ"
	ParameterDeclaration = "parameter"
	ResultDeclaration    = "result"
	LocalDeclaration     = "local"
)

// The forms of a CON block's constants.
const (
	ConInteger    = "integer value"
	ConFloat      = "float value"
	ConEnumerated = "enumerated"
	ConFromStart  = "enumerated from #start"
	ConByStep     = "enumerated from #start[step]"
	ConCount      = "enumerated, with a count"
	ConOverridden = "set by the parent"
)

// conPasses are the forms of a constant whose value a pass after the first
// finds, each at the index of its pass.
var conPasses = [...]string{2: "value found by pass 2", 3: "value found by pass 3", 4: "value found by pass 4"}

// ConPassForm is the form of a constant whose value pass n finds, which is 2
// to 4.
func ConPassForm(n int) string { return conPasses[n] }

// The forms of the type a declaration gives, and of what comes with it.
const (
	TypeNone      = "no size"
	TypeBefore    = "type of the variable before"
	TypeStructure = "structure"
	TypeBytePtr   = "^BYTE"
	TypeWordPtr   = "^WORD"
	TypeLongPtr   = "^LONG"
	TypeStructPtr = "^structure"
	WithCount     = "with a count"

	// PaddedVar and PaddedLocal are the forms of ALIGNW and ALIGNL where they
	// move the next variable.
	PaddedVar   = "VAR, with padding"
	PaddedLocal = "local, with padding"

	StructCopy      = "= another"
	StructNameless  = "member with no name"
	StructBit       = "bitfield of one bit"
	StructBits      = "bitfield of a range"
	StructBitfields = "several bitfields of a member"

	// StructOfObject is the form of STRUCT that a child object's structure is,
	// used through the object's name.
	StructOfObject = "of another object"
)

// VariableTypeForm is the form of a variable declared with the type typ, a
// VAR block's or a method's.
func VariableTypeForm(typ spin2.ElementType) string {
	switch typ {
	case spin2.TypeVarByte, spin2.TypeLocByte:
		return SizeNames[0]
	case spin2.TypeVarWord, spin2.TypeLocWord:
		return SizeNames[1]
	case spin2.TypeVarStruct, spin2.TypeLocStruct:
		return TypeStructure
	case spin2.TypeVarBytePtr, spin2.TypeLocBytePtr:
		return TypeBytePtr
	case spin2.TypeVarWordPtr, spin2.TypeLocWordPtr:
		return TypeWordPtr
	case spin2.TypeVarLongPtr, spin2.TypeLocLongPtr:
		return TypeLongPtr
	case spin2.TypeVarStructPtr, spin2.TypeLocStructPtr:
		return TypeStructPtr
	}
	return SizeNames[2]
}

// The forms of an OBJ line.
const (
	ObjOne        = "one"
	ObjArray      = "array"
	ObjSetInteger = "sets an integer constant"
	ObjSetFloat   = "sets a float constant"
	ObjExtension  = "file name with its extension"
	ObjSameFile   = "file of a line before"
)

// ObjectConstant is the name, of the kind langform.Constant, of a constant of
// a child object, and its forms are the constant's types.
const (
	ObjectConstant = "object.constant"
	IntegerType    = "integer"
	FloatType      = "float"
)

// The forms of the constants a program sets its clock with.
const (
	ClockAlone        = "alone"
	ClockLowXtl       = "with _XTLFREQ below 16 MHz"
	ClockHighXtl      = "with _XTLFREQ of 16 MHz or more"
	ClockXin          = "with _XINFREQ"
	ClockXtlLow       = "below 16 MHz"
	ClockXtlHigh      = "16 MHz or more"
	ClockDefault      = "no clock set"
	ClockDefaultDebug = "no clock set, DEBUG"
	AutoClockOff      = "0"
	AutoClockOn       = "not 0"

	// SettingSet is the form of a constant that only has to be there.
	SettingSet = "set"
)

// DebugSettings are the constants that set how a program is loaded and what the
// debugger does.
var DebugSettings = []string{
	"DOWNLOAD_BAUD", "DEBUG_PIN", "DEBUG_PIN_TX", "DEBUG_PIN_RX", "DEBUG_BAUD", "DEBUG_DISABLE", "DEBUG_MASK",
	"DEBUG_COGS", "DEBUG_COGINIT", "DEBUG_MAIN", "DEBUG_DELAY", "DEBUG_TIMESTAMP",
}

// statementForms are the forms of the statements, the calls and DEBUG.
func statementForms() []nameForms {
	ifs := []string{IfAlone, IfElse, IfElseIf, IfElseIfElse}
	calls := []string{AsStatement, AsTerm, CallSeveral, CallTrapStatement, CallTrapTerm, CallStart}
	var loops []string
	for _, b := range loopBlocks {
		if b.loop {
			loops = append(loops, LoopOfForm(b.kinds[0]))
		}
		loops = append(loops, LoopThroughForm(b.kinds[0]))
	}
	all := []nameForms{
		{langform.Keyword, "REPEAT", []string{RepeatForever, RepeatWhile, RepeatUntil, RepeatThenWhile, RepeatThenUntil,
			RepeatConstant, RepeatZero, RepeatRunTime, RepeatWith, RepeatFrom, RepeatStep}},
		{langform.Keyword, "IF", ifs},
		{langform.Keyword, "IFNOT", ifs},
		{langform.Keyword, "CASE", []string{CaseValue, CaseRange, CaseSeveral, CaseOther}},
		{langform.Keyword, "CASE_FAST", []string{CaseValue, CaseRange, CaseReversed, CaseSeveral, CaseOther}},
		{langform.Keyword, "NEXT", loops},
		{langform.Keyword, "QUIT", loops},
		{langform.Keyword, "RETURN", []string{NoValue, WithValue}},
		{langform.Keyword, "ABORT", []string{NoValue, WithValue}},
		{langform.Variable, "SEND", []string{SendBytes, SendValue, SendMethod}},

		{langform.Keyword, "DEBUG", debugListForms},
		{langform.Keyword, "DEBUG", []string{DebugAlone, DebugFlags, DebugResults}},
		{langform.Instruction, "DEBUG", debugListForms},
		{langform.Instruction, "DEBUG", []string{DebugRegister, DebugConstant, DebugLongConstant}},

		// A longer branch is out of a method's reach.
		{langform.Literal, BranchDistance, byteCounts[1:4]},
		{langform.Literal, BlockAddress, []string{BytesForm(1), BytesForm(2), BytesForm(4)}},
	}
	for _, callee := range []string{OwnMethod, ObjectMethod, IndexedMethod, PointerMethod} {
		all = append(all, nameForms{langform.Method, callee, calls})
	}
	return all
}

// declarationForms are the forms of the declarations and of the constants that
// make a program's settings.
func declarationForms() []nameForms {
	parameter := []string{TypeNone, TypeStructure, TypeBytePtr, TypeWordPtr, TypeLongPtr, TypeStructPtr}
	variable := slices.Concat(parameter, SizeNames[:], []string{WithCount})
	all := []nameForms{
		{langform.Declaration, ConDeclaration, []string{ConInteger, ConFloat, ConEnumerated, ConFromStart, ConByStep, ConCount, ConOverridden}},
		{langform.Declaration, ConDeclaration, conPasses[2:]},
		{langform.Declaration, StructDeclaration, append(SizeNames[:], TypeNone, TypeStructure, WithCount)},
		{langform.Declaration, StructDeclaration, []string{StructCopy, StructNameless, StructBit, StructBits, StructBitfields}},
		{langform.Declaration, VarDeclaration, append(variable, TypeBefore)},
		{langform.Declaration, LocalDeclaration, variable},
		{langform.Declaration, ParameterDeclaration, parameter},
		{langform.Declaration, ResultDeclaration, parameter},
		{langform.Declaration, ObjDeclaration, []string{ObjOne, ObjArray, ObjSetInteger, ObjSetFloat, ObjExtension, ObjSameFile}},

		{langform.Directive, "ALIGNW", []string{PaddedVar, PaddedLocal}},
		{langform.Directive, "ALIGNL", []string{PaddedVar, PaddedLocal}},
		{langform.Keyword, "STRUCT", []string{StructOfObject}},
		{langform.Constant, ObjectConstant, []string{IntegerType, FloatType}},

		{langform.Constant, "_CLKFREQ", []string{ClockAlone, ClockLowXtl, ClockHighXtl, ClockXin}},
		{langform.Constant, "_XTLFREQ", []string{ClockXtlLow, ClockXtlHigh}},
		{langform.Constant, "_XINFREQ", []string{ClockAlone}},
		{langform.Constant, "_RCFAST", []string{SettingSet}},
		{langform.Constant, "_RCSLOW", []string{SettingSet}},
		{langform.Constant, "_ERRFREQ", []string{SettingSet}},
		{langform.Constant, "_AUTOCLK", []string{AutoClockOff, AutoClockOn}},
		{langform.Constant, "CLKMODE_", []string{ClockDefault, ClockDefaultDebug}},
	}
	for _, name := range DebugSettings {
		all = append(all, nameForms{langform.Constant, name, []string{SettingSet}})
	}
	return all
}
