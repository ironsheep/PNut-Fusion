package spin2

// PNut keeps the small values below in one enumeration whose groups each
// count from zero. Here each group is a type of its own. The values are
// written into instructions and DEBUG records.

// Directive is a DAT assembler directive, the value of a TypeAsmDir token.
type Directive uint8

// Assembler directives.
const (
	DirOrgh Directive = iota
	DirAlignw
	DirAlignl
	DirOrg
	DirOrgf
	DirRes
	DirFit
	DirDitto
)

// Cond is a PASM2 condition, the value of a TypeAsmCond token and the
// condition field of an instruction. IfRet is _RET_.
type Cond uint8

// Conditions.
const (
	IfRet Cond = iota
	IfNcAndNz
	IfNcAndZ
	IfNc
	IfCAndNz
	IfNz
	IfCNeZ
	IfNcOrNz
	IfCAndZ
	IfCEqZ
	IfZ
	IfNcOrZ
	IfC
	IfCOrNz
	IfCOrZ
	IfAlways
)

// PushPop is one of the PUSHA, PUSHB, POPA and POPB aliases, which PNut
// assembles as WRLONG or RDLONG on PTRA or PTRB.
type PushPop uint8

// Push and pop aliases.
const (
	PpPusha PushPop = iota
	PpPushb
	PpPopa
	PpPopb
)

// DebugCmd is one of the low DEBUG record commands.
type DebugCmd uint8

// Low DEBUG commands.
const (
	DcEnd DebugCmd = iota
	DcAsm
	DcIf
	DcIfnot
	DcCogn
	DcChr
	DcStr
	DcDly
	DcPcKey
	DcPcMouse
	DcCZPre
	DcCZ
)

// Operand is the operand class of a PASM2 instruction: which operands it
// takes and how they are encoded. It is the top field of a packed asmcode.
type Operand uint8

// Operand classes.
const (
	OperandDs Operand = iota
	OperandBitx
	OperandTestb
	OperandDu
	OperandDuii
	OperandDuiz
	OperandDs3set
	OperandDs3get
	OperandDs2set
	OperandDs2get
	OperandDs1set
	OperandDs1get
	OperandDsj
	OperandLs
	OperandLsj
	OperandDsp
	OperandLsp
	OperandRep
	OperandJmp
	OperandCall
	OperandCalld
	OperandJpoll
	OperandLoc
	OperandAug
	OperandD
	OperandDe
	OperandL
	OperandCz
	OperandPollwait
	OperandGetbrk
	OperandPinop
	OperandTestp
	OperandPushpop
	OperandXlat
	OperandAkpin
	OperandAsmclk
	OperandNop
	OperandDebug
)

// Cog register addresses the compiler names.
const (
	// TaskhltReg is the register TASKHLT names.
	TaskhltReg = 0x1CC
	// PrxRegs is the first of the PR0..PR7 registers.
	PrxRegs = 0x1D8
)
