package compile

import (
	"encoding/binary"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// results is how many results a call compiled as a term must give.
type results uint8

const (
	resultsNone      results = iota // a statement: the results are dropped
	resultsOne                      // an expression term
	resultsOneOrMore                // a parameter, which may take several
)

// compileExpression compiles an expression: as a constant when it folds to
// one, else as the bytecode of its terms and operators.
func (o *object) compileExpression() error {
	v, ok, err := o.compileExpressionCheckCon()
	if err == nil && ok {
		o.compileConstant(v)
	}
	return err
}

// compileExpressionCheckCon compiles an expression, and writes nothing for
// it when it is a constant, whose value it returns. The caller uses the value,
// so the forms the constant was folded from are recorded.
func (o *object) compileExpressionCheckCon() (uint32, bool, error) {
	v, ok, err := o.trySpin2()
	if err != nil || ok {
		return v, ok, err
	}
	return 0, false, o.compileSubExpression(symbols.LowestPrecedence)
}

// compileOutOfSequenceExpression compiles the expression at mark, leaving
// the cursor where it is.
func (o *object) compileOutOfSequenceExpression(mark int) error {
	c := o.cur
	saved := c.mark()
	c.reset(mark)
	err := o.compileExpression()
	c.reset(saved)
	return err
}

// compileSubExpression compiles the operators of precedence prec-1 and
// below and their operands; at 0, a term.
func (o *object) compileSubExpression(prec uint8) error {
	c := o.cur
	if prec == 0 {
		for {
			t, err := o.getObj()
			if err != nil {
				return err
			}
			if !isPlus(t) {
				break
			}
			o.noteCurrent(useNone)
		}
		if o.negConToCon() {
			return o.compileNegativeLiteral()
		}
		subToNeg(&c.cur)
		fsubToFneg(&c.cur)
		op, isOp := operatorOf(c.cur)
		switch {
		case c.cur.Type == spin2.TypeAtat:
			if err := o.compileSubExpression(0); err != nil {
				return err
			}
			o.emit(spin2.BcAddPbase)
		case isOp && op.Unary:
			if c.accept(spin2.TypeEqual) {
				if !op.Assign {
					return errtext.NotAssignableUnary
				}
				return o.compileVarPre(op.ByteCode - spin2.BcLognot + spin2.BcLognotWritePush)
			}
			if err := o.compileSubExpression(op.Prec); err != nil {
				return err
			}
			o.enterExpOp(op)
		case c.cur.Type == spin2.TypeLeft:
			if err := o.compileSubExpression(symbols.LowestPrecedence); err != nil {
				return err
			}
			return c.expect(spin2.TypeRight, errtext.ExpectedRightParen)
		default:
			return o.compileTerm()
		}
		return nil
	}
	level := prec - 1
	if err := o.compileSubExpression(level); err != nil {
		return err
	}
	for {
		op, isOp := operatorOf(c.get())
		switch {
		case isOp && op.Ternary:
			if level != symbols.TernaryPrecedence {
				c.back()
				return nil
			}
			if err := o.compileSubExpression(symbols.LowestPrecedence); err != nil {
				return err
			}
			if err := c.expect(spin2.TypeColon, errtext.ExpectedColon); err != nil {
				return err
			}
			if err := o.compileSubExpression(symbols.LowestPrecedence); err != nil {
				return err
			}
			o.emit(spin2.BcTernary)
			o.image.emitted(formKey(langform.Operator, "?", symbols.OpRunTime))
			return nil
		case !isOp || !op.Binary || op.Prec != level:
			c.back()
			return nil
		}
		if err := o.compileSubExpression(level); err != nil {
			return err
		}
		o.enterExpOp(op)
	}
}

// enterExpOp writes an operator's bytecode.
func (o *object) enterExpOp(op symbols.OpInfo) {
	if op.Hub {
		o.emit(spin2.BcHubBytecode)
	}
	o.emit(op.ByteCode)
	if o.image.forms != nil {
		o.image.emitted(formKey(langform.Operator, symbols.Spelling(op.Op), symbols.OpRunTime))
	}
}

// negConToCon reads a - before a literal as the literal negated, and reports
// whether there was one.
func (o *object) negConToCon() bool {
	c := o.cur
	if op, ok := operatorOf(c.cur); !ok || op.Op != spin2.OpSub {
		return false
	}
	switch t := c.get(); t.Type {
	case spin2.TypeConInt:
		c.cur.Value = int64(-t.Bits())
	case spin2.TypeConFloat:
		c.cur.Value = int64(t.Bits() ^ signBit)
	default:
		c.back()
		return false
	}
	return true
}

// compileNegativeLiteral compiles the literal that negConToCon negated.
func (o *object) compileNegativeLiteral() error {
	t := o.cur.cur
	form := symbols.NegativeIntegerRunTime
	if t.Type == spin2.TypeConFloat {
		form = symbols.NegativeFloatRunTime
	}
	o.compileConstant(t.Bits())
	o.image.emitted(formKey(langform.Literal, symbols.Negative, form))
	return nil
}

// compileTerm compiles the term the current token starts.
func (o *object) compileTerm() error {
	c := o.cur
	t := c.cur
	switch t.Type {
	case spin2.TypeConInt, spin2.TypeConFloat:
		o.compileConstant(t.Bits())
		return nil
	case spin2.TypeSizeof:
		return o.ctSizeof()
	case spin2.TypeOffsetof:
		return o.ctOffsetof()
	case spin2.TypeConstr:
		return o.compileConString()
	case spin2.TypeConlstr:
		return o.compileConLString()
	case spin2.TypeFloat:
		return o.compileConversion("FLOAT", symbols.FcFloat)
	case spin2.TypeRound:
		return o.compileConversion("ROUND", symbols.FcRound)
	case spin2.TypeTrunc:
		return o.compileConversion("TRUNC", symbols.FcTrunc)
	case spin2.TypeBack:
		return o.ctTry(resultsNone, spin2.BcDropTrapPush)
	case spin2.TypeObj:
		return o.ctObjPub(resultsOne, spin2.BcDropPush)
	case spin2.TypeMethod:
		return o.ctMethod(resultsOne, spin2.BcDropPush)
	case spin2.TypeILook:
		return o.ctLook()
	case spin2.TypeICogspin:
		return o.ctCogspinTaskspin(spin2.BcCoginitPush, false)
	case spin2.TypeITaskspin:
		return o.ctCogspinTaskspin(spin2.BcTaskspin, true)
	case spin2.TypeIFlex:
		info := symbols.UnpackFlex(t.Bits())
		if info.ByteCode == spin2.BcCoginit {
			if err := o.compileFlex(symbols.FcCoginitPush); err != nil {
				return err
			}
			o.image.emitted(formKey(langform.Method, "COGINIT", symbols.AsTerm))
			return nil
		}
		if info.Results != 1 {
			return errtext.TermSingleResult
		}
		return o.compileFlexByteCode(info.ByteCode)
	case spin2.TypeAt:
		return o.ctAt()
	case spin2.TypeUpat:
		return o.ctUpat()
	case spin2.TypeInc:
		return o.compileVarPre(spin2.BcVarPreincPush)
	case spin2.TypeDec:
		return o.compileVarPre(spin2.BcVarPredecPush)
	case spin2.TypeRnd:
		return o.compileVarPre(spin2.BcVarRndPush)
	case spin2.TypeSize:
		if c.accept(spin2.TypeLeft) {
			return o.compileConData(t.Bits())
		}
	}

	start := c.mark() - 1
	v, ok, err := o.checkVariable()
	if err != nil {
		return err
	}
	if !ok {
		return o.unknownTerm(errtext.ExpectedTerm172)
	}
	if isStruct(v.typ) && !v.structBWL {
		if v.structSize <= 4 {
			v.op = opRead
			return o.compileVar(v)
		}
		op, isOp := operatorOf(c.get())
		if !isOp || op.Op != spin2.OpE && op.Op != spin2.OpNe {
			return errtext.ExpectedEqualOrNotEqual
		}
		return o.compileStructCompare(op.Op == spin2.OpNe, v)
	}
	next := c.get()
	op, isOp := operatorOf(next)
	switch {
	case next.Type == spin2.TypeLeft:
		return o.ctMethodPtr(start, resultsOne, spin2.BcDropPush)
	case next.Type == spin2.TypeInc:
		return o.compileVarPost(v, spin2.BcVarPostincPush)
	case next.Type == spin2.TypeDec:
		return o.compileVarPost(v, spin2.BcVarPostdecPush)
	case isOp && op.Op == spin2.OpLognot:
		return o.compileVarPost(v, spin2.BcVarLognotPush)
	case isOp && op.Op == spin2.OpBitnot:
		return o.compileVarPost(v, spin2.BcVarBitnotPush)
	case next.Type == spin2.TypeBack:
		return o.compileVarExpression(v, spin2.BcVarSwap)
	case next.Type == spin2.TypeTil:
		return o.compileVarClearSetTerm(v, false)
	case next.Type == spin2.TypeTiltil:
		return o.compileVarClearSetTerm(v, true)
	case next.Type == spin2.TypeAssign:
		return o.compileVarExpression(v, spin2.BcWritePush)
	case isOp && op.Binary && op.Assign && c.peek() == spin2.TypeEqual:
		c.get()
		if err := o.compileExpression(); err != nil {
			return err
		}
		return o.compileVarPost(v, op.ByteCode-spin2.BcLognot+spin2.BcLognotWritePush)
	}
	c.back()
	v.op = opRead
	return o.compileVar(v)
}

// compileConversion compiles FLOAT, ROUND or TRUNC, whose name is given. In a
// method it is never folded.
func (o *object) compileConversion(name string, f symbols.Flexcode) error {
	if err := o.compileFlex(f); err != nil {
		return err
	}
	o.image.emitted(formKey(langform.Method, name, symbols.CallInMethod))
	return nil
}

// compileFlexByteCode compiles the built-in method whose bytecode is bc.
func (o *object) compileFlexByteCode(bc spin2.ByteCode) error {
	f, ok := symbols.FlexcodeFor(bc)
	if !ok {
		return errtext.FlexUnknown
	}
	return o.compileFlex(f)
}

// compileFlex compiles a call of a built-in method: its parameters in
// parentheses, then its bytecode. A first parameter that is a pin field,
// a..b, is a constant when both pins are.
func (o *object) compileFlex(f symbols.Flexcode) error {
	c := o.cur
	info := f.Info()
	if err := c.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	if o.rec != nil {
		o.rec.launch(launchEntry(c.toks, c.mark(), f))
		outer := o.blockReach
		o.blockReach = o.blockReaches(f)
		defer func() { o.blockReach = outer }()
	}
	if params := int(info.Params); params > 0 {
		if info.PinField {
			if err := o.compilePinFieldParams(params); err != nil {
				return err
			}
		} else if err := o.compileParametersNoParens(params); err != nil {
			return err
		}
	}
	if err := c.expect(spin2.TypeRight, errtext.ExpectedRightParen); err != nil {
		return err
	}
	if info.Hub {
		o.emit(spin2.BcHubBytecode)
	}
	o.emit(info.ByteCode)
	return nil
}

// blockUnit is the size in bytes of what a fill, move, swap or compare of
// bytes, words or longs counts, and whether its second parameter is an address
// too; zero for any other built-in method.
func blockUnit(f symbols.Flexcode) (size int64, second bool) {
	switch f {
	case symbols.FcBytefill:
		return 1, false
	case symbols.FcWordfill:
		return 2, false
	case symbols.FcLongfill:
		return 4, false
	case symbols.FcBytemove, symbols.FcByteswap, symbols.FcBytecomp:
		return 1, true
	case symbols.FcWordmove, symbols.FcWordswap, symbols.FcWordcomp:
		return 2, true
	case symbols.FcLongmove, symbols.FcLongswap, symbols.FcLongcomp:
		return 4, true
	}
	return 0, false
}

// blockReaches reads the parameters of the call of f that follow, without
// compiling them, when the compile records: for each address parameter that is
// @name alone, with a count that folds to a constant, the bytes the call
// reaches from the name, by the name's token index. The cursor is left where it
// was.
func (o *object) blockReaches(f symbols.Flexcode) map[int]int64 {
	size, second := blockUnit(f)
	if size == 0 {
		return nil
	}
	c := o.cur
	mark, cur, math, at := c.mark(), c.cur, o.math, o.image.offset()
	defer func() {
		c.reset(mark)
		c.cur, o.math = cur, math
		o.image.setOffset(at)
	}()
	var names []int
	for p := 0; p < 2; p++ {
		n := c.mark()
		whole := n+1 < len(c.toks) && c.toks[n].Type == spin2.TypeAt && c.toks[n+1].Type == spin2.TypeUndefined
		if o.skipExpression() != nil {
			return nil
		}
		if whole && c.mark() == n+2 && (p == 0 || second) {
			names = append(names, n+1)
		}
		if !c.accept(spin2.TypeComma) {
			return nil
		}
	}
	count, ok, err := o.skipExpressionCheckCon()
	if err != nil || !ok || int32(count) <= 0 {
		return nil
	}
	reach := make(map[int]int64, len(names))
	for _, n := range names {
		reach[n] = int64(int32(count)) * size
	}
	return reach
}

// launchEntry is the token index of the label whose @ is the cog launch's
// entry in a call of the built-in method f, whose parameters start at token
// first: @label alone as COGINIT's code address, or as the hub address of
// REGLOAD or REGEXEC. It is -1 for any other call or parameter.
func launchEntry(toks []token.Token, first int, f symbols.Flexcode) int {
	n := -1
	switch f {
	case symbols.FcCoginit, symbols.FcCoginitPush:
		n = 1
	case symbols.FcRegload, symbols.FcRegexec:
		n = 0
	}
	if n < 0 {
		return -1
	}
	depth, param, start := 0, 0, first
	for i := first; i < len(toks); i++ {
		switch t := toks[i]; t.Type {
		case spin2.TypeLeft, spin2.TypeLeftb:
			depth++
			continue
		case spin2.TypeRight, spin2.TypeRightb:
			if depth > 0 {
				depth--
				continue
			}
		case spin2.TypeComma:
			if depth > 0 || t.MidString {
				continue
			}
		case spin2.TypeEnd, spin2.TypeEndFile:
			return -1
		default:
			continue
		}
		// The end of a parameter.
		if param == n {
			if i-start == 2 && toks[start].Type == spin2.TypeAt && toks[start+1].Type == spin2.TypeUndefined {
				return start + 1
			}
			return -1
		}
		if toks[i].Type != spin2.TypeComma {
			return -1
		}
		param, start = param+1, i+1
	}
	return -1
}

// compilePinFieldParams compiles the parameters of a built-in method whose
// first one is a pin field.
func (o *object) compilePinFieldParams(params int) error {
	c := o.cur
	mark, at := c.mark(), o.image.offset()
	restart := func() {
		o.image.setOffset(at)
		c.reset(mark)
	}
	n, err := o.compileParameter()
	if err != nil {
		return err
	}
	if n != 1 || !c.accept(spin2.TypeDotdot) {
		restart()
		return o.compileParametersNoParens(params)
	}
	restart()
	rest := func() error {
		if params--; params > 0 {
			if err := c.expect(spin2.TypeComma, errtext.ExpectedComma); err != nil {
				return err
			}
			return o.compileParametersNoParens(params)
		}
		return nil
	}
	first, ok, err := o.skipExpressionCheckCon()
	if err != nil {
		return err
	}
	if ok {
		if err := c.expect(spin2.TypeDotdot, errtext.ExpectedDotDot); err != nil {
			return err
		}
		second, ok2, err := o.skipExpressionCheckCon()
		if err != nil {
			return err
		}
		if ok2 {
			first, second = first&0x3F, second&0x3F
			if (first^second)&0x20 != 0 {
				return errtext.PinsSamePort
			}
			o.compileConstant((first-second)&0x1F<<6 | second&0x3F)
			o.image.emitted(formKey(langform.Separator, "..", symbols.PinFieldConstant))
			return rest()
		}
	}
	restart()
	if err := o.compileExpression(); err != nil {
		return err
	}
	if err := c.expect(spin2.TypeDotdot, errtext.ExpectedDotDot); err != nil {
		return err
	}
	if err := o.compileExpression(); err != nil {
		return err
	}
	o.emit(spin2.BcBitrange)
	o.emit(spin2.BcAddpins)
	o.image.emitted(formKey(langform.Separator, "..", symbols.PinFieldRunTime))
	return rest()
}

// getMethodPointerVariable reads a variable that holds a method pointer: a
// long or a register, with no bitfield.
func (o *object) getMethodPointerVariable() (*varRef, error) {
	v, err := o.getVariable()
	if err != nil {
		return nil, err
	}
	good := isStruct(v.typ) && v.structBWL && v.structSize == 4
	good = good || v.size == 2 || v.typ == spin2.TypeRegister
	if !good || v.bitfield {
		return nil, errtext.MethodPointerLong
	}
	return v, nil
}

// scanToRightParenSpin reads on to the ) that closes a ( already read, on
// the same line.
func (o *object) scanToRightParenSpin() error {
	for depth := 1; depth > 0; {
		switch o.cur.get().Type {
		case spin2.TypeEnd, spin2.TypeEndFile:
			return errtext.StructUnclosed
		case spin2.TypeLeft:
			depth++
		case spin2.TypeRight:
			depth--
		}
	}
	return nil
}

// scanToRightBracket reads on to the ] that closes a [ already read, on the
// same line.
func (o *object) scanToRightBracket() error {
	for depth := 1; depth > 0; {
		switch o.cur.get().Type {
		case spin2.TypeEnd, spin2.TypeEndFile:
			return errtext.RightBrackUnclosed
		case spin2.TypeLeftb:
			depth++
		case spin2.TypeRightb:
			depth--
		}
	}
	return nil
}

// compileParameters compiles a parenthesized list of n parameters.
func (o *object) compileParameters(n int) error {
	c := o.cur
	if err := c.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	if n > 0 {
		if err := o.compileParametersNoParens(n); err != nil {
			return err
		}
	}
	return c.expect(spin2.TypeRight, errtext.ExpectedRightParen)
}

// compileParametersNoParens compiles parameters that give n values, a
// parameter that gives several counting for each.
func (o *object) compileParametersNoParens(n int) error {
	for {
		got, err := o.compileParameter()
		if err != nil {
			return err
		}
		if got == parameterWild {
			// A call of a method that takes the parameters it is given gives
			// the values the slot needs: all that are left, unless more
			// parameters follow, and then one.
			if o.cur.peek() != spin2.TypeComma {
				return nil
			}
			got = 1
		}
		if n -= got; n < 0 {
			return errtext.TooManyParameters
		} else if n == 0 {
			return nil
		}
		if err := o.cur.expect(spin2.TypeComma, errtext.ExpectedComma); err != nil {
			return err
		}
	}
}

// parameterWild is what compileParameter returns for a call of a method that
// takes the parameters it is given, which gives as many values as the
// parameter list needs.
const parameterWild = -2

// compileParameter compiles one parameter and returns the number of values
// it gives: one for an expression, more for a structure or a call that
// returns several.
func (o *object) compileParameter() (int, error) {
	c := o.cur
	mark := c.mark()
	count := -1
	if _, err := o.getObj(); err != nil {
		return 0, err
	}
	v, isVar, err := o.checkVariable()
	if err != nil {
		return 0, err
	}
	checkKinds := true
	if isVar {
		switch {
		case isStruct(v.typ) && v.structBWL:
			if c.accept(spin2.TypeLeft) {
				c.reset(mark)
				c.get()
				isMethod, n, err := o.checkVariableMethod()
				if err != nil {
					return 0, err
				}
				if isMethod && n >= 2 {
					c.reset(mark)
					if _, err := o.getObj(); err != nil {
						return 0, err
					}
					if err := o.ctMethodPtr(mark, resultsOneOrMore, spin2.BcDropPush); err != nil {
						return 0, err
					}
					count = n
				}
			}
			checkKinds = false
		case isStruct(v.typ):
			checkKinds = false
			if v.structSize > 4 {
				op, isOp := operatorOf(c.get())
				if !isOp || op.Op != spin2.OpE && op.Op != spin2.OpNe {
					c.back()
					count = int(v.structSize+3) >> 2
					v.op = opRead
					if err := o.compileVar(v); err != nil {
						return 0, err
					}
				}
			}
		default:
			c.reset(mark)
			if _, err := o.getObj(); err != nil {
				return 0, err
			}
		}
	}
	if checkKinds {
		switch t := c.cur; t.Type {
		case spin2.TypeIFlex:
			if info := symbols.UnpackFlex(t.Bits()); info.Results >= 2 {
				if err := o.compileFlexByteCode(info.ByteCode); err != nil {
					return 0, err
				}
				count = int(info.Results)
			}
		case spin2.TypeObj:
			if _, err := o.checkIndex(); err != nil {
				return 0, err
			}
			if err := c.expect(spin2.TypeDot, errtext.ExpectedDot); err != nil {
				return 0, err
			}
			typ, val, err := o.objMember(t)
			if err != nil {
				return 0, err
			}
			if typ != spin2.TypeObjPub {
				return 0, errtext.ObjectIndexBeforeConstant
			}
			if n := int(val>>20) & 0xF; wildMethod(val) || n >= 2 {
				at := o.image.offset()
				c.reset(mark)
				if _, err := o.getObj(); err != nil {
					return 0, err
				}
				if err := o.ctObjPub(resultsOneOrMore, spin2.BcDropPush); err != nil {
					return 0, err
				}
				count = n
				if wildMethod(val) {
					// Its results are as many as the parameters need if the call
					// is the whole parameter. If an operator follows, it is a
					// term of an expression, which is compiled as one.
					count = parameterWild
					if p := c.peek(); p != spin2.TypeComma && p != spin2.TypeRight && p != spin2.TypeEnd {
						o.image.setOffset(at)
						count = -1
					}
				}
			}
		case spin2.TypeMethod:
			if n := int(t.Bits()>>20) & 0xF; wildMethod(t.Bits()) || n >= 2 {
				at := o.image.offset()
				c.reset(mark)
				if _, err := o.getObj(); err != nil {
					return 0, err
				}
				if err := o.ctMethod(resultsOneOrMore, spin2.BcDropPush); err != nil {
					return 0, err
				}
				count = n
				if wildMethod(t.Bits()) {
					// As for a child's method that is not there.
					count = parameterWild
					if p := c.peek(); p != spin2.TypeComma && p != spin2.TypeRight && p != spin2.TypeEnd {
						o.image.setOffset(at)
						count = -1
					}
				}
			}
		default:
			isMethod, n, err := o.checkVariableMethod()
			if err != nil {
				return 0, err
			}
			if isMethod && n >= 2 {
				c.reset(mark)
				if _, err := o.getObj(); err != nil {
					return 0, err
				}
				if err := o.ctMethodPtr(mark, resultsOneOrMore, spin2.BcDropPush); err != nil {
					return 0, err
				}
				count = n
			}
		}
	}
	if count == -1 {
		c.reset(mark)
		if err := o.compileExpression(); err != nil {
			return 0, err
		}
		count = 1
	}
	return count, nil
}

// checkVariableMethod reports whether the current token starts a call
// through a method pointer, var({params}){:results}, and the number of
// results it gives.
func (o *object) checkVariableMethod() (bool, int, error) {
	c := o.cur
	v, ok, err := o.checkVariable()
	if err != nil || !ok {
		return false, 0, err
	}
	if !c.accept(spin2.TypeLeft) {
		return false, 0, nil
	}
	switch {
	case v.typ == spin2.TypeRegister && v.addr == mrecvReg:
		return true, 1, c.expect(spin2.TypeRight, errtext.ExpectedRightParen)
	case v.typ == spin2.TypeRegister && v.addr == msendReg:
		return true, 0, o.scanToRightParenSpin()
	}
	if err := o.scanToRightParenSpin(); err != nil {
		return false, 0, err
	}
	n, err := o.colonResultCount()
	return true, n, err
}

// colonResultCount reads the :results of a call through a method pointer,
// a count or a structure; 0 when there is none.
func (o *object) colonResultCount() (int, error) {
	c := o.cur
	if !c.accept(spin2.TypeColon) {
		return 0, nil
	}
	var n int
	switch t := c.get(); t.Type {
	case spin2.TypeConInt:
		n = int(int32(t.Bits()))
	case spin2.TypeConStruct:
		n = int(o.structSize(t.Bits())+3) >> 2
	default:
		return 0, errtext.ExpectedResultCount
	}
	if n > methodResultsLimit {
		return 0, errtext.ResultsLimitPtr
	}
	return n, nil
}

// ctSizeof compiles SIZEOF(structure).
func (o *object) ctSizeof() error {
	c := o.cur
	if err := c.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	size, err := o.getStructAndSize()
	if err != nil {
		return err
	}
	o.compileConstant(size)
	o.image.emitted(formKey(langform.Method, "SIZEOF", symbols.CallInMethod))
	return c.expect(spin2.TypeRight, errtext.ExpectedRightParen)
}

// ctOffsetof compiles OFFSETOF(structure.member).
func (o *object) ctOffsetof() error {
	c := o.cur
	if err := c.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	off, err := o.offsetOf()
	if err != nil {
		return err
	}
	o.compileConstant(off)
	o.image.emitted(formKey(langform.Method, "OFFSETOF", symbols.CallInMethod))
	return c.expect(spin2.TypeRight, errtext.ExpectedRightParen)
}

// ctTry compiles \obj.method(), \method() or \var(): a call whose abort is
// caught.
func (o *object) ctTry(need results, bc spin2.ByteCode) error {
	c := o.cur
	if _, err := o.getObj(); err != nil {
		return err
	}
	switch c.cur.Type {
	case spin2.TypeObj:
		return o.ctObjPub(need, bc)
	case spin2.TypeMethod:
		return o.ctMethod(need, bc)
	}
	start := c.mark() - 1
	_, ok, err := o.checkVariable()
	if err != nil {
		return err
	}
	if !ok {
		return errtext.ExpectedMethodObjectVariable
	}
	if err := c.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	return o.ctMethodPtr(start, need, bc)
}

// ctLook compiles LOOKUP, LOOKUPZ, LOOKDOWN or LOOKDOWNZ.
func (o *object) ctLook() error {
	kind := int(o.cur.cur.Bits())
	o.blocks.push(spin2.TypeILook, 1)
	err := o.optimizeBlock(blockLook, kind)
	o.blocks.pop()
	return err
}

// blockLook is the body of a LOOKUP/LOOKDOWN: the address after it, the
// target, then each value or range.
func (o *object) blockLook(kind int) error {
	c := o.cur
	o.compileBlockAddress(0)
	if err := c.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	if err := o.compileExpression(); err != nil {
		return err
	}
	if err := c.expect(spin2.TypeColon, errtext.ExpectedColon); err != nil {
		return err
	}
	o.emit(spin2.BcConN1_14 + 1 + spin2.ByteCode(kind&1))
	for {
		look := spin2.ByteCode(kind>>1) & 1
		isRange, err := o.compileRange()
		if err != nil {
			return err
		}
		form := symbols.LookValue
		if isRange {
			look |= 2
			form = symbols.LookRange
		}
		o.emit(spin2.BcLookupValue + look)
		o.image.emitted(formKey(langform.Method, symbols.LookNames[kind], form))
		more, err := o.commaOrRightParen()
		if err != nil {
			return err
		}
		if !more {
			break
		}
	}
	o.emit(spin2.BcLookDone)
	o.blocks.writeHere(0, o.image.offset())
	return nil
}

// compileRange compiles a value, or a range a..b, and reports a range.
func (o *object) compileRange() (bool, error) {
	if err := o.compileExpression(); err != nil {
		return false, err
	}
	if !o.cur.accept(spin2.TypeDotdot) {
		return false, nil
	}
	return true, o.compileExpression()
}

// commaOrRightParen reads a comma, which reports more to come, or a ).
func (o *object) commaOrRightParen() (bool, error) {
	switch o.cur.get().Type {
	case spin2.TypeComma:
		return true, nil
	case spin2.TypeRight:
		return false, nil
	}
	return false, errtext.ExpectedCommaOrRightParen
}

// ctCogspinTaskspin compiles COGSPIN(cog, method(params), stack) or
// TASKSPIN(task, method(params), stack).
func (o *object) ctCogspinTaskspin(bc spin2.ByteCode, push bool) error {
	c := o.cur
	task := bc == spin2.BcTaskspin
	if err := c.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	if err := o.compileExpression(); err != nil {
		return err
	}
	if err := c.expect(spin2.TypeComma, errtext.ExpectedComma); err != nil {
		return err
	}
	if _, err := o.getObj(); err != nil {
		return err
	}
	start := c.mark() - 1
	var params int
	var callee string
	pointerHere := func(compile func() error) error {
		saved := c.mark()
		c.reset(start)
		err := compile()
		c.reset(saved)
		return err
	}
	switch t := c.cur; t.Type {
	case spin2.TypeObj:
		indexed, err := o.checkIndex()
		if err != nil {
			return err
		}
		callee = objectCallee(indexed)
		if err := c.expect(spin2.TypeDot, errtext.ExpectedDot); err != nil {
			return err
		}
		typ, val, err := o.objMember(t)
		if err != nil {
			return err
		}
		if typ != spin2.TypeObjPub {
			return errtext.ExpectedMethodName180
		}
		if wildMethod(val) {
			err = o.compileParametersAny()
		} else {
			params = int(val >> 24)
			err = o.compileParameters(params)
		}
		if err != nil {
			return err
		}
		if err := pointerHere(o.ctAt); err != nil {
			return err
		}
	case spin2.TypeMethod:
		callee = symbols.OwnMethod
		var err error
		if wildMethod(t.Bits()) {
			err = o.compileParametersAny()
		} else {
			params = int(t.Bits()>>24) & 0x7F
			err = o.compileParameters(params)
		}
		if err != nil {
			return err
		}
		if err := pointerHere(o.ctAt); err != nil {
			return err
		}
	default:
		callee = symbols.PointerMethod
		_, ok, err := o.checkVariable()
		if err != nil {
			return err
		}
		if !ok {
			return errtext.ExpectedMethodOrPointer
		}
		c.reset(start)
		if _, err := o.getMethodPointerVariable(); err != nil {
			return err
		}
		if params, err = o.compileParametersMethodPtr(); err != nil {
			return err
		}
		if err := pointerHere(o.compileVarRead); err != nil {
			return err
		}
	}
	if err := c.expect(spin2.TypeComma, errtext.ExpectedComma); err != nil {
		return err
	}
	if err := o.compileExpression(); err != nil {
		return err
	}
	if err := c.expect(spin2.TypeRight, errtext.ExpectedRightParen); err != nil {
		return err
	}
	name, form := "COGSPIN", symbols.AsStatement
	if push || bc == spin2.BcCoginitPush {
		form = symbols.AsTerm
	}
	o.emit(spin2.BcHubBytecode)
	if !task {
		o.emit(spin2.BcCogspin)
		o.image.put(byte(params))
		o.emit(bc)
	} else {
		name = "TASKSPIN"
		o.emit(bc)
		flag := byte(params)
		if push {
			flag |= 0x80
		}
		o.image.put(flag)
	}
	o.image.emitted(formKey(langform.Method, name, form))
	o.emittedCall(callee, symbols.CallStart)
	return nil
}

// ctAt compiles @"string", @\"string", @obj.method, @method or @variable.
func (o *object) ctAt() error {
	c := o.cur
	emitted := func(form string) { o.image.emitted(formKey(langform.Operator, "@", form)) }
	t, err := o.getObj()
	if err != nil {
		return err
	}
	switch t.Type {
	case spin2.TypeConInt:
		return o.ctAtString(false)
	case spin2.TypeBack:
		if t, err := o.getObj(); err != nil {
			return err
		} else if t.Type != spin2.TypeConInt {
			return errtext.ExpectedStringChar320
		}
		return o.ctAtString(true)
	case spin2.TypeObj:
		indexMark := c.mark() + 1
		found, err := o.checkIndex()
		if err != nil {
			return err
		}
		if err := c.expect(spin2.TypeDot, errtext.ExpectedDot); err != nil {
			return err
		}
		typ, val, member, err := o.objMemberNamed(t)
		if err != nil {
			return err
		}
		if typ != spin2.TypeObjPub {
			return errtext.ExpectedMethodName181
		}
		form := symbols.AtObjectMethod
		if found {
			if err := o.compileOutOfSequenceExpression(indexMark); err != nil {
				return err
			}
			o.emit(spin2.BcMptrObjiSub)
			form = symbols.AtIndexMethod
		} else {
			o.emit(spin2.BcMptrObjSub)
		}
		o.emitRfvar(t.Bits() & 0xFFFFFF)
		o.emitRfvar(val & 0xFFFFF)
		emitted(form)
		if !wildMethod(val) {
			o.rec.childMethod(t, member, found, true)
		}
		return nil
	case spin2.TypeMethod:
		o.emit(spin2.BcMptrSub)
		o.emitRfvar(t.Bits() & 0xFFFFF)
		emitted(symbols.AtMethod)
		o.rec.methodAddress(t.Name)
		return nil
	}
	v, ok, err := o.checkVariable()
	if err != nil {
		return err
	}
	switch {
	case !ok:
		return errtext.ExpectedStringVariableMethodObject
	case v.typ == spin2.TypeRegister:
		return errtext.AtRegister
	case v.bitfield:
		return errtext.AtBitfield
	}
	if err := o.compileVarAssign(v, spin2.BcGetAddr); err != nil {
		return err
	}
	emitted(symbols.AtVariable)
	return nil
}

// ctAtString compiles the string of @"string": its characters, with
// escapes when escape is set, in a STRING bytecode with its length.
func (o *object) ctAtString(escape bool) error {
	c := o.cur
	o.emit(spin2.BcString)
	patch := o.image.offset()
	o.image.put(0)
	length := 1
	c.back()
	for {
		v, err := o.getValue(exprInt, resolveMust)
		if err != nil {
			return err
		}
		if v.resolved && (v.v < 1 || v.v > 255) {
			return errtext.StringChar510
		}
		b := byte(v.v)
		if escape {
			if b, err = o.escapeChar(b); err != nil {
				return err
			}
		}
		o.image.put(b)
		if length++; length > 255 {
			return errtext.StringTooLong520
		}
		if t, err := o.getObj(); err != nil {
			return err
		} else if t.Type != spin2.TypeComma || !t.MidString {
			break
		}
	}
	c.back()
	o.image.put(0)
	o.image.buf[patch] = byte(length)
	form := symbols.AtString
	if escape {
		form = symbols.AtEscapeString
	}
	o.image.emitted(formKey(langform.Operator, "@", form))
	return nil
}

// escapeChar reads the escape a backslash in an @\"string" starts.
func (o *object) escapeChar(b byte) (byte, error) {
	if b != '\\' {
		return b, nil
	}
	ch, err := o.stringChar()
	if err != nil {
		return 0, err
	}
	switch ch {
	case 'A':
		return 7, nil
	case 'B':
		return 8, nil
	case 'T':
		return 9, nil
	case 'N':
		return 10, nil
	case 'F':
		return 12, nil
	case 'R':
		return 13, nil
	case '\\':
		return '\\', nil
	case 'X':
		hi, err := o.stringChar()
		if err != nil {
			return 0, err
		}
		if !isHexDigit(hi) {
			return 0, errtext.InvalidEscape390
		}
		lo, err := o.stringChar()
		if err != nil {
			return 0, err
		}
		if !isHexDigit(lo) {
			return 0, errtext.InvalidEscape391
		}
		v := hexValue(hi)<<4 | hexValue(lo)
		if v == 0 {
			return 0, errtext.StringChar513
		}
		return v, nil
	}
	o.cur.back()
	o.cur.back()
	return '\\', nil
}

func isHexDigit(b byte) bool { return b >= '0' && b <= '9' || b >= 'A' && b <= 'F' }

func hexValue(b byte) byte {
	if b >= 'A' {
		return b - 'A' + 10
	}
	return b - '0'
}

// stringChar reads the next character of a string, after its mid-string
// comma, upper-cased.
func (o *object) stringChar() (byte, error) {
	t, err := o.getObj()
	if err != nil {
		return 0, err
	}
	if t.Type != spin2.TypeComma || !t.MidString {
		return 0, errtext.ExpectedStringChar321
	}
	if t, err = o.getObj(); err != nil {
		return 0, err
	}
	if t.Type != spin2.TypeConInt {
		return 0, errtext.ExpectedStringChar322
	}
	v := int64(int32(t.Bits()))
	if v < 1 || v > 255 {
		return 0, errtext.StringChar511
	}
	ch := byte(v)
	if ch >= 'a' && ch <= 'z' {
		ch -= 0x20
	}
	return ch, nil
}

// ctObjPub compiles obj{[index]}.method({params}).
func (o *object) ctObjPub(need results, bc spin2.ByteCode) error {
	c := o.cur
	o.emit(bc)
	obj := c.cur
	indexMark := c.mark() + 1
	found, err := o.checkIndex()
	if err != nil {
		return err
	}
	if err := c.expect(spin2.TypeDot, errtext.ExpectedDot); err != nil {
		return err
	}
	typ, val, member, err := o.objMemberNamed(obj)
	if err != nil {
		return err
	}
	if typ != spin2.TypeObjPub {
		return errtext.ExpectedMethodName182
	}
	if wildMethod(val) {
		// A method of a child that is not there: it takes the parameters it is
		// given, and gives the results the call needs. A member that is not
		// called is not a method, and is nothing the statement can go on with.
		if c.peek() != spin2.TypeLeft {
			return unknownValue
		}
		if err := o.compileParametersAny(); err != nil {
			return err
		}
	} else {
		if err := confirmResult(need, val); err != nil {
			return err
		}
		if err := o.compileParameters(int(val>>24) & 0x7F); err != nil {
			return err
		}
	}
	if found {
		if err := o.compileOutOfSequenceExpression(indexMark); err != nil {
			return err
		}
		o.emit(spin2.BcCallObjiSub)
	} else {
		o.emit(spin2.BcCallObjSub)
	}
	o.emitRfvar(obj.Bits() & 0xFFFFFF)
	o.emitRfvar(val & 0xFFFFF)
	o.emittedCall(objectCallee(found), symbols.CallForm(bc, need == resultsOneOrMore))
	if !wildMethod(val) {
		o.rec.childMethod(obj, member, found, false)
	}
	return nil
}

// objectCallee is the name in the record of forms of a method of a child
// object, or of one of an array of them.
func objectCallee(indexed bool) string {
	if indexed {
		return symbols.IndexedMethod
	}
	return symbols.ObjectMethod
}

// emittedCall records a call of a method the program declares.
func (o *object) emittedCall(callee, form string) {
	o.image.emitted(formKey(langform.Method, callee, form))
}

// compileParametersAny compiles a parenthesized list of parameters of whatever
// number it holds, for a method that takes the parameters it is given.
func (o *object) compileParametersAny() error {
	c := o.cur
	if err := c.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	if c.accept(spin2.TypeRight) {
		return nil
	}
	for {
		if _, err := o.compileParameter(); err != nil {
			return err
		}
		more, err := o.commaOrRightParen()
		if err != nil || !more {
			return err
		}
	}
}

// ctMethod compiles method({params}). A method whose header failed before its
// counts were known takes the parameters it is given, and gives the results
// the call needs.
func (o *object) ctMethod(need results, bc spin2.ByteCode) error {
	callee := o.cur.cur
	v := callee.Bits()
	if wildMethod(v) {
		o.emit(bc)
		if err := o.compileParametersAny(); err != nil {
			return err
		}
	} else {
		if err := confirmResult(need, v); err != nil {
			return err
		}
		o.emit(bc)
		if err := o.compileParameters(int(v>>24) & 0x7F); err != nil {
			return err
		}
	}
	o.emit(spin2.BcCallSub)
	o.emitRfvar(v & 0xFFFFF)
	o.emittedCall(symbols.OwnMethod, symbols.CallForm(bc, need == resultsOneOrMore))
	o.rec.call(callee.Name)
	return nil
}

// ctMethodPtr compiles var({params}){:results}, RECV() or SEND(...), whose
// variable starts at mark.
func (o *object) ctMethodPtr(mark int, need results, bc spin2.ByteCode) error {
	c := o.cur
	c.reset(mark)
	v, err := o.getMethodPointerVariable()
	if err != nil {
		return err
	}
	switch {
	case v.typ == spin2.TypeRegister && v.addr == mrecvReg:
		if bc != spin2.BcDropPush {
			return errtext.RecvOnlyTerm
		}
		if err := c.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
			return err
		}
		if err := c.expect(spin2.TypeRight, errtext.ExpectedRightParen); err != nil {
			return err
		}
		o.emit(spin2.BcCallRecv)
		return nil
	case v.typ == spin2.TypeRegister && v.addr == msendReg:
		if bc != spin2.BcDrop {
			return errtext.SendOnlyInstruction
		}
		return o.ciSend()
	}
	o.emit(bc)
	if _, err := o.compileParametersMethodPtr(); err != nil {
		return err
	}
	n, err := o.colonResultCount()
	if err != nil {
		return err
	}
	if err := confirmResult(need, uint32(n)<<20); err != nil {
		return err
	}
	saved := c.mark()
	c.reset(mark)
	if err := o.compileVarRead(); err != nil {
		return err
	}
	c.reset(saved)
	o.emit(spin2.BcCallPtr)
	o.emittedCall(symbols.PointerMethod, symbols.CallForm(bc, need == resultsOneOrMore))
	return nil
}

// ctUpat compiles ^@variable: the variable's field pointer.
func (o *object) ctUpat() error {
	o.cur.get()
	v, ok, err := o.checkVariable()
	if err != nil {
		return err
	}
	if !ok {
		return errtext.ExpectedVariable250
	}
	return o.compileVarAssign(v, spin2.BcGetField)
}

// compileParametersMethodPtr compiles the parenthesized parameters of a
// call through a method pointer, and returns how many values they give.
func (o *object) compileParametersMethodPtr() (int, error) {
	c := o.cur
	if err := c.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return 0, err
	}
	if c.accept(spin2.TypeRight) {
		return 0, nil
	}
	n := 0
	for {
		got, err := o.compileParameter()
		if err != nil {
			return 0, err
		}
		if got == parameterWild {
			got = 1
		}
		if n += got; n > methodParamsLimit {
			return 0, errtext.ParamsLimitPtr
		}
		more, err := o.commaOrRightParen()
		if err != nil {
			return 0, err
		}
		if !more {
			return n, nil
		}
	}
}

// confirmResult requires a called method to give what the call needs: a
// term needs one result, a parameter at least one.
func confirmResult(need results, v uint32) error {
	if need == resultsNone {
		return nil
	}
	switch n := v >> 20 & 0xF; {
	case n == 0:
		return errtext.MethodNoResults
	case n > 1 && need == resultsOne:
		return errtext.MethodMultipleResults
	}
	return nil
}

// compileConData compiles BYTE(...), WORD(...) or LONG(...): the data in a
// STRING bytecode with its length. A value may give its own size.
func (o *object) compileConData(size uint32) error {
	c := o.cur
	o.emit(spin2.BcString)
	patch := o.image.offset()
	o.image.put(0)
	count := 0
	for {
		ws, form := size, symbols.ExprValue
		if c.peek() == spin2.TypeSize {
			ws, form = c.get().Bits(), symbols.ExprOverride
		}
		mode := exprInt
		if ws == 2 {
			mode = exprIntOrFloat
		}
		v, err := o.getValue(mode, resolveMust)
		if err != nil {
			return err
		}
		switch ws {
		case 0:
			o.image.put(byte(v.v))
			count++
		case 1:
			o.image.putAll([]byte{byte(v.v), byte(v.v >> 8)})
			count += 2
		case 2:
			o.putLong(v.v)
			count += 4
		}
		if count > 255 {
			return errtext.ConDataTooLong
		}
		o.image.emitted(formKey(langform.Keyword, symbols.SizeNames[ws], form))
		if v.float {
			o.image.emitted(formKey(langform.Keyword, symbols.SizeNames[ws], symbols.ExprFloat))
		}
		more, err := o.commaOrRightParen()
		if err != nil {
			return err
		}
		if !more {
			break
		}
	}
	o.image.buf[patch] = byte(count)
	return nil
}

// compileConString compiles STRING("..."): the characters and a zero in a
// STRING bytecode with its length.
func (o *object) compileConString() error {
	c := o.cur
	if err := c.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	o.emit(spin2.BcString)
	patch := o.image.offset()
	o.image.put(0)
	count := 0
	for {
		v, err := o.getValue(exprInt, resolveMust)
		if err != nil {
			return err
		}
		if v.resolved && (v.v < 1 || v.v > 255) {
			return errtext.StringChar512
		}
		o.image.put(byte(v.v))
		if count++; count > 254 {
			return errtext.StringTooLong521
		}
		more, err := o.commaOrRightParen()
		if err != nil {
			return err
		}
		if !more {
			break
		}
	}
	o.image.put(0)
	o.image.buf[patch] = byte(count + 1)
	return nil
}

// compileConLString compiles LSTRING("..."): the length and the characters
// in a STRING bytecode with its length.
func (o *object) compileConLString() error {
	c := o.cur
	if err := c.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	o.emit(spin2.BcString)
	patch := o.image.offset()
	o.image.put(0)
	o.image.put(0)
	count := 0
	for {
		v, err := o.getValue(exprInt, resolveMust)
		if err != nil {
			return err
		}
		if v.v&0xFFFFFF00 != 0 {
			return errtext.LStringChar
		}
		o.image.put(byte(v.v))
		if count++; count > 254 {
			return errtext.StringTooLong522
		}
		more, err := o.commaOrRightParen()
		if err != nil {
			return err
		}
		if !more {
			break
		}
	}
	o.image.buf[patch] = byte(count + 1)
	o.image.buf[patch+1] = byte(count)
	return nil
}

// compileConstant writes the shortest bytecode that pushes v.
func (o *object) compileConstant(v uint32) {
	b := constantBytes(v)
	o.image.putAll(b)
	if o.image.forms == nil {
		return
	}
	o.image.emitted(formKey(langform.Literal, symbols.ConstantCode, symbols.ConstantForm(spin2.ByteCode(b[0]))))
	if form, ok := symbols.ConstantEdgeForm(int32(v)); ok {
		o.image.emitted(formKey(langform.Literal, symbols.ConstantEdge, form))
	}
}

// constantBytes is the shortest bytecode that pushes v: a one-byte
// constant for -1..14, else a byte, a decoded bit or mask, a word or a
// long, each possibly inverted.
func constantBytes(v uint32) []byte {
	n := int32(v)
	switch {
	case n >= -1 && n <= 14:
		return []byte{byte(spin2.BcConN1_14) | byte(n+1)&0xF}
	case n >= 0 && n <= 0xFF:
		return []byte{byte(spin2.BcConRfbyte), byte(n)}
	case n >= -0x100 && n <= -1:
		return []byte{byte(spin2.BcConRfbyteNot), byte(^n)}
	}
	for s := range uint32(32) {
		switch v {
		case 1 << s:
			return []byte{byte(spin2.BcConRfbyteDecod), byte(s)}
		case ^(uint32(1) << s):
			return []byte{byte(spin2.BcConRfbyteDecodNot), byte(s)}
		case 2<<s - 1:
			return []byte{byte(spin2.BcConRfbyteBmask), byte(s)}
		case ^(2<<s - 1):
			return []byte{byte(spin2.BcConRfbyteBmaskNot), byte(s)}
		}
	}
	switch {
	case n >= 0 && n <= 0xFFFF:
		return []byte{byte(spin2.BcConRfword), byte(n), byte(n >> 8)}
	case n >= -0x10000 && n <= -1:
		w := ^n
		return []byte{byte(spin2.BcConRfwordNot), byte(w), byte(w >> 8)}
	}
	return binary.LittleEndian.AppendUint32([]byte{byte(spin2.BcConRflong)}, v)
}

// Limits of a method's parameters and results, in longs.
const (
	methodParamsLimit  = 127
	methodResultsLimit = 15
)
