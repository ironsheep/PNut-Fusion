package compile

import (
	"cmp"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/isa"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// instructionRow returns the instruction table row the token names, if it
// names one. Besides the instruction names, some are operators (ROR, ENCOD,
// NOT, ...) and some built-in methods (COGINIT, WRPIN, ...) of Spin2.
func instructionRow(t token.Token) (symbols.AsmInfo, bool) {
	var ac symbols.Asmcode
	switch t.Type {
	case spin2.TypeAsmInst:
		return symbols.UnpackAsm(t.Bits()), true
	case spin2.TypeOp:
		op, _ := operatorOf(t)
		var ok bool
		if ac, ok = operatorInstructions[op.Op]; !ok {
			if op.Alias {
				return symbols.AsmInfo{}, false
			}
			if ac, ok = nameOperatorInstructions[op.Op]; !ok {
				return symbols.AsmInfo{}, false
			}
		}
	case spin2.TypeIFlex:
		var ok bool
		if ac, ok = flexInstructions[symbols.UnpackFlex(t.Bits()).ByteCode]; !ok {
			return symbols.AsmInfo{}, false
		}
	case spin2.TypeDebug:
		ac = symbols.AcDebug
	default:
		return symbols.AsmInfo{}, false
	}
	return ac.Info(), true
}

// operatorInstructions are the operators of Spin2 that are also PASM2
// instructions, whichever way they are spelt.
var operatorInstructions = map[spin2.Op]symbols.Asmcode{
	spin2.OpAbs: symbols.AcAbs, spin2.OpEncod: symbols.AcEncod, spin2.OpDecod: symbols.AcDecod,
	spin2.OpBmask: symbols.AcBmask, spin2.OpOnes: symbols.AcOnes, spin2.OpQlog: symbols.AcQlog,
	spin2.OpQexp: symbols.AcQexp, spin2.OpSar: symbols.AcSar, spin2.OpRor: symbols.AcRor,
	spin2.OpRol: symbols.AcRol, spin2.OpRev: symbols.AcRev, spin2.OpZerox: symbols.AcZerox,
	spin2.OpSignx: symbols.AcSignx, spin2.OpSca: symbols.AcSca, spin2.OpScas: symbols.AcScas,
}

// nameOperatorInstructions are the operators that are instructions only
// when written as names (NOT, AND, XOR, OR), not as symbols (!!, &&, ^^, ||).
var nameOperatorInstructions = map[spin2.Op]symbols.Asmcode{
	spin2.OpLognot: symbols.AcNot, spin2.OpLogand: symbols.AcAnd,
	spin2.OpLogxor: symbols.AcXor, spin2.OpLogor: symbols.AcOr,
}

// flexInstructions are the built-in methods of Spin2 that are also PASM2
// instructions.
var flexInstructions = map[spin2.ByteCode]symbols.Asmcode{
	spin2.BcMovbyts: symbols.AcMovbyts, spin2.BcHubset: symbols.AcHubset, spin2.BcCoginit: symbols.AcCoginit,
	spin2.BcCogstop: symbols.AcCogstop, spin2.BcCogid: symbols.AcCogid, spin2.BcGetrnd: symbols.AcGetrnd,
	spin2.BcGetct: symbols.AcGetct, spin2.BcWrpin: symbols.AcWrpin, spin2.BcWxpin: symbols.AcWxpin,
	spin2.BcWypin: symbols.AcWypin, spin2.BcAkpin: symbols.AcAkpin, spin2.BcRdpin: symbols.AcRdpin,
	spin2.BcRqpin: symbols.AcRqpin, spin2.BcLocknew: symbols.AcLocknew, spin2.BcLockret: symbols.AcLockret,
	spin2.BcLocktry: symbols.AcLocktry, spin2.BcLockrel: symbols.AcLockrel, spin2.BcCogatn: symbols.AcCogatn,
	spin2.BcPollatn: symbols.AcPollatn, spin2.BcWaitatn: symbols.AcWaitatn, spin2.BcCall: symbols.AcCall,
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
	// dForm, sForm and effect are how the source wrote the operands and the
	// effect, for the record of forms: "" for one the instruction does not
	// have, and for an operand with a form of its own.
	dForm, sForm, effect string
}

// The ways an operand is written, as the record of forms names them.
const (
	operandRegister     = "register"
	operandImmediate    = "#"
	operandLong         = "##"
	operandRelative     = "# relative"
	operandLongRelative = "## relative"
)

// recordForms records the forms of the instruction just written: its name with
// its effect, with each operand, and its condition. name and cond are as the
// source wrote them, cond "" for none.
func (a *asmLine) recordForms(name, cond string) {
	img := &a.o.image
	if img.forms == nil || a.d.resolve != resolveMust {
		return
	}
	key := langform.Key{Chip: langform.P2, Kind: langform.Instruction, Name: name}
	key.Form = "effect " + cmp.Or(a.effect, "none")
	img.emitted(key)
	if a.dForm != "" {
		key.Form = "D " + a.dForm
		img.emitted(key)
	}
	if a.sForm != "" {
		key.Form = "S " + a.sForm
		img.emitted(key)
	}
	if cond != "" {
		img.emitted(langform.Key{Chip: langform.P2, Kind: langform.Condition, Name: cond})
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
	return v.v, isa.CheckImmediate(v.v)
}

// augment writes the AUGS or AUGD an operand of 32 bits needs.
func (a *asmLine) augment(kind isa.AugKind, v uint32) error {
	return a.o.enterData(a.d, isa.Aug(kind, a.img.Cond(), v), sizeLong, 1, false)
}

func (a *asmLine) comma() error { return a.cur().expect(spin2.TypeComma, errtext.ExpectedComma) }
func (a *asmLine) pound() error { return a.cur().expect(spin2.TypePound, errtext.ExpectedPound) }

// destination reads D as a register.
func (a *asmLine) destination() error {
	a.dForm = operandRegister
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
	a.dForm = operandImmediate
	a.img = a.img.With(imm)
	if c.accept(spin2.TypePound) {
		a.dForm = operandLong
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
	a.sForm = operandRegister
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
	a.sForm = operandImmediate
	a.img = a.img.With(isa.ImmS)
	if c.accept(spin2.TypePound) {
		a.sForm = operandLong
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
	a.sForm = operandRelative
	a.img = a.img.With(isa.ImmS)
	long := c.accept(spin2.TypePound)
	if long {
		a.sForm = operandLongRelative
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
	if long {
		if err := a.augment(isa.AugS, s); err != nil {
			return err
		}
	}
	a.img = a.img.WithS(s & isa.MaxImmediate)
	return nil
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
	cond, condName := spin2.IfAlways, ""
	if c.cur.Type == spin2.TypeAsmCond {
		cond, condName = spin2.Cond(c.cur.Value), c.cur.Name
		if _, err := o.getObj(); err != nil {
			return err
		}
	}
	info, ok := instructionRow(c.cur)
	if !ok {
		return errtext.ExpectedAsmInstruction
	}
	name := c.cur.Name
	a := &asmLine{o: o, d: d, img: isa.New(cond, info), effects: uint32(info.CZ), launch: info == symbols.AcCoginit.Info()}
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
		return nil
	}
	if a.brk > 0 {
		o.image.addBrk(BrkSite{Offset: o.image.offset(), Kind: BrkPasm, Index: a.brk})
	}
	if err := o.enterData(d, a.img.Long(), sizeLong, 1, false); err != nil {
		return err
	}
	a.recordForms(name, condName)
	return nil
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
		a.img = a.img.With(isa.ImmS + 0b101100100)
	case spin2.OperandDuiz:
		if err := a.destination(); err != nil {
			return err
		}
		if c.accept(spin2.TypeComma) {
			return a.sourceImmediate()
		}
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
		v, err := a.value()
		a.img = a.img.With(isa.Image(v.v >> 9))
		return err
	case spin2.OperandD:
		return a.destination()
	case spin2.OperandDe:
		// GETRND with no D, only effects, is the form with S immediate.
		if c.peek() == spin2.TypeAsmEffect {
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
		return nil
	}
	// What was read as S was D.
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
	}
	return nil
}

// jump reads the operand of JMP, CALL, CALLA and CALLB: # and an address,
// or a register, which makes it the instruction on a register.
func (a *asmLine) jump(register func() isa.Image) error {
	if a.cur().accept(spin2.TypePound) {
		addr, relative, err := a.address()
		if err != nil {
			return err
		}
		a.img = a.img.With(isa.Branch20(a.place(), addr, relative))
		return nil
	}
	a.img = register()
	a.effects = 0b11
	return a.destination()
}

// address reads the address after the # of a jump, CALLD or LOC: a
// backslash may force it absolute.
func (a *asmLine) address() (addr uint32, relative bool, err error) {
	absolute := a.cur().accept(spin2.TypeBack)
	v, err := a.valueAs(formBranch)
	if err != nil {
		return 0, false, err
	}
	if v.v > isa.MaxAddress {
		return 0, false, errtext.AddressTooBigBr
	}
	return v.v, isa.IsRelative(a.place(), v.v, absolute), nil
}

// calld reads CALLD: PA, PB, PTRA or PTRB and a # address, or D and S.
func (a *asmLine) calld() error {
	d, err := a.reg()
	if err != nil {
		return err
	}
	if err := a.comma(); err != nil {
		return err
	}
	if !a.cur().accept(spin2.TypePound) {
		s, err := a.reg()
		a.img = isa.CalldRegisters(a.img, d, s)
		a.effects = 0b11
		return err
	}
	addr, relative, err := a.address()
	if err != nil {
		return err
	}
	if !a.checksAddresses() {
		return nil
	}
	r, err := isa.CalldAddress(a.img, a.place(), d, addr, relative)
	if err != nil {
		return err
	}
	a.img = r.Image
	if r.Effects {
		a.effects = 0b11
	}
	return nil
}

// loc reads LOC: PA, PB, PTRA or PTRB, and # and an address.
func (a *asmLine) loc() error {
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
	}
	if !c.accept(spin2.TypeLeft) {
		a.img = a.img.With(1 << 18)
		if err := c.expect(spin2.TypeEnd, errtext.ExpectedEndOfLine); err != nil {
			return err
		}
		c.back()
		return nil
	}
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
		a.img = a.img.With(isa.ImmS)
		if c.accept(spin2.TypePound) {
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
		s, err := isa.ConstantPtrForm(v.v)
		a.img = a.img.With(s)
		return err
	}
	if !c.accept(spin2.TypeLeftb) {
		a.img = a.img.With(ptr.S())
		return nil
	}
	if c.accept(spin2.TypePound) {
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
		a.img = a.img.With(s)
	}
	return c.expect(spin2.TypeRightb, errtext.ExpectedRightBrack)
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
