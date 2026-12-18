package compile

import (
	"encoding/binary"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/listing"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// Limits of an object's methods and of a method's locals.
const (
	subsLimit         = 1024
	methodLocalsLimit = 0x10000 + methodParamsLimit*4 + methodResultsLimit*4
	inlineOrgLimit    = 0x120
)

// pubExport is a PUB method in the object's interface.
type pubExport struct {
	name            string
	params, results int
}

// methodTable enters the object's methods: a long each in the method
// table, PUB methods first, and a symbol each, which numbers the method by
// its long. The table ends with a long that the method compile fills in.
func (o *object) methodTable() error {
	start := o.image.offset() >> 2
	found, err := o.methodIDs(spin2.BlockPub, start)
	if err != nil {
		return err
	}
	if !found {
		return errtext.NoPubOrDat
	}
	if _, err := o.methodIDs(spin2.BlockPri, start); err != nil {
		return err
	}
	o.image.beginOther(linetable.MethodTableEnd)
	o.putLong(0)
	o.image.endLine()
	return nil
}

// methodIDs enters the methods of the PUB or PRI blocks.
//
// In a compile that goes on past its errors, a header that fails is reported,
// and its method's body is not compiled. The method is entered all the same,
// so its calls are not reported: with its counts, when the header failed in
// its locals, after they were read; otherwise as a method that takes the
// parameters it is given and gives the results its use needs (anyParams). A
// header whose name is taken enters nothing.
func (o *object) methodIDs(kind spin2.Block, start int) (bool, error) {
	c := o.cur
	c.reset(0)
	found := false
	for {
		more, err := o.nextBlock(kind)
		if err != nil || !more {
			return found, err
		}
		t, err := o.getObj()
		if err != nil {
			return found, err
		}
		name := t.Name
		at := c.mark() - 1
		// A removed method is not entered: its name is free, and the methods
		// after it are numbered as if it were not there.
		if drop, err := o.dropsMethod(name); err != nil || drop {
			if err != nil {
				return found, err
			}
			continue
		}
		if o.taken(t) {
			if err := o.headerFailed(errtext.ExpectedUniqueMethodName, at, at); err != nil {
				return found, err
			}
			continue
		}
		var sig signature
		if err := o.methodSignatureSizes(&sig); err != nil {
			if err := o.headerFailed(err, at, o.exceptAt(err, signatureNameErrors[:]...)); err != nil {
				return found, err
			}
		}
		if !sig.counted {
			// Counts not known: its calls are not checked, and its body,
			// which would read them, is not compiled.
			sig.params, sig.results = 0, 0
			o.failedHeader(at)
		}
		index := o.image.offset() >> 2
		if index-start >= subsLimit {
			return found, errtext.SubsLimit
		}
		value := uint32(sig.params)<<24 | uint32(sig.results)<<20 | uint32(index)
		if !sig.counted {
			value = anyParams | uint32(index)
			o.markFailed(name)
		}
		o.main.Add(name, symbols.Own, symbol{Type: spin2.TypeMethod, Value: value})
		if o.rec != nil {
			o.rec.declareMethod(name, t.Pos, o.blockEnd(t.Pos.File))
		}
		o.image.beginLine(t.Pos)
		o.putLong(0x80000000 | uint32(sig.params)<<24 | uint32(sig.results)<<20)
		o.image.endLine()
		if kind == spin2.BlockPub {
			if err := o.reserveInterface(1 + len(name) + 2); err != nil {
				return found, err
			}
			o.pubs = append(o.pubs, pubExport{name: name, params: sig.params, results: sig.results})
		}
		found = true
	}
}

// signatureNameErrors are the errors of a method's header that say a name it
// declares is taken, which are found at the name.
var signatureNameErrors = [...]errtext.Error{
	errtext.ExpectedParamName220, errtext.ExpectedResultName230, errtext.ExpectedLocalName241,
	errtext.ExpectedParamName221, errtext.ExpectedResultName231, errtext.ExpectedLocalName242,
}

// headerFailed reports err, the error of the header of the method whose name
// is at name, to the compile's errors, as definitionFailed does, and notes
// that the method's body is not compiled. It returns the error the compile
// ends with, if it ends there.
func (o *object) headerFailed(err error, name, except int) error {
	if err := o.definitionFailed(err, name, except); err != nil {
		return err
	}
	o.failedHeader(name)
	return nil
}

// failedHeader notes that the body of the method whose name is at name is not
// compiled, so the object's program is not whole.
func (o *object) failedHeader(name int) {
	if o.failedHeaders == nil {
		o.failedHeaders = make(map[int]struct{})
	}
	o.failedHeaders[name] = struct{}{}
	o.gone.unlinked = true
}

// signature is what the method table takes of a method's header: the longs
// its parameters and its results take. counted is set when both are known:
// the header was read past its results, and no parameter or result has a type
// whose definition failed.
type signature struct {
	params, results int
	counted         bool
}

// methodSignatureSizes reads a method's parameters, results and locals for
// the method table: the longs its parameters and results take.
func (o *object) methodSignatureSizes(sig *signature) error {
	c := o.cur
	if err := c.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	typed := true
	if !c.accept(spin2.TypeRight) {
		for {
			n, known, err := o.signatureItem(errtext.ExpectedParamName220)
			if err != nil {
				return err
			}
			typed = typed && known
			if sig.params += n; sig.params > methodParamsLimit {
				return errtext.ParamsLimit
			}
			more, err := o.commaOrRightParen()
			if err != nil {
				return err
			}
			if !more {
				break
			}
		}
	}
	if c.accept(spin2.TypeColon) {
		for {
			n, known, err := o.signatureItem(errtext.ExpectedResultName230)
			if err != nil {
				return err
			}
			typed = typed && known
			if sig.results += n; sig.results > methodResultsLimit {
				return errtext.ResultsLimit
			}
			if !c.accept(spin2.TypeComma) {
				break
			}
		}
	}
	hasLocals, err := o.pipeOrEnd()
	if err != nil {
		return err
	}
	sig.counted = typed
	if !hasLocals {
		return nil
	}
	for {
		if _, err := o.getObj(); err != nil {
			return err
		}
		if _, ok := alignMask(c.cur); ok {
			if _, err := o.getObj(); err != nil {
				return err
			}
		}
		pointer, named := false, false
		if o.failedType() {
			named = true
		} else if c.cur.Type == spin2.TypeSize {
			if _, err := o.getObj(); err != nil {
				return err
			}
		} else if c.cur.Type == spin2.TypeConStruct {
			named = true
		} else if isPtr, err := o.checkPtr(); err != nil {
			return err
		} else if isPtr {
			pointer, named = true, true
		}
		if named {
			if _, err := o.getObj(); err != nil {
				return err
			}
		}
		if o.taken(c.cur) {
			return errtext.ExpectedLocalName241
		}
		if c.accept(spin2.TypeLeftb) {
			if pointer {
				return errtext.PointerArrayLocal
			}
			if err := o.scanToRightBracket(); err != nil {
				return err
			}
		}
		more, err := o.commaOrEnd()
		if err != nil {
			return err
		}
		if !more {
			return nil
		}
	}
}

// signatureItem reads a parameter or result for the method table, and
// returns the longs it takes; known is false for one whose type's definition
// failed, whose size is not known.
func (o *object) signatureItem(notName errtext.Error) (n int, known bool, err error) {
	c := o.cur
	if _, err := o.getObj(); err != nil {
		return 0, false, err
	}
	if o.failedType() {
		if _, err := o.getObj(); err != nil {
			return 0, false, err
		}
		if o.taken(c.cur) {
			return 0, false, notName
		}
		return 0, false, nil
	}
	n, named := 1, false
	if c.cur.Type == spin2.TypeConStruct {
		n = int(o.structSize(c.cur.Bits())+3) >> 2
		named = true
	}
	isPtr, err := o.checkPtr()
	if err != nil {
		return 0, false, err
	}
	if named || isPtr {
		if _, err := o.getObj(); err != nil {
			return 0, false, err
		}
	}
	if o.taken(c.cur) {
		return 0, false, notName
	}
	return n, true, nil
}

// checkPtr reads ^ and the type it points to, BYTE, WORD, LONG or a
// structure, if the current token is ^.
func (o *object) checkPtr() (bool, error) {
	if op, ok := operatorOf(o.cur.cur); !ok || op.Op != spin2.OpBitxor {
		return false, nil
	}
	o.noteCurrent(useNone) // not the operator
	t, err := o.getObj()
	if err != nil {
		return false, err
	}
	if t.Type != spin2.TypeSize && t.Type != spin2.TypeConStruct {
		return false, errtext.ExpectedVarPointerType
	}
	return true, nil
}

// pipeOrEnd reads the | before a method's locals, or the end of the line.
func (o *object) pipeOrEnd() (bool, error) {
	t := o.cur.get()
	if op, ok := operatorOf(t); ok && op.Op == spin2.OpBitor {
		o.noteCurrent(useNone) // not the operator
		return true, nil
	}
	if t.Type != spin2.TypeEnd {
		return false, errtext.ExpectedPipeOrEnd
	}
	return false, nil
}

// compileMethods compiles the methods, PUB then PRI, each after the code
// before it, and enters each one's offset in its method table long, and
// the end of the last in the long after the table.
func (o *object) compileMethods() error {
	lastPub, err := o.compileMethodBlocks(spin2.BlockPub)
	if err != nil {
		return err
	}
	lastPri, err := o.compileMethodBlocks(spin2.BlockPri)
	if err != nil {
		return err
	}
	last := lastPri
	if last == 0 {
		last = lastPub
	}
	at := int((last+1)&0xFFFFF) << 2
	o.image.replaceLong(at, o.image.readLong(at)|uint32(o.image.offset()))
	return nil
}

// compileMethodBlocks compiles the methods of the PUB or PRI blocks and
// returns the symbol value of the last.
func (o *object) compileMethodBlocks(kind spin2.Block) (uint32, error) {
	c := o.cur
	c.reset(0)
	var method uint32
	for {
		more, err := o.nextBlock(kind)
		if err != nil || !more {
			return method, err
		}
		t := c.get()
		if drop, err := o.dropsMethod(t.Name); err != nil || drop {
			if err != nil {
				return method, err
			}
			continue
		}
		if _, failed := o.failedHeaders[c.mark()-1]; failed {
			o.rec.passedOver(o.restOfBlock(c.mark() - 1))
			continue
		}
		method = t.Bits()
		// The search for the next method reads the blocks between, whose
		// names are no method's.
		o.rec.enter(t.Name)
		err = o.compileMethod(method)
		o.rec.enter("")
		if err != nil {
			return method, err
		}
	}
}

// blockEnd is the last line of the block the cursor is in, in file: the
// line of its last token there before the next block or the end of the
// file. It is 0 when no token of the block from the cursor on is in file.
func (o *object) blockEnd(file int) int {
	end := 0
	for _, t := range o.cur.toks[o.cur.mark():] {
		if t.Type == spin2.TypeBlock || t.Type == spin2.TypeEndFile {
			break
		}
		if t.Pos.File == file {
			end = t.Pos.Line
		}
	}
	return end
}

// compileMethod compiles one method, whose symbol value is method: its
// parameters, results and locals become its local names, and its code
// follows the count of its local longs.
//
// In a compile that goes on past its errors, a header that fails here, after
// the method was entered with its counts, is reported, and the method's body
// is not compiled.
func (o *object) compileMethod(method uint32) error {
	at := o.cur.mark() - 1
	o.local = symbols.NewTable[symbol](&o.s.seq)
	defer func() {
		o.local = symbols.NewTable[symbol](&o.s.seq)
		clear(o.gone.locals)
	}()
	offset, localsStart, err := o.methodNames()
	if err != nil {
		if err := o.definitionFailed(err, at, o.exceptAt(err, signatureNameErrors[:]...)); err != nil {
			return err
		}
		o.gone.unlinked = true
		o.rec.passedOver(o.restOfBlock(at))
		return nil
	}
	return o.compileMethodBody(method, at, offset, localsStart)
}

// restOfBlock is the tokens of the block from the token at index from, up to
// the next block or the end of the file.
func (o *object) restOfBlock(from int) []token.Token {
	toks := o.cur.toks
	end := from
	for end < len(toks) && toks[end].Type != spin2.TypeBlock && toks[end].Type != spin2.TypeEndFile {
		end++
	}
	return toks[from:end]
}

// methodNames reads a method's header, whose name is the current token, and
// defines its parameters, results and locals. It returns the bytes they take,
// and where the locals start.
func (o *object) methodNames() (offset, localsStart uint32, err error) {
	c := o.cur
	if err := c.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return 0, 0, err
	}
	if !c.accept(spin2.TypeRight) {
		for {
			if err := o.methodParam(&offset, symbols.ParameterDeclaration, errtext.ExpectedParamName221); err != nil {
				return 0, 0, err
			}
			more, err := o.commaOrRightParen()
			if err != nil {
				return 0, 0, err
			}
			if !more {
				break
			}
		}
	}
	if c.accept(spin2.TypeColon) {
		for {
			if err := o.methodParam(&offset, symbols.ResultDeclaration, errtext.ExpectedResultName231); err != nil {
				return 0, 0, err
			}
			if !c.accept(spin2.TypeComma) {
				break
			}
		}
	}
	localsStart = offset
	hasLocals, err := o.pipeOrEnd()
	if err != nil {
		return 0, 0, err
	}
	for hasLocals {
		if err := o.methodLocal(&offset); err != nil {
			return 0, 0, err
		}
		if hasLocals, err = o.commaOrEnd(); err != nil {
			return 0, 0, err
		}
	}
	return offset, localsStart, nil
}

// compileMethodBody compiles the code of the method whose symbol value is
// method and whose name is the token at index name, after its header: the count
// of its local longs, past localsStart to offset, then its statements.
func (o *object) compileMethodBody(method uint32, name int, offset, localsStart uint32) error {
	at := int(method&0xFFFFF) << 2
	o.image.replaceLong(at, o.image.readLong(at)|uint32(o.image.offset()))
	o.image.beginLine(o.cur.toks[name].Pos)
	o.emitRfvar((offset - localsStart + 3) >> 2)
	o.recordNames(name, o.cur.mark())
	o.image.endLine()
	o.results = int(method>>20) & 0xF
	return o.compileTopBlock()
}

// methodParam reads a parameter or result, whichever kind says, and defines it
// at offset, which it moves past it.
func (o *object) methodParam(offset *uint32, kind string, notName errtext.Error) error {
	c := o.cur
	if _, err := o.getObj(); err != nil {
		return err
	}
	size, typ, id, named := uint32(4), spin2.TypeLocLong, uint32(0), false
	if c.cur.Type == spin2.TypeConStruct {
		id = c.cur.Bits()
		size = (o.structSize(id) + 3) >> 2 << 2
		typ, named = spin2.TypeLocStruct, true
	}
	isPtr, err := o.checkPtr()
	if err != nil {
		return err
	}
	if isPtr {
		typ, id = o.pointerType(id)
		named = true
	}
	if named {
		if _, err := o.getObj(); err != nil {
			return err
		}
	}
	if c.cur.Type != spin2.TypeUndefined {
		return notName
	}
	o.defineLocal(c.cur.Name, symbol{Type: typ, Value: id<<20 | *offset})
	o.declareTyped(kind, typ, named)
	*offset += size
	return nil
}

// declareTyped records the declaration of a method's variable of the type typ,
// which it names or, when named is false, leaves out.
func (o *object) declareTyped(kind string, typ spin2.ElementType, named bool) {
	form := symbols.TypeNone
	if named {
		form = symbols.VariableTypeForm(typ)
	}
	o.declareForm(kind, form)
}

// pointerType is the local type of a pointer to what the current token
// names, and the structure id it points to.
func (o *object) pointerType(id uint32) (spin2.ElementType, uint32) {
	if t := o.cur.cur; t.Type == spin2.TypeSize {
		return spin2.TypeLocBytePtr + spin2.ElementType(t.Value), id
	}
	return spin2.TypeLocStructPtr, o.cur.cur.Bits()
}

// methodLocal reads a local variable and defines it at offset, which it
// moves past it: an alignment, a size, a structure or a pointer, a name,
// and a count.
func (o *object) methodLocal(offset *uint32) error {
	c := o.cur
	if _, err := o.getObj(); err != nil {
		return err
	}
	if mask, ok := alignMask(c.cur); ok {
		if *offset&uint32(mask) != 0 {
			*offset = (*offset | uint32(mask)) + 1
			o.image.forms.Declare(formKey(langform.Directive, c.cur.Name, symbols.PaddedLocal))
		}
		if _, err := o.getObj(); err != nil {
			return err
		}
	}
	if o.failedType() {
		// A local whose type's definition failed: its uses are unknown and
		// silent, and it takes no room.
		if _, err := o.getObj(); err != nil {
			return err
		}
		o.markFailedLocal(c.cur.Name)
		if c.accept(spin2.TypeLeftb) {
			return o.scanToRightBracket()
		}
		return nil
	}
	size, typ, id, named := uint32(4), spin2.TypeLocLong, uint32(0), false
	if c.cur.Type == spin2.TypeSize {
		size = 1 << c.cur.Bits()
		typ = spin2.TypeLocByte + spin2.ElementType(c.cur.Value)
		named = true
	}
	if c.cur.Type == spin2.TypeConStruct {
		id = c.cur.Bits()
		size = o.structSize(id)
		typ, named = spin2.TypeLocStruct, true
	}
	isPtr, err := o.checkPtr()
	if err != nil {
		return err
	}
	if isPtr {
		typ, id = o.pointerType(id)
		named = true
	}
	if named {
		if _, err := o.getObj(); err != nil {
			return err
		}
	}
	if c.cur.Type != spin2.TypeUndefined {
		return errtext.ExpectedLocalName242
	}
	o.defineLocal(c.cur.Name, symbol{Type: typ, Value: id<<20 | *offset})
	o.declareTyped(symbols.LocalDeclaration, typ, named)
	count := uint32(1)
	if c.accept(spin2.TypeLeftb) {
		o.declareForm(symbols.LocalDeclaration, symbols.WithCount)
		v, err := o.getValue(exprInt, resolveMust)
		if err != nil {
			return err
		}
		count = v.v
		if err := c.expect(spin2.TypeRightb, errtext.ExpectedRightBrack); err != nil {
			return err
		}
	}
	total := uint64(*offset) + uint64(size)*uint64(count)
	if total > methodLocalsLimit {
		return errtext.LocalsLimit
	}
	*offset = uint32(total)
	return nil
}

// defineLocal defines a method's local name, which the listing shows.
func (o *object) defineLocal(name string, sym symbol) {
	o.local.Add(name, symbols.Own, sym)
	o.listLocal(name, sym)
}

// listLocal records a name of a method or of an inline block for the
// listing, which shows every one entered, even under a name met before.
func (o *object) listLocal(name string, sym symbol) {
	o.listingLocal = append(o.listingLocal, listedSymbol{
		seq: o.s.seq.Next(),
		sym: listing.Symbol{Type: sym.Type, Value: sym.Value, Name: name},
	})
}

// listedSymbol is a symbol the listing shows, and when it was entered.
type listedSymbol struct {
	seq uint64
	sym listing.Symbol
}

// compileTopBlock compiles a method's statements and its closing return.
func (o *object) compileTopBlock() error {
	o.blocks.reset()
	o.memo.clear()
	o.scopeColumn = 0
	if err := o.compileBlock(0); err != nil {
		return err
	}
	o.image.beginOther(linetable.MethodReturn)
	o.emit(spin2.BcReturnResults)
	o.image.endLine()
	return nil
}

// putLong appends a long to the image.
func (o *object) putLong(v uint32) {
	o.image.putAll(binary.LittleEndian.AppendUint32(nil, v))
}
