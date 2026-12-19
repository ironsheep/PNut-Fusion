package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/expr"
	"github.com/ironsheep/PNut-Fusion/internal/p1/isa"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// directive assembles a line of NOP, FIT, RES, ORG or ORGX, each a long's
// line: aligned to a long, where its label is defined (OpenSpin d1991aa
// CompileDatBlocks.cpp:247-380). The operands of FIT, RES and ORG must
// resolve on the first pass too.
func (p *datPass) directive(tok token.Token, label string) *token.Error {
	p.size = symbols.SizeLong
	switch tok.Value & 0xFF {
	case symbols.DirNop:
		// A zero long, whose condition is never.
		p.o.Record.datCode()
		if err := p.align(label, false, symbols.SizeLong); err != nil {
			return err
		}
		if err := p.expect(symbols.End, errtext.ExpectedEnd); err != nil {
			return err
		}
		return p.enter(0, 1, symbols.SizeLong)
	case symbols.DirFit:
		return p.fit(label)
	case symbols.DirRes:
		return p.res(label)
	case symbols.DirOrg:
		p.o.Record.datOrg(tok.Pos.Line, p.o.Image.Len(), false)
		return p.org(label)
	}
	// ORGX: the cog address stays 0 from here, for code run from the hub.
	p.o.Record.datOrg(tok.Pos.Line, p.o.Image.Len(), true)
	if err := p.align(label, false, symbols.SizeLong); err != nil {
		return err
	}
	if err := p.expect(symbols.End, errtext.ExpectedEnd); err != nil {
		return err
	}
	p.cog, p.orgx, p.orged = 0, true, true
	return nil
}

// optionalOperand reads the operand of FIT, RES or ORG, which must resolve,
// and the end of the line, or returns def for a line that ends with the
// directive. It reports whether the line gave an operand. name is the directive's.
func (p *datPass) optionalOperand(name string, def int32) (v int32, given bool, err *token.Error) {
	if p.check(symbols.End) {
		p.o.placeForm(langform.Directive, name, symbols.NoOperand)
		return def, false, nil
	}
	p.o.placeForm(langform.Directive, name, symbols.WithOperand)
	r, err := p.value(p.operand(true, true))
	if err != nil {
		return 0, true, err
	}
	return r.Value, true, p.expect(symbols.End, errtext.ExpectedEnd)
}

// fit requires the cog address to be at or below a long address, $1F0 when
// none is given. The addresses are compared unsigned, so a negative limit is
// a huge one that nothing exceeds (ledger entry 22).
func (p *datPass) fit(label string) *token.Error {
	if err := p.align(label, false, symbols.SizeLong); err != nil {
		return err
	}
	limit, _, err := p.optionalOperand("FIT", cogLimit)
	if err != nil {
		return err
	}
	if uint32(p.cog) > uint32(limit<<2) {
		return p.failAddress(errtext.OriginExceedsFit)
	}
	return nil
}

// res reserves longs in the cog, one when no count is given: it moves the
// cog address on and writes nothing, so the data after it is in the image
// where it would be without the reservation, and at a cog address the
// reservation has moved on (ledger entry 42). Its label is a long that
// cannot be written by its line. The cog address after the count is compared
// unsigned with the origin's limit, so a negative count moves the address back
// and is refused only where it would go below 0 (ledger entry 22).
func (p *datPass) res(label string) *token.Error {
	if p.orgx {
		return p.fail(errtext.ResInOrgx)
	}
	if err := p.align(label, true, symbols.SizeLong); err != nil {
		return err
	}
	n, _, err := p.optionalOperand("RES", 1)
	if err != nil {
		return err
	}
	if p.cog += n << 2; uint32(p.cog) > cogLimit*4 {
		return p.failAddress(errtext.OriginTooBig)
	}
	return nil
}

// org sets the cog address to a long address, 0 when none is given, and
// ends ORGX mode. Its label, and the alignment before it, take the address
// before the change. An address outside 0 to $1F0 is refused; OpenSpin
// checks the top alone (ledger entry 22).
func (p *datPass) org(label string) *token.Error {
	if err := p.align(label, false, symbols.SizeLong); err != nil {
		return err
	}
	n, given, err := p.optionalOperand("ORG", 0)
	if err != nil {
		return err
	}
	if n < 0 || n > cogLimit {
		return p.fail(errtext.OriginTooBig)
	}
	p.cog, p.orgx, p.orged = n<<2, false, true
	if given {
		p.addrUnknown = false
	}
	return nil
}

// condition assembles an instruction that follows its condition tok.
func (p *datPass) condition(tok token.Token, label string) *token.Error {
	cond := uint8(tok.Value)
	inst, err := p.next()
	if err != nil {
		return err
	}
	if !isInstruction(inst) {
		return p.fail(errtext.ExpectedInstruction)
	}
	return p.instruction(inst, label, cond)
}

// instruction assembles the instruction tok under the condition cond: a long,
// aligned, where its label is defined, made of the instruction's code, its
// operands and its effects (OpenSpin d1991aa CompileDatBlocks.cpp:425-692).
// An operand must fit its field, 0 to $1FF (operandFits), and a register's
// address as a destination is accepted as any other, INA and INB included
// (ledger entry 45).
func (p *datPass) instruction(tok token.Token, label string, cond uint8) *token.Error {
	p.size = symbols.SizeLong
	p.o.noteUse(p.last(), useInstruction)
	p.o.Record.datCode()
	if err := p.align(label, false, symbols.SizeLong); err != nil {
		return err
	}
	p.now.instr, p.now.offset, p.now.cog = true, p.o.Image.Len(), p.cog
	code := uint8(tok.Value)
	if tok.HasAsm() {
		code = tok.Asm
	}
	w := isa.Word(code, cond)
	var err *token.Error
	var form string
	switch isa.FormOf(code) {
	case isa.HubOp:
		form = symbols.DRegister
		w, err = p.dest(w)
	case isa.Call:
		form = symbols.CallAddress
		w, err = p.call(w)
	case isa.Jmp:
		form, w, err = p.source(w)
	case isa.DestSource:
		if w, err = p.dest(w); err != nil {
			return err
		}
		if err := p.expect(symbols.Comma, errtext.ExpectedComma); err != nil {
			return err
		}
		form, w, err = p.source(w)
	}
	if err != nil {
		return err
	}
	if form != "" {
		p.o.placeForm(langform.Instruction, tok.Name, form)
	}
	if w, err = p.effects(w); err != nil {
		return err
	}
	return p.enter(w, 1, symbols.SizeLong)
}

// dest reads the destination operand into w.
func (p *datPass) dest(w uint32) (uint32, *token.Error) {
	d, err := p.value(p.operand(p.final, true))
	if err != nil {
		return w, err
	}
	if !operandFits(d) {
		return w, p.failOperand(errtext.DestinationTooBig)
	}
	return isa.SetD(w, d.Value), nil
}

// source reads the source operand into w, with a "#" before it for a
// constant, and returns which of the two the instruction's form has.
func (p *datPass) source(w uint32) (form string, _ uint32, _ *token.Error) {
	form = symbols.SRegister
	if p.check(symbols.Pound) {
		form = symbols.SImmediate
		w |= isa.Immediate
	}
	s, err := p.value(p.operand(p.final, true))
	if err != nil {
		return form, w, err
	}
	if !operandFits(s) {
		return form, w, p.failOperand(errtext.SourceTooBig)
	}
	return form, isa.SetS(w, s.Value), nil
}

// operandFits reports whether the operand v fits its nine-bit field: 0 to
// $1FF. OpenSpin checks the top alone, so a negative operand sets the bits
// above the field (ledger entry 21). An operand with a name not yet defined,
// on the first pass, is not judged below 0: its value is not known.
func operandFits(v expr.Result) bool {
	return v.Value <= isa.MaxRegister && (v.Value >= 0 || v.Undefined)
}

// call reads the operand of a CALL, "#label", into w: the label and its
// return label, label_RET. On the last pass both must be DAT labels at long
// addresses below the registers.
func (p *datPass) call(w uint32) (uint32, *token.Error) {
	if err := p.expect(symbols.Pound, errtext.ExpectedPound); err != nil {
		return w, err
	}
	target, err := p.next()
	if err != nil {
		return w, err
	}
	if !isName(target) {
		return w, p.fail(errtext.ExpectedDatSymbol)
	}
	ret, _ := p.syms.Find(symbols.RetName(target.Name))
	if p.final {
		if err := p.callTarget(target.Name, target.Entry, false); err != nil {
			return w, err
		}
		if err := p.callTarget(symbols.RetName(target.Name), ret, true); err != nil {
			return w, err
		}
		p.o.Record.callTargets(target, ret)
	}
	return isa.CallFields(w, target.Value2, ret.Value2), nil
}

// callTarget checks the label e a CALL names, or its return label when ret
// is set, whose name is name. An error blames the name the CALL was written
// with (OpenSpin d1991aa CompileDatBlocks.cpp:382-423). A label that is not
// defined is reported once, and is then unknown and silent.
func (p *datPass) callTarget(name string, e symbols.Entry, ret bool) *token.Error {
	pick := func(label, retLabel errtext.Error) *token.Error {
		if ret {
			return p.fail(retLabel)
		}
		return p.fail(label)
	}
	switch {
	case e.Type == symbols.Undefined:
		if p.o.seenGone(name) {
			return p.unknown()
		}
		return pick(errtext.UndefinedSymbol, errtext.UndefinedRet)
	case !isDatSymbol(e.Type):
		return p.fail(errtext.ExpectedDatSymbol)
	case e.Value2&3 != 0:
		return pick(errtext.AddressNotLong, errtext.RetNotLong)
	case e.Value2>>2 >= cogLimit:
		return pick(errtext.AddressOutOfRange, errtext.RetOutOfRange)
	}
	return nil
}

// effects reads the effects after the operands, a list of WZ, WC, WR and NR,
// into w, and the end of the line.
func (p *datPass) effects(w uint32) (uint32, *token.Error) {
	afterComma := false
	writes := isa.Writes(w)
	for {
		tok, err := p.next()
		switch {
		case err != nil:
			return w, err
		case tok.Type == symbols.AsmEffect:
			e := isa.Effect(tok.Value)
			if e.SetsWrite() && isa.IsMemory(w) {
				return w, p.fail(errtext.MemoryInstructionEffect)
			}
			w = isa.Apply(w, e)
			place := symbols.EffectFirst
			if afterComma {
				place = symbols.EffectLater
			}
			p.o.placeForm(langform.Effect, tok.Name, place)
			switch {
			case e.SetsWrite() && writes:
				p.o.placeForm(langform.Effect, tok.Name, symbols.EffectOnWriter)
			case e.SetsWrite():
				p.o.placeForm(langform.Effect, tok.Name, symbols.EffectOnReader)
			case isa.IsMemory(w):
				p.o.placeForm(langform.Effect, tok.Name, symbols.EffectOnHubData)
			}
			more, err := p.commaOrEnd()
			if err != nil || !more {
				return w, err
			}
			afterComma = true
		case afterComma:
			return w, p.fail(errtext.ExpectedEffect)
		case tok.Type != symbols.End:
			return w, p.fail(errtext.ExpectedEffectOrEnd)
		default:
			return w, nil
		}
	}
}
