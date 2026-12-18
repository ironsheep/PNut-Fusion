package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// varOp is what the bytecode does with a variable once it is set up.
type varOp uint8

const (
	opNone   varOp = iota
	opRead         // push its value
	opWrite        // pop a value into it
	opAssign       // apply an assignment bytecode to it
)

// varRef is a variable a method's statement names, as read from the
// tokens: what it is, where, and what follows it. The tokens after the
// variable are read again when it is compiled: next is where they start.
type varRef struct {
	typ  spin2.ElementType
	addr uint32 // the address; for a structure, its id above bit 20 too
	next int    // the cursor mark after the variable's name
	size uint32 // 0, 1 or 2 for byte, word, long

	sizeOverride   bool // .BYTE, .WORD or .LONG after the name
	index          bool // [index]
	bitfield       bool // .[bitfield]
	bitfieldConst  bool // the bitfield is a constant
	bitfieldStruct bool // the bitfield is a structure member's named one
	bitfieldDesc   uint32

	op       varOp
	assign   spin2.ByteCode // the assignment bytecode, for opAssign
	modifier spin2.ByteCode // a pointer's ++ or -- with its push, or 0

	structBWL  bool   // a structure path that ends at a BYTE, WORD or LONG
	structSize uint32 // the size of the structure, or of the member

	// name is the variable's name as the statement wrote it, upper case; ""
	// for a pointer a structure path reads.
	name string
	// whole is set when the address of a structure is taken for its own
	// bytes alone: a copy, a compare or a fill.
	whole bool
}

func isStruct(t spin2.ElementType) bool {
	switch t {
	case spin2.TypeConStruct, spin2.TypeLocStruct, spin2.TypeVarStruct, spin2.TypeDatStruct:
		return true
	}
	return isStructPtr(t)
}

func isPtr(t spin2.ElementType) bool {
	switch t {
	case spin2.TypeVarBytePtr, spin2.TypeVarWordPtr, spin2.TypeVarLongPtr,
		spin2.TypeLocBytePtr, spin2.TypeLocWordPtr, spin2.TypeLocLongPtr:
		return true
	}
	return isStructPtr(t)
}

func isStructPtr(t spin2.ElementType) bool {
	return t == spin2.TypeVarStructPtr || t == spin2.TypeLocStructPtr
}

func isPtrValue(t spin2.ElementType) bool {
	switch t {
	case spin2.TypeLocBytePtrVal, spin2.TypeVarBytePtrVal, spin2.TypeLocWordPtrVal,
		spin2.TypeVarWordPtrVal, spin2.TypeLocLongPtrVal, spin2.TypeVarLongPtrVal:
		return true
	}
	return isStructPtrValue(t)
}

func isStructPtrValue(t spin2.ElementType) bool {
	return t == spin2.TypeLocStructPtrVal || t == spin2.TypeVarStructPtrVal
}

// emit writes one bytecode.
func (o *object) emit(b spin2.ByteCode) { o.image.put(byte(b)) }

// emitRfvar writes an unsigned RFVAR operand.
func (o *object) emitRfvar(v uint32) { o.image.putAll(encodeRfvar(v)) }

// emitRfvars writes a signed RFVARS operand.
func (o *object) emitRfvars(v uint32) { o.image.putAll(encodeRfvars(v)) }

// checkVariable reads the current token as a variable, if it is one, with
// what follows it that belongs to it: a pointer's ++ or --, a size
// override, an index, a structure path and a bitfield. The tokens of the
// indexes and bitfields are read but not compiled; compileVar reads them
// again.
func (o *object) checkVariable() (*varRef, bool, error) {
	c := o.cur
	typ := c.cur.Type
	addr := c.cur.Bits()
	switch typ {
	case spin2.TypeRecv:
		typ, addr = spin2.TypeRegister, mrecvReg
	case spin2.TypeSend:
		typ, addr = spin2.TypeRegister, msendReg
	}
	v := &varRef{typ: typ, addr: addr, next: c.mark(), name: c.cur.Name}
	if !isStruct(typ) {
		v.addr &= 0xFFFFF
	}

	switch {
	case isPtr(typ):
		if c.accept(spin2.TypeLeftb) {
			op := c.get().Type
			if c.accept(spin2.TypeRightb) {
				switch op {
				case spin2.TypeInc:
					v.modifier = spin2.BcVarPostincPush
				case spin2.TypeDec:
					v.modifier = spin2.BcVarPostdecPush
				default:
					c.back()
					c.back()
					c.back()
				}
			} else {
				c.back()
				c.back()
			}
		}
		v.next = c.mark()
		if isStruct(typ) {
			return v, true, o.checkStructVariable(v)
		}
	case c.cur.Type == spin2.TypeLeftb:
		t := c.get()
		inner, innerValue := t.Type, t.Bits()
		if err := c.expect(spin2.TypeRightb, errtext.ExpectedRightBrack); err != nil {
			return nil, false, err
		}
		if isPtr(inner) {
			v.typ = inner + 4
			v.addr = innerValue
			v.next = c.mark()
			v.name = t.Name
			return v, true, nil
		}
		switch inner {
		case spin2.TypeInc:
			v.modifier = spin2.BcVarPreincPush
		case spin2.TypeDec:
			v.modifier = spin2.BcVarPredecPush
		default:
			return nil, false, errtext.ExpectedPointerOrIncDec
		}
		if t := c.get(); !isPtr(t.Type) {
			return nil, false, errtext.ExpectedPointer
		}
		typ = c.cur.Type
		v.typ, v.addr = typ, c.cur.Bits()
		v.next = c.mark()
		v.name = c.cur.Name
		if isStruct(typ) {
			return v, true, o.checkStructVariable(v)
		}
	case isStruct(c.cur.Type):
		return v, true, o.checkStructVariable(v)
	}

	v.addr &= 0xFFFFF
	var err error
	switch typ {
	case spin2.TypeLocByte, spin2.TypeLocWord, spin2.TypeLocLong:
		err = o.checkPlainVariable(v, spin2.TypeLocByte, typ)
	case spin2.TypeLocBytePtr, spin2.TypeLocWordPtr, spin2.TypeLocLongPtr:
		err = o.checkPlainVariable(v, spin2.TypeLocBytePtr, typ)
	case spin2.TypeVarByte, spin2.TypeVarWord, spin2.TypeVarLong:
		err = o.checkPlainVariable(v, spin2.TypeVarByte, typ)
	case spin2.TypeVarBytePtr, spin2.TypeVarWordPtr, spin2.TypeVarLongPtr:
		err = o.checkPlainVariable(v, spin2.TypeVarBytePtr, typ)
	case spin2.TypeDatByte, spin2.TypeDatWord, spin2.TypeDatLong:
		err = o.checkPlainVariable(v, spin2.TypeDatByte, typ)
	case spin2.TypeHubByte, spin2.TypeHubWord, spin2.TypeHubLong:
		err = o.checkPlainVariable(v, spin2.TypeHubByte, typ)
	case spin2.TypeReg:
		if err := c.expect(spin2.TypeLeftb, errtext.ExpectedLeftBrack); err != nil {
			return nil, false, err
		}
		r, err := o.getValue(exprOperandInt, resolveMust)
		if err != nil {
			return nil, false, err
		}
		if r.resolved && (int32(r.v) < 0 || r.v > 511) {
			return nil, false, errtext.RegisterRange
		}
		if err := c.expect(spin2.TypeRightb, errtext.ExpectedRightBrack); err != nil {
			return nil, false, err
		}
		v.typ, v.addr, v.next = spin2.TypeRegister, r.v, c.mark()
		if err := o.checkVarIndex(v); err != nil {
			return nil, false, err
		}
		if err := o.checkVarBitfield(v); err != nil {
			return nil, false, err
		}
	case spin2.TypeField:
		if err := o.skipIndex(); err != nil {
			return nil, false, err
		}
		err = o.checkVarIndex(v)
	case spin2.TypeRegister:
		if err := o.checkVarIndex(v); err != nil {
			return nil, false, err
		}
		err = o.checkVarBitfield(v)
	case spin2.TypeSize:
		found, err := o.checkIndex()
		if err != nil {
			return nil, false, err
		}
		if !found {
			return v, false, nil
		}
		v.size = addr
		if err := o.checkVarIndex(v); err != nil {
			return nil, false, err
		}
		if err := o.checkVarBitfield(v); err != nil {
			return nil, false, err
		}
	default:
		return v, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return v, true, nil
}

// checkPlainVariable reads what may follow a byte, word or long variable or
// pointer: a size override, an index and a bitfield.
func (o *object) checkPlainVariable(v *varRef, base, typ spin2.ElementType) error {
	v.typ = base
	v.size = uint32(typ - base)
	if c := o.cur; c.accept(spin2.TypeDot) {
		if t := c.get(); t.Type == spin2.TypeSize {
			v.size = t.Bits()
			v.sizeOverride = true
		} else {
			c.back()
			c.back()
		}
	}
	if err := o.checkVarIndex(v); err != nil {
		return err
	}
	return o.checkVarBitfield(v)
}

// checkStructVariable reads the path of a structure variable, compiling it
// to learn what it ends at, and the bitfield after a BYTE, WORD or LONG
// member.
func (o *object) checkStructVariable(v *varRef) error {
	st, err := o.skipStructSetup(v.typ, v.addr, v.modifier)
	if err != nil {
		return err
	}
	v.structBWL = st.flags == structBWL
	v.structSize = st.size
	if !v.structBWL {
		return nil
	}
	if st.bitfield != 0 {
		v.bitfield = true
		v.bitfieldStruct = true
		v.bitfieldDesc = st.bitfield & 0xFFFF
		o.cur.get() // the dot
		o.cur.get() // the bitfield's name
		return nil
	}
	return o.checkVarBitfield(v)
}

// checkVarIndex reads an index, if one follows.
func (o *object) checkVarIndex(v *varRef) error {
	found, err := o.checkIndex()
	if found {
		v.index = true
	}
	return err
}

// checkVarBitfield reads a bitfield, .[bit] or .[high..low], if one follows,
// and notes whether it is constant.
func (o *object) checkVarBitfield(v *varRef) error {
	c := o.cur
	if !c.accept(spin2.TypeDot) {
		return nil
	}
	v.bitfield = true
	if err := c.expect(spin2.TypeLeftb, errtext.ExpectedLeftBrack); err != nil {
		return err
	}
	first, ok, err := o.skipExpressionCheckCon()
	if err != nil {
		return err
	}
	v.bitfieldConst = ok
	v.bitfieldDesc = first & 0x3FF
	if c.accept(spin2.TypeDotdot) {
		second, ok, err := o.skipExpressionCheckCon()
		if err != nil {
			return err
		}
		if !ok {
			v.bitfieldConst = false
		}
		low := second & 0x3FF
		v.bitfieldDesc = ((v.bitfieldDesc-low)&0x1F)<<5 | low&0x1F
	}
	return c.expect(spin2.TypeRightb, errtext.ExpectedRightBrack)
}

// checkIndex reads an index, [expression], if one follows, without
// compiling it.
func (o *object) checkIndex() (bool, error) {
	if !o.cur.accept(spin2.TypeLeftb) {
		return false, nil
	}
	if err := o.skipExpression(); err != nil {
		return true, err
	}
	return true, o.cur.expect(spin2.TypeRightb, errtext.ExpectedRightBrack)
}

// skipIndex reads [expression] without compiling it.
func (o *object) skipIndex() error {
	if err := o.cur.expect(spin2.TypeLeftb, errtext.ExpectedLeftBrack); err != nil {
		return err
	}
	if err := o.skipExpression(); err != nil {
		return err
	}
	return o.cur.expect(spin2.TypeRightb, errtext.ExpectedRightBrack)
}

// compileIndex compiles [expression].
func (o *object) compileIndex() error {
	if err := o.cur.expect(spin2.TypeLeftb, errtext.ExpectedLeftBrack); err != nil {
		return err
	}
	if err := o.compileExpression(); err != nil {
		return err
	}
	return o.cur.expect(spin2.TypeRightb, errtext.ExpectedRightBrack)
}

// compileIndexCheckCon compiles [expression], unless it is a constant,
// whose value it returns.
func (o *object) compileIndexCheckCon() (uint32, bool, error) {
	if err := o.cur.expect(spin2.TypeLeftb, errtext.ExpectedLeftBrack); err != nil {
		return 0, false, err
	}
	v, ok, err := o.compileExpressionCheckCon()
	if err != nil {
		return 0, false, err
	}
	return v, ok, o.cur.expect(spin2.TypeRightb, errtext.ExpectedRightBrack)
}

// skipExpression reads an expression and writes nothing for it.
func (o *object) skipExpression() error {
	at := o.image.offset()
	o.rec.mute()
	err := o.compileExpression()
	o.rec.unmute()
	o.image.setOffset(at)
	return err
}

// skipExpressionCheckCon reads an expression, writes nothing for it, and
// returns its value if it is a constant.
func (o *object) skipExpressionCheckCon() (uint32, bool, error) {
	at := o.image.offset()
	o.rec.mute()
	v, ok, err := o.compileExpressionCheckCon()
	o.rec.unmute()
	o.image.setOffset(at)
	return v, ok, err
}

// getVariable reads a variable, which must follow.
func (o *object) getVariable() (*varRef, error) {
	if _, err := o.getObj(); err != nil {
		return nil, err
	}
	v, ok, err := o.checkVariable()
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errtext.ExpectedVariable
	}
	return v, nil
}

// compileVarRead compiles a read of the variable that follows.
func (o *object) compileVarRead() error { return o.compileVarAs(opRead) }

// compileVarWrite compiles a write of the variable that follows.
func (o *object) compileVarWrite() error { return o.compileVarAs(opWrite) }

func (o *object) compileVarAs(op varOp) error {
	v, err := o.getVariable()
	if err != nil {
		return err
	}
	v.op = op
	return o.compileVar(v)
}

// compileVarPre compiles the assignment bc to the variable that follows.
func (o *object) compileVarPre(bc spin2.ByteCode) error {
	v, err := o.getVariable()
	if err != nil {
		return err
	}
	return o.compileVarAssign(v, bc)
}

// compileVarAssign compiles the assignment bc to v.
func (o *object) compileVarAssign(v *varRef, bc spin2.ByteCode) error {
	v.op = opAssign
	v.assign = bc
	return o.compileVar(v)
}

// compileVarExpression compiles the expression that follows, then the
// assignment bc to v.
func (o *object) compileVarExpression(v *varRef, bc spin2.ByteCode) error {
	if err := o.compileExpression(); err != nil {
		return err
	}
	return o.compileVarAssign(v, bc)
}

// compileVarClearSetInst compiles var~ or var~~ as a statement: a write of
// 0 or -1.
func (o *object) compileVarClearSetInst(v *varRef, set bool) error {
	o.emit(clearSetConstant(set))
	v.op = opWrite
	return o.compileVar(v)
}

// compileVarClearSetTerm compiles var~ or var~~ as a term: the variable's
// value, swapped for 0 or -1.
func (o *object) compileVarClearSetTerm(v *varRef, set bool) error {
	o.emit(clearSetConstant(set))
	return o.compileVarAssign(v, spin2.BcVarSwap)
}

// clearSetConstant is the bytecode of the constant ~~ (-1) or ~ (0) writes.
func clearSetConstant(set bool) spin2.ByteCode {
	if set {
		return spin2.BcConN1_14
	}
	return spin2.BcConN1_14 + 1
}

// compileVar compiles the setup of v and its read, write or assignment. The
// tokens after the variable's name are read again from v.next; the cursor
// is left where it was.
func (o *object) compileVar(v *varRef) error {
	c := o.cur
	resume := c.mark()
	c.reset(v.next)
	if err := o.compileVarAt(v); err != nil {
		return err
	}
	c.reset(resume)
	return nil
}

func (o *object) compileVarAt(v *varRef) error {
	c := o.cur
	if v.bitfield && !v.bitfieldConst && !v.bitfieldStruct {
		if err := o.compileRuntimeBitfield(v); err != nil {
			return err
		}
	}

	switch {
	case isPtrValue(v.typ):
		return o.compilePtrValue(v)
	case isPtr(v.typ) && !isStructPtr(v.typ):
		ptr := &varRef{
			typ:    v.typ + 4 + spin2.ElementType(v.size),
			addr:   v.addr,
			next:   v.next,
			size:   v.size,
			op:     opRead,
			assign: v.modifier,
			name:   v.name,
		}
		if v.modifier != 0 {
			ptr.op = opAssign
		}
		if err := o.compileVar(ptr); err != nil {
			return err
		}
		if v.sizeOverride {
			if err := o.getDotSize(); err != nil {
				return err
			}
		}
		if v.index {
			if err := o.compileIndex(); err != nil {
				return err
			}
			o.emit(spin2.BcSetupBytePbPi + spin2.ByteCode(v.size))
		} else {
			o.emit(spin2.BcSetupBytePa + spin2.ByteCode(v.size))
		}
		return o.compileVarTail(v)
	case isStruct(v.typ):
		st, err := o.compileStructSetup(v.typ, v.addr, v.modifier)
		if err != nil {
			return err
		}
		if st.flags != structBWL || st.indexMode > 1 {
			switch v.typ {
			case spin2.TypeVarStruct:
				o.noteStruct(v, st)
			case spin2.TypeDatStruct:
				o.noteDatStruct(v, st)
			}
		}
		if st.flags != structBWL {
			if v.op == opAssign {
				if v.assign != spin2.BcGetAddr {
					return errtext.StructOnlyAddress
				}
				o.image.put(0)
				return nil
			}
			if err := checkStructStackFit(st.size); err != nil {
				return err
			}
			flagged := st.size
			if v.op != opWrite {
				flagged |= 0x80
			}
			o.image.put(byte(flagged))
			return nil
		}
		if v.typ == spin2.TypeConStruct || isStructPtr(v.typ) || st.indexMode > 1 {
			return o.compileVarTail(v)
		}
		if st.indexMode == 1 {
			v.index = true
		}
		v.typ -= 3 // the structure's base, as a byte variable of the same kind
		v.size = st.wordSize
		v.addr = st.addr
		o.image.setOffset(st.objPtr)
		c.reset(st.elemMark)
	}

	switch v.typ {
	case spin2.TypeField:
		if err := o.compileIndex(); err != nil {
			return err
		}
		if v.index {
			if err := o.compileIndex(); err != nil {
				return err
			}
			o.emit(spin2.BcSetupFieldPi)
		} else {
			o.emit(spin2.BcSetupFieldP)
		}
		return o.compileVarReadWriteAssign(v)
	case spin2.TypeRegister:
		return o.compileRegister(v)
	case spin2.TypeSize:
		base := o.addressBase()
		o.rec.openBase(base.name)
		if err := o.compileIndex(); err != nil {
			return err
		}
		o.rec.closeBase()
		if v.index {
			if base.name != "" {
				base.idx, base.known = o.peekIndex()
			}
			if err := o.compileIndex(); err != nil {
				return err
			}
			o.emit(spin2.BcSetupBytePbPi + spin2.ByteCode(v.size))
		} else {
			o.emit(spin2.BcSetupBytePa + spin2.ByteCode(v.size))
		}
		if base.name != "" {
			o.noteBase(v, base)
		}
		return o.compileVarTail(v)
	}

	if v.sizeOverride {
		if err := o.getDotSize(); err != nil {
			return err
		}
	}
	firstLong := v.size == 2 && v.addr&3 == 0 && v.addr < 16*4 && !v.index
	switch {
	case v.typ == spin2.TypeVarByte && firstLong:
		o.noteVar(v, 0, true)
		o.emit(spin2.BcSetupVar0_15 + spin2.ByteCode(v.addr>>2))
		o.emittedVariable("VAR", "first 16 longs")
		return o.compileVarTail(v)
	case v.typ == spin2.TypeLocByte && firstLong:
		n := spin2.ByteCode(v.addr >> 2)
		switch {
		case v.bitfield || v.op == opAssign:
			o.emit(spin2.BcSetupLocal0_15 + n)
			o.emittedVariable("local", "first 16 longs")
			return o.compileVarTail(v)
		case v.op == opWrite:
			o.emit(spin2.BcWriteLocal0_15 + n)
		default:
			o.emit(spin2.BcReadLocal0_15 + n)
		}
		o.emittedVariable("local", "first 16 longs")
		return nil
	case v.typ == spin2.TypeHubByte:
		o.compileConstant(v.addr)
		if v.index {
			if err := o.compileIndex(); err != nil {
				return err
			}
			o.emit(spin2.BcSetupBytePbPi + spin2.ByteCode(v.size))
		} else {
			o.emit(spin2.BcSetupBytePa + spin2.ByteCode(v.size))
		}
		return o.compileVarTail(v)
	}

	access := spin2.BcSetupBytePbase + spin2.ByteCode(v.size*6)
	switch v.typ {
	case spin2.TypeVarByte:
		access++
	case spin2.TypeLocByte:
		access += 2
	}
	form := "offset"
	if v.index {
		idx, ok, err := o.compileIndexCheckCon()
		if err != nil {
			return err
		}
		switch v.typ {
		case spin2.TypeVarByte:
			o.noteVar(v, idx, ok)
		case spin2.TypeDatByte:
			o.noteDatLabel(v, idx, ok)
		}
		if ok {
			o.emit(access)
			o.emitRfvar(v.addr + idx<<v.size)
		} else {
			form = "offset and index"
			o.emit(access + 3)
			o.emitRfvar(v.addr)
		}
	} else {
		switch v.typ {
		case spin2.TypeVarByte:
			o.noteVar(v, 0, true)
		case spin2.TypeDatByte:
			o.noteDatLabel(v, 0, true)
		}
		o.emit(access)
		o.emitRfvar(v.addr)
	}
	o.emittedVariable(variableHolder(v.typ), form)
	return o.compileVarTail(v)
}

// noteVar records an access to a variable of the object's own, v, set up
// with a constant index idx when known: its reach, from the setup's size and
// any bitfield, and whether its address is taken.
func (o *object) noteVar(v *varRef, idx uint32, known bool) {
	if o.rec == nil {
		return
	}
	if v.size == 2 && !v.index {
		o.rec.alignedAccess(v.name, v.addr)
	}
	a := varAccess{name: v.name, addr: v.addr}
	switch {
	case v.op == opAssign && (v.assign == spin2.BcGetAddr || v.assign == spin2.BcGetField):
		a.kind = accessAddress
		o.blockAccess(&a, v)
	case !known || v.bitfield && !v.bitfieldConst && !v.bitfieldStruct:
		a.kind = accessRunTime
	default:
		a.kind = accessData
		a.start = int64(int32(v.addr + idx<<v.size))
		a.length = v.reach(1 << v.size)
		a.reason = dce.ConstantIndex
		if v.sizeOverride {
			a.reason = dce.SizeOverride
		}
	}
	o.rec.access(a, o.varPos(v))
}

// blockAccess makes a, the address of v taken with @, the base of a reach when
// it is the @name parameter of a fill, move, swap or compare whose count is
// constant: what it can touch is then known, as for BYTE, WORD or LONG[@name][i].
func (o *object) blockAccess(a *varAccess, v *varRef) {
	if length, ok := o.blockReach[v.next-1]; ok && v.op == opAssign && v.assign == spin2.BcGetAddr {
		a.kind, a.start, a.length = accessBase, int64(int32(v.addr)), length
	}
}

// reach is the bytes from its setup's address an access to v of size bytes
// reaches: the size, or the bits a constant bitfield names, from the bit it
// starts at, if they run further.
func (v *varRef) reach(size int64) int64 {
	if !v.bitfield {
		return size
	}
	desc := v.bitfieldDesc
	bits := int64(desc&0x1F) + int64(desc>>5&0x1F) + 1
	return max(size, (bits+7)/8)
}

// noteStruct records an access to a structure variable of the object's own,
// v, whose path st set up: the structure, a member structure, or a member
// whose index is known only at run time.
func (o *object) noteStruct(v *varRef, st structSetup) {
	if o.rec == nil {
		return
	}
	a := varAccess{name: v.name, addr: v.addr & 0xFFFFF}
	switch {
	case st.live > 0:
		a.kind = accessRunTime
	case v.op == opAssign && !v.whole:
		a.kind = accessAddress
	default:
		a.kind = accessData
		a.start, a.length, a.reason = int64(st.reach), int64(st.size), dce.ConstantIndex
	}
	o.rec.access(a, o.varPos(v))
}

// noteDatLabel records an access to a label of the object's DAT blocks, v,
// set up with a constant index idx when known: its name alone, its reach,
// from the setup's size and any bitfield, or its address taken.
func (o *object) noteDatLabel(v *varRef, idx uint32, known bool) {
	if o.rec == nil {
		return
	}
	a := varAccess{name: v.name, addr: v.addr}
	switch {
	case v.op == opAssign && (v.assign == spin2.BcGetAddr || v.assign == spin2.BcGetField):
		a.kind = accessAddress
		o.blockAccess(&a, v)
	case !known || v.bitfield && !v.bitfieldConst && !v.bitfieldStruct:
		a.kind = accessRunTime
	case !v.index && !v.sizeOverride && !v.bitfield && !v.structBWL:
		o.rec.label(v.name, v.next-1, o.varPos(v), false, labelUse{kind: useNamed})
		return
	default:
		a.kind = accessData
		a.start = int64(int32(v.addr + idx<<v.size))
		a.length = v.reach(1 << v.size)
		a.reason = dce.ConstantIndex
		if v.sizeOverride {
			a.reason = dce.SizeOverride
		}
	}
	o.rec.labelAccess(a, v.next-1, o.varPos(v))
}

// noteDatStruct records an access to a structure the object's DAT blocks
// declare, v, whose path st set up: the structure, a member structure, or a
// member whose index is known only at run time.
func (o *object) noteDatStruct(v *varRef, st structSetup) {
	if o.rec == nil {
		return
	}
	a := varAccess{name: v.name, addr: v.addr & 0xFFFFF}
	switch {
	case st.live > 0:
		a.kind = accessRunTime
	case v.op == opAssign && !v.whole:
		a.kind = accessAddress
	default:
		a.kind = accessData
		a.start, a.length, a.reason = int64(st.reach), int64(st.size), dce.ConstantIndex
	}
	o.rec.labelAccess(a, v.next-1, o.varPos(v))
}

// sizedBase is the variable or DAT label of a BYTE, WORD or LONG[@name]
// access whose base is @ and a variable or label of the object's own alone,
// and the constant index after the base, if any.
type sizedBase struct {
	name   string
	offset uint32
	idx    uint32
	known  bool
	// label is set for a DAT label.
	label bool
}

// addressBase reads the base that follows, [@var] or [@label], without
// compiling it, when the compile records; its name is "" for any other base.
func (o *object) addressBase() sizedBase {
	toks, n := o.cur.toks, o.cur.mark()
	if o.rec == nil || n+3 >= len(toks) || toks[n].Type != spin2.TypeLeftb || toks[n+1].Type != spin2.TypeAt ||
		toks[n+2].Type != spin2.TypeUndefined || toks[n+3].Type != spin2.TypeRightb {
		return sizedBase{}
	}
	name := toks[n+2].Name
	sym, ok := o.lookupIn(name, symbols.Own)
	switch {
	case ok && sym.Type >= spin2.TypeVarByte && sym.Type <= spin2.TypeVarStruct:
		return sizedBase{name: name, offset: sym.Value & 0xFFFFF, known: true}
	case ok && sym.Type >= spin2.TypeDatByte && sym.Type <= spin2.TypeDatStruct && o.isDatLabel(name):
		return sizedBase{name: name, offset: sym.Value & 0xFFFFF, known: true, label: true}
	}
	return sizedBase{}
}

// peekIndex reads the [index] that follows as compileIndexCheckCon does, and
// leaves the compile where it was: the index's value, and whether it is a
// constant.
func (o *object) peekIndex() (uint32, bool) {
	c := o.cur
	mark, cur, math, at := c.mark(), c.cur, o.math, o.image.offset()
	o.rec.mute()
	idx, ok, err := o.compileIndexCheckCon()
	o.rec.unmute()
	c.reset(mark)
	c.cur, o.math = cur, math
	o.image.setOffset(at)
	return idx, ok && err == nil
}

// noteBase records a BYTE, WORD or LONG[@var] access, v, whose base is b:
// what it reaches from the variable's address, when that is constant.
func (o *object) noteBase(v *varRef, b sizedBase) {
	a := varAccess{kind: accessBase, name: b.name, addr: b.offset}
	switch {
	case v.op == opAssign && (v.assign == spin2.BcGetAddr || v.assign == spin2.BcGetField):
		a.kind = accessAddress
	case b.known && (!v.bitfield || v.bitfieldConst):
		a.start = int64(int32(b.offset + b.idx<<v.size))
		a.length = v.reach(1 << v.size)
	}
	if b.label {
		o.rec.labelAccess(a, -1, o.varPos(v))
		return
	}
	o.rec.access(a, o.varPos(v))
}

// varPos is where the statement names v.
func (o *object) varPos(v *varRef) token.Pos {
	if v.next > 0 && v.next <= len(o.cur.toks) {
		return o.cur.toks[v.next-1].Pos
	}
	return o.cur.cur.Pos
}

// compileRuntimeBitfield compiles the bitfield of v whose bits are not
// constant, from the tokens after the variable, leaving the cursor where
// it was: its value is on the stack when the setup runs.
func (o *object) compileRuntimeBitfield(v *varRef) error {
	c := o.cur
	at := c.mark()
	if isStruct(v.typ) {
		if _, err := o.skipStructSetup(v.typ, v.addr, v.modifier); err != nil {
			return err
		}
	}
	if v.typ == spin2.TypeSize {
		if err := o.skipIndex(); err != nil {
			return err
		}
	}
	if v.sizeOverride {
		if err := o.getDotSize(); err != nil {
			return err
		}
	}
	if v.index {
		if err := o.skipIndex(); err != nil {
			return err
		}
	}
	if err := c.expect(spin2.TypeDot, errtext.ExpectedDot); err != nil {
		return err
	}
	if err := c.expect(spin2.TypeLeftb, errtext.ExpectedLeftBrack); err != nil {
		return err
	}
	if err := o.compileExpression(); err != nil {
		return err
	}
	if c.accept(spin2.TypeDotdot) {
		if err := o.compileExpression(); err != nil {
			return err
		}
		o.emit(spin2.BcBitrange)
		o.emit(spin2.BcAddbits)
	}
	if err := c.expect(spin2.TypeRightb, errtext.ExpectedRightBrack); err != nil {
		return err
	}
	c.reset(at)
	return nil
}

// compilePtrValue compiles a pointer's own value, [ptr]: a long variable,
// whose ++ and -- step by the size of what it points to.
func (o *object) compilePtrValue(v *varRef) error {
	step, steps := uint32(1), false
	if v.op == opAssign {
		switch v.assign {
		case spin2.BcVarInc, spin2.BcVarDec, spin2.BcVarPreincPush, spin2.BcVarPredecPush,
			spin2.BcVarPostincPush, spin2.BcVarPostdecPush:
			steps = true
			switch v.typ {
			case spin2.TypeLocStructPtrVal, spin2.TypeVarStructPtrVal:
				step = o.structSize(v.addr >> 20)
			case spin2.TypeLocBytePtrVal, spin2.TypeVarBytePtrVal:
				step = 1
			case spin2.TypeLocWordPtrVal, spin2.TypeVarWordPtrVal:
				step = 2
			default:
				step = 4
			}
		}
	}
	switch v.typ {
	case spin2.TypeLocBytePtrVal, spin2.TypeLocWordPtrVal, spin2.TypeLocLongPtrVal, spin2.TypeLocStructPtrVal:
		v.typ = spin2.TypeLocByte
	default:
		v.typ = spin2.TypeVarByte
	}
	v.size = 2
	v.addr &= 0xFFFFF
	if err := o.compileVar(v); err != nil {
		return err
	}
	form := "step 1"
	if step != 1 {
		o.image.setOffset(o.image.offset() - 1) // back over the assignment
		if step <= 33 {
			form = "step 2 to 33"
			o.emit(spin2.BcSetIncdec2_33 + spin2.ByteCode(step-2))
		} else {
			form = "step over 33"
			o.emit(spin2.BcSetIncdecRfvar)
			o.emitRfvar(step)
		}
		o.emit(v.assign)
	}
	if steps {
		o.emittedVariable("pointer", form)
	}
	return nil
}

// emittedVariable records the form of a variable, by the way the code just
// written reaches it: name is what holds it, and form the code's form.
func (o *object) emittedVariable(name, form string) {
	o.image.emitted(langform.Key{Chip: langform.P2, Kind: langform.Variable, Name: name, Form: form})
}

// variableHolder names what holds the variables of type typ, a type of plain or
// structure variable, for the record of forms.
func variableHolder(typ spin2.ElementType) string {
	switch typ {
	case spin2.TypeVarByte, spin2.TypeVarStruct:
		return "VAR"
	case spin2.TypeDatByte, spin2.TypeDatStruct:
		return "DAT"
	case spin2.TypeLocByte, spin2.TypeLocStruct:
		return "local"
	}
	return "address"
}

// compileRegister compiles the setup of a register: one byte for PR0..PR7
// and $1F8..$1FF, else the register's number, plus a constant index.
func (o *object) compileRegister(v *varRef) error {
	switch {
	case v.addr >= prxRegs && v.addr <= prxRegs+7 && !v.index:
		o.emit(spin2.BcSetupReg1D8_1F8 + spin2.ByteCode(v.addr-prxRegs))
	case v.addr >= 0x1F8 && v.addr <= 0x1FF && !v.index:
		o.emit(spin2.BcSetupReg1D8_1F8 + spin2.ByteCode(v.addr-0x1F8+8))
	default:
		if v.index {
			idx, ok, err := o.compileIndexCheckCon()
			if err != nil {
				return err
			}
			if ok {
				o.emit(spin2.BcSetupReg)
				v.addr += idx
			} else {
				o.emit(spin2.BcSetupRegPi)
			}
		} else {
			o.emit(spin2.BcSetupReg)
		}
		reg := v.addr & 0x1FF
		if v.addr&0x100 != 0 {
			reg = v.addr | 0xFFFFFE00
		}
		o.emitRfvars(reg)
	}
	return o.compileVarTail(v)
}

// compileVarTail compiles the bitfield of v, if any, and its read, write or
// assignment.
func (o *object) compileVarTail(v *varRef) error {
	if err := o.compileVarBitfield(v); err != nil {
		return err
	}
	return o.compileVarReadWriteAssign(v)
}

// compileVarReadWriteAssign compiles the read, write or assignment of a set
// up variable. A bitfield's read and write bytecodes do it themselves.
func (o *object) compileVarReadWriteAssign(v *varRef) error {
	if v.bitfield && (v.op == opRead || v.op == opWrite) {
		return nil
	}
	switch v.op {
	case opRead:
		o.emit(spin2.BcRead)
	case opWrite:
		o.emit(spin2.BcWrite)
	case opAssign:
		o.emit(v.assign)
	}
	return nil
}

// compileVarBitfield compiles the bitfield of v, if it has one: a constant
// one in the bytecode, a runtime one popped from the stack.
func (o *object) compileVarBitfield(v *varRef) error {
	if !v.bitfield {
		return nil
	}
	pop, rfvar, single := spin2.BcSetupBfieldPop, spin2.BcSetupBfieldRfvar, spin2.BcSetupBfield0_31
	switch v.op {
	case opRead:
		pop, rfvar, single = spin2.BcReadBfieldPop, spin2.BcReadBfieldRfvar, spin2.BcReadBfield0_31
	case opWrite:
		pop, rfvar, single = spin2.BcWriteBfieldPop, spin2.BcWriteBfieldRfvar, spin2.BcWriteBfield0_31
	}
	c := o.cur
	emitDesc := func(desc uint32) {
		if desc <= 0x1F {
			o.emit(single + spin2.ByteCode(desc))
		} else {
			o.emit(rfvar)
			o.emitRfvar(desc)
		}
	}
	if v.bitfieldStruct {
		if err := c.expect(spin2.TypeDot, errtext.ExpectedDot); err != nil {
			return err
		}
		c.get() // the bitfield's name
		emitDesc(v.bitfieldDesc & 0xFFFF)
		return nil
	}
	if err := c.expect(spin2.TypeDot, errtext.ExpectedDot); err != nil {
		return err
	}
	if err := c.expect(spin2.TypeLeftb, errtext.ExpectedLeftBrack); err != nil {
		return err
	}
	if !v.bitfieldConst {
		if err := o.skipExpression(); err != nil {
			return err
		}
		if c.accept(spin2.TypeDotdot) {
			if err := o.skipExpression(); err != nil {
				return err
			}
		}
		o.emit(pop)
	} else {
		first, ok, err := o.skipExpressionCheckCon()
		if err != nil {
			return err
		}
		if !ok {
			return errtext.ExpectedIntConstantBitfield
		}
		desc := first & 0x3FF
		if c.accept(spin2.TypeDotdot) {
			second, ok, err := o.skipExpressionCheckCon()
			if err != nil {
				return err
			}
			if !ok {
				return errtext.ExpectedIntConstantBitfieldHigh
			}
			low := second & 0x3FF
			desc = ((desc-low)&0x1F)<<5 | low&0x1F
		}
		emitDesc(desc)
	}
	return c.expect(spin2.TypeRightb, errtext.ExpectedRightBrack)
}

// getDotSize reads .BYTE, .WORD or .LONG.
func (o *object) getDotSize() error {
	if err := o.cur.expect(spin2.TypeDot, errtext.ExpectedDot); err != nil {
		return err
	}
	return o.cur.expect(spin2.TypeSize, errtext.ExpectedSize)
}

// checkStructStackFit requires a structure moved through the stack to be
// at most 15 longs.
func checkStructStackFit(size uint32) error {
	if size > 15*4 {
		return errtext.StructStackFit
	}
	return nil
}

// Registers the method compiler names.
const (
	mrecvReg = 0x1D1 // RECV
	msendReg = 0x1D2 // SEND
	prxRegs  = 0x1D8 // PR0, the first of the eight
)
