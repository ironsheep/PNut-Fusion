package compile

import "encoding/binary"

// objImage is the image of the object being compiled: the bytes written so
// far, and the offset the next byte goes to. The offset can be set back, as
// the assembler's second pass starts over at the first pass's start, and
// bytes written past it are lost to the image but stay in the buffer, as
// bytes written over by the next write.
type objImage struct {
	buf []byte
	off int
}

// offset is where the next byte is written, which is the image's length.
func (m *objImage) offset() int { return m.off }

// setOffset moves the write offset.
func (m *objImage) setOffset(n int) {
	m.grow(n)
	m.off = n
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

func (m *objImage) grow(n int) {
	if n > len(m.buf) {
		m.buf = append(m.buf, make([]byte, n-len(m.buf))...)
	}
}
