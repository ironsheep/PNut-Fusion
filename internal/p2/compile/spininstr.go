package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
)

// compileInstruction compiles the statement the current token starts.
func (o *object) compileInstruction() error {
	c := o.cur
	t := c.cur
	switch t.Type {
	case spin2.TypeBack:
		return o.ctTry(resultsNone, spin2.BcDropTrap)
	case spin2.TypeObj:
		return o.ctObjPub(resultsNone, spin2.BcDrop)
	case spin2.TypeMethod:
		return o.ctMethod(resultsNone, spin2.BcDrop)
	case spin2.TypeINextQuit:
		return o.ciNextQuit()
	case spin2.TypeIReturn:
		return o.ciReturn()
	case spin2.TypeIAbort:
		return o.ciAbort()
	case spin2.TypeICogspin:
		return o.ctCogspinTaskspin(spin2.BcCoginit, false)
	case spin2.TypeITaskspin:
		return o.ctCogspinTaskspin(spin2.BcTaskspin, false)
	case spin2.TypeDebug:
		return o.ciDebug()
	case spin2.TypeIFlex:
		info := symbols.UnpackFlex(t.Bits())
		if info.Results > 0 {
			return errtext.InstructionReturnsResults
		}
		if err := o.compileFlexByteCode(info.ByteCode); err != nil {
			return err
		}
		if info.ByteCode == spin2.BcCoginit {
			o.image.emitted(formKey(langform.Method, "COGINIT", symbols.AsStatement))
		}
		return nil
	case spin2.TypeAsmDir:
		switch spin2.Directive(t.Value) {
		case spin2.DirOrg:
			return o.compileOrg()
		case spin2.DirOrgh:
			return o.compileOrgh()
		}
	case spin2.TypeInc:
		return o.compileVarPre(spin2.BcVarInc)
	case spin2.TypeDec:
		return o.compileVarPre(spin2.BcVarDec)
	case spin2.TypeRnd:
		return o.compileVarPre(spin2.BcVarRnd)
	}

	subToNeg(&c.cur)
	fsubToFneg(&c.cur)
	if op, ok := operatorOf(c.cur); ok && op.Unary {
		return o.ciUnary(op)
	}
	start := c.mark() - 1
	if c.cur.Type == spin2.TypeUnder {
		c.back()
		if _, _, err := o.checkWriteSkip(); err != nil {
			return err
		}
		if err := c.expect(spin2.TypeComma, errtext.ExpectedComma); err != nil {
			return err
		}
		return o.compileVarMultiple(start)
	}
	v, ok, err := o.checkVariable()
	if err != nil {
		return err
	}
	if !ok {
		return o.unknownTerm(errtext.ExpectedInstructionOrVariable)
	}
	next, err := o.getObj()
	if err != nil {
		return err
	}
	op, isOp := operatorOf(next)
	switch {
	case next.Type == spin2.TypeComma:
		return o.compileVarMultiple(start)
	case isStruct(v.typ) && !v.structBWL:
		switch next.Type {
		case spin2.TypeAssign:
			if v.structSize <= 15*4 {
				return o.compileVarMultiple(start)
			}
			return o.compileStructCopy(spin2.BcBytemove, v)
		case spin2.TypeSwap:
			return o.compileStructCopy(spin2.BcByteswap, v)
		case spin2.TypeTil:
			return o.compileStructFill(spin2.BcConN1_14+1, v)
		case spin2.TypeTiltil:
			return o.compileStructFill(spin2.BcConN1_14, v)
		}
		return errtext.ExpectedStructOperator
	case next.Type == spin2.TypeAssign:
		return o.compileVarMultiple(start)
	case next.Type == spin2.TypeLeft:
		return o.ctMethodPtr(start, resultsNone, spin2.BcDrop)
	case next.Type == spin2.TypeInc:
		return o.compileVarPost(v, spin2.BcVarInc)
	case next.Type == spin2.TypeDec:
		return o.compileVarPost(v, spin2.BcVarDec)
	case isOp && op.Op == spin2.OpLognot:
		return o.compileVarPost(v, spin2.BcVarLognot)
	case isOp && op.Op == spin2.OpBitnot:
		return o.compileVarPost(v, spin2.BcVarBitnot)
	case next.Type == spin2.TypeTil:
		return o.compileVarClearSetInst(v, false)
	case next.Type == spin2.TypeTiltil:
		return o.compileVarClearSetInst(v, true)
	case isOp && op.Binary && c.peek() == spin2.TypeEqual:
		if !op.Assign {
			return errtext.NotAssignableBinary
		}
		c.get()
		if err := o.compileExpression(); err != nil {
			return err
		}
		return o.compileVarPost(v, op.ByteCode-spin2.BcLognot+spin2.BcLognotWrite)
	}
	c.back()
	return errtext.VariableNeedsOperator
}

// checkWriteSkip reads _ or _[count], a place in a multiple assignment
// whose values are dropped, and returns the longs it drops.
func (o *object) checkWriteSkip() (bool, int, error) {
	c := o.cur
	if !c.accept(spin2.TypeUnder) {
		return false, 1, nil
	}
	if !c.accept(spin2.TypeLeftb) {
		return true, 1, nil
	}
	if _, err := o.getObj(); err != nil {
		return true, 0, err
	}
	var n int
	if c.cur.Type == spin2.TypeConInt {
		n = int(int32(c.cur.Bits()))
		if n < 1 || n > 15 {
			return true, 0, errtext.SkipCount
		}
	} else {
		c.back()
		size, err := o.getStructAndSize()
		if err != nil {
			return true, 0, err
		}
		if err := checkStructStackFit(size); err != nil {
			return true, 0, err
		}
		n = int(size+3) >> 2
	}
	return true, n, c.expect(spin2.TypeRightb, errtext.ExpectedRightBrack)
}

// compileVarMultiple compiles var, ... := value, ...: the values, then a
// write of each variable, last first. A _ drops its values.
func (o *object) compileVarMultiple(start int) error {
	c := o.cur
	c.reset(start)
	var marks []int
	longs := 0
	for {
		marks = append(marks, c.mark())
		skip, n, err := o.checkWriteSkip()
		if err != nil {
			return err
		}
		if !skip {
			v, err := o.getVariable()
			if err != nil {
				return err
			}
			n = 1
			if isStruct(v.typ) && !v.structBWL {
				if err := checkStructStackFit(v.structSize); err != nil {
					return err
				}
				n = int(v.structSize+3) >> 2
			}
		}
		longs += n
		if !c.accept(spin2.TypeComma) {
			break
		}
	}
	if err := c.expect(spin2.TypeAssign, errtext.ExpectedAssign); err != nil {
		return err
	}
	if err := o.compileParametersNoParens(longs); err != nil {
		return err
	}
	end := c.mark()
	for i := len(marks) - 1; i >= 0; i-- {
		c.reset(marks[i])
		skip, n, err := o.checkWriteSkip()
		if err != nil {
			return err
		}
		switch {
		case !skip:
			if err := o.compileVarWrite(); err != nil {
				return err
			}
		case n == 1:
			o.emit(spin2.BcPop)
			o.image.emitted(formKey(langform.Keyword, "_", symbols.SkipOne))
		default:
			o.emit(spin2.BcPopRfvar)
			o.emitRfvar(uint32(n-1) << 2)
			o.image.emitted(formKey(langform.Keyword, "_", symbols.SkipSeveral))
		}
	}
	c.reset(end)
	form := symbols.AsStatement
	if len(marks) > 1 {
		form = symbols.AssignSeveral
	}
	o.image.emitted(formKey(langform.Operator, ":=", form))
	return nil
}

// compileOrg compiles an inline ORG block: ORG {start{, limit}}, the PASM2
// lines, END. The code is loaded into cog registers from start and run.
func (o *object) compileOrg() error {
	c := o.cur
	var origin uint32
	limit := uint32(inlineOrgLimit)
	form := symbols.InlineAlone
	if !c.accept(spin2.TypeEnd) {
		form = symbols.InlineAddress
		v, err := o.getValue(exprInt, resolveMust)
		if err != nil {
			return err
		}
		if !v.resolved {
			// The addresses of the block's lines depend on where it starts.
			return unknownValue
		}
		if v.v > inlineOrgLimit {
			return errtext.InlineOrgStart
		}
		origin = v.v
		if c.accept(spin2.TypeComma) {
			v, err := o.getValue(exprInt, resolveMust)
			if err != nil {
				return err
			}
			if !v.resolved {
				return unknownValue
			}
			if v.v > inlineOrgLimit {
				return errtext.InlineOrgLimit
			}
			limit = v.v
			form = symbols.InlineLimit
		}
		if err := c.expect(spin2.TypeEnd, errtext.ExpectedEndOfLine); err != nil {
			return err
		}
	}
	o.emit(spin2.BcHubBytecode)
	o.emit(spin2.BcOrg)
	o.image.putAll([]byte{byte(origin), byte(origin >> 8), 0, 0})
	patch := o.image.offset()
	o.s.loc.hubMode = false
	o.memo.taint++
	if err := o.compileInline(origin<<2, limit<<2); err != nil {
		return err
	}
	longs, err := o.padInline(patch, errtext.InlineEmptyOrg)
	if err != nil {
		return err
	}
	o.image.replaceWord(patch-2, uint16(longs-1))
	o.image.emitted(formKey(langform.Directive, "ORG", form))
	return nil
}

// compileOrgh compiles an inline ORGH block, which runs from hub RAM.
func (o *object) compileOrgh() error {
	if err := o.cur.expect(spin2.TypeEnd, errtext.ExpectedEndOfLine); err != nil {
		return err
	}
	o.emit(spin2.BcHubBytecode)
	o.emit(spin2.BcOrgh)
	o.image.putAll([]byte{0, 0})
	patch := o.image.offset()
	o.s.loc.hubMode = true
	o.memo.taint++
	if err := o.compileInline(0, 0x1F8<<2); err != nil {
		return err
	}
	longs, err := o.padInline(patch, errtext.InlineEmptyOrgh)
	if err != nil {
		return err
	}
	if longs > 0xFFFF {
		return errtext.InlineOrghTooBig
	}
	o.image.replaceWord(patch-2, uint16(longs))
	o.image.emitted(formKey(langform.Directive, "ORGH", symbols.InlineAlone))
	return nil
}

// padInline pads an inline block to a long from its start, and returns
// its length in longs.
func (o *object) padInline(start int, empty errtext.Error) (int, error) {
	for (o.image.offset()^start)&3 != 0 {
		o.image.put(0)
	}
	longs := (o.image.offset() - start) >> 2
	if longs == 0 {
		return 0, empty
	}
	return longs, nil
}

// compileInline assembles an inline block's lines in two passes, as the DAT
// blocks are, with its cog code from cogOrg below cogLimit. Its labels are
// its own, and are forgotten after it.
func (o *object) compileInline(cogOrg, cogLimit uint32) error {
	at := datStart{imageOffset: o.image.offset(), asmLocal: o.asmLocal}
	start := o.cur.mark()
	for pass := range 2 {
		o.image.setOffset(at.imageOffset)
		o.cur.reset(start)
		d := newInlinePass(&o.s.loc, pass, at, cogOrg, cogLimit)
		o.dat = d
		if err := o.datBlocks(d); err != nil {
			return err
		}
		o.asmLocal = d.asmLocal
	}
	o.dat = nil
	// The block's lines recorded their own names.
	o.noteUse(start, o.cur.mark(), useNone)
	o.inline = symbols.NewTable[symbol](&o.s.seq)
	return nil
}

// ciNextQuit compiles NEXT or QUIT, with an optional level: the pops of
// the blocks it leaves, and the branch to the REPEAT's next or quit label.
func (o *object) ciNextQuit() error {
	c := o.cur
	quit := c.cur.Value == 1
	levels := 0
	if c.peek() != spin2.TypeEnd {
		v, err := o.getValue(exprInt, resolveMust)
		if err != nil {
			return err
		}
		if !v.resolved {
			// How many blocks the statement leaves is not known.
			return unknownValue
		}
		if n := int32(v.v); n < 1 || n > 15 {
			return errtext.NextQuitLevel
		}
		levels = int(v.v)
	}
	level := o.blocks.top()
	pops := 0
	bc := spin2.BcJmp
	for {
		if level < 0 {
			return errtext.NextQuitNotNested
		}
		bc = spin2.BcJmp
		kind := o.blocks.kindAt(level)
		done := false
		switch kind {
		case spin2.TypeRepeat:
			done = levels == 0
		case spin2.TypeRepeatVar, spin2.TypeRepeatCountVar:
			if quit || levels > 0 {
				pops += 16
			}
			done = levels == 0
		case spin2.TypeRepeatCount:
			if levels > 0 {
				pops += 4
			} else {
				if quit {
					bc = spin2.BcJnz
				}
				done = true
			}
		case spin2.TypeCase:
			pops += 8
		case spin2.TypeCaseFast:
			pops += 4
		case spin2.TypeIf:
		default:
			return errtext.InternalNextQuit
		}
		if done {
			break
		}
		switch kind {
		case spin2.TypeRepeat, spin2.TypeRepeatVar, spin2.TypeRepeatCountVar, spin2.TypeRepeatCount:
			levels--
		}
		level--
	}
	switch {
	case pops == 4:
		o.emit(spin2.BcPop)
	case pops > 4:
		o.emit(spin2.BcPopRfvar)
		o.emitRfvar(uint32(pops - 4))
	}
	slot := repeatNext
	if quit {
		slot = repeatQuit
	} else {
		bc = spin2.BcJmp
	}
	addr := o.blocks.readAt(level, slot)
	o.noteLabel(level, slot, addr)
	o.compileBranch(bc, addr)
	o.emittedNextQuit(quit, level)
	return nil
}

// emittedNextQuit records the forms of a NEXT, or a QUIT, of the REPEAT at
// level: that REPEAT's kind, and the kind of each block it leaves inside it.
func (o *object) emittedNextQuit(quit bool, level int) {
	if o.image.forms == nil {
		return
	}
	name := "NEXT"
	if quit {
		name = "QUIT"
	}
	for l := o.blocks.top(); l > level; l-- {
		o.emittedStatement(name, symbols.LoopThroughForm(o.blocks.kindAt(l)))
	}
	o.emittedStatement(name, symbols.LoopOfForm(o.blocks.kindAt(level)))
}

// ciReturn compiles RETURN, with the method's results when it has values.
func (o *object) ciReturn() error {
	if o.cur.peek() == spin2.TypeEnd {
		o.emit(spin2.BcReturnResults)
		o.emittedStatement("RETURN", symbols.NoValue)
		return nil
	}
	if o.results == 0 {
		return errtext.ExpectedEndOfLine280
	}
	if err := o.compileParametersNoParens(o.results); err != nil {
		return err
	}
	o.emit(spin2.BcReturnArgs)
	o.emittedStatement("RETURN", symbols.WithValue)
	return nil
}

// ciAbort compiles ABORT, with a value or without.
func (o *object) ciAbort() error {
	if o.cur.peek() == spin2.TypeEnd {
		o.emit(spin2.BcAbort0)
		o.emittedStatement("ABORT", symbols.NoValue)
		return nil
	}
	if err := o.compileExpression(); err != nil {
		return err
	}
	o.emit(spin2.BcAbortArg)
	o.emittedStatement("ABORT", symbols.WithValue)
	return nil
}

// ciSend compiles SEND(...): runs of two or more byte constants as one
// bytecode, and each other value, or method called for its side effect.
func (o *object) ciSend() error {
	c := o.cur
	emitted := func(form string) { o.image.emitted(formKey(langform.Variable, "SEND", form)) }
	if err := c.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	if c.accept(spin2.TypeRight) {
		return errtext.ExpectedSendData
	}
	for {
		mark := c.mark()
		count := 0
		for {
			t, err := o.getObj()
			if err != nil {
				return err
			}
			if t.Type != spin2.TypeConInt || int64(int32(t.Bits())) < 0 || t.Bits() > 255 {
				break
			}
			count++
			if !c.accept(spin2.TypeComma) {
				break
			}
		}
		c.reset(mark)
		if count >= 2 {
			o.emit(spin2.BcCallSendBytes)
			o.emitRfvar(uint32(count))
			for ; count > 0; count-- {
				t, err := o.getObj()
				if err != nil {
					return err
				}
				o.image.put(byte(t.Value))
				if count != 1 {
					if err := c.expect(spin2.TypeComma, errtext.ExpectedComma); err != nil {
						return err
					}
				}
			}
			emitted(symbols.SendBytes)
		} else {
			pushed, err := o.compileParameterSend()
			if err != nil {
				return err
			}
			if pushed {
				o.emit(spin2.BcCallSend)
				emitted(symbols.SendValue)
			} else {
				emitted(symbols.SendMethod)
			}
		}
		more, err := o.commaOrRightParen()
		if err != nil {
			return err
		}
		if !more {
			return nil
		}
	}
}

// compileParameterSend compiles one value of SEND, and reports whether it
// left a value to send: a method that returns none is just called.
func (o *object) compileParameterSend() (bool, error) {
	c := o.cur
	mark := c.mark()
	t := c.get()
	expression := func() (bool, error) {
		c.reset(mark)
		return true, o.compileExpression()
	}
	switch t.Type {
	case spin2.TypeObj:
		if _, err := o.checkIndex(); err != nil {
			return false, err
		}
		if err := c.expect(spin2.TypeDot, errtext.ExpectedDot); err != nil {
			return false, err
		}
		typ, val, err := o.objMember(t)
		if err != nil {
			return false, err
		}
		c.reset(mark)
		if typ == spin2.TypeObjPub {
			switch n := val >> 20 & 0xF; {
			case wildMethod(val):
				// A method of a child that is not there gives the one value sent.
			case n > 1:
				return false, errtext.SendMultiple590
			case n == 0:
				if _, err := o.getObj(); err != nil {
					return false, err
				}
				return false, o.ctObjPub(resultsNone, spin2.BcDrop)
			}
		}
		return expression()
	case spin2.TypeMethod:
		switch n := t.Bits() >> 20 & 0xF; {
		case wildMethod(t.Bits()):
			// A method whose header failed gives the one value sent.
			return expression()
		case n > 1:
			return false, errtext.SendMultiple591
		case n == 1:
			return expression()
		}
		c.reset(mark)
		c.get()
		return false, o.ctMethod(resultsNone, spin2.BcDrop)
	}
	isMethod, n, err := o.checkVariableMethod()
	if err != nil {
		return false, err
	}
	c.reset(mark)
	if isMethod {
		switch {
		case n > 1:
			return false, errtext.SendMultiple592
		case n == 0:
			c.get()
			return false, o.ctMethodPtr(mark, resultsNone, spin2.BcDrop)
		}
	}
	return expression()
}

// ciUnary compiles a unary operator's assignment, op= var.
func (o *object) ciUnary(op symbols.OpInfo) error {
	if !op.Assign {
		return errtext.NotAssignableUnaryInst
	}
	if err := o.cur.expect(spin2.TypeEqual, errtext.ExpectedEqual); err != nil {
		return err
	}
	return o.compileVarPre(op.ByteCode - spin2.BcLognot + spin2.BcLognotWrite)
}
