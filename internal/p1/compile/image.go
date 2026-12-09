package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
)

// Image is the bytes of one object's image as its stages write them, from
// offset 0, which is the object's first byte.
type Image struct {
	b []byte
	// limit is the most bytes the image may hold.
	limit int
	// lines is the image's line table, or nil when no table is kept.
	lines *linetable.Table
}

// NewImage returns an empty image that may hold limit bytes, and enters the
// lines its stages compile in lines, when lines is not nil. OpenSpin's limit
// is the larger of the EEPROM size and 128 KiB (OpenSpin d1991aa
// CompileSpin.cpp:640).
func NewImage(limit int, lines *linetable.Table) *Image {
	return &Image{limit: limit, lines: lines}
}

// Len is the number of bytes written, which is the offset of the next.
func (m *Image) Len() int { return len(m.b) }

// Bytes returns the bytes written. The slice is the image's own, valid until
// the next write.
func (m *Image) Bytes() []byte { return m.b }

// Reserve writes n zero bytes, the room for the tables an object fills in
// when its stages are done: the long that starts it and its tables of
// methods and objects.
func (m *Image) Reserve(n int) error {
	for range n {
		if err := m.put(0); err != nil {
			return err
		}
	}
	return nil
}

// put writes the byte c after the last.
func (m *Image) put(c byte) error {
	if len(m.b) >= m.limit {
		return errtext.ObjectTooBig
	}
	m.b = append(m.b, c)
	return nil
}

// rewind sets the image back to its first at bytes, which are written again
// from there: the line table drops what it holds from at on.
func (m *Image) rewind(at int) {
	m.b = m.b[:at]
	if m.lines != nil {
		m.lines.Truncate(at)
	}
}
