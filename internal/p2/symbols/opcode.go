// Package symbols holds the Spin2 compiler's symbol tables: the built-in
// operators and their packed values, and the tables of names a compile
// defines.
package symbols

import "github.com/ironsheep/PNut-Fusion/internal/p2/spin2"

// Opcode names one row of PNut's operator table. The row says which
// operation an operator performs and how the parser and the code generator
// treat it. An operation can have two rows: the symbolic operator and the
// named one (OcLognot is !!, OcLognotName is NOT), which differ only in the
// Alias flag.
type Opcode uint8

// Operator table rows.
const (
	OcBitnot Opcode = iota
	OcNeg
	OcFneg
	OcAbs
	OcFabs
	OcEncod
	OcDecod
	OcBmask
	OcOnes
	OcSqrt
	OcFsqrt
	OcQlog
	OcQexp
	OcLog2
	OcLog10
	OcLog
	OcExp2
	OcExp10
	OcExp
	OcShr
	OcShl
	OcSar
	OcRor
	OcRol
	OcRev
	OcZerox
	OcSignx
	OcBitand
	OcBitxor
	OcBitor
	OcMul
	OcFmul
	OcDiv
	OcFdiv
	OcDivu
	OcRem
	OcRemu
	OcSca
	OcScas
	OcFrac
	OcAdd
	OcFadd
	OcSub
	OcFsub
	OcPow
	OcFge
	OcFle
	OcAddbits
	OcAddpins
	OcLt
	OcFlt
	OcLtu
	OcLte
	OcFlte
	OcLteu
	OcE
	OcFe
	OcNe
	OcFne
	OcGte
	OcFgte
	OcGteu
	OcGt
	OcFgt
	OcGtu
	OcLtegt
	OcLognot
	OcLognotName
	OcLogand
	OcLogandName
	OcLogxor
	OcLogxorName
	OcLogor
	OcLogorName
	OcTernary
	opcodeCount
)

// Precedence levels of the operator table. Unary operators bind tightest,
// at 0; binary operators run from 1 to 13.
const (
	// TernaryPrecedence is the level of the ? : operator.
	TernaryPrecedence = 14
	// LowestPrecedence is one below every operator, where an expression
	// starts.
	LowestPrecedence = 15
)

// OpInfo is one row of the operator table, field by field.
type OpInfo struct {
	Op       spin2.Op
	Prec     uint8
	ByteCode spin2.ByteCode // the interpreter's code for the operation; 0 for ? :
	Ternary  bool
	Binary   bool
	Unary    bool
	Assign   bool // has an assignment form, such as +=
	Float    bool // takes floating-point operands, or has a float form
	Alias    bool // the symbolic form of an operation that also has a name
	Hub      bool // ByteCode is in the hub table
}

// Pack returns the row as PNut packs it into a 32-bit value: the operation
// in bits 0-7, the precedence in bits 8-15, the bytecode in bits 16-23,
// then one bit each for ternary, binary, unary, assign, float, alias and
// hub, from bit 24 up. A TypeOp token carries this value.
func (i OpInfo) Pack() uint32 {
	v := uint32(i.Op) | uint32(i.Prec)<<8 | uint32(i.ByteCode)<<16
	for n, flag := range [...]bool{i.Ternary, i.Binary, i.Unary, i.Assign, i.Float, i.Alias, i.Hub} {
		if flag {
			v |= 1 << (24 + n)
		}
	}
	return v
}

// UnpackOp returns the fields of a packed operator value.
func UnpackOp(v uint32) OpInfo {
	bit := func(n int) bool { return v>>(24+n)&1 != 0 }
	return OpInfo{
		Op:       spin2.Op(v),
		Prec:     uint8(v >> 8),
		ByteCode: spin2.ByteCode(v >> 16),
		Ternary:  bit(0),
		Binary:   bit(1),
		Unary:    bit(2),
		Assign:   bit(3),
		Float:    bit(4),
		Alias:    bit(5),
		Hub:      bit(6),
	}
}

// Info returns the row of the operator table for o.
func (o Opcode) Info() OpInfo { return opcodes[o] }

// Value returns the packed value of the row for o.
func (o Opcode) Value() uint32 { return opcodes[o].Pack() }

var opcodes = [opcodeCount]OpInfo{
	OcBitnot:     {Op: spin2.OpBitnot, Prec: 0, ByteCode: spin2.BcBitnot, Unary: true, Assign: true},
	OcNeg:        {Op: spin2.OpNeg, Prec: 0, ByteCode: spin2.BcNeg, Unary: true, Assign: true, Float: true},
	OcFneg:       {Op: spin2.OpFneg, Prec: 0, ByteCode: spin2.BcFneg, Unary: true, Float: true, Hub: true},
	OcAbs:        {Op: spin2.OpAbs, Prec: 0, ByteCode: spin2.BcAbs, Unary: true, Assign: true, Float: true},
	OcFabs:       {Op: spin2.OpFabs, Prec: 0, ByteCode: spin2.BcFabs, Unary: true, Float: true, Hub: true},
	OcEncod:      {Op: spin2.OpEncod, Prec: 0, ByteCode: spin2.BcEncod, Unary: true, Assign: true},
	OcDecod:      {Op: spin2.OpDecod, Prec: 0, ByteCode: spin2.BcDecod, Unary: true, Assign: true},
	OcBmask:      {Op: spin2.OpBmask, Prec: 0, ByteCode: spin2.BcBmask, Unary: true, Assign: true},
	OcOnes:       {Op: spin2.OpOnes, Prec: 0, ByteCode: spin2.BcOnes, Unary: true, Assign: true},
	OcSqrt:       {Op: spin2.OpSqrt, Prec: 0, ByteCode: spin2.BcSqrt, Unary: true, Assign: true},
	OcFsqrt:      {Op: spin2.OpFsqrt, Prec: 0, ByteCode: spin2.BcFsqrt, Unary: true, Float: true, Hub: true},
	OcQlog:       {Op: spin2.OpQlog, Prec: 0, ByteCode: spin2.BcQlog, Unary: true, Assign: true},
	OcQexp:       {Op: spin2.OpQexp, Prec: 0, ByteCode: spin2.BcQexp, Unary: true, Assign: true},
	OcLog2:       {Op: spin2.OpLog2, Prec: 0, ByteCode: spin2.BcLog2, Unary: true, Float: true, Hub: true},
	OcLog10:      {Op: spin2.OpLog10, Prec: 0, ByteCode: spin2.BcLog10, Unary: true, Float: true, Hub: true},
	OcLog:        {Op: spin2.OpLog, Prec: 0, ByteCode: spin2.BcLog, Unary: true, Float: true, Hub: true},
	OcExp2:       {Op: spin2.OpExp2, Prec: 0, ByteCode: spin2.BcExp2, Unary: true, Float: true, Hub: true},
	OcExp10:      {Op: spin2.OpExp10, Prec: 0, ByteCode: spin2.BcExp10, Unary: true, Float: true, Hub: true},
	OcExp:        {Op: spin2.OpExp, Prec: 0, ByteCode: spin2.BcExp, Unary: true, Float: true, Hub: true},
	OcShr:        {Op: spin2.OpShr, Prec: 1, ByteCode: spin2.BcShr, Binary: true, Assign: true},
	OcShl:        {Op: spin2.OpShl, Prec: 1, ByteCode: spin2.BcShl, Binary: true, Assign: true},
	OcSar:        {Op: spin2.OpSar, Prec: 1, ByteCode: spin2.BcSar, Binary: true, Assign: true},
	OcRor:        {Op: spin2.OpRor, Prec: 1, ByteCode: spin2.BcRor, Binary: true, Assign: true},
	OcRol:        {Op: spin2.OpRol, Prec: 1, ByteCode: spin2.BcRol, Binary: true, Assign: true},
	OcRev:        {Op: spin2.OpRev, Prec: 1, ByteCode: spin2.BcRev, Binary: true, Assign: true},
	OcZerox:      {Op: spin2.OpZerox, Prec: 1, ByteCode: spin2.BcZerox, Binary: true, Assign: true},
	OcSignx:      {Op: spin2.OpSignx, Prec: 1, ByteCode: spin2.BcSignx, Binary: true, Assign: true},
	OcBitand:     {Op: spin2.OpBitand, Prec: 2, ByteCode: spin2.BcBitand, Binary: true, Assign: true},
	OcBitxor:     {Op: spin2.OpBitxor, Prec: 3, ByteCode: spin2.BcBitxor, Binary: true, Assign: true},
	OcBitor:      {Op: spin2.OpBitor, Prec: 4, ByteCode: spin2.BcBitor, Binary: true, Assign: true},
	OcMul:        {Op: spin2.OpMul, Prec: 5, ByteCode: spin2.BcMul, Binary: true, Assign: true, Float: true},
	OcFmul:       {Op: spin2.OpFmul, Prec: 5, ByteCode: spin2.BcFmul, Binary: true, Float: true, Hub: true},
	OcDiv:        {Op: spin2.OpDiv, Prec: 5, ByteCode: spin2.BcDiv, Binary: true, Assign: true, Float: true},
	OcFdiv:       {Op: spin2.OpFdiv, Prec: 5, ByteCode: spin2.BcFdiv, Binary: true, Float: true, Hub: true},
	OcDivu:       {Op: spin2.OpDivu, Prec: 5, ByteCode: spin2.BcDivu, Binary: true, Assign: true},
	OcRem:        {Op: spin2.OpRem, Prec: 5, ByteCode: spin2.BcRem, Binary: true, Assign: true},
	OcRemu:       {Op: spin2.OpRemu, Prec: 5, ByteCode: spin2.BcRemu, Binary: true, Assign: true},
	OcSca:        {Op: spin2.OpSca, Prec: 5, ByteCode: spin2.BcSca, Binary: true, Assign: true},
	OcScas:       {Op: spin2.OpScas, Prec: 5, ByteCode: spin2.BcScas, Binary: true, Assign: true},
	OcFrac:       {Op: spin2.OpFrac, Prec: 5, ByteCode: spin2.BcFrac, Binary: true, Assign: true},
	OcAdd:        {Op: spin2.OpAdd, Prec: 6, ByteCode: spin2.BcAdd, Binary: true, Assign: true, Float: true},
	OcFadd:       {Op: spin2.OpFadd, Prec: 6, ByteCode: spin2.BcFadd, Binary: true, Float: true, Hub: true},
	OcSub:        {Op: spin2.OpSub, Prec: 6, ByteCode: spin2.BcSub, Binary: true, Assign: true, Float: true},
	OcFsub:       {Op: spin2.OpFsub, Prec: 6, ByteCode: spin2.BcFsub, Binary: true, Float: true, Hub: true},
	OcPow:        {Op: spin2.OpPow, Prec: 6, ByteCode: spin2.BcPow, Binary: true, Float: true, Hub: true},
	OcFge:        {Op: spin2.OpFge, Prec: 7, ByteCode: spin2.BcFge, Binary: true, Assign: true, Float: true},
	OcFle:        {Op: spin2.OpFle, Prec: 7, ByteCode: spin2.BcFle, Binary: true, Assign: true, Float: true},
	OcAddbits:    {Op: spin2.OpAddbits, Prec: 8, ByteCode: spin2.BcAddbits, Binary: true, Assign: true},
	OcAddpins:    {Op: spin2.OpAddpins, Prec: 8, ByteCode: spin2.BcAddpins, Binary: true, Assign: true},
	OcLt:         {Op: spin2.OpLt, Prec: 9, ByteCode: spin2.BcLt, Binary: true, Float: true},
	OcFlt:        {Op: spin2.OpFlt, Prec: 9, ByteCode: spin2.BcFlt, Binary: true, Float: true, Hub: true},
	OcLtu:        {Op: spin2.OpLtu, Prec: 9, ByteCode: spin2.BcLtu, Binary: true},
	OcLte:        {Op: spin2.OpLte, Prec: 9, ByteCode: spin2.BcLte, Binary: true, Float: true},
	OcFlte:       {Op: spin2.OpFlte, Prec: 9, ByteCode: spin2.BcFlte, Binary: true, Float: true, Hub: true},
	OcLteu:       {Op: spin2.OpLteu, Prec: 9, ByteCode: spin2.BcLteu, Binary: true},
	OcE:          {Op: spin2.OpE, Prec: 9, ByteCode: spin2.BcE, Binary: true, Float: true},
	OcFe:         {Op: spin2.OpFe, Prec: 9, ByteCode: spin2.BcFe, Binary: true, Float: true, Hub: true},
	OcNe:         {Op: spin2.OpNe, Prec: 9, ByteCode: spin2.BcNe, Binary: true, Float: true},
	OcFne:        {Op: spin2.OpFne, Prec: 9, ByteCode: spin2.BcFne, Binary: true, Float: true, Hub: true},
	OcGte:        {Op: spin2.OpGte, Prec: 9, ByteCode: spin2.BcGte, Binary: true, Float: true},
	OcFgte:       {Op: spin2.OpFgte, Prec: 9, ByteCode: spin2.BcFgte, Binary: true, Float: true, Hub: true},
	OcGteu:       {Op: spin2.OpGteu, Prec: 9, ByteCode: spin2.BcGteu, Binary: true},
	OcGt:         {Op: spin2.OpGt, Prec: 9, ByteCode: spin2.BcGt, Binary: true, Float: true},
	OcFgt:        {Op: spin2.OpFgt, Prec: 9, ByteCode: spin2.BcFgt, Binary: true, Float: true, Hub: true},
	OcGtu:        {Op: spin2.OpGtu, Prec: 9, ByteCode: spin2.BcGtu, Binary: true},
	OcLtegt:      {Op: spin2.OpLtegt, Prec: 9, ByteCode: spin2.BcLtegt, Binary: true, Float: true},
	OcLognot:     {Op: spin2.OpLognot, Prec: 10, ByteCode: spin2.BcLognot, Unary: true, Assign: true, Alias: true},
	OcLognotName: {Op: spin2.OpLognot, Prec: 10, ByteCode: spin2.BcLognot, Unary: true, Assign: true},
	OcLogand:     {Op: spin2.OpLogand, Prec: 11, ByteCode: spin2.BcLogand, Binary: true, Assign: true, Alias: true},
	OcLogandName: {Op: spin2.OpLogand, Prec: 11, ByteCode: spin2.BcLogand, Binary: true, Assign: true},
	OcLogxor:     {Op: spin2.OpLogxor, Prec: 12, ByteCode: spin2.BcLogxor, Binary: true, Assign: true, Alias: true},
	OcLogxorName: {Op: spin2.OpLogxor, Prec: 12, ByteCode: spin2.BcLogxor, Binary: true, Assign: true},
	OcLogor:      {Op: spin2.OpLogor, Prec: 13, ByteCode: spin2.BcLogor, Binary: true, Assign: true, Alias: true},
	OcLogorName:  {Op: spin2.OpLogor, Prec: 13, ByteCode: spin2.BcLogor, Binary: true, Assign: true},
	OcTernary:    {Op: spin2.OpTernary, Prec: TernaryPrecedence, Ternary: true, Assign: true},
}
