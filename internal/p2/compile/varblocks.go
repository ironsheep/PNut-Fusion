package compile

import (
	"errors"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// varBlocks lays out the object's VAR blocks: each variable takes the next
// place in the object's variables, which start at 4, after the long that
// points to the object, and the variables end at a long. A line is a list of
// names, each of the size, the pointer or the structure the last type on
// the line gave, and an optional count in brackets. ALIGNW and ALIGNL align
// the next variable.
func (o *object) varBlocks() error {
	c := o.cur
	o.block = inVarBlock
	defer func() { o.block = inOtherBlock }()
	o.varSize = varsStart
	o.varSizes = make(map[string]int)
	c.reset(0)
	for {
		found, err := o.nextBlock(spin2.BlockVar)
		if err != nil || !found {
			return o.finishVar(err)
		}
		if o.rec != nil {
			at := o.blockStart()
			o.rec.varStatement(at, o.blockEnd(at.File))
		}
		for {
			if _, err := o.getObj(); err != nil {
				return err
			}
			if c.cur.Type == spin2.TypeEnd {
				if _, err := o.getObj(); err != nil {
					return err
				}
			}
			if c.cur.Type == spin2.TypeEndFile {
				break
			}
			if c.cur.Type == spin2.TypeBlock { // an empty VAR block
				c.back()
				break
			}
			c.back()
			if err := o.varLine(); err != nil {
				return err
			}
			if c.peek() == spin2.TypeBlock {
				break
			}
		}
	}
}

// finishVar ends the VAR blocks: the variables end at a long.
func (o *object) finishVar(err error) error {
	if err != nil {
		return err
	}
	if err := o.alignVar(0b11); err != nil {
		return err
	}
	o.ownVar = o.varSize
	o.rec.varsEnd(o.ownVar)
	return nil
}

// blockStart is where the block the cursor has just entered begins: its
// block word, the last read.
func (o *object) blockStart() token.Pos {
	for i := o.cur.mark() - 1; i >= 0; i-- {
		if t := o.cur.toks[i]; t.Type == spin2.TypeBlock {
			return t.Pos
		}
	}
	return o.cur.cur.Pos
}

// varLine lays out the variables of one line.
//
// In a compile that goes on past its errors, an item that fails is reported,
// and the line goes on at its next item. The names the item declares are
// failed. A limit of the variables' space is not an item's error: it ends the
// VAR blocks, as it does any compile.
func (o *object) varLine() error {
	l := varLineType{typ: spin2.TypeVarLong, size: 4}
	for {
		start := o.cur.mark()
		more, err := o.varItem(&l)
		if err != nil {
			if o.s.errs == nil || isVarSpaceLimit(err) {
				return err
			}
			if err := o.definitionFailed(err, start, o.exceptAt(err, errtext.ExpectedVarStart, errtext.ExpectedVarName)); err != nil {
				return err
			}
			more = o.varItemFailed(start)
		}
		if !more {
			return nil
		}
	}
}

// varItem lays out one item of a VAR line, an alignment or a variable, and
// reads the comma or the end of the line after it, and reports whether
// another item follows.
func (o *object) varItem(l *varLineType) (bool, error) {
	c := o.cur
	from := c.mark()
	if _, err := o.getObj(); err != nil {
		return false, err
	}
	if mask, ok := alignMask(c.cur); ok {
		before := o.varSize
		if err := o.alignVar(mask); err != nil {
			return false, err
		}
		if o.varSize != before {
			o.image.forms.Declare(formKey(langform.Directive, c.cur.Name, symbols.PaddedVar))
		}
		o.rec.align(mask)
	} else if err := o.varName(l); err != nil {
		return false, err
	}
	o.declareNames(from)
	return o.commaOrEnd()
}

// varItemFailed passes over the VAR item that began at start and failed, and
// reports whether another item follows. Each name the item declares, outside
// its brackets, that has not been defined is failed.
func (o *object) varItemFailed(start int) bool {
	toks := o.cur.toks
	end := o.failedItemEnd(start)
	o.rec.passedOver(toks[start:end])
	depth := 0
	for i := start; i < end; i++ {
		switch t := toks[i]; t.Type {
		case spin2.TypeLeft, spin2.TypeLeftb:
			depth++
		case spin2.TypeRight, spin2.TypeRightb:
			depth--
		case spin2.TypeUndefined:
			if _, defined := o.lookupIn(t.Name, symbols.Own); depth == 0 && !defined {
				o.markFailed(t.Name)
			}
		}
	}
	return o.resumeItem(end)
}

// isVarSpaceLimit reports whether err is an error of the limit of the
// variables' space.
func isVarSpaceLimit(err error) bool {
	return errors.Is(err, errtext.VarSpace) || errors.Is(err, errtext.VarSpaceCount) || errors.Is(err, errtext.VarSpaceAlign)
}

// varLineType is the type the last variable of a VAR line was given, which
// the variables after it on the line take unless they give their own: its
// type, its size, and the structure it is or points to. The structure is
// kept by a variable that gives a size, as PNut keeps it. given is set once a
// variable gives a type, and failed when the type is one whose definition
// failed.
type varLineType struct {
	typ    spin2.ElementType
	size   int
	id     uint32
	given  bool
	failed bool
}

// varName lays out one variable of a line, whose type the line's last type
// set, and which this variable's own type may change.
//
// A variable whose type's definition failed is failed, and takes no room: the
// variables after it are where the source puts them or sooner, and the limits
// on the space are not reported once an error is held.
func (o *object) varName(l *varLineType) error {
	c := o.cur
	if o.failedType() {
		l.failed = true
		if _, err := o.getObj(); err != nil {
			return err
		}
		return o.failedVariable()
	}
	hadType := false
	if c.cur.Type == spin2.TypeSize {
		n := spin2.ElementType(c.cur.Value)
		l.size, l.typ = 1<<n, spin2.TypeVarByte+n
		hadType = true
		if _, err := o.getObj(); err != nil {
			return err
		}
	}
	if c.cur.Type == spin2.TypeConStruct {
		hadType = true
		l.id = c.cur.Bits()
		l.size = int(o.structSize(l.id))
		l.typ = spin2.TypeVarStruct
		if _, err := o.getObj(); err != nil {
			return err
		}
	}
	isPtr, err := o.checkPtr()
	if err != nil {
		return err
	}
	if isPtr {
		hadType = true
		l.size = 4
		if c.cur.Type == spin2.TypeSize {
			l.typ = spin2.TypeVarBytePtr + spin2.ElementType(c.cur.Value)
		} else {
			l.id = c.cur.Bits()
			l.typ = spin2.TypeVarStructPtr
		}
		if _, err := o.getObj(); err != nil {
			return err
		}
	}
	if hadType {
		l.given, l.failed = true, false
	} else if l.failed && c.cur.Type == spin2.TypeUndefined {
		return o.failedVariable()
	}
	if o.taken(c.cur) && !hadType {
		return errtext.ExpectedVarStart
	}
	c.back()
	if _, err := o.getObj(); err != nil {
		return err
	}
	if o.taken(c.cur) {
		return errtext.ExpectedVarName
	}
	name, namePos := c.cur.Name, c.cur.Pos
	count := uint32(1)
	hasCount := c.accept(spin2.TypeLeftb)
	if hasCount {
		if isPointer(l.typ) {
			return errtext.PointerArray
		}
		n, err := o.getValue(exprInt, resolveMust)
		if err != nil {
			return err
		}
		if n.resolved && n.v > objSizeLimit {
			return errtext.VarSpaceCount
		}
		// A count that is not known takes no room: the variables after it are
		// where the source puts them or sooner, and the limits on the space
		// are not reported once an error is held.
		count = n.v
		if err := c.expect(spin2.TypeRightb, errtext.ExpectedRightBrack); err != nil {
			return err
		}
	}
	// A removed variable takes no room and defines no name.
	if drop, err := o.dropsVariable(name); err != nil || drop {
		return err
	}
	at := o.varSize
	if o.varSize += int(count) * l.size; o.varSize >= objSizeLimit {
		return errtext.VarSpace
	}
	o.main.Add(name, symbols.Own, symbol{Type: l.typ, Value: l.id<<20 | uint32(at)})
	o.varSizes[name] = int(count) * l.size
	o.rec.variable(name, at, int(count)*l.size, namePos)
	switch {
	case hadType:
		o.declareForm(symbols.VarDeclaration, symbols.VariableTypeForm(l.typ))
	case l.given:
		o.declareForm(symbols.VarDeclaration, symbols.TypeBefore)
	default:
		o.declareForm(symbols.VarDeclaration, symbols.TypeNone)
	}
	if hasCount {
		o.declareForm(symbols.VarDeclaration, symbols.WithCount)
	}
	return nil
}

// failedVariable passes over the variable whose name is the current token, of
// a type whose definition failed: the name is failed, and its count is read
// past.
func (o *object) failedVariable() error {
	c := o.cur
	if o.taken(c.cur) {
		return errtext.ExpectedVarName
	}
	o.markFailed(c.cur.Name)
	if c.accept(spin2.TypeLeftb) {
		return o.scanToRightBracket()
	}
	return nil
}

// alignMask reports whether the token is ALIGNW or ALIGNL, and gives the
// mask of the alignment.
func alignMask(t token.Token) (int, bool) {
	if t.Type != spin2.TypeAsmDir {
		return 0, false
	}
	switch spin2.Directive(t.Value) {
	case spin2.DirAlignw:
		return 0b01, true
	case spin2.DirAlignl:
		return 0b11, true
	}
	return 0, false
}

// alignVar moves the next variable to the alignment the mask gives. The
// limit is tested only when alignment moved it.
func (o *object) alignVar(mask int) error {
	if o.varSize&mask != 0 {
		if o.varSize = (o.varSize | mask) + 1; o.varSize >= objSizeLimit {
			return errtext.VarSpaceAlign
		}
	}
	return nil
}

// isPointer reports whether a variable type is a pointer.
func isPointer(t spin2.ElementType) bool {
	switch t {
	case spin2.TypeVarBytePtr, spin2.TypeVarWordPtr, spin2.TypeVarLongPtr, spin2.TypeVarStructPtr:
		return true
	}
	return false
}
