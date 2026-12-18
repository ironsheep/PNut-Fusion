package compile

import (
	"strconv"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/isa"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
)

// compileDat assembles the object's DAT blocks in two passes. The first
// leaves a name not yet defined unresolved so that a label may be used
// before its line, and defines the labels; the second needs every name and
// writes the final bytes over the first's.
func (o *object) compileDat() error {
	at := datStart{imageOffset: o.image.offset(), asmLocal: o.asmLocal}
	o.datFailed, o.unreliable = nil, nil
	for pass := range 2 {
		d := o.datPass(pass, at)
		o.image.setOffset(at.imageOffset)
		o.cur.reset(0)
		o.rec.datBegin(pass)
		o.regions.begin()
		if err := o.datBlocks(d); err != nil {
			return o.cur.at(err)
		}
		o.rec.datEnd(o.image.offset())
		o.asmLocal = d.asmLocal
	}
	o.dat = nil
	return nil
}

// datBlocks assembles the lines of the DAT blocks, or of one inline block,
// of one pass.
func (o *object) datBlocks(d *datAssembler) error {
	c := o.cur
	for {
		if !d.inline {
			more, err := o.nextBlock(spin2.BlockDat)
			if err != nil {
				return err
			}
			if more {
				o.rec.datStatement(c.cur.Pos, o.image.offset())
				o.regions.statement()
			}
		}
		for {
			stop, err := o.datLineOrSkip(d)
			if err != nil {
				return err
			}
			if !stop && !d.inline {
				o.rec.datLine(c.cur.Pos)
				o.regions.line()
			}
			// A block that ends with a DITTO block still open is read on, so
			// that the error lands on the next block's designator.
			if stop || c.peek() == spin2.TypeBlock && (!d.inDitto || d.inline) {
				break
			}
		}
		if !d.inline {
			o.rec.datBlockEnd()
			o.regions.blockEnd()
		}
		if c.peek() != spin2.TypeBlock {
			return nil
		}
	}
}

// datLineOrSkip assembles one line, or reads past it when it is in a region
// the used set removes. It reports that the lines of the block are done.
//
// A compile that goes on past its errors passes a line that fails over, and
// assembles the next.
func (o *object) datLineOrSkip(d *datAssembler) (bool, error) {
	if skipped, err := o.skipsLine(d); err != nil || skipped {
		return false, err
	}
	if o.s.errs == nil || d.inline {
		return o.datLine(d)
	}
	start := o.cur.mark()
	o.addrUsed = false
	d.line = datLineState{start: start}
	done, err := o.datLine(d)
	if err != nil {
		return false, o.passDatLine(d, start, err)
	}
	return done, nil
}

// datLineState is what the DAT line being assembled has done, which passing it
// over when it fails reads.
type datLineState struct {
	// start is the index of the line's first token.
	start int
	// entered is set once the line has defined its label.
	entered bool
	// ditto is set for a DITTO line.
	ditto bool
	// instr is set for a line known to be an instruction of one long, which
	// starts at offset of the image and at loc of the location counter, past
	// the padding that aligns it and the label it defines.
	instr  bool
	offset int
	loc    location
	// forms are the forms the line has, for the record of forms.
	forms []langform.Key
}

// noteForm notes a form of the DAT line being assembled, which is recorded with
// the line's names once the line is written.
func (o *object) noteForm(kind langform.Kind, name, form string) {
	if o.image.forms == nil {
		return
	}
	o.dat.line.forms = append(o.dat.line.forms, formKey(kind, name, form))
}

// byMode is the one of two names that fits the code of the pass: cog code's, or
// hub code's.
func (d *datAssembler) byMode(inCog, inHub string) string {
	if d.loc.hubMode {
		return inHub
	}
	return inCog
}

// locationErrors are the errors that depend on where the assembler is, which
// is not known once a line of unknown size has failed. valueErrors are the
// errors that depend on the value of a label, or of $, read in an operand.
var (
	locationErrors = [...]errtext.Error{
		errtext.HubFit, errtext.CogFit, errtext.OrgfBehind, errtext.CogLimitRes, errtext.CogLimitOrgf,
		errtext.CogLimitFile, errtext.CogLimitData, errtext.CogSymbolAligned, errtext.HubLimitFile,
		errtext.HubLimitData, errtext.HubDecrease, errtext.RelativeAlignedLng, errtext.RelativeAligned,
		errtext.RelativeRange,
	}
	valueErrors = [...]errtext.Error{
		errtext.AddressTooBigLoc, errtext.AddressTooBigBr, errtext.RegisterTooBig, errtext.ConstantTooBig,
		errtext.ConstantTooBigPtr, errtext.RegisterRange,
	}
)

// dependsOnAddress reports whether err is an error that an address not known
// takes away: one of the location, when the location is unknown or the
// statement read a value of an address not known, or one of a value, when it did.
func dependsOnAddress(err error, unknown, used bool) bool {
	msg := err.Error()
	for _, e := range locationErrors {
		if msg == string(e) {
			return unknown || used
		}
	}
	for _, e := range valueErrors {
		if msg == string(e) {
			return used
		}
	}
	return false
}

// passDatLine reports err, the error of the DAT line that began at the token
// start, to the compile's errors, and returns the error the compile ends with,
// if it ends there. When it goes on, the line is passed over: the assembler
// goes on with the line after the one the failed item began on, wherever the
// error was found.
//
// The line keeps its label. An instruction takes one long, as a placeholder
// instruction does; a line of any other kind takes a size not known, and the
// errors that depend on an address are not reported from there until an ORG or
// ORGH gives one. An error of a line the first pass failed is not reported
// again by the second.
//
// A DITTO line, a line in a DITTO block and an error at the end of the text end
// the compile.
func (o *object) passDatLine(d *datAssembler, start int, err error) error {
	c := o.cur
	err = c.at(err)
	if c.toks[start].Type == spin2.TypeEndFile || d.inDitto || d.line.ditto {
		return o.s.errs.Stop(err)
	}
	if d.pass == 0 {
		if o.datFailed == nil {
			o.datFailed = make(map[int]struct{})
		}
		o.datFailed[start] = struct{}{}
	}
	_, again := o.datFailed[start]
	// Nor is an error of a line that uses a name whose definition failed.
	failedUse := o.failedUse(start, lineEnd(c.toks, start), -1)
	if (d.pass != 1 || !again) && !dependsOnAddress(err, d.addrUnknown, o.addrUsed) && !failedUse {
		if end := o.s.errs.Add(err); end != nil {
			return end
		}
	}
	if d.line.instr {
		o.image.setOffset(d.line.offset)
		*d.loc = d.line.loc
		for range 4 {
			o.image.put(0)
		}
		_ = d.advance(4)
	}
	if d.label != "" && !d.line.entered {
		_ = o.enterDatSymbol(d)
	}
	if !d.line.instr {
		d.addrUnknown = true
	}
	resume := lineEnd(c.toks, start)
	if c.toks[resume].Type == spin2.TypeEnd {
		resume++
	}
	c.reset(resume)
	return nil
}

// isDatStorage reports whether a DAT line starts with a name an earlier
// pass defined as a label: data, a reservation or a structure. The STRUCT
// keyword is not one, so a line that starts with it is no DAT line.
func isDatStorage(t spin2.ElementType) bool {
	switch t {
	case spin2.TypeDatByte, spin2.TypeDatWord, spin2.TypeDatLong, spin2.TypeDatStruct, spin2.TypeDatLongRes:
		return true
	}
	return false
}

// datLine assembles one line, which starts with a label, a size, a
// directive, an instruction, FILE, or a block designator, which ends the
// block. It reports that the lines of the block are done.
//
// The last pass enters the line in the image's line table, when it has one:
// the bytes it put in the image, and, for a line that ends in cog code, the
// cog address it started at.
func (o *object) datLine(d *datAssembler) (done bool, err error) {
	c := o.cur
	if _, err := o.getObj(); err != nil {
		return false, err
	}
	if c.cur.Type == spin2.TypeEndFile {
		switch {
		case d.inDitto:
			return false, errtext.ExpectedDittoEndFile
		case d.inline:
			return false, errtext.ExpectedEndInline
		}
		return true, nil
	}
	from, at := c.mark()-1, o.image.offset()
	d.line.forms = d.line.forms[:0]
	if lines := o.image.lines; lines == nil || d.pass == 0 {
		done, err = o.datStatement(d)
	} else {
		start := int(d.loc.cogOrg)
		lines.Begin(c.cur.Pos.File, c.cur.Pos.Line, at)
		done, err = o.datStatement(d)
		cog := linetable.NoCog
		if !d.loc.hubMode {
			cog = start
		}
		lines.End(o.image.offset(), cog)
	}
	if err == nil {
		o.recordDatLine(from, at)
	}
	return done, err
}

// datStatement assembles the line whose first token is the current one.
func (o *object) datStatement(d *datAssembler) (done bool, err error) {
	c := o.cur
	local, err := o.localSymbol(d)
	if err != nil {
		return false, err
	}
	hasSymbol := c.cur.Type == spin2.TypeUndefined
	storage := isDatStorage(c.cur.Type)
	if (hasSymbol || storage) && !local {
		if d.asmLocal++; d.asmLocal > 9999 {
			return false, errtext.TooManyDatSymbols
		}
	}
	if storage && d.pass == 0 {
		return false, errtext.DatSymbolDefined
	}
	if storage {
		o.rec.defined(c.mark() - 1)
	}
	d.label = ""
	if hasSymbol {
		d.label = c.cur.Name
	}
	if hasSymbol || storage {
		if _, err := o.getObj(); err != nil {
			return false, err
		}
	}

	switch typ := c.cur.Type; typ {
	case spin2.TypeEnd:
		return false, o.enterDatSymbol(d)
	case spin2.TypeConStruct:
		return false, o.datStruct(d)
	case spin2.TypeSize, spin2.TypeSizeFit:
		return false, o.datData(d, typ == spin2.TypeSizeFit)
	case spin2.TypeAsmDir:
		return false, o.directive(d)
	}
	isInstruction, err := o.isInstruction()
	switch {
	case err != nil:
		return false, err
	case isInstruction:
		if !d.inline {
			o.rec.datCode()
		}
		o.advanceToCogLong(d)
		d.wordSize = sizeLong
		if err := o.enterDatSymbol(d); err != nil {
			return false, err
		}
		d.line.instr, d.line.offset, d.line.loc = true, o.image.offset(), *d.loc
		if err := o.assembleInstruction(d); err != nil {
			return false, err
		}
		return false, o.endOfLine()
	case d.inline:
		return true, o.inlineEnd(d)
	case c.cur.Type == spin2.TypeFile:
		return false, o.datFile(d)
	case c.cur.Type != spin2.TypeBlock:
		return false, errtext.ExpectedDatLineStart
	}
	if d.inDitto {
		return false, errtext.ExpectedDittoEndBlock
	}
	c.back()
	return true, nil
}

// inlineEnd ends an inline block: the END, as the last line, is assembled
// as the RET that returns to the method.
func (o *object) inlineEnd(d *datAssembler) error {
	c := o.cur
	switch {
	case d.inDitto:
		return errtext.ExpectedDittoEndInline
	case c.cur.Type != spin2.TypeAsmEnd:
		return errtext.ExpectedInlineLine
	}
	if err := o.enterData(d, isa.Ret, sizeLong, 1, false); err != nil {
		return err
	}
	if err := o.endOfLine(); err != nil {
		return err
	}
	c.back() // the caller sees the end of the line
	return nil
}

// localSymbol reads a local label, which is a name after a dot or a colon,
// as the current token. A local label is a name of its own for the scope
// that the labels without a dot or colon open, made of the name and the
// scope's number, and the token becomes the symbol of that name, or a
// name not yet defined. It reports whether the current token was one.
func (o *object) localSymbol(d *datAssembler) (bool, error) {
	c := o.cur
	if c.cur.Type != spin2.TypeDot && c.cur.Type != spin2.TypeColon {
		return false, nil
	}
	c.get()
	if c.cur.Name == "" {
		return false, errtext.ExpectedLocalSymbol
	}
	name := c.cur.Name + "'" + pad4(d.asmLocal)
	if sym, ok := o.lookupIn(name, symbols.Own); ok {
		c.cur.Type, c.cur.Value = sym.Type, int64(sym.Value)
	} else {
		c.cur.Type, c.cur.Value = spin2.TypeUndefined, 0
	}
	c.cur.Name = name
	o.noteCurrent(useNone)
	return true, nil
}

func pad4(n int) string {
	s := strconv.Itoa(n)
	for len(s) < 4 {
		s = "0" + s
	}
	return s
}

// datStruct is a structure declared as a DAT symbol: a name, then the
// STRUCT's name. The first pass defines it, as it does every DAT symbol, so
// the listing has it in source order and a second declaration of the name is
// an error at once.
func (o *object) datStruct(d *datAssembler) error {
	if d.pass == 0 {
		switch {
		case !d.loc.hubMode:
			return errtext.DatStructNotHub
		case d.label == "":
			return errtext.DatStructNoSymbol
		}
		id := uint32(o.cur.cur.Value)
		o.recordSymbol(d, d.label, symbol{Type: spin2.TypeDatStruct, Value: id<<20 | uint32(o.image.offset())})
	}
	o.noteForm(langform.Keyword, "STRUCT", symbols.DataStruct)
	return o.endOfLine()
}

// recordSymbol defines a DAT label in the table the assembler fills: the
// object's, or the inline block's.
func (o *object) recordSymbol(d *datAssembler, name string, sym symbol) {
	if d.inline {
		o.inline.Add(name, symbols.Own, sym)
		o.listLocal(name, sym)
		return
	}
	o.main.Add(name, symbols.Own, sym)
	o.rec.datLabel(name)
	if d.addrUnknown {
		if o.unreliable == nil {
			o.unreliable = make(map[string]struct{})
		}
		o.unreliable[name] = struct{}{}
	}
}

// enterDatSymbol defines the label the line starts with, if it has one, as
// the current place of the image, typed by the size of the data on the line.
func (o *object) enterDatSymbol(d *datAssembler) error {
	if d.label == "" {
		return nil
	}
	var typ spin2.ElementType
	switch d.wordSize {
	case sizeByte:
		typ = spin2.TypeDatByte
	case sizeWord:
		typ = spin2.TypeDatWord
	case sizeLong:
		typ = spin2.TypeDatLong
	default:
		typ = spin2.TypeDatLongRes
		d.wordSize = sizeLong
	}
	var v uint32
	if d.loc.hubMode {
		v = uint32(o.image.offset()) | 0xFFF00000
	} else {
		if d.loc.cogOrg&3 != 0 {
			return errtext.CogSymbolAligned
		}
		v = uint32(o.image.offset()) | d.loc.cogOrg<<18
	}
	o.recordSymbol(d, d.label, symbol{Type: typ, Value: v})
	d.line.entered = true
	return nil
}

// advanceToCogLong pads the cog image to the next long, where an
// instruction or a RES starts.
func (o *object) advanceToCogLong(d *datAssembler) {
	if !d.loc.hubMode {
		for d.loc.cogOrg&3 != 0 {
			_ = o.enterData(d, 0, sizeByte, 1, false)
		}
	}
}

// endOfLine requires the line to end after what has been read.
func (o *object) endOfLine() error {
	if o.cur.get().Type != spin2.TypeEnd {
		return errtext.ExpectedEndOfLine
	}
	return nil
}

// errorIfSymbol refuses a label before a directive that cannot have one.
func (d *datAssembler) errorIfSymbol() error {
	if d.label != "" {
		return errtext.DirectiveNoSymbol
	}
	return nil
}

// directive assembles a line of ORG, ORGH, ORGF, ALIGNW, ALIGNL, RES, FIT
// or DITTO.
func (o *object) directive(d *datAssembler) error {
	c := o.cur
	dir := spin2.Directive(c.cur.Value)
	d.wordSize = sizeLong
	var err error
	switch dir {
	case spin2.DirDitto:
		// A DITTO line reads its own end of line.
		d.line.ditto = true
		return o.ditto(d)
	case spin2.DirFit:
		err = o.fit(d)
	case spin2.DirRes:
		err = o.res(d)
	case spin2.DirOrgf:
		err = o.orgf(d)
	case spin2.DirOrg, spin2.DirOrgh:
		if !d.inline {
			o.rec.datOrg(c.cur.Pos, o.image.offset(), dir == spin2.DirOrgh)
		}
		if dir == spin2.DirOrg {
			err = o.org(d)
		} else {
			err = o.orgh(d)
		}
	case spin2.DirAlignw, spin2.DirAlignl:
		if d.inline {
			return errtext.AlignInInline
		}
		mask := 1
		if dir == spin2.DirAlignl {
			mask = 3
		}
		if o.image.offset()&mask != 0 {
			o.noteForm(langform.Directive, c.cur.Name, symbols.AlignPadded)
		}
		for o.image.offset()&mask != 0 {
			if err = o.enterData(d, 0, sizeByte, 1, false); err != nil {
				return err
			}
		}
	}
	if err != nil {
		return err
	}
	return o.endOfLine()
}

// ditto starts or ends a DITTO block, whose lines are assembled count
// times.
func (o *object) ditto(d *datAssembler) error {
	c := o.cur
	if d.inDitto {
		if c.get().Type != spin2.TypeAsmEnd {
			return errtext.ExpectedEndAfterDitto
		}
		if err := o.endOfLine(); err != nil {
			return err
		}
		done := false
		if d.dittoCount == 0 {
			o.image.setOffset(d.dittoOffset)
			o.noteForm(langform.Directive, "DITTO", symbols.DittoZero)
			done = true
		} else if d.dittoIndex++; d.dittoIndex < d.dittoCount {
			o.noteForm(langform.Directive, "DITTO", symbols.DittoRepeated)
			c.reset(d.dittoMark)
		} else {
			done = true
		}
		if done {
			d.inDitto = false
			return o.enterDatSymbol(d)
		}
		return nil
	}
	if err := o.enterDatSymbol(d); err != nil {
		return err
	}
	n, err := o.getValue(exprInt, resolveMust)
	if err != nil {
		return err
	}
	if !n.resolved {
		// How many times the block is assembled is not known.
		return unknownValue
	}
	if int32(n.v) < 0 {
		return errtext.DittoCount
	}
	if err := o.endOfLine(); err != nil {
		return err
	}
	d.inDitto, d.dittoIndex, d.dittoCount = true, 0, n.v
	d.dittoMark, d.dittoOffset = c.mark(), o.image.offset()
	return nil
}

// operandValue is a directive's operand: an integer that may use $ and the
// labels, which must be defined. The directives that call it place code by the
// value, which is a name's that is not there: they go no further.
func (o *object) operandValue() (uint32, error) {
	v, err := o.getValue(exprOperandInt, resolveMust)
	if err == nil && !v.resolved {
		err = unknownValue
	}
	return v.v, err
}

// fit requires the code assembled so far to end at or before an address.
func (o *object) fit(d *datAssembler) error {
	if err := d.errorIfSymbol(); err != nil {
		return err
	}
	v, err := o.getValue(exprOperandInt, resolveMust)
	if err != nil {
		return err
	}
	if !v.resolved {
		// An address that is not known is no limit.
		return nil
	}
	addr := v.v
	switch {
	case d.loc.hubMode && uint64(d.loc.hubOrg) > uint64(addr):
		return errtext.HubFit
	case !d.loc.hubMode && int64(d.loc.cogOrg) > int64(int32(addr)<<2):
		return errtext.CogFit
	}
	o.noteForm(langform.Directive, "FIT", d.byMode(symbols.InCog, symbols.InHub))
	return nil
}

// res reserves cog longs.
func (o *object) res(d *datAssembler) error {
	if d.loc.hubMode {
		return errtext.ResInHub
	}
	o.advanceToCogLong(d)
	d.wordSize = sizeLongRes
	if err := o.enterDatSymbol(d); err != nil {
		return err
	}
	n, err := o.operandValue()
	if err != nil {
		return err
	}
	// The count is compared unsigned, so a negative count fails here too;
	// else a large one would wrap when it is made a byte count.
	if n > 0x400 {
		return errtext.CogLimitResCount
	}
	if d.loc.cogOrg += n << 2; d.loc.cogOrg > d.cogOrgLimit {
		return errtext.CogLimitRes
	}
	return nil
}

// orgf fills the cog with zeros up to a long address.
func (o *object) orgf(d *datAssembler) error {
	if d.loc.hubMode {
		return errtext.OrgfInHub
	}
	if err := d.errorIfSymbol(); err != nil {
		return err
	}
	addr, err := o.operandValue()
	if err != nil {
		return err
	}
	target := int64(int32(addr) << 2)
	switch {
	case target > int64(d.cogOrgLimit):
		return errtext.CogLimitOrgf
	case int64(d.loc.cogOrg) > target:
		return errtext.OrgfBehind
	}
	return o.enterData(d, 0, sizeByte, uint32(target)-d.loc.cogOrg, false)
}

// org starts cog code at a long address, below a limit.
func (o *object) org(d *datAssembler) error {
	switch {
	case d.inline:
		return errtext.OrgInInline
	case d.inDitto:
		return errtext.OrgInDitto
	}
	if err := d.errorIfSymbol(); err != nil {
		return err
	}
	d.loc.hubMode = false
	d.loc.cogOrg = 0
	d.cogOrgLimit = 0x1F8 << 2
	if o.cur.peek() == spin2.TypeEnd {
		o.noteForm(langform.Directive, "ORG", symbols.OrgAlone)
		return nil
	}
	start, err := o.operandValue()
	if err != nil {
		return err
	}
	if start > 0x400 {
		return errtext.CogCeilingOrg
	}
	d.addrUnknown = false
	d.loc.cogOrg = start << 2
	d.cogOrgLimit = 0x200 << 2
	form := symbols.OrgAddress
	if start >= 0x200 {
		d.cogOrgLimit = 0x400 << 2
		form = symbols.OrgLUT
	}
	if !o.cur.accept(spin2.TypeComma) {
		o.noteForm(langform.Directive, "ORG", form)
		return nil
	}
	o.noteForm(langform.Directive, "ORG", symbols.OrgLimit)
	limit, err := o.operandValue()
	if err != nil {
		return err
	}
	switch {
	case start > limit:
		return errtext.CogLimitOrgLimit
	case limit > 0x400:
		return errtext.CogCeilingOrgEnd
	}
	d.cogOrgLimit = limit << 2
	return nil
}

// orgh starts hub code at an address, below a limit. In a PASM-only object
// the bytes up to the address are filled with zeros.
func (o *object) orgh(d *datAssembler) error {
	switch {
	case d.inline:
		return errtext.OrghInInline
	case d.inDitto:
		return errtext.OrghInDitto
	}
	if err := d.errorIfSymbol(); err != nil {
		return err
	}
	loc := d.loc
	loc.hubMode = true
	loc.hubOrg = hubCodeStart
	if o.pasmMode {
		loc.hubOrg = uint32(o.image.offset())
	}
	d.orghOffset = int(loc.hubOrg) - o.image.offset()
	d.hubOrgLimit = objSizeLimit
	if o.cur.peek() == spin2.TypeEnd {
		o.noteForm(langform.Directive, "ORGH", symbols.OrgAlone)
		return nil
	}
	addr, err := o.operandValue()
	if err != nil {
		return err
	}
	switch {
	case !o.pasmMode && addr < hubCodeStart:
		return errtext.HubBelowCode
	case addr > objSizeLimit:
		return errtext.HubCeilingOrgh
	}
	d.addrUnknown = false
	loc.hubOrg = addr
	d.orghOffset = int(addr) - o.image.offset()
	form := symbols.OrgAddress
	if o.cur.accept(spin2.TypeComma) {
		form = symbols.OrgLimit
		limit, err := o.operandValue()
		if err != nil {
			return err
		}
		d.hubOrgLimit = limit
		switch {
		case limit < addr:
			return errtext.HubLimitOrgh
		case limit > objSizeLimit:
			return errtext.HubCeilingOrghEnd
		}
	}
	o.noteForm(langform.Directive, "ORGH", form)
	if !o.pasmMode {
		return nil
	}
	if int(loc.hubOrg) < o.image.offset() {
		return errtext.HubDecrease
	}
	fill := uint32(int(loc.hubOrg) - o.image.offset())
	if fill > 0 {
		o.noteForm(langform.Directive, "ORGH", symbols.OrghFill)
	}
	loc.hubOrg -= fill
	return o.enterData(d, 0, sizeByte, fill, false)
}
