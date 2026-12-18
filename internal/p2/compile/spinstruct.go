package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
)

// structFlags is what a structure path ends at.
type structFlags uint8

const (
	structBase  structFlags = 0 // the structure itself
	structInner structFlags = 1 // an element or a member structure
	structBWL   structFlags = 3 // a BYTE, WORD or LONG member
)

// structSetup is what compileStructSetup learned of a structure path.
type structSetup struct {
	flags    structFlags
	size     uint32 // size of what the path ends at
	addr     uint32 // offset of the BYTE, WORD or LONG member, before a runtime index
	wordSize uint32 // 0, 1 or 2 for a BYTE, WORD or LONG member
	elemMark int    // cursor mark after the member (before its index, if one runtime index)
	objPtr   int    // image offset where the setup's bytecodes start
	// indexMode is 0 with no runtime index, 1 with one runtime index on the
	// BYTE, WORD or LONG member, and more otherwise.
	indexMode int
	// bitfield is a named bitfield of the member the path names, with bit
	// 31 set; 0 when none is named.
	bitfield uint32
	// reach is the offset of what the path ends at, its constant indexes
	// folded in, and live the count of its runtime indexes.
	reach uint32
	live  int
}

// maxLiveIndexes is the number of runtime indexes a structure path may have.
const maxLiveIndexes = 3

// skipStructSetup reads a structure path as compileStructSetup does, and
// writes nothing for it.
func (o *object) skipStructSetup(typ spin2.ElementType, value uint32, modifier spin2.ByteCode) (structSetup, error) {
	at := o.image.offset()
	st, err := o.compileStructSetup(typ, value, modifier)
	o.image.setOffset(at)
	return st, err
}

// compileStructSetup compiles the setup of a structure path:
//
//	struct_name[address]{[index]}{.member{[index]}...}
//	struct_var{[index]}{.member{[index]}...}
//	{[++/--]}struct_ptr{[++/--]}{[index]}{.member{[index]}...}
//
// Constant indexes fold into the offset; up to three runtime ones are
// compiled and scaled at runtime. The cursor is at the token after the
// variable's name.
func (o *object) compileStructSetup(typ spin2.ElementType, value uint32, modifier spin2.ByteCode) (structSetup, error) {
	c := o.cur
	id := value
	var offset uint32
	if typ != spin2.TypeConStruct {
		id >>= 20
		offset = value & 0xFFFFF
	}
	var st structSetup
	var liveCount int
	var liveMark [maxLiveIndexes + 1]int
	var liveSize [maxLiveIndexes + 1]uint32
	var popMark int
	var ptr *varRef

	if int(id) >= len(o.structRecords) {
		return st, errtext.StructRecordMissing(id)
	}
	rec := o.structRecords[id]
	switch {
	case typ == spin2.TypeConStruct:
		if err := c.expect(spin2.TypeLeftb, errtext.ExpectedLeftBrack); err != nil {
			return st, err
		}
		popMark = c.mark()
		if err := o.skipExpression(); err != nil {
			return st, err
		}
		if err := c.expect(spin2.TypeRightb, errtext.ExpectedRightBrack); err != nil {
			return st, err
		}
	case isStructPtr(typ):
		ptr = &varRef{typ: typ + 4, assign: modifier, op: opRead, addr: value, next: c.mark()}
		if modifier != 0 {
			ptr.op = opAssign
		}
		offset = 0
	}

	index := func(memberSize uint32) (bool, error) {
		found, live, at, next, err := o.structIndex(memberSize, liveCount, offset)
		if err != nil || !found {
			return found, err
		}
		if live {
			liveMark[liveCount] = at
			liveSize[liveCount] = memberSize
			liveCount++
		} else {
			offset = next
		}
		return true, nil
	}

	var member *structMember
	for member == nil {
		memberSize := rec.size
		st.size = memberSize
		st.wordSize = memberStruct

		if len(rec.members) > 0 && rec.members[0].name == "" {
			// The structure is one nameless BYTE, WORD or LONG: an index is
			// the member's.
			member = &rec.members[0]
			offset += member.offset
			memberSize = 1 << member.size
			st.flags, st.size, st.wordSize = structBWL, memberSize, member.size
			st.elemMark = c.mark()
			before := liveCount
			if _, err := index(memberSize); err != nil {
				return st, err
			}
			st.indexMode = before<<2 | liveCount
			if st.indexMode != 1 {
				st.elemMark = c.mark()
			}
			st.addr = offset
			break
		}

		found, err := index(memberSize)
		if err != nil {
			return st, err
		}
		if found {
			st.flags |= structInner
		}
		if !c.accept(spin2.TypeDot) {
			break
		}
		if c.accept(spin2.TypeLeftb) {
			c.back() // the bracket
			c.back() // the dot
			break
		}
		st.flags |= structInner
		name, ok := o.getSymbol()
		if !ok {
			return st, errtext.ExpectedMemberNameStruct
		}
		m := rec.member(name)
		if m == nil {
			return st, errtext.StructNoSuchName
		}
		offset += m.offset
		if m.size == memberStruct {
			rec = m.nested
			st.size = rec.size
		} else {
			member = m
			memberSize = 1 << m.size
			st.flags, st.size, st.wordSize = structBWL, memberSize, m.size
			st.elemMark = c.mark()
			before := liveCount
			if _, err := index(memberSize); err != nil {
				return st, err
			}
			st.indexMode = before<<2 | liveCount
			if st.indexMode != 1 {
				st.elemMark = c.mark()
			}
		}
		st.addr = offset
	}
	st.reach, st.live = offset, liveCount

	if member != nil && len(member.bitfields) > 0 && c.accept(spin2.TypeDot) {
		if c.accept(spin2.TypeLeftb) {
			c.back()
			c.back()
		} else {
			name, ok := o.getSymbol()
			if !ok {
				return st, errtext.ExpectedMemberNameBitfield
			}
			bf := member.bitfield(name)
			if bf == nil {
				return st, errtext.StructNoSuchBitfield
			}
			st.bitfield = 0x80000000 | bf.desc&0xFFFF
			c.back() // the name
			c.back() // the dot
		}
	}

	st.objPtr = o.image.offset()
	if liveCount > 0 {
		saved := c.mark()
		for i := range liveCount {
			c.reset(liveMark[i])
			if err := o.compileExpression(); err != nil {
				return st, err
			}
		}
		// PNut resumes a struct_name[address] path with a runtime index at
		// that index's "]", which the caller then rejects.
		if typ != spin2.TypeConStruct {
			c.reset(saved)
		}
	}
	if typ == spin2.TypeConStruct {
		c.back()
		saved := c.mark()
		c.reset(popMark)
		if err := o.compileExpression(); err != nil {
			return st, err
		}
		c.reset(saved)
		c.get()
	}
	if ptr != nil {
		if err := o.compileVar(ptr); err != nil {
			return st, err
		}
		o.emittedPointerUpdate(modifier)
	}

	switch typ {
	case spin2.TypeLocStruct:
		o.emit(spin2.BcSetupStructDbase)
	case spin2.TypeVarStruct:
		o.emit(spin2.BcSetupStructVbase)
	case spin2.TypeDatStruct:
		o.emit(spin2.BcSetupStructPbase)
	default:
		o.emit(spin2.BcSetupStructPop)
	}
	o.emitRfvar((st.wordSize+1)&3<<2 | uint32(liveCount) | offset<<4)
	for i := liveCount - 1; i >= 0; i-- {
		o.emitRfvar(liveSize[i])
	}
	if liveCount > 0 && o.image.forms != nil {
		o.image.emitted(formKey(langform.Variable, symbols.StructureIndexes, symbols.IndexesForm(liveCount)))
	}
	return st, nil
}

// bitfield returns the member's named bitfield.
func (m *structMember) bitfield(name string) *structBitfield {
	for i := range m.bitfields {
		if m.bitfields[i].name == name {
			return &m.bitfields[i]
		}
	}
	return nil
}

// structIndex reads the index of a structure or member of memberSize bytes,
// if one follows. A constant index moves the offset, which it returns; a
// runtime one is live, and at is the mark of its expression.
func (o *object) structIndex(memberSize uint32, liveCount int, offset uint32) (found, live bool, at int, next uint32, err error) {
	c := o.cur
	next = offset
	if !c.accept(spin2.TypeLeftb) {
		return false, false, 0, next, nil
	}
	if memberSize > 0xFFFF {
		return true, false, 0, next, errtext.IndexedStructSizeSetup
	}
	at = c.mark()
	v, ok, err := o.skipExpressionCheckCon()
	if err != nil {
		return true, false, 0, next, err
	}
	if ok {
		if int32(v) < 0 || v > 0xFFFF {
			return true, false, 0, next, errtext.StructIndexSetup
		}
		scaled := uint64(memberSize) * uint64(v)
		if scaled > objSizeLimit {
			return true, false, 0, next, errtext.StructSizeScaled
		}
		sum := uint64(offset) + scaled
		if sum > objSizeLimit {
			return true, false, 0, next, errtext.StructSizeIndexed
		}
		next = uint32(sum)
	} else {
		live = true
		if liveCount >= maxLiveIndexes {
			return true, true, at, next, errtext.StructLiveIndexes
		}
	}
	return true, live, at, next, c.expect(spin2.TypeRightb, errtext.ExpectedRightBrack)
}

// getStructAndSize reads a structure name, or a structure variable, and
// returns its size. A structure of the DAT blocks is named by its label.
func (o *object) getStructAndSize() (uint32, error) {
	c := o.cur
	if _, err := o.getObj(); err != nil {
		return 0, err
	}
	var size uint32
	if c.cur.Type == spin2.TypeConStruct {
		if !c.accept(spin2.TypeLeftb) {
			size = o.structSize(c.cur.Bits())
		} else {
			c.back()
		}
	}
	if size == 0 {
		c.back()
		v, err := o.getStructVariable()
		if err != nil {
			return 0, err
		}
		if v.typ == spin2.TypeDatStruct {
			o.rec.label(v.name, v.next-1, o.varPos(v), false, labelUse{kind: useNamed})
		}
		size = v.structSize
	}
	return size, nil
}

// getStructVariable reads a variable that must be a whole structure.
func (o *object) getStructVariable() (*varRef, error) {
	v, err := o.getVariable()
	if err != nil {
		return nil, err
	}
	if !isStruct(v.typ) || v.structBWL {
		return nil, errtext.ExpectedStructVariable
	}
	return v, nil
}

// compileStructCompare compiles struct1 == struct2 or struct1 <> struct2,
// a byte comparison of the two.
func (o *object) compileStructCompare(notEqual bool, v *varRef) error {
	v.whole = true
	if err := o.compileVarAssign(v, spin2.BcGetAddr); err != nil {
		return err
	}
	other, err := o.getStructVariable()
	if err != nil {
		return err
	}
	if other.structSize != v.structSize {
		return errtext.StructSameSizeCompare
	}
	other.whole = true
	if err := o.compileVarAssign(other, spin2.BcGetAddr); err != nil {
		return err
	}
	o.compileConstant(v.structSize)
	o.emit(spin2.BcHubBytecode)
	o.emit(spin2.BcBytecomp)
	name := "=="
	if notEqual {
		o.emit(spin2.BcLognot)
		name = "<>"
	}
	o.image.emitted(formKey(langform.Operator, name, symbols.OpStructures))
	return nil
}

// compileStructCopy compiles struct1 := struct2 or struct1 :=: struct2, a
// BYTEMOVE or BYTESWAP of the two.
func (o *object) compileStructCopy(bc spin2.ByteCode, v *varRef) error {
	v.whole = true
	if err := o.compileVarAssign(v, spin2.BcGetAddr); err != nil {
		return err
	}
	other, err := o.getStructVariable()
	if err != nil {
		return err
	}
	if other.structSize != v.structSize {
		return errtext.StructSameSizeCopy
	}
	other.whole = true
	if err := o.compileVarAssign(other, spin2.BcGetAddr); err != nil {
		return err
	}
	o.compileConstant(v.structSize)
	o.emit(spin2.BcHubBytecode)
	o.emit(bc)
	if bc == spin2.BcBytemove {
		o.image.emitted(formKey(langform.Operator, ":=", symbols.AssignStructure))
	}
	return nil
}

// compileStructFill compiles struct~ or struct~~, a BYTEFIL of 0 or -1.
func (o *object) compileStructFill(fill spin2.ByteCode, v *varRef) error {
	v.whole = true
	if err := o.compileVarAssign(v, spin2.BcGetAddr); err != nil {
		return err
	}
	o.emit(fill)
	o.compileConstant(v.structSize)
	o.emit(spin2.BcHubBytecode)
	o.emit(spin2.BcBytefill)
	o.image.emitted(formKey(langform.Operator, clearSetName(fill == clearSetConstant(true)), symbols.ClearStructure))
	return nil
}
