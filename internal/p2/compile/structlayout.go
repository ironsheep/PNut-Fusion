package compile

// StructLayout is a structure's definition as an object's interface carries it,
// as plain data: its size in bytes and its members in order.
type StructLayout struct {
	Size    uint32
	Members []StructMemberLayout
}

// StructMemberLayout is one member of a structure. Size is 0, 1 or 2 for a BYTE,
// WORD or LONG, and 3 for a structure, which Nested then is. Name is empty for
// the one nameless first member. A member of an array fills the bytes from its
// offset to the next member's.
type StructMemberLayout struct {
	Name      string
	Offset    uint32
	Size      uint32
	Nested    *StructLayout
	Bitfields []StructBitfieldLayout
}

// StructBitfieldLayout is a named bitfield: its lowest bit, and its width.
type StructBitfieldLayout struct {
	Name       string
	Low, Width uint32
}

// ParseStructLayout reads the definition record of an interface entry of kind
// ConStruct. It reports false for bytes that are not one.
func ParseStructLayout(record []byte) (StructLayout, bool) {
	rec, ok := parseStructRecord(record)
	if !ok {
		return StructLayout{}, false
	}
	return rec.layout(), true
}

func (r *structRecord) layout() StructLayout {
	out := StructLayout{Size: r.size}
	for _, m := range r.members {
		lm := StructMemberLayout{Name: m.name, Offset: m.offset, Size: m.size}
		if m.nested != nil {
			n := m.nested.layout()
			lm.Nested = &n
		}
		for _, b := range m.bitfields {
			lm.Bitfields = append(lm.Bitfields, StructBitfieldLayout{Name: b.name, Low: b.desc & 0x1F, Width: b.desc>>5&0x3FF + 1})
		}
		out.Members = append(out.Members, lm)
	}
	return out
}
