package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/expr"
	"github.com/ironsheep/PNut-Fusion/internal/p1/listing"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// cogLimit is the end of the cog's code and data, in longs: the registers
// follow it.
const cogLimit = 0x1F0

// CompileDat assembles the object's DAT blocks into its image, after what
// the image holds, in two passes over the same text (OpenSpin d1991aa
// CompileDatBlocks.cpp:727-911).
//
// The first pass defines the labels and lays every line out, with a name
// not yet defined taken as 0, so that a label may be used before its line.
// The second resolves every name and writes the bytes the image keeps, over
// the first's at the same offsets: a line's size never depends on what its
// names resolve to, as the count of a datum and the operands of ORG, RES and
// FIT must resolve on the first pass too. Every error of the first pass, on
// whatever line, is found before any of the second.
//
// The DAT blocks of an object are one assembly: where the image and the cog
// are, the scope of local labels and the size a line leaves carry from one
// block to the next.
func (o *Object) CompileDat() *token.Error {
	start := o.Image.Len()
	o.Names.Labels = nil
	for _, final := range []bool{false, true} {
		o.Image.rewind(start)
		p := &datPass{reader: o.newReader(), o: o, final: final}
		if final && o.Record != nil {
			p.label = o.Record.labelTerm
		} else if !final && o.Report != nil {
			p.label = p.touch
		}
		o.Record.datBegin(final)
		o.regions.begin()
		if err := p.blocks(); err != nil {
			return err
		}
		o.Record.datEnd(o.Image.Len())
		if !final {
			p.enterBlockInfo()
			if p.failed {
				// The second pass resolves what the first defined and sized, which
				// a line that failed leaves wrong.
				return nil
			}
		}
	}
	// A method that starts with a flow-control block is compiled from here more
	// than once, which does not touch the DAT blocks' last lines.
	o.Image.forms.Settle(o.Image.Len())
	return nil
}

// enterBlockInfo enters the records of the DAT blocks the first pass has read:
// one for each block that a block designator ended, and one more when the pass
// read any element after a DAT designator (OpenSpin d1991aa
// CompileDatBlocks.cpp:882-908). The records are not shown by the symbol dump;
// they hold places in the log.
func (p *datPass) enterBlockInfo() {
	for range p.blockEnds {
		p.o.Info.Add(listing.Info{Kind: listing.Dat})
	}
	if p.read {
		p.o.Info.Add(listing.Info{Kind: listing.Dat})
	}
}

// datPass is one pass of the assembler over an object's DAT blocks.
type datPass struct {
	*reader
	o *Object
	// final is set on the second pass, which needs every name defined and
	// writes the line table.
	final bool

	// cog is the cog address of the next byte, in bytes: in the cog, an
	// instruction or a long at cog/4. Each byte written advances it, except
	// in ORGX mode, where it stays 0.
	cog  int32
	orgx bool
	// orged is set once an ORG or ORGX line has been assembled.
	orged bool
	// scope is the scope of the local labels: the count of the labels that
	// are not local, in four base-32 digits, one to a byte, low digit first.
	scope uint32
	// size is the size, symbols.SizeByte to symbols.SizeLong, of the last
	// line that had one: the data of a BYTE, WORD or LONG line, a byte for a
	// FILE line, a long for an instruction or a directive. A label alone on
	// its line takes its type from it.
	size int32

	// lineCog is the cog address the line being entered in the line table
	// started at.
	lineCog int

	// blockEnds is the number of DAT blocks a block designator ended, and read
	// is set once an element has been read after a DAT designator.
	blockEnds int
	read      bool

	// failed is set once a line of the pass has failed and been passed over.
	failed bool
	// now is what the line being assembled has done.
	now datLineState
	// addrUnknown is set once a line of a size not known has failed: the cog
	// address is then not where the source puts it, until an ORG gives it an
	// address. unreliable are the labels defined then.
	addrUnknown bool
	unreliable  map[string]struct{}
	// touched is set when the line has read an unreliable label; addrFail when
	// its error depends on an address.
	touched, addrFail bool
}

// datLineState is what the DAT line being assembled has done, which passing it
// over when it fails reads.
type datLineState struct {
	// label is the name the line defines, and defined is set once it has.
	label   string
	defined bool
	// instr is set for a line known to be an instruction of one long, which
	// starts at offset of the image and at the cog address cog, past the padding
	// that aligns it and the label it defines.
	instr  bool
	offset int
	cog    int32
}

// touch notes that the line read the label tok, which is of no use to it when
// it is not one defined where the cog address was not known.
func (p *datPass) touch(tok token.Token, _ bool) {
	if _, bad := p.unreliable[tok.Name]; bad {
		p.touched = true
	}
}

// failAddress is fail for an error that depends on the cog address.
func (p *datPass) failAddress(msg errtext.Error) *token.Error {
	p.addrFail = true
	return p.fail(msg)
}

// failOperand is fail for an error of an operand's value, which depends on an
// address when the operand read a label of one not known.
func (p *datPass) failOperand(msg errtext.Error) *token.Error {
	p.addrFail = p.touched
	return p.fail(msg)
}

// blocks assembles the lines of every DAT block, in the order of the text.
func (p *datPass) blocks() *token.Error {
	for {
		found, err := p.nextBlock()
		if err != nil || !found {
			return err
		}
		p.o.Record.datStatement(p.f.Tokens[p.cur.Mark()-1].Pos.Line, p.o.Image.Len())
		p.o.regions.statement()
		// A statement whose every line a used set removes is no statement of
		// the program that is left: it leaves no record of its block.
		var read, skipped, assembled bool
		for {
			tok, err := p.next()
			switch {
			case err != nil:
				if !err.Lexical || p.o.Report == nil {
					return err
				}
				// A line that starts with an element the lexer went on past is a
				// line that failed, whose error is the lexical one.
				read = true
				p.now, p.touched, p.addrFail = datLineState{}, false, false
				if err = p.passLine(p.cur.Mark(), p.o.Image.openLines(), err); err != nil {
					return err
				}
				continue
			case tok.EOF:
				p.noteBlock(read, skipped, assembled, false)
				return nil
			}
			read = true
			if tok.Type == symbols.End {
				continue
			}
			drop, err := p.skipsLine(tok)
			if err != nil {
				return err
			}
			if drop {
				skipped = true
				continue
			}
			from, lines := p.cur.Mark(), p.o.Image.openLines()
			p.now, p.touched, p.addrFail = datLineState{}, false, false
			blockEnd, err := p.line(tok)
			if err != nil {
				if p.o.Report == nil {
					return err
				}
				if err = p.passLine(from, lines, err); err != nil {
					return err
				}
				assembled = true
				p.o.regions.line()
				continue
			}
			if blockEnd {
				p.noteBlock(read, skipped, assembled, true)
				break
			}
			p.o.recordDatLine(from-1, p.cur.Mark())
			assembled = true
			p.o.regions.line()
		}
	}
}

// passLine reports err, the error of the line that began at the element before
// the mark from, with lines of the line table open, when the compile can go on
// from it, and returns the error the compile ends with otherwise. When it goes
// on, the assembler goes on with the line after the one the failed item began
// on, wherever the error was found.
//
// The line keeps its label. An instruction takes one long, as a NOP does; a line
// of any other kind takes a size not known, and an error that depends on an
// address is not reported from there until an ORG gives one.
func (p *datPass) passLine(from, lines int, err *token.Error) *token.Error {
	p.failed = true
	if !p.addrFail || !p.addrUnknown && !p.touched {
		if !p.o.report(err) {
			return err
		}
	}
	p.o.Image.unwindLines(lines)
	if p.now.instr {
		p.o.Image.rewind(p.now.offset)
		p.cog = p.now.cog
		_ = p.enter(0, 1, symbols.SizeLong)
	}
	if p.now.label != "" && !p.now.defined {
		p.defineLabel(p.now.label, false, p.size)
	}
	if !p.now.instr {
		p.addrUnknown = true
	}
	p.cur.Seek(lineEnd(p.f.Tokens, from))
	return nil
}

// noteBlock counts what a DAT statement read: that it read an element, and,
// when a block designator ended it (ended), that it was a block. A statement
// with a line a used set removed, and no line left, counts for nothing.
func (p *datPass) noteBlock(read, skipped, assembled, ended bool) {
	if skipped && !assembled {
		return
	}
	p.read = p.read || read
	if ended {
		p.blockEnds++
	}
}

// skipsLine reports whether the line that starts with tok is in a region a used
// set removes, and reads it past if it is: a removed region emits nothing and
// defines no label. The line's region is found as the analysis numbered it.
func (p *datPass) skipsLine(tok token.Token) (bool, *token.Error) {
	o := p.o
	if o.Used == nil || tok.Type == symbols.Block {
		return false, nil
	}
	if o.isOrgLine(p.cur.Mark() - 1) {
		o.regions.org()
	}
	drop, uerr := o.dropsRegion(o.regions.ordinal())
	if uerr != nil {
		return false, p.failUsed(uerr)
	}
	if !drop {
		return false, nil
	}
	for {
		t, err := p.cur.Next()
		if err != nil || t.EOF || t.Type == symbols.End {
			break
		}
	}
	o.regions.line()
	return true, nil
}

// nextBlock reads on to the next DAT designator, which must start its line,
// and reports false at the end of the text.
func (p *datPass) nextBlock() (bool, *token.Error) {
	return nextBlockOf(p.reader, symbols.BlockDat)
}

// nextBlockOf reads on to the next designator of the block kind kind, which
// must start its line, and reports false at the end of the text (OpenSpin
// d1991aa Elementizer.cpp:609-631).
func nextBlockOf(r *reader, kind int32) (bool, *token.Error) {
	for {
		tok, err := r.scan()
		switch {
		case err != nil:
			return false, err
		case tok.EOF:
			return false, nil
		case tok.Type == symbols.Block && tok.Value == kind:
			if tok.Pos.Col != 1 {
				return false, r.fail(errtext.BlockNotInFirstColumn)
			}
			return true, nil
		}
	}
}

// line assembles the line that starts with tok, entering it in the line
// table on the last pass. It reports that the line starts the next block,
// which ends the DAT block.
func (p *datPass) line(tok token.Token) (blockEnd bool, err *token.Error) {
	p.beginLine(tok)
	p.reader.res.BeginItem()
	blockEnd, err = p.statement(tok)
	if err == nil {
		p.endLine()
		if !blockEnd {
			p.o.Record.datLine(tok.Pos.Line)
		}
	}
	return blockEnd, err
}

// statement assembles the line that starts with tok: an optional label, then
// data, FILE, a directive, or an instruction with an optional condition.
func (p *datPass) statement(tok token.Token) (blockEnd bool, err *token.Error) {
	tok, local, err := p.localLabel(tok)
	if err != nil {
		return false, err
	}
	var label string
	switch {
	case tok.Type == symbols.Undefined:
		// A name not yet defined is a label, defined here on the first pass.
		if !local {
			if err := p.nextScope(); err != nil {
				return false, err
			}
		}
		label = tok.Name
		p.now.label = label
		if tok, err = p.next(); err != nil {
			return false, err
		}
		if tok.Type == symbols.End {
			p.defineLabel(label, false, p.size)
			return false, nil
		}
	case isDatSymbol(tok.Type):
		// A label the first pass defined, met again on the second.
		if !local {
			if err := p.nextScope(); err != nil {
				return false, err
			}
		}
		if !p.final {
			return false, p.fail(errtext.SymbolDefined)
		}
		form := symbols.LabelGlobal
		if local {
			form = symbols.LabelLocal
		}
		p.o.placeForm(langform.Declaration, symbols.LabelDeclaration, form)
		if tok.Type == symbols.DatLongRes {
			p.o.placeForm(langform.Declaration, symbols.LabelDeclaration, symbols.LabelOfRes)
		}
		if tok, err = p.next(); err != nil {
			return false, err
		}
		if tok.Type == symbols.End {
			p.o.placeForm(langform.Declaration, symbols.LabelDeclaration, symbols.LabelAlone)
			return false, nil
		}
	}

	switch {
	case tok.Type == symbols.Size:
		return false, p.data(tok, label)
	case tok.Type == symbols.File:
		return false, p.file(label)
	case tok.Type == symbols.AsmDir:
		return false, p.directive(tok, label)
	case tok.Type == symbols.AsmCond:
		return false, p.condition(tok, label)
	case isInstruction(tok):
		return false, p.instruction(tok, label, symbols.CondAlways)
	case tok.Type == symbols.Block:
		p.backup()
		return true, nil
	}
	return false, p.fail(errtext.ExpectedUniqueDatName)
}

// localLabel reads a local label, a name after a colon, when tok is the
// colon, and returns the element it stands for: the symbol of the name in the
// current scope (symbols.LocalLabel), or that name undefined. An error blames
// the colon and the element after it (OpenSpin d1991aa Utilities.cpp:223-275).
func (p *datPass) localLabel(tok token.Token) (token.Token, bool, *token.Error) {
	if tok.Type != symbols.Colon {
		return tok, false, nil
	}
	colon := p.start
	name, err := p.next()
	if err != nil {
		return tok, false, err
	}
	p.start = colon
	if !isName(name) {
		return tok, false, p.fail(errtext.ExpectedLocalSymbol)
	}
	p.o.noteUse(p.last(), useNone)
	if len(name.Name) > symbols.MaxLocalName {
		return tok, false, p.fail(errtext.SymbolTooLong)
	}
	label := symbols.LocalLabel(name.Name, p.scope)
	name.Entry = symbols.Entry{Name: label}
	if e, ok := p.syms.Find(label); ok {
		name.Entry = e
	}
	return name, true, nil
}

// nextScope opens the scope of local labels of a label that is not local. A
// pass has 32^2 = 1024 scopes, the first before any label.
func (p *datPass) nextScope() *token.Error {
	scope, ok := nextScope(p.scope)
	if !ok {
		return p.fail(errtext.TooManyDatSymbols)
	}
	p.scope = scope
	return nil
}

// nextScope returns the scope after scope, counting each of its two digits,
// the low bytes, from 0 to 31 and carrying into the next, and false when both
// carry out.
func nextScope(scope uint32) (uint32, bool) {
	for shift := 0; shift < 16; shift += 8 {
		digit := (scope>>shift + 1) & 0x1F
		scope = scope&^(0xFF<<shift) | digit<<shift
		if digit != 0 {
			return scope, true
		}
	}
	return scope, false
}

// isDatSymbol reports whether typ is the type of a DAT label.
func isDatSymbol(typ symbols.Type) bool {
	return symbols.DatByte <= typ && typ <= symbols.DatLongRes
}

// isInstruction reports whether tok is a PASM instruction: one of PASM alone,
// one of both Spin and PASM, or the operator AND or OR.
func isInstruction(tok token.Token) bool {
	return tok.Type == symbols.AsmInst || tok.HasAsm()
}

// defineLabel defines the label name at the next byte of the image and of the
// cog: a long on a RES line, and otherwise of the size size.
func (p *datPass) defineLabel(name string, res bool, size int32) {
	typ := symbols.DatLong
	switch {
	case res:
		typ = symbols.DatLongRes
	case size == symbols.SizeByte:
		typ = symbols.DatByte
	case size == symbols.SizeWord:
		typ = symbols.DatWord
	}
	p.o.Record.datLabel(name)
	p.now.defined = true
	if p.addrUnknown {
		if p.unreliable == nil {
			p.unreliable = make(map[string]struct{})
		}
		p.unreliable[name] = struct{}{}
	}
	if !p.final {
		p.o.Info.Add(listing.Info{Kind: listing.DatSymbol})
		p.o.Names.Labels = append(p.o.Names.Labels, DatLabel{
			Name: name, Type: typ, Offset: p.o.Image.Len(), Cog: int(p.cog >> 2), Org: p.orged, Orgx: p.orgx,
		})
	}
	p.syms.Add(name, typ, int32(p.o.Image.Len()), p.cog)
}

// align writes zeros up to the next multiple of the size size in the image,
// then defines the line's label, if it has one, there.
func (p *datPass) align(label string, res bool, size int32) *token.Error {
	mask := 1<<size - 1
	for p.o.Image.Len()&mask != 0 {
		if err := p.put(0); err != nil {
			return err
		}
	}
	if label != "" {
		p.defineLabel(label, res, size)
	}
	return nil
}

// put writes the byte c, which advances the cog address unless in ORGX mode.
func (p *datPass) put(c byte) *token.Error {
	if err := p.o.Image.put(c); err != nil {
		return p.fail(p.o.Image.tooBig())
	}
	if !p.orgx {
		p.cog++
	}
	return nil
}

// enter writes the low bytes of v, of the size size, count times, low byte
// first. A count of 0 or less writes nothing.
func (p *datPass) enter(v uint32, count int32, size int32) *token.Error {
	n := 1 << size
	for range max(count, 0) {
		for i := range n {
			if err := p.put(byte(v >> (8 * i))); err != nil {
				return err
			}
		}
	}
	return nil
}

// operand returns the options that resolve a DAT operand: one where "$", the
// registers and the DAT labels are values.
func (p *datPass) operand(mustResolve, integer bool) expr.Options {
	return expr.Options{
		MustResolve: mustResolve,
		Integer:     integer,
		Operand:     &expr.Operand{Org: p.cog, LocalCounter: p.scope},
	}
}

// data assembles a BYTE, WORD or LONG line whose size is tok: a list of
// items, each a value, an optional count in brackets, and an optional size
// before it, which may be larger than the line's and holds for the items after
// it too (OpenSpin d1991aa CompileDatBlocks.cpp:119-203). A value is cut to
// its size; a float is allowed only as a long.
func (p *datPass) data(tok token.Token, label string) *token.Error {
	p.size = tok.Value & 0xFF
	size := p.size
	record := func(form string) { p.o.placeForm(langform.Keyword, symbols.SizeNames[size], form) }
	before := p.o.Image.Len()
	if err := p.align(label, false, p.size); err != nil {
		return err
	}
	if p.o.Image.Len() > before {
		record(symbols.DataPadded)
	}
	tok, err := p.next()
	if err != nil {
		return err
	}
	if tok.Type == symbols.End {
		record(symbols.DataNone)
		return nil
	}
	for {
		if tok.Type == symbols.Size {
			if size = tok.Value & 0xFF; size < p.size {
				return p.fail(errtext.SizeOverrideLarger)
			}
			record(symbols.DataOverride)
		} else {
			p.backup()
		}
		v, err := p.value(p.operand(p.final, size != symbols.SizeLong))
		if err != nil {
			return err
		}
		count := int32(1)
		if p.check(symbols.LeftB) {
			n, err := p.value(p.operand(true, true))
			if err != nil {
				return err
			}
			if err := p.expect(symbols.RightB, errtext.ExpectedRightBracket); err != nil {
				return err
			}
			count = n.Value
			record(symbols.DataCount)
		}
		record(symbols.DataValue)
		if v.Float {
			record(symbols.DataFloat)
		}
		if err := p.enter(uint32(v.Value), count, size); err != nil {
			return err
		}
		more, err := p.commaOrEnd()
		if err != nil || !more {
			return err
		}
		if tok, err = p.next(); err != nil {
			return err
		}
		if tok.EOF {
			return nil
		}
	}
}

// file assembles a FILE line: the bytes of the named file, where the image
// is, with no alignment. Its label is a byte's (OpenSpin d1991aa
// CompileDatBlocks.cpp:205-245).
func (p *datPass) file(label string) *token.Error {
	p.size = symbols.SizeByte
	if label != "" {
		p.defineLabel(label, false, symbols.SizeByte)
	}
	name, err := fileName(p.reader)
	if err != nil {
		return err
	}
	var data []byte
	found := false
	if p.o.Files != nil {
		data, found = p.o.Files(name)
	}
	if !found {
		// The loader has read every file the names of the FILE lines name
		// before the DAT blocks are assembled.
		return p.fail(errtext.DatFileNotFound)
	}
	for _, c := range data {
		if err := p.put(c); err != nil {
			return err
		}
	}
	return p.expect(symbols.End, errtext.ExpectedEnd)
}
