package compile

import (
	"strconv"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/isa"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// instructionRow returns the instruction table row the token names, if it
// names one.
func instructionRow(t token.Token) (symbols.AsmInfo, bool) {
	return symbols.InstructionFor(t.Type, t.Bits())
}

// isInstruction reports whether the DAT line, whose first token is the
// current one, is an instruction: a condition and an instruction, or an
// instruction alone. A condition not followed by one is an error.
func (o *object) isInstruction() (bool, error) {
	c := o.cur
	if c.cur.Type != spin2.TypeAsmCond {
		_, ok := instructionRow(c.cur)
		return ok, nil
	}
	c.get()
	_, ok := instructionRow(c.cur)
	c.back() // the condition is current again
	if !ok {
		return false, errtext.ExpectedAsmInstruction
	}
	return true, nil
}

// asmLine is one instruction being assembled: its image, the effects it
// takes, and the places the operand parsers need.
type asmLine struct {
	o       *object
	d       *datAssembler
	img     isa.Image
	effects uint32 // the effects the instruction takes: WC in bit 1, WZ in bit 0
	skip    bool   // the instruction is not written: a DEBUG in a build with no DEBUG
	brk     int    // the record number a BRK instruction holds, 0 for none
	launch  bool   // COGINIT, whose S is the address the cog starts at
	// unknown is set when an operand used a name that is not there. The line
	// takes the room it takes whatever the operand is, but no check of an
	// address or a distance is made.
	unknown bool
	// name is the instruction's name in the source. dForm, sForm and effect are
	// how the source wrote the operands and the effect, for the record of forms:
	// "" for one the instruction does not have, and for an operand that is
	// neither D nor S.
	name, dForm, sForm, effect string
}

// noteForm notes a form of the instruction.
func (a *asmLine) noteForm(form string) { a.o.noteForm(langform.Instruction, a.name, form) }

// noteOperand notes a form of an operand that instructions share.
func (a *asmLine) noteOperand(name, form string) { a.o.noteForm(langform.Operand, name, form) }

// noteAddress notes how the address after a # was encoded, for an instruction
// whose addresses are of the operand name. relative is how a relative one is.
func (a *asmLine) noteAddress(name string, absolute bool, relative string) {
	form := relative
	switch {
	case absolute:
		form = symbols.AbsoluteForced
	case relative == "":
		form = a.d.byMode(symbols.AbsoluteFromCog, symbols.AbsoluteFromHub)
	}
	a.noteOperand(name, form)
}

// noteForms notes the forms of an instruction of the table row info, all of it
// read: its operands, and its effect if it takes any.
func (a *asmLine) noteForms(info symbols.AsmInfo) {
	if a.o.image.forms == nil {
		return
	}
	if a.dForm != "" {
		a.noteForm(symbols.DForm(a.dForm))
	}
	if a.sForm != "" {
		a.noteForm(symbols.SForm(a.sForm))
	}
	if a.dForm == symbols.OperandLong && a.sForm == symbols.OperandLong {
		a.noteOperand(symbols.LongOperand, symbols.LongBoth)
	}
	switch {
	case a.effect != "":
		a.noteForm(symbols.EffectForm(a.effect))
	case info.TakesEffects():
		a.noteForm(symbols.EffectNone)
	}
}

// checksAddresses reports whether the instruction's addresses are checked: on
// the pass that resolves every name, when every operand read so far is known.
func (a *asmLine) checksAddresses() bool { return a.d.resolve == resolveMust && !a.unknown }

func (a *asmLine) cur() *cursor { return a.o.cur }

// place is where the instruction is.
func (a *asmLine) place() isa.Place {
	if a.d.loc.hubMode {
		return isa.Place{Hub: true, Addr: a.d.loc.hubOrg}
	}
	return isa.Place{Addr: a.d.loc.cogOrg}
}

// value reads an operand's value, resolved or not by the pass.
func (a *asmLine) value() (value, error) {
	v, err := a.o.getValue(exprOperandInt, a.d.resolve)
	if err == nil && !v.resolved {
		a.unknown = true
	}
	return v, err
}

// valueAs reads an operand's value as value does, for code that does what
// form says with the address.
func (a *asmLine) valueAs(form operandForm) (value, error) {
	a.o.rec.setForm(form)
	defer a.o.rec.setForm(formPlain)
	return a.value()
}

// reg reads a cog register operand.
func (a *asmLine) reg() (uint32, error) {
	v, err := a.value()
	if err != nil {
		return 0, err
	}
	return v.v, isa.CheckRegister(v.v)
}

// immediate reads a 9-bit constant operand.
func (a *asmLine) immediate() (uint32, error) {
	v, err := a.value()
	if err != nil {
		return 0, err
	}
	if v.v == isa.MaxImmediate {
		a.noteOperand(symbols.ConstantOperand, symbols.ConstantHighest)
	}
	return v.v, isa.CheckImmediate(v.v)
}

// augment writes the AUGS or AUGD an operand of 32 bits needs.
func (a *asmLine) augment(kind isa.AugKind, v uint32) error {
	if a.img.Cond() == spin2.IfRet {
		a.o.noteForm(langform.Condition, "_RET_", symbols.RetLong)
	}
	return a.o.enterData(a.d, isa.Aug(kind, a.img.Cond(), v), sizeLong, 1, false)
}

func (a *asmLine) comma() error { return a.cur().expect(spin2.TypeComma, errtext.ExpectedComma) }
func (a *asmLine) pound() error { return a.cur().expect(spin2.TypePound, errtext.ExpectedPound) }

// destination reads D as a register.
func (a *asmLine) destination() error {
	a.dForm = symbols.OperandRegister
	v, err := a.reg()
	a.img = a.img.WithD(v)
	return err
}

// destinationImmediate reads D as a register, # and a constant of 9 bits, or
// ## and a constant of 32. imm is the bit that says D is an immediate.
func (a *asmLine) destinationImmediate(imm isa.Image) error {
	c := a.cur()
	if !c.accept(spin2.TypePound) {
		return a.destination()
	}
	a.dForm = symbols.OperandImmediate
	a.img = a.img.With(imm)
	if c.accept(spin2.TypePound) {
		a.dForm = symbols.OperandLong
		v, err := a.value()
		if err != nil {
			return err
		}
		if err := a.augment(isa.AugD, v.v); err != nil {
			return err
		}
		a.img = a.img.WithD(v.v & isa.MaxImmediate)
		return nil
	}
	v, err := a.immediate()
	a.img = a.img.WithD(v)
	return err
}

// source reads S as a register.
func (a *asmLine) source() error {
	a.sForm = symbols.OperandRegister
	v, err := a.reg()
	a.img = a.img.WithS(v)
	return err
}

// sourceImmediate reads S as a register, # and a constant of 9 bits, or ##
// and a constant of 32.
func (a *asmLine) sourceImmediate() error {
	c := a.cur()
	if !c.accept(spin2.TypePound) {
		return a.source()
	}
	a.sForm = symbols.OperandImmediate
	a.img = a.img.With(isa.ImmS)
	if c.accept(spin2.TypePound) {
		a.sForm = symbols.OperandLong
		v, err := a.value()
		if err != nil {
			return err
		}
		if err := a.augment(isa.AugS, v.v); err != nil {
			return err
		}
		a.img = a.img.WithS(v.v & isa.MaxImmediate)
		return nil
	}
	v, err := a.immediate()
	a.img = a.img.WithS(v)
	return err
}

// sourceRelative reads S as a register, or # and the address of a label,
// which is relative to the instruction, or ## and the address as 20 bits.
func (a *asmLine) sourceRelative() error {
	c := a.cur()
	if !c.accept(spin2.TypePound) {
		return a.source()
	}
	a.sForm = symbols.OperandRelative
	a.img = a.img.With(isa.ImmS)
	long := c.accept(spin2.TypePound)
	if long {
		a.sForm = symbols.OperandLongRelative
	}
	v, err := a.valueAs(formBranch)
	if err != nil {
		return err
	}
	var s uint32
	if a.checksAddresses() {
		if long {
			s, err = isa.Rel20Aug(a.place(), v.v)
		} else {
			s, err = isa.Rel9(a.place(), v.v)
		}
		if err != nil {
			return err
		}
	}
	inMode := a.d.byMode(symbols.InCog, symbols.InHub)
	if long {
		a.noteOperand(symbols.LongRelativeOperand, inMode)
		if err := a.augment(isa.AugS, s); err != nil {
			return err
		}
	} else {
		a.noteOperand(symbols.RelativeOperand, inMode)
		a.noteLimits(symbols.RelativeOperand, s)
	}
	a.img = a.img.WithS(s & isa.MaxImmediate)
	return nil
}

// noteLimits notes that the 9-bit relative address s, of the operand name, is as
// far back or as far on as one can be.
func (a *asmLine) noteLimits(name string, s uint32) {
	switch s {
	case 0x100:
		a.noteOperand(name, symbols.Lowest9)
	case 0x0FF:
		a.noteOperand(name, symbols.Highest9)
	}
}

// selector reads the # and the selector of SETNIB, GETBYTE and the like.
func (a *asmLine) selector(highest uint32, bad errtext.Error) error {
	if err := a.comma(); err != nil {
		return err
	}
	if err := a.pound(); err != nil {
		return err
	}
	v, err := a.value()
	if err != nil {
		return err
	}
	if v.v == highest {
		a.noteOperand(symbols.SelectorOperand, "#"+strconv.Itoa(int(highest)))
	}
	a.img = a.img.WithSelector(v.v)
	return isa.CheckSelector(v.v, highest, bad)
}

// effect reads the effect a WC or WZ line ends with, if there is one, and
// applies it to the instruction.
func (a *asmLine) finish() error {
	c := a.cur()
	if c.peek() == spin2.TypeEnd {
		return nil
	}
	if _, err := a.o.getObj(); err != nil {
		return err
	}
	if c.cur.Type != spin2.TypeAsmEffect {
		return errtext.ExpectedEffectOrEnd
	}
	a.effect = c.cur.Name
	img, err := a.img.ApplyEffects(uint32(c.cur.Value), a.effects)
	a.img = img
	return err
}

// wcz reads a WCZ that follows, and no other effect.
func (a *asmLine) wcz() {
	c := a.cur()
	if t := c.peekToken(); t.Type == spin2.TypeAsmEffect && t.Value == 0b11 {
		c.get()
		a.effect = t.Name
		a.img = a.img.WithEffects(0b11)
	}
}

// logic reads the effect of TESTB and TESTP, one of WC, WZ, ANDC, ORC and
// the like, which gives the flag and the logic function, and returns the
// function.
func (a *asmLine) logic() (uint32, error) {
	c := a.cur()
	if _, err := a.o.getObj(); err != nil {
		return 0, err
	}
	t := c.cur
	isLogic := t.Type == spin2.TypeAsmEffect2 || t.Type == spin2.TypeAsmEffect && t.Value != 0b11
	if !isLogic {
		return 0, errtext.ExpectedLogicEffect
	}
	a.effect = t.Name
	a.img = a.img.WithEffects(uint32(t.Value) & 0b11)
	return uint32(t.Value) >> 2, nil
}

// assembleInstruction assembles the instruction the current token starts,
// after its condition if it has one, and writes it.
func (o *object) assembleInstruction(d *datAssembler) error {
	c := o.cur
	first := c.mark() - 1
	cond := spin2.IfAlways
	if c.cur.Type == spin2.TypeAsmCond {
		cond = spin2.Cond(c.cur.Value)
		if _, err := o.getObj(); err != nil {
			return err
		}
	}
	info, ok := instructionRow(c.cur)
	if !ok {
		return errtext.ExpectedAsmInstruction
	}
	o.noteCurrent(useInstruction)
	a := &asmLine{o: o, d: d, name: c.cur.Name, img: isa.New(cond, info), effects: uint32(info.CZ), launch: info == symbols.AcCoginit.Info()}
	if info.Operand == spin2.OperandDebug {
		// DEBUG takes none, one or two longs, by the build and its condition.
		d.line.instr = false
	}
	if err := a.operands(info.Operand); err != nil {
		return err
	}
	if err := a.finish(); err != nil {
		return err
	}
	if a.skip {
		o.noteUse(first, c.mark(), useNone)
		return nil
	}
	if a.brk > 0 {
		o.image.addBrk(BrkSite{Offset: o.image.offset(), Kind: BrkPasm, Index: a.brk})
	}
	a.noteForms(info)
	return o.enterData(d, a.img.Long(), sizeLong, 1, false)
}

// operands reads the operands of an instruction of the operand class, and
// puts them in the instruction.
func (a *asmLine) operands(class spin2.Operand) error {
	c := a.cur()
	switch class {
	case spin2.OperandDs:
		return a.destThenSource()
	case spin2.OperandBitx:
		if err := a.destThenSource(); err != nil {
			return err
		}
		a.wcz()
	case spin2.OperandTestb:
		if err := a.destThenSource(); err != nil {
			return err
		}
		fn, err := a.logic()
		a.img = a.img.WithLogic(fn, 22)
		return err
	case spin2.OperandDu:
		if err := a.destination(); err != nil {
			return err
		}
		if c.accept(spin2.TypeComma) {
			return a.sourceImmediate()
		}
		a.sForm = symbols.OperandNone
		a.img = a.img.CopyDToS()
	case spin2.OperandDuii:
		// ALTI: with no S, S is the immediate that makes it execute D in
		// place of the next instruction.
		if err := a.destination(); err != nil {
			return err
		}
		if c.accept(spin2.TypeComma) {
			return a.sourceImmediate()
		}
		a.sForm = symbols.OperandNone
		a.img = a.img.With(isa.ImmS + 0b101100100)
	case spin2.OperandDuiz:
		if err := a.destination(); err != nil {
			return err
		}
		if c.accept(spin2.TypeComma) {
			return a.sourceImmediate()
		}
		a.sForm = symbols.OperandNone
		a.img = a.img.With(isa.ImmS)
	case spin2.OperandDs3set:
		return a.selected(7, errtext.SelectorTo7Set)
	case spin2.OperandDs2set:
		return a.selected(3, errtext.SelectorTo3Set)
	case spin2.OperandDs1set:
		return a.selected(1, errtext.SelectorTo1Set)
	case spin2.OperandDs3get:
		return a.selectedGet(7, errtext.SelectorTo7Get)
	case spin2.OperandDs2get:
		return a.selectedGet(3, errtext.SelectorTo3Get)
	case spin2.OperandDs1get:
		return a.selectedGet(1, errtext.SelectorTo1Get)
	case spin2.OperandDsj:
		if err := a.destination(); err != nil {
			return err
		}
		if err := a.comma(); err != nil {
			return err
		}
		return a.sourceRelative()
	case spin2.OperandLs:
		if err := a.destinationImmediate(isa.ImmD); err != nil {
			return err
		}
		if err := a.comma(); err != nil {
			return err
		}
		if a.launch {
			a.o.rec.setForm(formLaunch)
			defer a.o.rec.setForm(formPlain)
		}
		return a.sourceImmediate()
	case spin2.OperandLsj:
		if err := a.destinationImmediate(isa.ImmD); err != nil {
			return err
		}
		if err := a.comma(); err != nil {
			return err
		}
		return a.sourceRelative()
	case spin2.OperandDsp:
		if err := a.destination(); err != nil {
			return err
		}
		if err := a.comma(); err != nil {
			return err
		}
		return a.sourcePointer()
	case spin2.OperandLsp:
		if err := a.destinationImmediate(isa.ImmD); err != nil {
			return err
		}
		if err := a.comma(); err != nil {
			return err
		}
		return a.sourcePointer()
	case spin2.OperandRep:
		return a.rep()
	case spin2.OperandJmp:
		return a.jump(a.img.JmpRegister)
	case spin2.OperandCall:
		return a.jump(a.img.CallRegister)
	case spin2.OperandCalld:
		return a.calld()
	case spin2.OperandJpoll:
		a.img = isa.Jpoll(a.img)
		return a.sourceRelative()
	case spin2.OperandLoc:
		return a.loc()
	case spin2.OperandAug:
		if err := a.pound(); err != nil {
			return err
		}
		a.noteForm(symbols.FormValue)
		v, err := a.value()
		a.img = a.img.With(isa.Image(v.v >> 9))
		return err
	case spin2.OperandD:
		return a.destination()
	case spin2.OperandDe:
		// GETRND with no D, only effects, is the form with S immediate.
		if c.peek() == spin2.TypeAsmEffect {
			a.dForm = symbols.OperandNone
			a.img = a.img.With(isa.ImmS)
			return nil
		}
		return a.destination()
	case spin2.OperandL:
		return a.destinationImmediate(isa.ImmS)
	case spin2.OperandCz:
		return a.modcz()
	case spin2.OperandPollwait:
		a.img = isa.PollWait(a.img)
	case spin2.OperandGetbrk:
		if err := a.destinationImmediate(isa.ImmS); err != nil {
			return err
		}
		if c.peek() != spin2.TypeAsmEffect {
			return errtext.ExpectedWcWzWcz
		}
	case spin2.OperandPinop:
		if err := a.destinationImmediate(isa.ImmS); err != nil {
			return err
		}
		a.wcz()
	case spin2.OperandTestp:
		if err := a.destinationImmediate(isa.ImmS); err != nil {
			return err
		}
		fn, err := a.logic()
		a.img = a.img.WithLogic(fn, 1)
		return err
	case spin2.OperandPushpop:
		img, push := isa.PushPop(a.img)
		a.img = img
		if push {
			return a.destinationImmediate(isa.ImmD)
		}
		return a.destination()
	case spin2.OperandXlat:
		img, ok := isa.Translated(a.img)
		if !ok {
			return errtext.ExpectedAsmInstruction
		}
		a.img = img
	case spin2.OperandAkpin:
		a.img = isa.Akpin(a.img)
		return a.sourceImmediate()
	case spin2.OperandAsmclk:
		return a.asmclk()
	case spin2.OperandNop:
		if a.img.Cond() != spin2.IfAlways {
			return errtext.NopCondition
		}
		a.img = isa.Nop
	case spin2.OperandDebug:
		return a.debug()
	}
	return nil
}

// destThenSource reads D, a comma and S.
func (a *asmLine) destThenSource() error {
	if err := a.destination(); err != nil {
		return err
	}
	if err := a.comma(); err != nil {
		return err
	}
	return a.sourceImmediate()
}

// selected is the set form of SETNIB, SETBYTE and the like: either one
// operand, S, with D left to ALTx, or D, S and a selector after #.
func (a *asmLine) selected(highest uint32, bad errtext.Error) error {
	if err := a.sourceImmediate(); err != nil {
		return err
	}
	if a.img.Has(isa.ImmS) || !a.cur().accept(spin2.TypeComma) {
		a.dForm = symbols.OperandNone
		return nil
	}
	// What was read as S was D.
	a.dForm = symbols.OperandRegister
	a.img = a.img.MoveSToD()
	if err := a.sourceImmediate(); err != nil {
		return err
	}
	return a.selector(highest, bad)
}

// selectedGet is the get form: D alone, or D, S and a selector after #.
func (a *asmLine) selectedGet(highest uint32, bad errtext.Error) error {
	if err := a.destination(); err != nil {
		return err
	}
	if !a.cur().accept(spin2.TypeComma) {
		a.sForm = symbols.OperandNone
		return nil
	}
	if err := a.sourceImmediate(); err != nil {
		return err
	}
	return a.selector(highest, bad)
}

// rep reads REP's count and the end of the block it repeats: a count in D
// and the number of instructions in S, or an address after @.
func (a *asmLine) rep() error {
	c := a.cur()
	if !c.accept(spin2.TypeAt) {
		if err := a.destinationImmediate(isa.ImmD); err != nil {
			return err
		}
		if err := a.comma(); err != nil {
			return err
		}
		return a.sourceImmediate()
	}
	a.dForm = symbols.OperandEnd
	a.img = a.img.With(isa.ImmD)
	end, err := a.valueAs(formBranch)
	if err != nil {
		return err
	}
	if err := a.comma(); err != nil {
		return err
	}
	if err := a.sourceImmediate(); err != nil {
		return err
	}
	if a.checksAddresses() {
		n, err := isa.RepEnd(a.place(), end.v)
		if err != nil {
			return err
		}
		a.img = a.img.WithD(n)
		a.noteOperand(symbols.RepOperand, a.d.byMode(symbols.InCog, symbols.InHub))
		switch n {
		case 0:
			a.noteOperand(symbols.RepOperand, symbols.RepShortest)
		case isa.MaxImmediate:
			a.noteOperand(symbols.RepOperand, symbols.RepLongest)
		}
	}
	return nil
}

// jump reads the operand of JMP, CALL, CALLA and CALLB: # and an address,
// or a register, which makes it the instruction on a register.
func (a *asmLine) jump(register func() isa.Image) error {
	if a.cur().accept(spin2.TypePound) {
		addr, absolute, err := a.address()
		if err != nil {
			return err
		}
		form, relative := "", isa.IsRelative(a.place(), addr, absolute)
		if relative {
			form = a.d.byMode(symbols.RelativeInCog, symbols.RelativeInHub)
		}
		a.noteAddress(symbols.AddressOperand, absolute, form)
		a.img = a.img.With(isa.Branch20(a.place(), addr, relative))
		return nil
	}
	a.img = register()
	a.effects = 0b11
	return a.destination()
}

// address reads the address after the # of a jump or CALLD, and reports
// whether a backslash forces it absolute.
func (a *asmLine) address() (addr uint32, absolute bool, err error) {
	a.noteForm(symbols.FormAddress)
	absolute = a.cur().accept(spin2.TypeBack)
	v, err := a.valueAs(formBranch)
	if err != nil {
		return 0, false, err
	}
	if v.v > isa.MaxAddress {
		return 0, false, errtext.AddressTooBigBr
	}
	return v.v, absolute, nil
}

// calld reads CALLD: PA, PB, PTRA or PTRB and a # address, or D and S.
func (a *asmLine) calld() error {
	a.dForm = symbols.OperandRegister
	d, err := a.reg()
	if err != nil {
		return err
	}
	if err := a.comma(); err != nil {
		return err
	}
	if !a.cur().accept(spin2.TypePound) {
		a.sForm = symbols.OperandRegister
		s, err := a.reg()
		a.img = isa.CalldRegisters(a.img, d, s)
		a.effects = 0b11
		return err
	}
	addr, absolute, err := a.address()
	if err != nil {
		return err
	}
	if !a.checksAddresses() {
		return nil
	}
	relative := isa.IsRelative(a.place(), addr, absolute)
	r, err := isa.CalldAddress(a.img, a.place(), d, addr, relative)
	if err != nil {
		return err
	}
	a.img = r.Image
	form := ""
	switch {
	case r.Effects:
		a.effects = 0b11
		form = a.d.byMode(symbols.NearInCog, symbols.NearInHub)
		a.noteLimits(symbols.CalldOperand, r.Image.SField())
	case relative && a.d.loc.hubMode && (addr-a.d.loc.hubOrg)&3 != 0:
		form = symbols.FarUnaligned
	case relative:
		form = a.d.byMode(symbols.FarInCog, symbols.FarInHub)
	}
	a.noteAddress(symbols.CalldOperand, absolute, form)
	return nil
}

// loc reads LOC: PA, PB, PTRA or PTRB, and # and an address.
func (a *asmLine) loc() error {
	a.dForm = symbols.OperandRegister
	d, err := a.reg()
	if err != nil {
		return err
	}
	if a.checksAddresses() {
		if a.img, err = isa.LocRegister(a.img, d); err != nil {
			return err
		}
	}
	if err := a.comma(); err != nil {
		return err
	}
	if err := a.pound(); err != nil {
		return err
	}
	a.noteForm(symbols.FormAddress)
	absolute := a.cur().accept(spin2.TypeBack)
	a.d.orghSymbol = false
	v, err := a.value()
	if err != nil {
		return err
	}
	if v.v > isa.MaxAddress {
		return errtext.AddressTooBigLoc
	}
	a.img = isa.LocAddress(a.img, a.place(), v.v, absolute, a.d.orghSymbol)
	form := ""
	if a.img.Has(isa.Relative) {
		form = a.d.byMode(symbols.RelativeInCog, symbols.RelativeInHub)
	}
	a.noteAddress(symbols.LocOperand, absolute, form)
	if a.d.orghSymbol && v.v < hubCodeStart {
		a.noteOperand(symbols.LocOperand, symbols.HubLabelLow)
	}
	return nil
}

// modcz reads the flag sources of MODC, MODZ and MODCZ.
func (a *asmLine) modcz() error {
	var c, z uint32
	hasC, hasZ := a.effects&0b10 != 0, a.effects&0b01 != 0
	if hasC {
		v, err := a.value()
		if err != nil {
			return err
		}
		c = v.v
		if hasZ {
			if err := a.comma(); err != nil {
				return err
			}
		}
	}
	if hasZ {
		v, err := a.value()
		if err != nil {
			return err
		}
		z = v.v
	}
	a.img = isa.Modcz(a.img, c, z, hasC, hasZ)
	return nil
}

// asmclk is ASMCLK: the longs that set the clock the program asks for. When the
// setting is not known, nor is their number, and the address after them.
func (a *asmLine) asmclk() error {
	if a.o.unknownClock {
		a.d.addrUnknown = true
	}
	longs := isa.AsmClk(a.img, a.o.clock.Mode)
	if len(longs) == 1 {
		a.noteForm(symbols.AsmclkRC)
	} else {
		a.noteForm(symbols.AsmclkPLL)
	}
	for _, l := range longs[:len(longs)-1] {
		if err := a.o.enterData(a.d, l, sizeLong, 1, false); err != nil {
			return err
		}
	}
	a.img = isa.Image(longs[len(longs)-1])
	return nil
}

// debug is DEBUG in assembly. In a build without DEBUG, or with DEBUG
// disabled, the rest of the line is skipped and nothing is written. Otherwise
// it is a BRK instruction: BRK #0 for DEBUG alone, and for DEBUG(list) BRK
// with the number of the list's record, which the second pass finds. An
// instruction with a condition other than always is made always, and
// preceded by the instruction that skips it when the condition does not hold.
func (a *asmLine) debug() error {
	o := a.o
	c := a.cur()
	emit, err := o.debugWillEmit()
	if err != nil {
		return err
	}
	if !emit {
		o.skipToEnd()
		a.skip = true
		return nil
	}
	if cond := uint32(a.img.Cond()); cond != 0 && cond != 0xF {
		if err := o.enterData(a.d, cond<<28^0xFD640231, sizeLong, 1, false); err != nil {
			return err
		}
		a.img = a.img.With(0xF0000000)
		a.noteForm(symbols.DebugCondition)
	}
	if !c.accept(spin2.TypeLeft) {
		a.noteForm(symbols.DebugAlone)
		a.img = a.img.With(1 << 18)
		if err := c.expect(spin2.TypeEnd, errtext.ExpectedEndOfLine); err != nil {
			return err
		}
		c.back()
		return nil
	}
	a.noteForm(symbols.DebugList)
	if a.d.pass == 0 {
		o.skipToEnd()
		return nil
	}
	brk, err := o.ciDebugAsm()
	if err != nil {
		return err
	}
	a.img = a.img.With(1<<18 | isa.Image(brk)<<9)
	if err := c.expect(spin2.TypeEnd, errtext.ExpectedEndOfLine); err != nil {
		return err
	}
	c.back()
	a.brk = brk
	return nil
}

// sourcePointer reads S of an instruction that takes a hub address: a
// register, an 8-bit constant, ## and a 32-bit one, or PTRA or PTRB with an
// update and an index.
func (a *asmLine) sourcePointer() error {
	c := a.cur()
	ptr, ok := a.pointer()
	if !ok {
		if !c.accept(spin2.TypePound) {
			return a.source()
		}
		a.sForm = symbols.OperandImmediate
		a.img = a.img.With(isa.ImmS)
		if c.accept(spin2.TypePound) {
			a.sForm = symbols.OperandLong
			v, err := a.value()
			if err != nil {
				return err
			}
			if err := a.augment(isa.AugS, v.v); err != nil {
				return err
			}
			a.img = a.img.WithS(v.v & isa.MaxImmediate)
			return nil
		}
		v, err := a.value()
		if err != nil {
			return err
		}
		if v.v == isa.MaxPtrConstant {
			a.noteOperand(symbols.ConstantOperand, symbols.ConstantHighestPt)
		}
		s, err := isa.ConstantPtrForm(v.v)
		a.img = a.img.With(s)
		return err
	}
	a.sForm = symbols.OperandPointer
	if !c.accept(spin2.TypeLeftb) {
		a.notePointer(ptr, symbols.PointerPlain, 0)
		a.img = a.img.With(ptr.S())
		return nil
	}
	if c.accept(spin2.TypePound) {
		a.notePointer(ptr, symbols.PointerLongIndex, 0)
		if err := a.pound(); err != nil {
			return err
		}
		v, err := a.value()
		if err != nil {
			return err
		}
		aug, s := ptr.WithLargeIndex(int32(v.v))
		if err := a.augment(isa.AugS, aug); err != nil {
			return err
		}
		a.img = a.img.With(s)
	} else {
		v, err := a.value()
		if err != nil {
			return err
		}
		s, err := ptr.WithIndex(int32(v.v))
		if err != nil {
			return err
		}
		a.notePointer(ptr, symbols.PointerIndex, int32(v.v))
		a.img = a.img.With(s)
	}
	return c.expect(spin2.TypeRightb, errtext.ExpectedRightBrack)
}

// notePointer notes the forms of the pointer operand ptr, whose index, written
// the way way says, is index.
func (a *asmLine) notePointer(ptr isa.Pointer, way string, index int32) {
	if a.o.image.forms == nil {
		return
	}
	note := func(form string) { a.noteOperand(symbols.PointerOperand, form) }
	note(symbols.PointerUpdates[ptr.Form()] + way)
	if ptr.IsB() {
		note(symbols.PointerB)
	}
	switch updates := ptr.Form() != isa.PtrPlain; {
	case updates && index == 16:
		note(symbols.PointerStepHigh)
	case !updates && index == -32:
		note(symbols.PointerIndexLow)
	case !updates && index == 31:
		note(symbols.PointerIndexHigh)
	}
}

// pointer reads a PTRA or PTRB operand, with a ++ or -- before or after,
// and reports whether there was one; if not, nothing is read.
func (a *asmLine) pointer() (isa.Pointer, bool) {
	c := a.cur()
	t := c.get()
	switch t.Type {
	case spin2.TypeInc, spin2.TypeDec:
		form := isa.PtrPreInc
		if t.Type == spin2.TypeDec {
			form = isa.PtrPreDec
		}
		if r := c.get(); r.Type == spin2.TypeRegister {
			if b, ok := isa.IsPointerRegister(r.Bits()); ok {
				return isa.NewPointer(b, form), true
			}
		}
		c.back()
		c.back()
		return 0, false
	case spin2.TypeRegister:
		b, ok := isa.IsPointerRegister(t.Bits())
		if !ok {
			break
		}
		form := isa.PtrPlain
		switch c.get().Type {
		case spin2.TypeInc:
			form = isa.PtrPostInc
		case spin2.TypeDec:
			form = isa.PtrPostDec
		default:
			c.back()
		}
		return isa.NewPointer(b, form), true
	}
	c.back()
	return 0, false
}
