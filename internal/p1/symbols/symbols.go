// Package symbols holds the symbols of the Spin1 compiler: what a name or an
// element stands for, and the built-in table every source starts with.
//
// Names are compared without regard to letter case, and only the ASCII letters
// a to z have a case: a name is stored with them in upper case (Fold).
package symbols

import "fmt"

// Type is what an element or a symbol is. The numbers are OpenSpin's: the
// compiler's listing prints them, and a stage that turns one type into another
// counts on their order (an object constant is turned into a constant by the
// distance from ObjCon to Con).
type Type uint8

// Types, numbered from 0 as OpenSpin numbers them.
const (
	Undefined     Type = iota // a name no table holds
	Left                      // (
	Right                     // )
	LeftB                     // [
	RightB                    // ]
	Comma                     // ,
	Equal                     // =
	Pound                     // #
	Colon                     // :
	Back                      // \
	Dot                       // .
	DotDot                    // ..
	At                        // @
	AtAt                      // @@
	Til                       // ~
	TilTil                    // ~~
	Rnd                       // ?
	Inc                       // ++
	Dec                       // --
	Assign                    // :=
	Spr                       // SPR
	Unary                     // a unary operator
	Binary                    // a binary operator
	Float                     // FLOAT
	Round                     // ROUND
	Trunc                     // TRUNC
	ConExp                    // CONSTANT
	ConStr                    // STRING
	Block                     // a block designator; Value is its BlockCon to BlockDev
	Size                      // BYTE, WORD or LONG; Value is SizeByte to SizeLong
	Precompile                // PRECOMPILE
	Archive                   // ARCHIVE
	File                      // FILE
	If                        // IF
	IfNot                     // IFNOT
	ElseIf                    // ELSEIF
	ElseIfNot                 // ELSEIFNOT
	Else                      // ELSE
	Case                      // CASE
	Other                     // OTHER
	Repeat                    // REPEAT
	RepeatCount               // a REPEAT with a count; no symbol has it
	While                     // WHILE
	Until                     // UNTIL
	From                      // FROM
	To                        // TO
	Step                      // STEP
	NextQuit                  // NEXT or QUIT
	AbortReturn               // ABORT or RETURN
	Look                      // LOOKUP, LOOKUPZ, LOOKDOWN or LOOKDOWNZ
	ClkMode                   // CLKMODE
	ClkFreq                   // CLKFREQ
	ChipVer                   // CHIPVER
	Reboot                    // REBOOT
	CogID                     // COGID
	CogNew                    // COGNEW
	CogInit                   // COGINIT
	AlwaysReturns             // an instruction that always returns a value
	MayReturn                 // an instruction that may return a value
	NoReturn                  // an instruction that never returns a value
	DualInst                  // an instruction of both Spin and PASM; no symbol has it
	AsmOrg                    // $ with no hex digit after it
	AsmDir                    // ORGX, ORG, RES, FIT or NOP; Value is DirOrgx to DirNop
	AsmCond                   // a PASM condition; Value is CondNever to CondAlways
	AsmInst                   // a PASM instruction
	AsmEffect                 // WZ, WC, WR or NR
	Reg                       // a cog register
	Con                       // an integer constant
	ConFloat                  // a float constant
	VarByte                   // a byte variable
	VarWord                   // a word variable
	VarLong                   // a long variable
	DatByte                   // a byte DAT symbol
	DatWord                   // a word DAT symbol
	DatLong                   // a long DAT symbol
	DatLongRes                // a DAT symbol on a RES
	LocByte                   // a byte local
	LocWord                   // a word local
	LocLong                   // a long local
	Obj                       // an object
	ObjPub                    // a method of an object
	ObjCon                    // an integer constant of an object
	ObjConFloat               // a float constant of an object
	Sub                       // a method
	End                       // the end of a line or of the file
)

// Operator is the operation of a Unary or Binary symbol, numbered as OpenSpin
// numbers it: a math bytecode is the operator ORed with 0xE0.
type Operator uint8

// Operators.
const (
	OpRor Operator = iota
	OpRol
	OpShr
	OpShl
	OpMin
	OpMax
	OpNeg
	OpNot
	OpAnd
	OpAbs
	OpOr
	OpXor
	OpAdd
	OpSub
	OpSar
	OpRev
	OpLogAnd
	OpNcd
	OpLogOr
	OpDcd
	OpMul
	OpScl
	OpDiv
	OpRem
	OpSqr
	OpCmpB
	OpCmpA
	OpCmpNe
	OpCmpE
	OpCmpBe
	OpCmpAe
	OpLogNot
)

var operatorNames = [...]string{
	OpRor:    "ror",
	OpRol:    "rol",
	OpShr:    "shr",
	OpShl:    "shl",
	OpMin:    "min",
	OpMax:    "max",
	OpNeg:    "neg",
	OpNot:    "not",
	OpAnd:    "and",
	OpAbs:    "abs",
	OpOr:     "or",
	OpXor:    "xor",
	OpAdd:    "add",
	OpSub:    "sub",
	OpSar:    "sar",
	OpRev:    "rev",
	OpLogAnd: "logand",
	OpNcd:    "ncd",
	OpLogOr:  "logor",
	OpDcd:    "dcd",
	OpMul:    "mul",
	OpScl:    "scl",
	OpDiv:    "div",
	OpRem:    "rem",
	OpSqr:    "sqr",
	OpCmpB:   "cmpb",
	OpCmpA:   "cmpa",
	OpCmpNe:  "cmpne",
	OpCmpE:   "cmpe",
	OpCmpBe:  "cmpbe",
	OpCmpAe:  "cmpae",
	OpLogNot: "lognot",
}

// String is the name of the operation.
func (o Operator) String() string {
	if int(o) < len(operatorNames) {
		return operatorNames[o]
	}
	return fmt.Sprintf("operator(%d)", uint8(o))
}

// Values of a Block symbol.
const (
	BlockCon = iota
	BlockVar
	BlockDat
	BlockObj
	BlockPub
	BlockPri
	BlockDev
)

// Values of a Size symbol.
const (
	SizeByte = iota
	SizeWord
	SizeLong
)

// Values of an AsmDir symbol.
const (
	DirOrgx = iota
	DirOrg
	DirRes
	DirFit
	DirNop
)

// Values of an AsmCond symbol: the condition field of a PASM instruction.
const (
	CondNever = iota
	CondNcAndNz
	CondNcAndZ
	CondNc
	CondCAndNz
	CondNz
	CondCNeZ
	CondNcOrNz
	CondCAndZ
	CondCEqZ
	CondZ
	CondNcOrZ
	CondC
	CondCOrNz
	CondCOrZ
	CondAlways
)

// Entry is a symbol: a name and what it stands for.
type Entry struct {
	// Name is the stored name: ASCII upper case, followed, for a name the
	// compiler makes unique, by the bytes it adds.
	Name string
	Type Type
	// Value is what the symbol stands for, by type: an operator's precedence,
	// a constant's value or float bits, an instruction's code, a block
	// designator's kind, and so on.
	Value int32
	// Value2 is a second value some user symbols have; 0 for the built-ins.
	Value2 int32
	// Op is the operation of a Unary or Binary symbol.
	Op Operator
	// Asm is the PASM instruction a symbol also stands for, when HasAsm says
	// it has one.
	Asm uint8
	// Dual marks an instruction of both Spin and PASM: its Spin form is Type
	// and Value, its PASM form is Asm.
	Dual bool
}

// HasAsm reports whether e also stands for the PASM instruction Asm: a Dual
// instruction does, and so do the operators AND and OR.
func (e Entry) HasAsm() bool {
	return e.Dual || (e.Type == Binary && (e.Op == OpLogAnd || e.Op == OpLogOr))
}

// Fold returns name with the ASCII letters a to z in upper case, which is how
// a name is stored and compared. Every other byte is left as it is.
func Fold(name string) string {
	i := 0
	for i < len(name) && !isLower(name[i]) {
		i++
	}
	if i == len(name) {
		return name
	}
	b := []byte(name)
	for ; i < len(b); i++ {
		if isLower(b[i]) {
			b[i] -= 'a' - 'A'
		}
	}
	return string(b)
}

func isLower(c byte) bool { return 'a' <= c && c <= 'z' }
