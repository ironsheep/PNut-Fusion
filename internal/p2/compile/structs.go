package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// maxStructures is the number of structures an object defines at most.
const maxStructures = 0x1000

// structRecord is a structure definition: its size in bytes and its members,
// in the order they were given. A member lies after the ones before it, with
// no padding.
type structRecord struct {
	size    uint32
	members []structMember
}

// structMember is one member of a structure: a BYTE, a WORD or a LONG, or a
// structure of its own. A member of an array is that many times its size.
type structMember struct {
	name   string // empty for the one nameless member of a structure
	offset uint32
	size   uint32 // 0, 1 or 2 for a BYTE, WORD or LONG, memberStruct for a structure
	nested *structRecord
}

// memberStruct is the member size that marks a structure.
const memberStruct = 3

// buildStruct reads a structure's definition, after STRUCT and its name: an
// existing structure's name after =, or a parenthesized list of members. It
// returns the structure's id, which numbers it in the object.
func (o *object) buildStruct() (uint32, error) {
	c := o.cur
	if len(o.structRecords) >= maxStructures {
		return 0, errtext.StructLimit
	}
	if c.accept(spin2.TypeEqual) {
		if _, err := o.getObj(); err != nil {
			return 0, err
		}
		if c.cur.Type != spin2.TypeConStruct {
			return 0, errtext.ExpectedExistingStruct
		}
		return o.addStruct(o.structRecords[c.cur.Value]), nil
	}
	if !c.accept(spin2.TypeLeft) {
		return 0, errtext.ExpectedEqualOrLeft
	}
	rec := &structRecord{}
	for first := true; ; first = false {
		more, err := o.structMember(rec, first)
		if err != nil {
			return 0, err
		}
		if !more {
			return o.addStruct(rec), nil
		}
	}
}

// addStruct enters a structure definition, and returns its id.
func (o *object) addStruct(r *structRecord) uint32 {
	o.structRecords = append(o.structRecords, r)
	return uint32(len(o.structRecords) - 1)
}

// structMember reads one member of a structure definition and adds it, and
// reports whether another follows. A member is a size or a structure's name
// (LONG if there is neither), a name, a count in brackets, and bitfield names
// after dots. The first member alone may have no name, if it is a BYTE, WORD
// or LONG: the structure is then that one nameless member.
func (o *object) structMember(rec *structRecord, first bool) (more bool, err error) {
	c := o.cur
	m := structMember{offset: rec.size}
	var unit uint32 // the size of what the count counts
	if _, err := o.getObj(); err != nil {
		return false, err
	}
	switch c.cur.Type {
	case spin2.TypeSize:
		m.size = uint32(c.cur.Value)
		unit = 1 << m.size
	case spin2.TypeConStruct:
		m.size, m.nested = memberStruct, o.structRecords[c.cur.Value]
		unit = m.nested.size
	default:
		m.size, unit = 2, 4
		c.back()
	}
	name, ok := o.getSymbol()
	nameless := false
	switch {
	case ok:
		m.name = name
	case !first || m.size == memberStruct:
		return false, errtext.ExpectedMemberName
	default:
		c.back()
		nameless = true
	}
	count := uint32(1)
	if !nameless && c.accept(spin2.TypeLeftb) {
		if count, err = o.memberCount(unit); err != nil {
			return false, err
		}
	}
	if elem := uint64(unit) * uint64(count); elem > objSizeLimit {
		return false, errtext.StructSizeMember
	} else if rec.size += uint32(elem); rec.size >= objSizeLimit {
		return false, errtext.StructSize
	}
	if c.accept(spin2.TypeDot) {
		if m.size == memberStruct {
			return false, errtext.BitfieldNotBWL
		}
		if err := o.bitfields(8 << m.size); err != nil {
			return false, err
		}
	}
	rec.members = append(rec.members, m)
	if nameless {
		return false, c.expect(spin2.TypeRight, errtext.ExpectedRightParen)
	}
	switch c.get().Type {
	case spin2.TypeComma:
		return true, nil
	case spin2.TypeRight:
		return false, nil
	}
	return false, errtext.ExpectedCommaOrRightParen
}

// memberCount reads the count of a member of an array, after its [, and
// the ].
func (o *object) memberCount(unit uint32) (uint32, error) {
	v, err := o.getValue(exprInt, resolveMust)
	if err != nil {
		return 0, err
	}
	n := int32(v.v)
	switch {
	case n < 1:
		return 0, errtext.InstanceCountLow
	case n > 1:
		if unit > 0xFFFF {
			return 0, errtext.IndexedStructSizeMember
		}
		if n > 0x10000 {
			return 0, errtext.InstanceCountHigh
		}
	}
	return uint32(n), o.cur.expect(spin2.TypeRightb, errtext.ExpectedRightBrack)
}

// bitfields reads the named bitfields of a member, after the first dot:
// name[bit] or name[high..low] for each, with a dot before the next. A bit
// number is below the bits of the member.
func (o *object) bitfields(bits uint32) error {
	c := o.cur
	for {
		if _, ok := o.getSymbol(); !ok {
			return errtext.ExpectedBitfieldName
		}
		if err := c.expect(spin2.TypeLeftb, errtext.ExpectedLeftBrack); err != nil {
			return err
		}
		high, err := o.getValue(exprInt, resolveMust)
		if err != nil {
			return err
		}
		if high.v >= bits {
			return errtext.BitNumber
		}
		if c.accept(spin2.TypeDotdot) {
			low, err := o.getValue(exprInt, resolveMust)
			if err != nil {
				return err
			}
			if low.v > high.v {
				return errtext.BitNumberOrder
			}
		}
		if err := c.expect(spin2.TypeRightb, errtext.ExpectedRightBrack); err != nil {
			return err
		}
		if !c.accept(spin2.TypeDot) {
			return nil
		}
	}
}

// sizeOfStruct is the size of the structure the current token names, if it
// names one.
func (o *object) sizeOfStruct() (uint32, bool) {
	if o.cur.cur.Type != spin2.TypeConStruct {
		return 0, false
	}
	return o.structRecords[o.cur.cur.Value].size, true
}

// offsetOf reads the structure and member of an OFFSETOF, after its (: the
// name of a structure, then each member in it after a dot, and a bracketed
// index after the structure or the member. The offset is that of the last.
func (o *object) offsetOf() (uint32, error) {
	c := o.cur
	if c.get().Type != spin2.TypeConStruct {
		return 0, errtext.ExpectedExistingStructOffsetof
	}
	rec := o.structRecords[c.cur.Value]
	var offset uint32
	for {
		var err error
		if offset, err = o.offsetIndex(rec.size, offset); err != nil {
			return 0, err
		}
		if !c.accept(spin2.TypeDot) {
			return offset, nil
		}
		name, ok := o.getSymbol()
		if !ok {
			return 0, errtext.ExpectedMemberNameOffsetof
		}
		m := rec.member(name)
		if m == nil {
			return 0, errtext.MemberNotFound
		}
		offset += m.offset
		if m.size != memberStruct {
			return o.offsetIndex(1<<m.size, offset)
		}
		rec = m.nested
	}
}

// member returns the member of the structure with the given name.
func (r *structRecord) member(name string) *structMember {
	for i := range r.members {
		if r.members[i].name == name {
			return &r.members[i]
		}
	}
	return nil
}

// offsetIndex reads the optional index of an OFFSETOF after a structure or
// a member of the given size, and adds the bytes it counts to offset.
func (o *object) offsetIndex(size, offset uint32) (uint32, error) {
	c := o.cur
	if !c.accept(spin2.TypeLeftb) {
		return offset, nil
	}
	v, err := o.getValue(exprInt, resolveMust)
	if err != nil {
		return 0, err
	}
	switch {
	case size > 0xFFFF:
		return 0, errtext.IndexedStructSize
	case v.v > 0xFFFF:
		return 0, errtext.StructIndex
	}
	at := uint64(v.v) * uint64(size)
	if at > objSizeLimit {
		return 0, errtext.StructSizeIndex
	}
	at += uint64(offset)
	if at > objSizeLimit {
		return 0, errtext.StructSizeOffset
	}
	return uint32(at), c.expect(spin2.TypeRightb, errtext.ExpectedRightBrack)
}
