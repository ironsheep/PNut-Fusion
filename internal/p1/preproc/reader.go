package preproc

import "github.com/ironsheep/PNut-Fusion/internal/source"

// mark is the UTF-8 byte order mark, which every file's first line begins with
// in the text a preprocess produces.
const mark = "\xEF\xBB\xBF"

// memFile is the bytes of one file and the reader's place in them.
type memFile struct {
	buf []byte
	off int
}

// underflowByte is the value read from the place just before the first byte of
// a file, which a reader that has stepped back too far reads.
const underflowByte = 0

// get returns the next byte, or -1 at the end.
func (m *memFile) get() int {
	if m.off >= len(m.buf) {
		return -1
	}
	var b byte = underflowByte
	if m.off >= 0 {
		b = m.buf[m.off]
	}
	m.off++
	return int(b)
}

// unget steps back one byte, whether or not the last get returned one: after a
// get that hit the end it steps back over a byte that is still to be read.
func (m *memFile) unget() { m.off-- }

// rewindAfterSniff puts back the bytes the sniff of the first three bytes read
// and the encoding's reader has to read again. The stepping back is the same
// for every encoding that has anything to put back, and it is not told how many
// bytes were really read, so a file shorter than three bytes steps back past
// its start. A UTF-16 file with no mark is put back only as far as one with a
// mark, which leaves its first character behind.
func (m *memFile) rewindAfterSniff(enc source.Encoding) {
	switch enc {
	case source.UTF16, source.UTF16NoMark:
		m.unget()
	case source.Latin1:
		m.unget()
		m.unget()
	case source.UTF8:
		// The mark is read and dropped.
	}
}

// fileFrame is a file being read: its name as it is shown in messages, the line
// it has read up to, and the way it is read.
type fileFrame struct {
	name   string
	lineno int
	mem    memFile
	// sniffed is set once the first line has chosen the encoding.
	sniffed bool
	enc     source.Encoding
	// index is the file's place among the files the run has read.
	index int
	// swallowed says the first line read was the mark alone: the file's first
	// line ended at a "\n" that the reading took and did not pass on.
	swallowed bool
}

// nextLine reads a line, ending at and including a "\n". The first line of a
// file also begins with the byte order mark. count is the number of bytes the
// reading took, 0 at the end of the file, where the line is of no use. A
// line's text ends at its first NUL, whether the NUL is in the file or came
// from stepping back past the start.
func (f *fileFrame) nextLine() (line []byte, count int) {
	f.lineno++
	if !f.sniffed {
		c0 := f.mem.get()
		if c0 < 0 {
			return nil, 0
		}
		f.mem.get()
		f.mem.get()
		f.enc = source.SniffOpenSpin(f.mem.buf)
		f.sniffed = true
		f.mem.rewindAfterSniff(f.enc)
		line = append(line, mark...)
		if f.enc == source.Latin1 {
			// The first byte goes in as it is, where every later byte goes in as
			// UTF-8, so a first byte above 127 is not a character.
			line = append(line, byte(c0))
		}
		if c0 == '\n' {
			f.swallowed = f.enc != source.Latin1
			return append(line, 0), 1
		}
	}
	for {
		unit := f.readUnit()
		if len(unit) == 0 {
			break
		}
		count += len(unit)
		line = append(line, unit...)
		if len(unit) == 1 && unit[0] == '\n' {
			break
		}
	}
	return append(line, 0), count
}

// readUnit reads one character as the file's encoding takes it, and returns its
// UTF-8. It returns nothing at the end of the file, and at a final odd byte of
// UTF-16.
func (f *fileFrame) readUnit() []byte {
	c := f.mem.get()
	if c < 0 {
		return nil
	}
	switch f.enc {
	case source.UTF8:
		return []byte{byte(c)}
	case source.UTF16, source.UTF16NoMark:
		d := f.mem.get()
		if d < 0 {
			return nil
		}
		return utf16Unit(c + d<<8)
	}
	if c <= 127 {
		return []byte{byte(c)}
	}
	return []byte{byte(0xC0 + (c>>6)&0x1F), byte(0x80 + c&0x3F)}
}

// utf16Unit is the UTF-8 of one 16-bit unit. A surrogate unit is a character of
// its own, in three bytes.
func utf16Unit(u int) []byte {
	switch {
	case u < 0x80:
		return []byte{byte(u)}
	case u < 0x800:
		return []byte{byte(0xC0 + (u>>6)&0x1F), byte(0x80 + u&0x3F)}
	}
	return []byte{byte(0xE0 + (u>>12)&0x0F), byte(0x80 + (u>>6)&0x3F), byte(0x80 + u&0x3F)}
}
