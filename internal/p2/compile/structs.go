package compile

import (
	"encoding/binary"

	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
)

// maxStructures is the number of structures an object defines at most.
const maxStructures = 0x1000

// maxStructBytes is the room PNut keeps for the records of an object's
// structure definitions, which the definitions must fit.
const maxStructBytes = 0x20000

// structRecord is a structure definition: its size in bytes and its members,
// in the order they were given. A member lies after the ones before it, with
// no padding.
type structRecord struct {
	size    uint32
	members []structMember
	// recLen is the length of the definition's record as PNut writes it:
	// a word and a long, then each member's offset, type, name, bitfields
	// and continuation byte, a nested structure's record inline.
	recLen int
}

// structMember is one member of a structure: a BYTE, a WORD or a LONG, or a
// structure of its own. A member of an array is that many times its size.
type structMember struct {
	name      string // empty for the one nameless member of a structure
	offset    uint32
	size      uint32 // 0, 1 or 2 for a BYTE, WORD or LONG, memberStruct for a structure
	nested    *structRecord
	bitfields []structBitfield
}

// structBitfield is a named bitfield of a BYTE, WORD or LONG member: its
// descriptor is its lowest bit, and above bit 5 its span less one.
type structBitfield struct {
	name string
	desc uint32
}

// structEnter takes n bytes of the room for structure records.
func (o *object) structEnter(n int) error {
	if o.structBytes+n > maxStructBytes {
		return errtext.StructDefinitionsLimit
	}
	o.structBytes += n
	return nil
}

// structSize is the size of the structure whose id is id.
func (o *object) structSize(id uint32) uint32 {
	if int(id) < len(o.structRecords) {
		return o.structRecords[id].size
	}
	return 0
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
		rec := o.structRecords[c.cur.Value]
		if err := o.structEnter(rec.recLen); err != nil {
			return 0, err
		}
		o.declareForm(symbols.StructDeclaration, symbols.StructCopy)
		return o.addStruct(rec), nil
	}
	if !c.accept(spin2.TypeLeft) {
		return 0, errtext.ExpectedEqualOrLeft
	}
	rec := &structRecord{recLen: 6}
	if err := o.structEnter(6); err != nil {
		return 0, err
	}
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
	enter := func(n int) error {
		rec.recLen += n
		return o.structEnter(n)
	}
	if err := enter(4); err != nil { // the member's offset
		return false, err
	}
	if _, err := o.getObj(); err != nil {
		return false, err
	}
	typeLen := 1
	declare := func(form string) { o.declareForm(symbols.StructDeclaration, form) }
	switch c.cur.Type {
	case spin2.TypeSize:
		m.size = uint32(c.cur.Value)
		unit = 1 << m.size
		declare(symbols.SizeNames[m.size])
	case spin2.TypeConStruct:
		m.size, m.nested = memberStruct, o.structRecords[c.cur.Value]
		unit = m.nested.size
		typeLen += m.nested.recLen
		declare(symbols.TypeStructure)
	default:
		m.size, unit = 2, 4
		c.back()
		declare(symbols.TypeNone)
	}
	if err := enter(typeLen); err != nil {
		return false, err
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
		declare(symbols.StructNameless)
	}
	if err := enter(1 + len(m.name)); err != nil {
		return false, err
	}
	count := uint32(1)
	if !nameless && c.accept(spin2.TypeLeftb) {
		if count, err = o.memberCount(unit); err != nil {
			return false, err
		}
		declare(symbols.WithCount)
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
		if m.bitfields, err = o.bitfields(8<<m.size, enter); err != nil {
			return false, err
		}
		if len(m.bitfields) > 1 {
			declare(symbols.StructBitfields)
		}
	}
	rec.members = append(rec.members, m)
	if nameless {
		if err := c.expect(spin2.TypeRight, errtext.ExpectedRightParen); err != nil {
			return false, err
		}
		return false, enter(1)
	}
	switch c.get().Type {
	case spin2.TypeComma:
		more = true
	case spin2.TypeRight:
	default:
		return false, errtext.ExpectedCommaOrRightParen
	}
	return more, enter(1)
}

// memberCount reads the count of a member of an array, after its [, and
// the ].
func (o *object) memberCount(unit uint32) (uint32, error) {
	v, err := o.getValue(exprInt, resolveMust)
	if err != nil {
		return 0, err
	}
	if !v.resolved {
		// The structure's size depends on the count.
		return 0, unknownValue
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
func (o *object) bitfields(bits uint32, enter func(int) error) ([]structBitfield, error) {
	c := o.cur
	var out []structBitfield
	for {
		name, ok := o.getSymbol()
		if !ok {
			return nil, errtext.ExpectedBitfieldName
		}
		if err := c.expect(spin2.TypeLeftb, errtext.ExpectedLeftBrack); err != nil {
			return nil, err
		}
		high, err := o.getValue(exprInt, resolveMust)
		if err != nil {
			return nil, err
		}
		if !high.resolved {
			// The bitfield's place and width are its bit numbers.
			return nil, unknownValue
		}
		if high.v >= bits {
			return nil, errtext.BitNumber
		}
		low, form := high, symbols.StructBit
		if c.accept(spin2.TypeDotdot) {
			form = symbols.StructBits
			if low, err = o.getValue(exprInt, resolveMust); err != nil {
				return nil, err
			}
			if !low.resolved {
				return nil, unknownValue
			}
			if low.v > high.v {
				return nil, errtext.BitNumberOrder
			}
		}
		if err := c.expect(spin2.TypeRightb, errtext.ExpectedRightBrack); err != nil {
			return nil, err
		}
		o.declareForm(symbols.StructDeclaration, form)
		span := high.v - low.v + 1
		out = append(out, structBitfield{name: name, desc: low.v&0x1F | (span-1)&0x3FF<<5})
		if err := enter(4 + len(name)); err != nil {
			return nil, err
		}
		if !c.accept(spin2.TypeDot) {
			return out, nil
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

// bytes is the structure's definition record as PNut writes it, which the
// object's interface carries: the record's length, a word, and the
// structure's size, a long; then for each member its offset, a long, its
// type, a byte, a nested structure's record, its name, a length byte and
// the characters, each bitfield after a 2 byte, by its name and its
// descriptor, a word, and a byte that is 1 if another member follows, 0
// after the last.
func (r *structRecord) bytes() []byte {
	out := make([]byte, 0, r.recLen)
	out = binary.LittleEndian.AppendUint16(out, uint16(r.recLen))
	out = binary.LittleEndian.AppendUint32(out, r.size)
	for i, m := range r.members {
		out = binary.LittleEndian.AppendUint32(out, m.offset)
		out = append(out, byte(m.size))
		if m.nested != nil {
			out = append(out, m.nested.bytes()...)
		}
		out = append(out, byte(len(m.name)))
		out = append(out, m.name...)
		for _, bf := range m.bitfields {
			out = append(out, 2, byte(len(bf.name)))
			out = append(out, bf.name...)
			out = append(out, byte(bf.desc), byte(bf.desc>>8))
		}
		more := byte(0)
		if i < len(r.members)-1 {
			more = 1
		}
		out = append(out, more)
	}
	return out
}

// parseStructRecord reads a structure's definition record as an object's
// interface carries it, which bytes writes. It reports false for bytes that
// are not one.
func parseStructRecord(b []byte) (*structRecord, bool) {
	r := recordReader{b: b}
	rec, ok := r.record()
	return rec, ok && r.at == len(b)
}

// recordReader reads definition records from bytes.
type recordReader struct {
	b  []byte
	at int
}

func (r *recordReader) take(n int) ([]byte, bool) {
	if n < 0 || r.at+n > len(r.b) {
		return nil, false
	}
	out := r.b[r.at : r.at+n]
	r.at += n
	return out, true
}

// record reads one record, a nested one included.
func (r *recordReader) record() (*structRecord, bool) {
	start := r.at
	head, ok := r.take(6)
	if !ok {
		return nil, false
	}
	rec := &structRecord{size: binary.LittleEndian.Uint32(head[2:])}
	for more := true; more; {
		fixed, ok := r.take(5)
		if !ok || fixed[4] > memberStruct {
			return nil, false
		}
		m := structMember{offset: binary.LittleEndian.Uint32(fixed), size: uint32(fixed[4])}
		if m.size == memberStruct {
			if m.nested, ok = r.record(); !ok {
				return nil, false
			}
		}
		if m.name, ok = r.name(); !ok {
			return nil, false
		}
	continuation:
		for {
			next, ok := r.take(1)
			if !ok {
				return nil, false
			}
			switch next[0] {
			case 0:
				more = false
				break continuation
			case 1:
				break continuation
			case 2:
				var bf structBitfield
				if bf.name, ok = r.name(); !ok {
					return nil, false
				}
				desc, ok := r.take(2)
				if !ok {
					return nil, false
				}
				bf.desc = uint32(binary.LittleEndian.Uint16(desc))
				m.bitfields = append(m.bitfields, bf)
			default:
				return nil, false
			}
		}
		rec.members = append(rec.members, m)
	}
	rec.recLen = r.at - start
	return rec, true
}

// name reads a name of a length byte and its characters.
func (r *recordReader) name() (string, bool) {
	n, ok := r.take(1)
	if !ok {
		return "", false
	}
	s, ok := r.take(int(n[0]))
	return string(s), ok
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
	if !v.resolved {
		// The offset depends on the index.
		return 0, unknownValue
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
