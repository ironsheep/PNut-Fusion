// Package isa encodes PASM1 instructions: the 32-bit longs the P1 assembler
// writes, built from an instruction's code and its operands.
//
// A PASM1 long is, from its top bit down:
//
//	iiiiii  Z C R I  cccc  ddddddddd  sssssssss
//
// the instruction field, the effect bits that write Z, write C and write the
// result, the immediate bit, the condition, the destination register and the
// source register or constant.
//
// The instruction table is the built-in table of package symbols, where each
// PASM instruction's code is its row's value (an instruction of both Spin and
// PASM, and the operators AND and OR, keep it apart from their Spin value).
// A code is the instruction field with two flags above it: WritesResult for
// an instruction that writes its result unless told not to, and System for
// one of the hub operations, whose low three bits pick the operation. Three
// codes are no instruction field of their own: CALL, RET and JMP are
// assembled as forms of JMPRET. Word turns a code into its long by one
// formula, and the operands and effects are added to it.
//
// The package is pure. It reads no source and keeps no state. Every value is
// a uint32 and every shift wraps at 32 bits, as the reference assembler's do:
// a flag shifted past the top bit is lost (OpenSpin d1991aa
// CompileDatBlocks.cpp:440-454).
package isa

// Flags of an instruction code, above its 6-bit instruction field.
const (
	// WritesResult marks an instruction that writes its result unless NR
	// says not to.
	WritesResult = 0x40
	// System marks a hub operation: the instruction is HUBOP, with the
	// operation in the code's low three bits as an immediate source.
	System = 0x80
)

// The codes that are forms of JMPRET rather than instructions of their own.
const (
	codeCall = 0x15
	codeRet  = 0x16
	codeJmp  = 0x17
)

// opHubop is the instruction field of HUBOP.
const opHubop = 0x03

// Bits of the instruction long.
const (
	// Immediate is the I bit: the source field is a constant, not a register.
	Immediate uint32 = 1 << 22
	// MaxRegister is the largest value of a destination or source field.
	MaxRegister = 0x1FF
)

// Form is the operands an instruction takes.
type Form uint8

// Forms.
const (
	// DestSource is "op d, [#]s", the form of most instructions.
	DestSource Form = iota
	// HubOp is "op d": a hub operation, whose source is fixed by its code.
	HubOp
	// Call is "CALL #label": a JMPRET that saves its return address in the
	// label's return instruction, label_RET, and jumps to the label.
	Call
	// Ret is "RET": a JMP to the address its CALL stored in it.
	Ret
	// Jmp is "JMP [#]s": only a source.
	Jmp
)

// FormOf returns the form of the instruction whose code is code.
func FormOf(code uint8) Form {
	switch {
	case code&System != 0:
		return HubOp
	case code == codeCall:
		return Call
	case code == codeRet:
		return Ret
	case code == codeJmp:
		return Jmp
	}
	return DestSource
}

// Word returns the long of the instruction whose code is code, under the
// condition cond, with no operand and no effect: the instruction field, the
// write bit its code gives it, and the condition. A hub operation is HUBOP
// with its operation as an immediate source. CALL is made a JMPRET that
// writes and has an immediate source, and RET a JMP #0 that does not write
// (OpenSpin d1991aa CompileDatBlocks.cpp:440-459, 478, 529).
func Word(code, cond uint8) uint32 {
	w := uint32(code) << 8
	if code&System != 0 {
		w = opHubop << 8
	}
	w |= uint32(cond)
	if code&WritesResult != 0 {
		w |= 0x20
	}
	w <<= 18
	switch FormOf(code) {
	case HubOp:
		w |= Immediate | uint32(code&7)
	case Call:
		w ^= 0x08C00000
	case Ret:
		w ^= 0x04400000
	}
	return w
}

// SetD adds the destination d to the long w. A value outside 0 to
// MaxRegister is for the caller to refuse (ledger entry 21); a negative one is
// added with its sign bits, which spill into the fields above the destination.
func SetD(w uint32, d int32) uint32 { return w | uint32(d<<9) }

// SetS adds the source s to the long w, as SetD adds a destination: a
// negative source sets every bit above it.
func SetS(w uint32, s int32) uint32 { return w | uint32(s) }

// CallFields adds the fields of a CALL to its long w: the source is the
// label's long address in the cog, and the destination its return
// instruction's. Each address is a byte address, of which the low 11 bits are
// kept (OpenSpin d1991aa CompileDatBlocks.cpp:504, 518).
func CallFields(w uint32, label, ret int32) uint32 {
	return w | uint32(label&0x7FF)>>2 | uint32(ret&0x7FF)>>2<<9
}

// Effect is a set of the effects WZ, WC, WR and NR, as the built-in symbols
// of those names carry them.
type Effect uint8

// Effects.
const (
	WR Effect = 0x01
	WC Effect = 0x02
	WZ Effect = 0x04
	NR Effect = 0x08
)

// Writes reports whether the long w writes its instruction's result.
func Writes(w uint32) bool { return w&(1<<23) != 0 }

// IsMemory reports whether w is a hub memory instruction: RDBYTE, RDWORD,
// RDLONG or their writes, which take no WR or NR.
func IsMemory(w uint32) bool { return w>>26 <= 2 }

// SetsWrite reports whether e says whether the result is written: WR or NR.
func (e Effect) SetsWrite() bool { return e&(WR|NR) != 0 }

// Apply adds the effect e to the long w. NR clears the write bit and the
// others set their bits, so of WR and NR the later one wins (OpenSpin d1991aa
// CompileDatBlocks.cpp:646-649).
func Apply(w uint32, e Effect) uint32 {
	off := uint32(e&0x38) << 20
	w |= off
	w ^= off
	return w | uint32(e&0x07)<<23
}
