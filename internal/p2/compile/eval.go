package compile

import (
	"errors"
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/fold"
	"github.com/ironsheep/PNut-Fusion/internal/p2/pfloat"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// exprMode is the kind of constant expression being evaluated, which
// decides what its terms may be and how its operators fold.
type exprMode uint8

const (
	// exprIntOrFloat is a value that may be an integer or a float: a CON
	// constant, a LONG datum.
	exprIntOrFloat exprMode = iota
	// exprInt is a value that must be an integer: an enumeration, a count,
	// an index.
	exprInt
	// exprOperandIntOrFloat and exprOperandInt are PASM2 operands. An
	// operand may use registers, $$ and local labels, and a DAT symbol in
	// one stands for its address as the instruction uses it.
	exprOperandIntOrFloat
	exprOperandInt
	// exprSpin2 is a method's expression, tried as a constant before it
	// is compiled to bytecode. Only literals, negated literals and #
	// registers are its constant terms, and it folds every operator as an
	// integer operator.
	exprSpin2
)

func (m exprMode) operand() bool { return m == exprOperandIntOrFloat || m == exprOperandInt }

// mathMode is what the terms and operators of a non-Spin2 expression have
// made it so far: integer, float, or not yet either. A term or operator of
// the other kind is an error.
type mathMode uint8

const (
	mathUnknown mathMode = iota
	mathFloat
	mathInt
)

// value is the result of a constant expression.
type value struct {
	v uint32
	// resolved is false when the expression used a name not yet defined;
	// v is then meaningless.
	resolved bool
	// float is set when the expression was a float expression, which types
	// the constant it defines.
	float bool
}

// errNotConstant ends the try of a method's expression as a constant: the
// expression has a term that is not one, and is compiled to bytecode.
var errNotConstant = errors.New("not a constant expression")

// evaluator is one evaluation of a constant expression. Its terms are
// pushed on a stack and folded as their operators are reached.
//
// Once a term is a name not yet defined the expression is unresolved, and
// stays so: every operation after that point pushes 0 without being
// folded, so it raises no error. Whether an operation that would fail is
// folded therefore depends on where it stands: (1/0) + X fails, X + (1/0)
// does not.
type evaluator struct {
	o          *object
	mode       exprMode
	resolve    resolveMode
	math       mathMode
	stack      []uint32
	unresolved bool
	// forms are the forms the value is made of so far. They are the object's
	// only once the expression ends with a value (commitForms).
	forms []langform.Key
	// unused are the tokens the value is not made of, the sides of ? : not
	// chosen, each from its first index up to its second. They are noted so
	// only once the expression ends with a value.
	unused [][2]int
}

// commitForms records the forms the finished value is made of: in the image,
// where what the value is for is written next, or, for a declaration, outside
// it. A name not yet defined leaves no value, and the pass that defines it
// evaluates the expression again.
func (e *evaluator) commitForms() {
	if e.unresolved {
		return
	}
	for _, span := range e.unused {
		e.o.noteUse(span[0], span[1], useNone)
	}
	if e.resolve != resolveMust {
		return
	}
	for _, k := range e.forms {
		if e.o.block == inOtherBlock {
			e.o.image.forms.Place(k, e.o.image.offset())
		} else {
			e.o.image.forms.Declare(k)
		}
	}
}

// getValue evaluates the constant expression at the cursor, in a CON, DAT
// or PASM2 context. With resolveTry a name not yet defined leaves the
// value unresolved; with resolveMust it is an error.
func (o *object) getValue(mode exprMode, resolve resolveMode) (value, error) {
	return o.evaluate(mode, resolve, mode == exprInt)
}

// getInteger is getValue with integer math forced from the first term, so a
// float in the expression is an error, as in a count. It reads the operand of
// byte and word data, which keeps no float.
func (o *object) getInteger(mode exprMode, resolve resolveMode) (value, error) {
	return o.evaluate(mode, resolve, true)
}

func (o *object) evaluate(mode exprMode, resolve resolveMode, integer bool) (value, error) {
	e := &evaluator{o: o, mode: mode, resolve: resolve}
	if integer {
		e.math = mathInt
	}
	err := e.exp(symbols.LowestPrecedence)
	o.math = e.math
	if err != nil {
		return value{}, o.cur.at(err)
	}
	e.commitForms()
	return value{v: e.pop(), resolved: !e.unresolved, float: e.math == mathFloat}, nil
}

// trySpin2 tries the method expression at the cursor as a constant. If it
// is one, it returns its value and true, with the cursor after it. If it
// is not, it returns false and leaves the cursor where it was, the current
// token aside. An error the try meets is the expression's error.
func (o *object) trySpin2() (uint32, bool, error) {
	m := o.cur.mark()
	e := &evaluator{o: o, mode: exprSpin2, resolve: resolveMust}
	if err := e.exp(symbols.LowestPrecedence); err != nil {
		if errors.Is(err, errNotConstant) {
			o.cur.reset(m)
			return 0, false, nil
		}
		return 0, false, o.cur.at(err)
	}
	if e.unresolved {
		// A term the compile does not know the value of: the expression is
		// compiled as the code it is, which checks no value.
		o.cur.reset(m)
		return 0, false, nil
	}
	e.commitForms()
	return e.pop(), true, nil
}

func (e *evaluator) push(v uint32) { e.stack = append(e.stack, v) }

func (e *evaluator) pop() uint32 {
	v := e.stack[len(e.stack)-1]
	e.stack = e.stack[:len(e.stack)-1]
	return v
}

// fold applies op, unless the expression is unresolved, and pushes the
// result. A method's expression folds every operator in its integer form.
func (e *evaluator) fold(op spin2.Op, a, b uint32) error {
	var r uint32
	if !e.unresolved {
		float := e.mode != exprSpin2 && e.math == mathFloat
		var err error
		if r, err = fold.Fold(op, a, b, float); err != nil {
			return err
		}
		e.note(langform.Operator, symbols.Spelling(op), symbols.FoldForm(op, float))
	}
	e.push(r)
	return nil
}

// note notes a form the value is made of.
func (e *evaluator) note(kind langform.Kind, name, form string) {
	if e.o.image.forms != nil {
		e.forms = append(e.forms, formKey(kind, name, form))
	}
}

// negative notes the literal t, which a - is in front of, and returns its value
// negated.
func (e *evaluator) negative(t token.Token) uint32 {
	if t.Type == spin2.TypeConFloat {
		e.note(langform.Literal, symbols.Negative, symbols.NegativeFloat)
		return t.Bits() ^ signBit
	}
	e.note(langform.Literal, symbols.Negative, symbols.NegativeInteger)
	return -t.Bits()
}

// exp evaluates the operators of precedence prec-1 and the operands they
// join, pushing one value: a term for prec 0, the whole expression for
// symbols.LowestPrecedence. Binary operators of one precedence are
// left-associative; ? : takes the rest of the expression as its false
// value.
func (e *evaluator) exp(prec uint8) error {
	if prec == 0 {
		return e.term()
	}
	level := prec - 1
	if err := e.exp(level); err != nil {
		return err
	}
	for {
		t, err := e.o.getObj()
		if err != nil {
			return err
		}
		op, isOp := operatorOf(t)
		switch {
		case isOp && op.Ternary:
			if op.Prec != level {
				e.o.cur.back()
				return nil
			}
			return e.ternary()
		case isOp && op.Binary:
			// The operator's kind is checked before its precedence, so an
			// operator a lower level will fold is checked here too.
			if err := e.dualModeOp(op.Float); err != nil {
				return err
			}
			if op.Prec != level {
				e.o.cur.back()
				return nil
			}
			if err := e.exp(level); err != nil {
				return err
			}
			b, a := e.pop(), e.pop()
			if err := e.fold(op.Op, a, b); err != nil {
				return err
			}
		default:
			e.o.cur.back()
			return nil
		}
	}
}

// ternary evaluates the true and false values of a ? : whose decision is
// on the stack. Any non-zero decision is true, -0.0 included. The forms of the
// value not chosen are dropped, as nothing the compile emits holds them.
func (e *evaluator) ternary() error {
	yesForms, yesMark := len(e.forms), e.o.cur.mark()
	if err := e.exp(symbols.LowestPrecedence); err != nil {
		return err
	}
	if err := e.o.cur.expect(spin2.TypeColon, errtext.ExpectedColon); err != nil {
		return err
	}
	noForms, noMark := len(e.forms), e.o.cur.mark()
	if err := e.exp(symbols.LowestPrecedence); err != nil {
		return err
	}
	no, yes, decision := e.pop(), e.pop(), e.pop()
	var r uint32
	switch {
	case e.unresolved:
	case decision != 0:
		r = yes
		e.forms = e.forms[:noForms]
		e.unused = append(e.unused, [2]int{noMark, e.o.cur.mark()})
	default:
		r = no
		e.forms = slices.Delete(e.forms, yesForms, noForms)
		e.unused = append(e.unused, [2]int{yesMark, noMark})
	}
	e.note(langform.Operator, "?", symbols.OpFolded)
	e.push(r)
	return nil
}

// term evaluates a term: a constant, a unary operator and its operand, or
// a parenthesized expression. Leading + and +. are skipped.
func (e *evaluator) term() error {
	for {
		t, err := e.o.getObj()
		if err != nil {
			return err
		}
		if !isPlus(t) {
			break
		}
		e.o.noteCurrent(useNone)
	}
	found, v, err := e.constant()
	if err != nil {
		return err
	}
	if found {
		if e.o.unknownMember {
			// A member of a child that is not there: its value is not known.
			e.unresolved, v = true, 0
		}
		e.push(v)
		return nil
	}
	cur := e.o.cur
	subToNeg(&cur.cur)
	fsubToFneg(&cur.cur)
	op, isOp := operatorOf(cur.cur)
	switch {
	case isOp && op.Unary:
		if err := e.dualModeOp(op.Float); err != nil {
			return err
		}
		if err := e.exp(op.Prec); err != nil {
			return err
		}
		return e.fold(op.Op, e.pop(), 0)
	case cur.cur.Type == spin2.TypeLeft:
		if err := e.exp(symbols.LowestPrecedence); err != nil {
			return err
		}
		return cur.expect(spin2.TypeRight, errtext.ExpectedRightParen)
	case e.mode == exprSpin2:
		return errNotConstant
	}
	return errtext.ExpectedTerm
}

// dualModeOp checks an operator of a non-Spin2 expression: one with no
// float form makes the expression an integer one, and is an error in a
// float expression.
func (e *evaluator) dualModeOp(hasFloat bool) error {
	if hasFloat || e.mode == exprSpin2 {
		return nil
	}
	if e.math == mathFloat {
		return errtext.IntOperatorInFloat
	}
	e.math = mathInt
	return nil
}

// intTerm notes an integer term.
func (e *evaluator) intTerm() error {
	if e.math == mathFloat {
		return errtext.IntInFloat
	}
	e.math = mathInt
	return nil
}

// floatTerm notes a float term.
func (e *evaluator) floatTerm() error {
	if e.math == mathInt {
		return errtext.FloatInInt
	}
	e.math = mathFloat
	return nil
}

// constant reads the current token as a constant term, reading on as the
// term needs. It reports false, leaving the cursor where the term began,
// when the token starts no constant. A name not yet defined is a constant
// whose value is 0, and makes the expression unresolved.
func (e *evaluator) constant() (bool, uint32, error) {
	if e.mode == exprSpin2 {
		return e.spin2Constant()
	}
	cur := e.o.cur
	if subToNeg(&cur.cur) {
		t, err := e.o.getObj()
		if err != nil {
			return false, 0, err
		}
		switch t.Type {
		case spin2.TypeConInt:
			return true, e.negative(t), e.intTerm()
		case spin2.TypeConFloat:
			return true, e.negative(t), e.floatTerm()
		}
		cur.back()
		return false, 0, nil
	}
	switch t := cur.cur; t.Type {
	case spin2.TypeConInt:
		return true, t.Bits(), e.intTerm()
	case spin2.TypeConFloat:
		return true, t.Bits(), e.floatTerm()
	case spin2.TypeFloat:
		v, err := e.toFloat()
		return true, v, err
	case spin2.TypeTrunc, spin2.TypeRound:
		v, err := e.toInt(t.Type == spin2.TypeRound)
		return true, v, err
	case spin2.TypeSizeof:
		v, err := e.sizeof()
		return true, v, err
	case spin2.TypeOffsetof:
		v, err := e.offsetof()
		return true, v, err
	}
	return e.symbolConstant()
}

// spin2Constant is constant for a method's expression: a literal, a
// negated literal, or # and a register or cog DAT symbol.
func (e *evaluator) spin2Constant() (bool, uint32, error) {
	cur := e.o.cur
	if subToNeg(&cur.cur) {
		t, err := e.o.getObj()
		if err != nil {
			return false, 0, err
		}
		if isNumber(t.Type) {
			return true, e.negative(t), nil
		}
		// Back to the minus, read again as the lexer wrote it.
		cur.back()
		cur.back()
		cur.get()
		return false, 0, nil
	}
	switch t := cur.cur; t.Type {
	case spin2.TypeConInt, spin2.TypeConFloat:
		return true, t.Bits(), nil
	case spin2.TypePound:
		switch r := cur.get(); r.Type {
		case spin2.TypeRegister:
			e.note(langform.Separator, "#", symbols.PoundRegister)
			return true, r.Bits(), nil
		case spin2.TypeDatByte, spin2.TypeDatWord, spin2.TypeDatLong, spin2.TypeDatLongRes:
			// A DAT symbol is a register when its cog address is one.
			if addr := r.Bits() >> 20; addr < 0x400 {
				e.noteLabel(r, cur.mark()-1, false)
				e.note(langform.Separator, "#", symbols.PoundLabel)
				return true, addr, nil
			}
		}
		return false, 0, errtext.ExpectedRegister
	}
	return false, 0, nil
}

// toFloat evaluates FLOAT(x): an integer expression, as a float.
func (e *evaluator) toFloat() (uint32, error) {
	if err := e.floatTerm(); err != nil {
		return 0, err
	}
	if err := e.o.cur.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return 0, err
	}
	e.math = mathInt
	if err := e.exp(symbols.LowestPrecedence); err != nil {
		return 0, err
	}
	e.math = mathFloat
	if err := e.o.cur.expect(spin2.TypeRight, errtext.ExpectedRightParen); err != nil {
		return 0, err
	}
	e.note(langform.Method, "FLOAT", symbols.CallConstant)
	return pfloat.FromInt(int32(e.pop())), nil
}

// toInt evaluates ROUND(x) or TRUNC(x): a float expression, as an integer.
func (e *evaluator) toInt(round bool) (uint32, error) {
	if err := e.intTerm(); err != nil {
		return 0, err
	}
	if err := e.o.cur.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return 0, err
	}
	e.math = mathFloat
	if err := e.exp(symbols.LowestPrecedence); err != nil {
		return 0, err
	}
	e.math = mathInt
	if err := e.o.cur.expect(spin2.TypeRight, errtext.ExpectedRightParen); err != nil {
		return 0, err
	}
	name, convert := "TRUNC", pfloat.Trunc
	if round {
		name, convert = "ROUND", pfloat.Round
	}
	e.note(langform.Method, name, symbols.CallConstant)
	n, err := convert(e.pop())
	if errors.Is(err, pfloat.ErrOverflow) {
		return 0, errtext.FloatOverflowConvert
	}
	return uint32(n), err
}

// sizeof evaluates SIZEOF(structure): the size of the structure in bytes.
// It is an error in a CON or OBJ block, which come before the structures.
func (e *evaluator) sizeof() (uint32, error) {
	if e.o.inConOrObj() {
		return 0, errtext.SizeofOnlyIn
	}
	if err := e.intTerm(); err != nil {
		return 0, err
	}
	if err := e.o.cur.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return 0, err
	}
	if _, err := e.o.getObj(); err != nil {
		return 0, err
	}
	size, ok := e.o.sizeOfStruct()
	if !ok {
		return 0, errtext.ExpectedStructure
	}
	e.note(langform.Method, "SIZEOF", symbols.CallConstant)
	return size, e.o.cur.expect(spin2.TypeRight, errtext.ExpectedRightParen)
}

// offsetof evaluates OFFSETOF(structure.member): the offset of the member in
// bytes. It is an error in a CON or OBJ block.
func (e *evaluator) offsetof() (uint32, error) {
	if e.o.inConOrObj() {
		return 0, errtext.OffsetofOnlyIn
	}
	if err := e.intTerm(); err != nil {
		return 0, err
	}
	if err := e.o.cur.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return 0, err
	}
	off, err := e.o.offsetOf()
	if err != nil {
		return 0, err
	}
	e.note(langform.Method, "OFFSETOF", symbols.CallConstant)
	return off, e.o.cur.expect(spin2.TypeRight, errtext.ExpectedRightParen)
}

// inConOrObj reports whether the block being compiled is a CON or an OBJ
// block.
func (o *object) inConOrObj() bool { return o.block == inConBlock || o.block == inObjBlock }

// symbolConstant is the rest of constant: a name not yet defined, $, $$, a
// register, a method's local as inline PASM2 sees it, @ and a DAT symbol,
// or a DAT symbol.
func (e *evaluator) symbolConstant() (bool, uint32, error) {
	o := e.o
	cur := o.cur
	if e.mode.operand() && o.dat != nil {
		// A local label stands for the symbol of its scope, or for a name
		// not yet defined.
		if _, err := o.localSymbol(o.dat); err != nil {
			return false, 0, err
		}
	}
	if undefined, err := e.undefined(); undefined || err != nil {
		return true, 0, err
	}
	inline := o.dat != nil && o.dat.inline
	t := &cur.cur
	switch {
	case t.Type == spin2.TypeDollar:
		v, err := o.dollar()
		if err != nil {
			return false, 0, err
		}
		return true, v, e.intTerm()
	case t.Type == spin2.TypeDollar2:
		if !e.mode.operand() || o.dat == nil || !o.dat.inDitto {
			return false, 0, errtext.DittoIndexOnlyInDitto
		}
		o.noteForm(langform.Directive, "DITTO", symbols.DittoIndex)
		return true, o.dat.dittoIndex, nil
	case t.Type == spin2.TypeRegister:
		if o.block != inConBlock && !e.mode.operand() {
			return false, 0, errtext.RegisterNotAllowed
		}
		return true, t.Bits(), e.intTerm()
	case inline && (t.Type == spin2.TypeLocByte || t.Type == spin2.TypeLocWord):
		return false, 0, errtext.InlineLocalNotLong
	case inline && t.Type == spin2.TypeLocLong && (t.Bits()&3 != 0 || t.Bits() >= 16<<2):
		return false, 0, errtext.InlineLocalOutOfReach
	case inline && inlineLocal(t.Type):
		return true, t.Bits()>>2 + inlineLocalsBase, nil
	case t.Type == spin2.TypeAt:
		return e.address()
	case e.datSymbol(t):
		if err := e.intTerm(); err != nil {
			return false, 0, err
		}
		v := t.Bits()
		hub := true
		switch {
		case !e.mode.operand():
			// Outside an instruction, the symbol's hub offset.
		case v >= 0xFFF00000:
			// A hub label as an operand: its hub address.
			o.dat.orghSymbol = true
			if !o.pasmMode {
				v += uint32(o.dat.orghOffset)
			}
		default:
			v >>= 20 // a cog label as an operand: its cog address
			hub = false
		}
		e.noteLabel(*t, cur.mark()-1, hub)
		return true, v & 0xFFFFF, nil
	}
	return false, 0, nil
}

// inlineLocalsBase is the register inline PASM2 sees a method's first
// local long at.
const inlineLocalsBase = 0x1E0

// inlineLocal reports whether a local of type typ is one inline PASM2 can
// use: a long, a structure or a pointer.
func inlineLocal(typ spin2.ElementType) bool {
	switch typ {
	case spin2.TypeLocLong, spin2.TypeLocStruct, spin2.TypeLocBytePtr, spin2.TypeLocWordPtr,
		spin2.TypeLocLongPtr, spin2.TypeLocStructPtr:
		return true
	}
	return false
}

// address evaluates @ and a DAT symbol: the symbol's hub offset.
func (e *evaluator) address() (bool, uint32, error) {
	if err := e.intTerm(); err != nil {
		return false, 0, err
	}
	t, err := e.o.getObj()
	if err != nil {
		return false, 0, err
	}
	if e.datSymbol(&e.o.cur.cur) || t.Type == spin2.TypeHubLong {
		e.noteLabel(e.o.cur.cur, e.o.cur.mark()-1, true)
		return true, e.o.cur.cur.Bits() & 0xFFFFF, nil
	}
	undefined, err := e.undefined()
	if err != nil {
		return false, 0, err
	}
	if !undefined {
		return false, 0, errtext.ExpectedDatSymbol
	}
	return true, 0, nil
}

// noteLabel records t, read as the token at index tok, when it is a label of
// the object's DAT blocks: a term of a PASM2 operand or datum, or of a
// method's expression. hub is set when the term is the label's hub address
// or offset, and clear when it is its cog address.
func (e *evaluator) noteLabel(t token.Token, tok int, hub bool) {
	if o := e.o; o.rec != nil && o.isDatLabel(t.Name) {
		o.rec.labelTerm(t.Name, tok, t.Pos, o.dat != nil, hub)
	}
}

// datSymbol reports whether t is a DAT symbol. In an operand a reserved
// long is read as a long, and t is changed to say so.
func (e *evaluator) datSymbol(t *token.Token) bool {
	if e.mode.operand() && t.Type == spin2.TypeDatLongRes {
		t.Type = spin2.TypeDatLong
	}
	switch t.Type {
	case spin2.TypeDatByte, spin2.TypeDatWord, spin2.TypeDatLong:
		return true
	}
	return false
}

// undefined reports whether the current token is a name not yet defined,
// which makes the expression unresolved. A dot and a name after it are
// read with it, as a child object's constant not yet known. With
// resolveMust the name is an error.
func (e *evaluator) undefined() (bool, error) {
	cur := e.o.cur
	if cur.cur.Type != spin2.TypeUndefined {
		return false, nil
	}
	name := cur.cur.Name
	e.unresolved = true
	if cur.accept(spin2.TypeDot) {
		if _, ok := e.o.getSymbol(); !ok {
			return false, errtext.ExpectedConstantName
		}
	}
	if e.resolve == resolveMust {
		// A compile that goes on past the name reports it once, and the
		// expression is unknown.
		if err := e.o.useMissing(name, errtext.UndefinedSymbol); err != nil {
			return false, err
		}
	}
	return true, nil
}

const signBit = 0x80000000

// operatorOf returns the operator table row of an operator token.
func operatorOf(t token.Token) (symbols.OpInfo, bool) {
	if t.Type != spin2.TypeOp {
		return symbols.OpInfo{}, false
	}
	return symbols.UnpackOp(t.Bits()), true
}

// isPlus reports whether t is + or +., which a term ignores in front of it.
func isPlus(t token.Token) bool {
	op, ok := operatorOf(t)
	return ok && (op.Op == spin2.OpAdd || op.Op == spin2.OpFadd)
}

// subToNeg makes a - token a negation and reports whether it was one.
func subToNeg(t *token.Token) bool {
	if op, ok := operatorOf(*t); !ok || op.Op != spin2.OpSub {
		return false
	}
	t.Value = int64(symbols.OcNeg.Value())
	return true
}

// fsubToFneg makes a -. token a float negation.
func fsubToFneg(t *token.Token) {
	if op, ok := operatorOf(*t); ok && op.Op == spin2.OpFsub {
		t.Value = int64(symbols.OcFneg.Value())
	}
}
