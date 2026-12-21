// Package isa encodes PASM2 instructions: the 32-bit longs the assembler
// writes, built from an instruction's table row and its operands.
//
// The package is pure. It reads no source and keeps no state: the DAT
// compiler parses an instruction's operands and hands their values here, and
// each function answers with the bits or with the reason the operands cannot
// be encoded. The names of the instruction fields follow the encoding key of
// the P2 knowledge base (p2kbPasm2InstructionEncodingKey): EEEE is the
// condition, then the opcode, then the C, Z and I bits, then D and S.
package isa

import (
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
)

// Image is an instruction long being assembled.
type Image uint32

// Bits of an instruction long.
const (
	condShift   = 28
	effectShift = 19 // the WC and WZ bits, which sit with the opcode's low bits

	// ImmS is the bit that makes S an immediate. The instructions that take
	// an immediate D have the bit one place up; the one-operand ones with
	// an immediate use ImmS too.
	ImmS Image = 1 << 18
	// ImmD is the bit that makes D an immediate.
	ImmD Image = 1 << 19
	// Relative is the R bit of CALLD PA/PB/PTRA/PTRB, LOC, JMP and CALL with a
	// #address: the address is relative to the next instruction.
	Relative Image = 1 << 20

	regMask = 0x1FF // a D or S field
)

// Cog register addresses of the registers CALLD and LOC take as D.
const (
	regPA   = 0x1F6
	regPTRB = 0x1F9
)

// Limits the operands are checked against.
const (
	// MaxRegister is the highest cog register address.
	MaxRegister = 0x1FF
	// MaxImmediate is the highest 9-bit immediate.
	MaxImmediate = 0x1FF
	// MaxPtrConstant is the highest immediate of an instruction that takes a
	// pointer.
	MaxPtrConstant = 0xFF
	// MaxAddress is the highest 20-bit address.
	MaxAddress = 0xFFFFF
)

// Place is where an instruction sits: the hub address, or the cog address,
// in bytes, of the instruction, which every relative operand is measured
// from.
type Place struct {
	Hub  bool
	Addr uint32
}

// New returns the instruction long of the table row a under the condition
// cond, with no operand set. An instruction of the operand classes from D
// on is one the table gives by its sub-code, under the common opcode 0x0D6.
func New(cond spin2.Cond, a symbols.AsmInfo) Image {
	img := Image(cond) << condShift
	if a.Operand >= spin2.OperandD {
		return img | 0x0D600000 | Image(a.Code)
	}
	return img | Image(a.Code)<<19
}

// Cond is the instruction's condition field.
func (i Image) Cond() spin2.Cond { return spin2.Cond(i >> condShift) }

// Long is the instruction as the long written to the image.
func (i Image) Long() uint32 { return uint32(i) }

// WithD puts a register or an immediate in the D field.
func (i Image) WithD(v uint32) Image { return i | Image(v)<<9 }

// WithS puts a register or an immediate in the S field.
func (i Image) WithS(v uint32) Image { return i | Image(v) }

// With sets the bits of mask.
func (i Image) With(mask Image) Image { return i | mask }

// Without clears the bits of mask.
func (i Image) Without(mask Image) Image { return i &^ mask }

// Has reports whether every bit of mask is set.
func (i Image) Has(mask Image) bool { return i&mask == mask }

// SField is the S field.
func (i Image) SField() uint32 { return uint32(i) & regMask }

// DField is the D field.
func (i Image) DField() uint32 { return uint32(i) >> 9 & regMask }

// CopyDToS puts the D field in the S field as well, which a one-register
// form of a two-operand instruction (ABS D) means.
func (i Image) CopyDToS() Image { return i | Image(i.DField()) }

// MoveSToD moves the S field to the D field, leaving S clear: the form of
// SETNIB and its kin that name one operand, which is the source, stands for
// the instruction with that register in D.
func (i Image) MoveSToD() Image { return (i | Image(i.SField())<<9) &^ regMask }

// WithEffects sets the WC and WZ bits.
func (i Image) WithEffects(e uint32) Image { return i | Image(e)<<effectShift }

// WithSelector puts the SETNIB, GETBYTE or similar selector in the bits
// above the S immediate.
func (i Image) WithSelector(n uint32) Image { return i | Image(n)<<19 }

// WithLogic puts the second-operand logic function of TESTB and TESTP
// (AND, OR, XOR of the flag) in the opcode's low bits at shift.
func (i Image) WithLogic(fn uint32, shift uint) Image { return i | Image(fn)<<shift }

// AugKind says which of AUGS and AUGD an augment is.
type AugKind uint8

// Augment kinds.
const (
	AugS AugKind = iota // AUGS, which carries the high bits of an S immediate
	AugD                // AUGD, which carries the high bits of a D immediate
)

// Aug returns the AUGS or AUGD long that carries the upper 23 bits of a 32-bit
// immediate for an instruction under cond. An augment is never conditional on
// _RET_: it is always executed.
func Aug(kind AugKind, cond spin2.Cond, value uint32) uint32 {
	aug := uint32(0x0F000000)
	if kind == AugD {
		aug = 0x0F800000
	}
	if cond == spin2.IfRet {
		cond = spin2.IfAlways
	}
	return aug | uint32(cond)<<condShift | value>>9&0x7FFFFF
}

// CheckRegister requires v to be a cog register address.
func CheckRegister(v uint32) error {
	if v > MaxRegister {
		return errtext.RegisterTooBig
	}
	return nil
}

// CheckImmediate requires v to fit a 9-bit immediate.
func CheckImmediate(v uint32) error {
	if v > MaxImmediate {
		return errtext.ConstantTooBig
	}
	return nil
}

// CheckSelector requires a SETNIB, GETBYTE or similar selector to be at most
// highest, and returns err when it is not.
func CheckSelector(v, highest uint32, err error) error {
	if v > highest {
		return err
	}
	return nil
}

// ApplyEffects adds the effect a line asks for, whose bits are WC in bit 1
// and WZ in bit 0, to an instruction that allows the effects allowed. WCZ,
// both bits, needs the instruction to allow both.
func (i Image) ApplyEffects(asked, allowed uint32) (Image, error) {
	if asked&allowed == 0 || asked == 0b11 && allowed != 0b11 {
		return i, errtext.EffectNotAllowed
	}
	return i.WithEffects(asked), nil
}

// Rel9 returns the S field of an instruction that jumps to target with a
// 9-bit relative address (DJNZ, JMP-like, the polls), where target is a hub
// address in hub mode and a cog long address otherwise. The address counts
// instructions from the one after this, in bytes in hub mode.
func Rel9(p Place, target uint32) (uint32, error) {
	if err := checkCrossing(p, target); err != nil {
		return 0, err
	}
	var b int32
	if p.Hub {
		b = int32(target) - int32(p.Addr)
	} else {
		b = int32(target)<<2 - int32(p.Addr)
	}
	b -= 4
	if b&3 != 0 {
		return 0, errtext.RelativeAligned
	}
	b >>= 2
	if b < -0x100 || b > 0xFF {
		return 0, errtext.RelativeRange
	}
	return uint32(b) & regMask, nil
}

// Rel20Aug returns the 20-bit relative address of an instruction that jumps
// to target with ##, as the value its AUGS carries the upper bits of: its
// low 9 bits are the instruction's S field.
func Rel20Aug(p Place, target uint32) (uint32, error) {
	if err := checkCrossing(p, target); err != nil {
		return 0, err
	}
	var b int32
	if p.Hub {
		b = int32(target)
	} else {
		b = int32(target) << 2
	}
	b -= int32(p.Addr) + 8
	if b&3 != 0 {
		return 0, errtext.RelativeAlignedLng
	}
	return uint32(b>>2) & (MaxAddress >> 2), nil
}

// checkCrossing refuses a relative address that crosses between the cog and
// the hub.
func checkCrossing(p Place, target uint32) error {
	if p.Hub && target < 0x400 || !p.Hub && target >= 0x400 {
		return errtext.RelativeCrossing
	}
	return nil
}

// IsRelative reports whether a JMP, CALL or CALLD #address is encoded
// relative: unless it is forced absolute with a backslash, an address in the
// space the instruction runs in (the hub from $400, else the cog) is.
func IsRelative(p Place, address uint32, absolute bool) bool {
	if absolute {
		return false
	}
	if p.Hub {
		return address >= 0x400
	}
	return address < 0x400
}

// Branch20 returns the S bits of JMP, CALL, CALLA and CALLB with #address:
// the 20-bit address, and the R bit when it is relative.
func Branch20(p Place, address uint32, relative bool) Image {
	if !relative {
		return Image(address)
	}
	var rel int32
	if p.Hub {
		rel = int32(address) - int32(p.Addr+4)
	} else {
		rel = int32(address)<<2 - int32(p.Addr+4)
	}
	return Relative | Image(uint32(rel)&MaxAddress)
}

// JmpRegister turns an instruction into JMP D, which the one-register forms
// of JMP and CALL are: the condition stays.
func (i Image) JmpRegister() Image { return i&0xF0000000 | 0x0D60002C }

// CallRegister turns CALL, CALLA or CALLB into the one-register form, which
// names its return register by the low bits of its opcode.
func (i Image) CallRegister() Image {
	return i&0xF0000000 | 0x0D60002C | i>>21&0b11
}

// IsMiniD reports whether d is one of the registers a CALLD or LOC with an
// address names in two bits: PA, PB, PTRA and PTRB.
func IsMiniD(d uint32) bool { return d >= regPA && d <= regPTRB }

// miniD is the two-bit field that names PA, PB, PTRA or PTRB, in bits 21
// and 22.
func miniD(d uint32) Image { return Image((d&0b11)^0b10) << 21 }

// Calld is a CALLD to an address as encoded: the instruction long, and
// whether it allows the C and Z effects.
//
// CALLD d,#address has two forms: the 9-bit relative one, which is CALLD
// D,#S of the opcode 0x0B2, and the 20-bit one for PA, PB, PTRA and PTRB,
// whose opcode holds the register in two bits (p2kbPasm2Calld, encodings 2
// and 1).
type Calld struct {
	Image   Image
	Effects bool // the instruction is the 9-bit form, which allows WC/WZ
}

// CalldAddress encodes CALLD d,#address. relative is whether the address is
// relative to the next instruction.
//
// In hub code a relative address too far for the 9-bit form, and a whole
// number of longs away, is encoded as that number of longs, though the chip
// reads the 20-bit field of that form as bytes (p2kbPasm2Calld,
// anti-pattern; known issue K1). PNut v55 encodes it that way, and this does
// the same until PNut changes. A distance that is not a whole number of longs
// is encoded in bytes.
func CalldAddress(img Image, p Place, d, address uint32, relative bool) (Calld, error) {
	far := func(s Image, err error) (Calld, error) {
		if !IsMiniD(d) {
			return Calld{}, err
		}
		return Calld{Image: img | miniD(d) | Relative | s}, nil
	}
	switch {
	case !relative:
		if !IsMiniD(d) {
			return Calld{}, errtext.CalldRegisterAbsolute
		}
		return Calld{Image: img | miniD(d) | Image(address&MaxAddress)}, nil
	case p.Hub:
		rel := int32(address) - int32(p.Addr+4)
		if rel&3 != 0 {
			return far(Image(uint32(rel)&MaxAddress), errtext.CalldRegisterHub)
		}
		rel >>= 2
		if rel < -0x100 || rel > 0xFF {
			return far(Image(uint32(rel)&MaxAddress), errtext.CalldRegisterHubFar)
		}
		return calldNear(img, d, rel), nil
	default:
		rel := int32(address) - int32(p.Addr>>2+1)
		if rel < -0x100 || rel > 0xFF {
			return far(Image(uint32(rel)&MaxAddress), errtext.CalldRegisterCog)
		}
		return calldNear(img, d, rel), nil
	}
}

// calldNear is CALLD d,#S with S the 9-bit relative address.
func calldNear(img Image, d uint32, rel int32) Calld {
	return Calld{
		Image:   img&0xF0000000 | 0x0B240000 | Image(d)<<9 | Image(uint32(rel)&regMask),
		Effects: true,
	}
}

// CalldRegisters encodes CALLD d,s with S a register.
func CalldRegisters(img Image, d, s uint32) Image {
	return img&0xF0000000 | 0x0B200000 | Image(d)<<9 | Image(s)
}

// LocRegister puts the register LOC loads, which must be PA, PB, PTRA or
// PTRB, in the instruction.
func LocRegister(img Image, d uint32) (Image, error) {
	if !IsMiniD(d) {
		return img, errtext.LocRegister
	}
	return img | miniD(d), nil
}

// LocAddress puts the address of LOC d,#address in the instruction. A hub
// symbol, or any address from $400, is a hub address. The address is
// relative unless forced absolute or it is in the other space than the code
// that loads it.
func LocAddress(img Image, p Place, address uint32, absolute, hubSymbol bool) Image {
	if absolute {
		return img | Image(address)
	}
	if address >= 0x400 {
		hubSymbol = true
	}
	if hubSymbol != p.Hub {
		return img | Image(address)
	}
	var next uint32
	if p.Hub {
		next = p.Addr + 4
	} else {
		next = p.Addr>>2 + 1
	}
	return img | Relative | Image((address-next)&MaxAddress)
}

// RepEnd returns the instruction count field of REP @end,count: the number
// of instructions between this one and end, less one.
func RepEnd(p Place, end uint32) (uint32, error) {
	var n int32
	if p.Hub {
		n = int32(end) - int32(p.Addr)
	} else {
		n = int32(end)<<2 - int32(p.Addr)
	}
	if n&3 != 0 {
		return 0, errtext.RepAlignment
	}
	n = n>>2 - 1
	if n < 0 || n > 0x1FF {
		return 0, errtext.RepRange
	}
	return uint32(n), nil
}

// PtrForm is the update an instruction's PTRA or PTRB operand makes.
type PtrForm uint8

// Pointer forms.
const (
	PtrPlain   PtrForm = iota // PTRx
	PtrPreInc                 // ++PTRx
	PtrPreDec                 // --PTRx
	PtrPostInc                // PTRx++
	PtrPostDec                // PTRx--
)

// Pointer is a PTRA or PTRB operand without its index: the register, the
// update, and the bits of the S field they make (p2kbPasm2Rdlong, the
// %1SUPNNNNN form).
type Pointer uint32

// Pointer bits.
const (
	ptrB      = 0x80 // PTRB, not PTRA
	ptrUpdate = 0x40 // the pointer is updated
	ptrPost   = 0x20 // after the access, not before
	ptrDec    = 0x10 // the update is a decrement
)

// NewPointer returns the operand for PTRA, or PTRB when b, in the given
// form, with an index of one (or minus one) in the field that holds one.
func NewPointer(b bool, form PtrForm) Pointer {
	var p Pointer
	if b {
		p = ptrB
	}
	switch form {
	case PtrPreInc:
		p |= ptrUpdate | 0x01
	case PtrPreDec:
		p |= ptrUpdate | 0x1F
	case PtrPostInc:
		p |= ptrUpdate | ptrPost | 0x01
	case PtrPostDec:
		p |= ptrUpdate | ptrPost | 0x1F
	}
	return p
}

// IsB reports whether the pointer is PTRB.
func (p Pointer) IsB() bool { return p&ptrB != 0 }

// Form is the update the pointer makes.
func (p Pointer) Form() PtrForm {
	form := PtrPlain
	switch p & (ptrUpdate | ptrPost) {
	case ptrUpdate:
		form = PtrPreInc
	case ptrUpdate | ptrPost:
		form = PtrPostInc
	default:
		return form
	}
	if p&ptrDec != 0 {
		form++ // the decrement follows its increment
	}
	return form
}

// S is the pointer as the S field of an instruction, which it also makes an
// immediate.
func (p Pointer) S() Image { return ImmS | 0x100 | Image(p) }

// WithIndex returns the S field, with the immediate bit, of the pointer
// scaled by the index of a PTRx[index] operand: an update step from 1 to 16
// (a decrement stores its negative), or else a signed offset from -32 to 31.
func (p Pointer) WithIndex(index int32) (Image, error) {
	if p&ptrUpdate != 0 {
		if index < 1 || index > 16 {
			return 0, errtext.PtrIndexRange16
		}
		step := uint32(index) & 0x0F
		if p&ptrDec != 0 {
			step = uint32(-index) & 0x1F
		}
		return ImmS | 0x100 | Image(p&^0x1F) | Image(step), nil
	}
	if index < -32 || index > 31 {
		return 0, errtext.PtrIndexRange6
	}
	return ImmS | 0x100 | Image(p&^0x3F) | Image(uint32(index)&0x3F), nil
}

// WithLargeIndex returns, for a PTRx[##index] operand, the value the AUGS of
// the instruction carries the upper bits of, and the S field with the
// immediate bit set. A decrementing pointer's index is negated.
func (p Pointer) WithLargeIndex(index int32) (aug uint32, s Image) {
	if p&(ptrUpdate|ptrDec) == ptrUpdate|ptrDec {
		index = -index
	}
	aug = (0x100|uint32(p)&0xE0)<<15 | uint32(index)&MaxAddress
	return aug, ImmS | Image(aug&regMask)
}

// IsPointerRegister reports whether the register is PTRA or PTRB, and says
// which, as the pointer operand's register bit.
func IsPointerRegister(reg uint32) (b, ok bool) {
	return reg&1 != 0, reg&0x1FE == 0x1F8
}

// ConstantPtrForm checks the 8-bit immediate of an instruction that takes a
// pointer, which has the bit above it for a pointer: a constant over 255 is
// not an address.
func ConstantPtrForm(v uint32) (Image, error) {
	if v > MaxPtrConstant {
		return 0, errtext.ConstantTooBigPtr
	}
	return ImmS | Image(v), nil
}

// PushPop returns the instruction that PUSHA, PUSHB, POPA or POPB stands
// for under the condition bits of img, and whether its operand is D or an
// immediate (a push) or D alone (a pop). PUSHA D is WRLONG D,PTRA++ and
// POPA D is RDLONG D,--PTRA.
func PushPop(img Image) (out Image, immediate bool) {
	cond := img & 0xF0000000
	switch spin2.PushPop(img & 0b11) {
	case spin2.PpPusha:
		return cond | 0x0C640161, true
	case spin2.PpPushb:
		return cond | 0x0C6401E1, true
	case spin2.PpPopa:
		return cond | 0x0B04015F, false
	default:
		return cond | 0x0B0401DF, false
	}
}

// xlat are the instructions the no-operand forms RET, RETA, RETB, RETI0..3,
// RESI0..3 and XSTOP stand for, in the order of their table sub-codes.
var xlat = [...]Image{
	0x0D64002D, // RET
	0x0D64002E, // RETA
	0x0D64002F, // RETB
	0x0B3BFFFF, // RETI0: CALLD INB,INB WCZ
	0x0B3BFFF5, // RETI1: CALLD INB,$1F5 WCZ
	0x0B3BFFF3, // RETI2: CALLD INB,$1F3 WCZ
	0x0B3BFFF1, // RETI3: CALLD INB,$1F1 WCZ
	0x0B3BFDFF, // RESI0: CALLD INA,INB WCZ
	0x0B3BE9F5, // RESI1: CALLD $1F4,$1F5 WCZ
	0x0B3BE5F3, // RESI2: CALLD $1F2,$1F3 WCZ
	0x0B3BE1F1, // RESI3: CALLD $1F0,$1F1 WCZ
	0x0CAC0000, // XSTOP: XINIT #0,#0
}

// Translated returns the instruction a no-operand form of the operand class
// OperandXlat stands for, under the condition of img.
func Translated(img Image) (Image, bool) {
	n := img & 0b1111
	if int(n) >= len(xlat) {
		return img, false
	}
	return img&0xF0000000 | xlat[n], true
}

// Akpin is AKPIN s, which is WRPIN #1,s.
func Akpin(img Image) Image { return img&0xF0000000 | 0x0C080200 }

// Jpoll turns the table row of a JINT-like instruction into the instruction:
// the poll's event is in the D field, and S is the jump address the caller
// puts in.
func Jpoll(img Image) Image {
	return img&0xF0000000 | 0x0BC80000 | img&0x0FF80000>>(19-9)
}

// PollWait is POLLxxx and WAITxxx with no operand: the table's S field
// moves to D and S is the register the event is polled into, $024.
func PollWait(img Image) Image {
	return img&0xFFFFFE00 | img&0x1FF<<9 | 0x024
}

// Modcz puts the flag-source operands of MODC, MODZ and MODCZ in the D
// field: c in the upper four bits, z in the lower.
func Modcz(img Image, c, z uint32, hasC, hasZ bool) Image {
	img |= ImmS
	if hasC {
		img |= Image(c&0b1111) << (9 + 4)
	}
	if hasZ {
		img |= Image(z&0b1111) << 9
	}
	return img
}

// AsmClk returns the instructions ASMCLK is: with the clock mode's PLL
// bit set it is HUBSET of the clock mode without the PLL source, a wait of
// 10 ms and HUBSET of the whole clock mode, each long behind the AUGD it
// needs, and otherwise the HUBSET of RCFAST or RCSLOW. The longs are in
// order; the last is the one the caller may still give effects.
func AsmClk(img Image, clkMode uint32) []uint32 {
	if clkMode&0b10 == 0 {
		return []uint32{uint32(img | 0x0D640000 | Image(clkMode&1)<<9)}
	}
	cond := img.Cond()
	always := cond
	if cond == spin2.IfRet {
		always = spin2.IfAlways
	}
	head := Image(always) << condShift
	const waitTime = 20_000_000 / 100 // 10 ms in clocks at the first, slow clock

	first := head | 0x0D640000 | Image(clkMode&0x1FC)<<9
	wait := head | 0x0D64001F | Image(waitTime&0x1FF)<<9
	last := Image(cond)<<condShift | 0x0D640000 | Image(clkMode&0x1FF)<<9
	return []uint32{
		Aug(AugD, always, clkMode), first.Long(),
		Aug(AugD, always, waitTime), wait.Long(),
		Aug(AugD, cond, clkMode), last.Long(),
	}
}

// Nop is the NOP instruction, the long of zero.
const Nop = 0

// Ret is the RET instruction an inline block ends with.
const Ret = 0xFD64002D
