// Package listing is the text OpenSpin keeps beside the compile of an object
// and prints on request: the listing (-v), the documentation (-d) and the
// symbol dump (-s).
//
// The listing and the documentation are each written into a buffer of
// Limit bytes, and a write that does not fit is refused. OpenSpin takes the
// refusal as an error it does not act on at once: it sets an error flag and
// goes on compiling, and the next step that looks at the flag fails with
// "List is too large". A Buffer keeps the same flag (Refused) for the stages
// that do the looking.
//
// The listing holds one line for every symbol the object adds, in the order it
// adds them, then the distiller's count and the object's bytes. The
// documentation holds the object's doc comments and the interface of its PUB
// methods. The symbol dump is read from the records the compile enters in an
// InfoLog.
package listing

import (
	"bytes"
	"strconv"
	"strings"
)

// Limit is the size in bytes of the listing buffer and, apart from it, of the
// documentation buffer (OpenSpin d1991aa CompileSpin.cpp:24-25).
const Limit = 2_000_000

// Flag is the error flag a refused write raises. OpenSpin keeps one flag for a
// whole compile, which nothing lowers, so a refusal in one object is still
// there for the objects compiled after it: the buffers of a compile share one
// Flag.
type Flag struct{ raised bool }

// Buffer is a text of at most a fixed number of bytes. A write that would pass
// the limit writes the bytes that fit, and is refused.
type Buffer struct {
	b     []byte
	limit int
	flag  *Flag
}

// NewBuffer returns an empty Buffer that holds at most limit bytes, with a
// flag of its own.
func NewBuffer(limit int) *Buffer { return NewSharedBuffer(limit, nil) }

// NewSharedBuffer returns an empty Buffer that holds at most limit bytes, and
// raises flag when a write is refused. A nil flag gives it one of its own.
func NewSharedBuffer(limit int, flag *Flag) *Buffer {
	if flag == nil {
		flag = new(Flag)
	}
	return &Buffer{limit: limit, flag: flag}
}

// NewBufferOn returns an empty Buffer that writes into the array backing from
// its start, and holds at most len(backing) bytes. The bytes of the array
// after those written are not changed, so a text written over a longer one
// leaves the rest of it in the array, as OpenSpin's buffers do when it makes
// each object's text in the same one.
func NewBufferOn(backing []byte) *Buffer {
	return &Buffer{b: backing[:0], limit: len(backing), flag: new(Flag)}
}

// Len returns the number of bytes written.
func (b *Buffer) Len() int { return len(b.b) }

// Bytes returns the bytes written. The caller must not change them.
func (b *Buffer) Bytes() []byte { return b.b }

// Refused reports whether a write has been refused, which is whether a write
// has been made to a buffer that was full or has run it full, to this buffer
// or to another that shares its flag. A buffer that holds exactly its limit
// has refused nothing.
func (b *Buffer) Refused() bool { return b.flag.raised }

// Put writes one byte, and reports whether it fit.
func (b *Buffer) Put(c byte) bool {
	if len(b.b) >= b.limit {
		b.flag.raised = true
		return false
	}
	b.b = append(b.b, c)
	return true
}

// PutBytes writes p, and reports whether all of it fit. The bytes that fit are
// written.
func (b *Buffer) PutBytes(p []byte) bool {
	room := b.limit - len(b.b)
	if len(p) > room {
		b.b = append(b.b, p[:max(room, 0)]...)
		b.flag.raised = true
		return false
	}
	b.b = append(b.b, p...)
	return true
}

// PutString writes s, and reports whether all of it fit.
func (b *Buffer) PutString(s string) bool {
	room := b.limit - len(b.b)
	if len(s) > room {
		b.b = append(b.b, s[:max(room, 0)]...)
		b.flag.raised = true
		return false
	}
	b.b = append(b.b, s...)
	return true
}

// Symbol writes the line of a symbol the object adds (OpenSpin d1991aa
// Utilities.cpp:58-73): its type and its two values in hexadecimal, the first
// two in upper case, and its name, which ends at its first NUL. The line ends
// with a CR. It reports whether the line fit.
func (b *Buffer) Symbol(name string, typ uint8, value, value2 int32) bool {
	if len(b.b) >= b.limit {
		b.flag.raised = true
		return false
	}
	if i := strings.IndexByte(name, 0); i >= 0 {
		name = name[:i]
	}
	var scratch [96]byte
	line := append(scratch[:0], "TYPE: "...)
	line = appendHex(line, uint32(typ), 2, true)
	line = append(line, "   VALUE: "...)
	line = appendHex(line, uint32(value), 8, true)
	line = append(line, " ("...)
	line = appendHex(line, uint32(value2), 8, false)
	line = append(line, ")   NAME: "...)
	line = append(line, name...)
	line = append(line, '\r')
	return b.PutBytes(line)
}

// Distilled writes the count of longs the distiller removed from the object
// (OpenSpin d1991aa DistillObjects.cpp:308-316), and reports whether it fit.
func (b *Buffer) Distilled(longs int) bool {
	return b.PutString("\rDistilled longs: "+strconv.Itoa(longs)) && b.Put('\r')
}

// Object writes the object's file, obj, with the clock mode and frequency its
// constants settle, as a listing shows it (OpenSpin d1991aa
// Utilities.cpp:75-154): its size, the clock, and its bytes, sixteen to a
// line. It reports whether it all fit.
func (b *Buffer) Object(obj []byte, clkMode uint8, clkFreq int32) bool {
	var head [64]byte
	text := append(head[:0], "\rOBJ bytes: "...)
	text = strconv.AppendInt(text, int64(len(obj)), 10)
	if !b.PutBytes(text) {
		return false
	}
	text = append(head[:0], "\r\r_CLKMODE: "...)
	text = appendHex(text, uint32(clkMode), 2, true)
	if !b.PutBytes(text) {
		return false
	}
	text = append(head[:0], "\r_CLKFREQ: "...)
	text = appendHex(text, uint32(clkFreq), 8, true)
	text = append(text, "\r\r"...)
	if !b.PutBytes(text) {
		return false
	}
	for off := 0; off < len(obj); off += 16 {
		if !b.row(obj[off:min(off+16, len(obj))], off) {
			return false
		}
	}
	return true
}

// row writes the line of the bytes row, which start at offset off of the
// object: the offset, seventeen columns of three characters that hold a byte
// in hexadecimal or are blank, the bytes as text, with any byte below a blank
// or from DEL up shown as a dot, and a CR.
func (b *Buffer) row(row []byte, off int) bool {
	var scratch [80]byte
	line := appendHex(scratch[:0], uint32(off), 4, true)
	line = append(line, '-')
	for i := range 17 {
		if i < len(row) {
			line = append(line, ' ')
			line = appendHex(line, uint32(row[i]), 2, true)
		} else {
			line = append(line, "   "...)
		}
	}
	for _, c := range row {
		if c < ' ' || c >= 0x7F {
			c = '.'
		}
		line = append(line, c)
	}
	line = append(line, '\r')
	return b.PutBytes(line)
}

// Lines returns the text OpenSpin prints for the buffer: each run of the text
// up to a CR, as a line ended with a line feed (OpenSpin d1991aa
// CompileSpin.cpp:524-568). It reads the text as OpenSpin does, as C strings in
// the buffer's whole array: a run that does not end in a CR before the end of
// the text goes on into the bytes after it, which are those an earlier use of
// the array left, up to the next CR or the first byte of 0. A buffer made on an
// array that earlier texts were written to (NewBufferOn) can have such bytes.
func (b *Buffer) Lines() []byte {
	if b == nil {
		return nil
	}
	whole := b.b[:cap(b.b)]
	if end := bytes.IndexByte(whole, 0); end >= 0 {
		whole = whole[:end]
	}
	var out []byte
	for off := 0; off < len(b.b) && off < len(whole); {
		rest := whole[off:]
		i := bytes.IndexByte(rest, '\r')
		if i < 0 {
			out = append(out, rest...)
			out = append(out, '\n')
			break
		}
		out = append(out, rest[:i]...)
		out = append(out, '\n')
		off += i + 1
	}
	return out
}

// appendHex appends v in hexadecimal, at least width digits wide with zeros in
// front, in upper or lower case.
func appendHex(dst []byte, v uint32, width int, upper bool) []byte {
	const (
		lowerDigits = "0123456789abcdef"
		upperDigits = "0123456789ABCDEF"
	)
	digits := lowerDigits
	if upper {
		digits = upperDigits
	}
	n := 1
	for x := v >> 4; x != 0; x >>= 4 {
		n++
	}
	for i := n; i < width; i++ {
		dst = append(dst, '0')
	}
	for shift := 4 * (n - 1); shift >= 0; shift -= 4 {
		dst = append(dst, digits[v>>shift&0xF])
	}
	return dst
}
