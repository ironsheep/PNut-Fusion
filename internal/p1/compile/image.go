package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/langform"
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
	// forms are the forms of the language the stages emitted, or nil when none
	// are recorded.
	forms *langform.Record
}

// NewImage returns an empty image that may hold limit bytes, and enters the
// lines its stages compile in lines, when lines is not nil. OpenSpin's limit
// is the larger of the EEPROM size and 128 KiB (OpenSpin d1991aa
// CompileSpin.cpp:640).
func NewImage(limit int, lines *linetable.Table) *Image {
	return &Image{limit: limit, lines: lines}
}

// RecordForms makes the stages record the forms of the language they emit
// (Forms). It is called before the first of them.
func (m *Image) RecordForms() { m.forms = &langform.Record{} }

// Forms is the record of the forms the stages emitted, nil without
// RecordForms.
func (m *Image) Forms() *langform.Record { return m.forms }

// emitted records form k, whose last byte is the one just written: a compile
// that goes back over any of its last bytes did not emit it.
func (m *Image) emitted(k langform.Key) { m.forms.Place(k, max(len(m.b)-1, 0)) }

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
		return m.tooBig()
	}
	m.b = append(m.b, c)
	return nil
}

// tooBig is the error of an image that outgrows its limit, which it names
// when the limit is not the default; OpenSpin's text says 128k whatever the
// limit (ledger entry 16).
func (m *Image) tooBig() errtext.Error { return errtext.ObjectExceeds(m.limit) }

// putLong writes the long v after the last byte, low byte first.
func (m *Image) putLong(v uint32) error {
	for i := range 4 {
		if err := m.put(byte(v >> (8 * i))); err != nil {
			return err
		}
	}
	return nil
}

// setWord writes the word v over the two bytes written at offset at, low
// byte first.
func (m *Image) setWord(at int, v uint16) {
	m.b[at] = byte(v)
	m.b[at+1] = byte(v >> 8)
}

// set writes the byte c over the byte written at offset at.
func (m *Image) set(at int, c byte) { m.b[at] = c }

// rewind sets the image back to its first at bytes, which are written again
// from there: the line table drops what it holds from at on, and so does the
// record of forms, also when at is the end of the image already, as a folded
// constant wrote no byte and is about to be read again.
func (m *Image) rewind(at int) {
	m.b = m.b[:at]
	m.forms.Truncate(at)
	if m.lines != nil {
		m.lines.Truncate(at)
	}
}

// openLines is the number of lines open in the line table, 0 when the image
// keeps none.
func (m *Image) openLines() int {
	if m.lines == nil {
		return 0
	}
	return m.lines.Depth()
}

// unwindLines forgets the lines opened after the first n, whose bytes a
// rewind has taken back and which the compile will not end.
func (m *Image) unwindLines(n int) {
	if m.lines != nil {
		m.lines.Unwind(n)
	}
}
