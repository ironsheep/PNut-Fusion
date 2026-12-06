package compile

import (
	"encoding/binary"
	"slices"
)

// BrkKind is what a break site holds the number of a DEBUG record in.
type BrkKind uint8

const (
	// BrkSpin is the byte that ends a DEBUG statement of a method.
	BrkSpin BrkKind = iota
	// BrkPasm is the long of a BRK instruction, whose bits 9 to 16 hold the
	// record.
	BrkPasm
)

// BrkSite is a place in an object's image that holds the number of a DEBUG
// record: the break code the debugger is given when the statement runs.
type BrkSite struct {
	// Offset is where the byte, or the instruction, is in the image, as the
	// image is at the time the site is read.
	Offset int
	Kind   BrkKind
	// Index is the number of the record, which is the break code there.
	Index int
}

// objImage is the image of the object being compiled: the bytes written so
// far, and the offset the next byte goes to. The offset can be set back, as
// the assembler's second pass starts over at the first pass's start, and
// bytes written past it are lost to the image but stay in the buffer, as
// bytes written over by the next write.
//
// The image also lists its break sites. Setting the offset back drops the
// sites at and past it, whose bytes are written again.
type objImage struct {
	buf   []byte
	off   int
	sites []BrkSite
}

// offset is where the next byte is written, which is the image's length.
func (m *objImage) offset() int { return m.off }

// setOffset moves the write offset.
func (m *objImage) setOffset(n int) {
	m.grow(n)
	if n < m.off {
		m.sites = slices.DeleteFunc(m.sites, func(s BrkSite) bool { return s.Offset >= n })
	}
	m.off = n
}

// addBrk lists a break site.
func (m *objImage) addBrk(s BrkSite) { m.sites = append(m.sites, s) }

// shiftBrk moves every break site by delta bytes.
func (m *objImage) shiftBrk(delta int) {
	for i := range m.sites {
		m.sites[i].Offset += delta
	}
}

// brkFrom returns the break sites at or past offset at.
func (m *objImage) brkFrom(at int) []BrkSite {
	var out []BrkSite
	for _, s := range m.sites {
		if s.Offset >= at {
			out = append(out, s)
		}
	}
	return out
}

// put writes one byte.
func (m *objImage) put(b byte) {
	m.grow(m.off + 1)
	m.buf[m.off] = b
	m.off++
}

// putAll writes bytes.
func (m *objImage) putAll(b []byte) {
	m.grow(m.off + len(b))
	copy(m.buf[m.off:], b)
	m.off += len(b)
}

// readWord reads the little-endian word at offset at.
func (m *objImage) readWord(at int) uint16 {
	m.grow(at + 2)
	return binary.LittleEndian.Uint16(m.buf[at:])
}

// readLong reads the little-endian long at offset at.
func (m *objImage) readLong(at int) uint32 {
	m.grow(at + 4)
	return binary.LittleEndian.Uint32(m.buf[at:])
}

// replaceWord writes the word v at offset at, which is already written.
func (m *objImage) replaceWord(at int, v uint16) {
	m.grow(at + 2)
	binary.LittleEndian.PutUint16(m.buf[at:], v)
}

// replaceLong writes the long v at offset at, which is already written.
func (m *objImage) replaceLong(at int, v uint32) {
	m.grow(at + 4)
	binary.LittleEndian.PutUint32(m.buf[at:], v)
}

// bytes is the image: everything before the write offset.
func (m *objImage) bytes() []byte { return m.buf[:m.off] }

// beyond returns what the buffer holds from byte n on: bytes written past a
// later, lower offset, which the image has lost.
func (m *objImage) beyond(n int) []byte {
	if n >= len(m.buf) {
		return nil
	}
	return m.buf[n:]
}

func (m *objImage) grow(n int) {
	if n > len(m.buf) {
		m.buf = append(m.buf, make([]byte, n-len(m.buf))...)
	}
}
