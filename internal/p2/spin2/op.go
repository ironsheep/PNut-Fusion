package spin2

import "strconv"

// Op is an operation of a Spin2 expression, the operation an operator token
// stands for. It is the low byte of a packed operator value, and the constant
// folder selects its arithmetic by it.
//
// The operations run from the highest precedence to the lowest:
//
//	unary    !, -, ABS, FABS, ENCOD, DECOD, BMASK, ONES, SQRT, FSQRT, QLOG, QEXP, LOG2..EXP
//	1        >>, <<, SAR, ROR, ROL, REV, ZEROX, SIGNX
//	2        &
//	3        ^
//	4        |
//	5        *, *., /, /., +/, //, +//, SCA, SCAS, FRAC
//	6        +, +., -, -., POW
//	7        #>, <#
//	8        ADDBITS, ADDPINS
//	9        <, <., +<, <=, <=., +<=, ==, ==., <>, <>., >=, >=., +>=, >, >., +>, <=>
//	10       !!, NOT
//	11       &&, AND
//	12       ^^, XOR
//	13       ||, OR
//	14       ? :
type Op uint8

// Operations.
const (
	OpBitnot Op = iota
	OpNeg
	OpFneg
	OpAbs
	OpFabs
	OpEncod
	OpDecod
	OpBmask
	OpOnes
	OpSqrt
	OpFsqrt
	OpQlog
	OpQexp
	OpLog2
	OpLog10
	OpLog
	OpExp2
	OpExp10
	OpExp
	OpShr
	OpShl
	OpSar
	OpRor
	OpRol
	OpRev
	OpZerox
	OpSignx
	OpBitand
	OpBitxor
	OpBitor
	OpMul
	OpFmul
	OpDiv
	OpFdiv
	OpDivu
	OpRem
	OpRemu
	OpSca
	OpScas
	OpFrac
	OpAdd
	OpFadd
	OpSub
	OpFsub
	OpPow
	OpFge
	OpFle
	OpAddbits
	OpAddpins
	OpLt
	OpFlt
	OpLtu
	OpLte
	OpFlte
	OpLteu
	OpE
	OpFe
	OpNe
	OpFne
	OpGte
	OpFgte
	OpGteu
	OpGt
	OpFgt
	OpGtu
	OpLtegt
	OpLognot
	OpLogand
	OpLogxor
	OpLogor
	OpTernary
)

// opNames are PNut's names of the operations. The resolver's regression
// report prints them.
var opNames = [...]string{
	OpBitnot:  "op_bitnot",
	OpNeg:     "op_neg",
	OpFneg:    "op_fneg",
	OpAbs:     "op_abs",
	OpFabs:    "op_fabs",
	OpEncod:   "op_encod",
	OpDecod:   "op_decod",
	OpBmask:   "op_bmask",
	OpOnes:    "op_ones",
	OpSqrt:    "op_sqrt",
	OpFsqrt:   "op_fsqrt",
	OpQlog:    "op_qlog",
	OpQexp:    "op_qexp",
	OpLog2:    "op_log2",
	OpLog10:   "op_log10",
	OpLog:     "op_log",
	OpExp2:    "op_exp2",
	OpExp10:   "op_exp10",
	OpExp:     "op_exp",
	OpShr:     "op_shr",
	OpShl:     "op_shl",
	OpSar:     "op_sar",
	OpRor:     "op_ror",
	OpRol:     "op_rol",
	OpRev:     "op_rev",
	OpZerox:   "op_zerox",
	OpSignx:   "op_signx",
	OpBitand:  "op_bitand",
	OpBitxor:  "op_bitxor",
	OpBitor:   "op_bitor",
	OpMul:     "op_mul",
	OpFmul:    "op_fmul",
	OpDiv:     "op_div",
	OpFdiv:    "op_fdiv",
	OpDivu:    "op_divu",
	OpRem:     "op_rem",
	OpRemu:    "op_remu",
	OpSca:     "op_sca",
	OpScas:    "op_scas",
	OpFrac:    "op_frac",
	OpAdd:     "op_add",
	OpFadd:    "op_fadd",
	OpSub:     "op_sub",
	OpFsub:    "op_fsub",
	OpPow:     "op_pow",
	OpFge:     "op_fge",
	OpFle:     "op_fle",
	OpAddbits: "op_addbits",
	OpAddpins: "op_addpins",
	OpLt:      "op_lt",
	OpFlt:     "op_flt",
	OpLtu:     "op_ltu",
	OpLte:     "op_lte",
	OpFlte:    "op_flte",
	OpLteu:    "op_lteu",
	OpE:       "op_e",
	OpFe:      "op_fe",
	OpNe:      "op_ne",
	OpFne:     "op_fne",
	OpGte:     "op_gte",
	OpFgte:    "op_fgte",
	OpGteu:    "op_gteu",
	OpGt:      "op_gt",
	OpFgt:     "op_fgt",
	OpGtu:     "op_gtu",
	OpLtegt:   "op_ltegt",
	OpLognot:  "op_lognot",
	OpLogand:  "op_logand",
	OpLogxor:  "op_logxor",
	OpLogor:   "op_logor",
	OpTernary: "op_ternary",
}

// String is PNut's name of the operation, such as "op_add".
func (o Op) String() string {
	if int(o) < len(opNames) {
		return opNames[o]
	}
	return "Op(" + strconv.Itoa(int(o)) + ")"
}
