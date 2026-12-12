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

// get returns the next byte, or -1 at the end.
func (m *memFile) get() int {
	if m.off >= len(m.buf) {
		return -1
	}
	b := m.buf[m.off]
	m.off++
	return int(b)
}

// textStart is where the text of a file in the encoding enc begins, after
// its mark: a file of UTF-16 with no mark begins at its first byte, and a
// file read a byte at a time at its second, its first being read as it is
// (fileFrame.nextLine).
func textStart(enc source.Encoding) int {
	switch enc {
	case source.UTF8:
		return len(mark)
	case source.UTF16:
		return 2
	case source.Latin1:
		return 1
	}
	return 0
}

// fileFrame is a file being read: its name as it is shown in messages, the
// path it was read from, the line it has read up to, and the way it is read.
type fileFrame struct {
	name   string
	path   string
	lineno int
	mem    memFile
	// sniffed is set once the first line has chosen the encoding.
	sniffed bool
	enc     source.Encoding
	// index is the file's place among the files the run has read.
	index int
	// inComment is how many brace comments are open in the file's text read
	// so far. Each file's text starts outside any comment.
	inComment int
	// entry is the state the file began to be read in.
	entry entryState
}

// nextLine reads a line, ending at and including a "\n". The first line of a
// file also begins with the byte order mark. count is the number of bytes of
// text the reading took, 0 at the end of the file, where the line is of no
// use. A line's text ends at its first NUL.
func (f *fileFrame) nextLine() (line []byte, count int) {
	f.lineno++
	if !f.sniffed {
		f.sniffed = true
		if len(f.mem.buf) == 0 {
			return nil, 0
		}
		f.enc = source.SniffOpenSpin(f.mem.buf)
		f.mem.off = min(textStart(f.enc), len(f.mem.buf))
		line = append(line, mark...)
		if f.enc == source.Latin1 {
			// The first byte goes in as it is, where every later byte goes in as
			// UTF-8, so a first byte above 127 is not a character.
			c0 := f.mem.buf[0]
			line = append(line, c0)
			count = 1
			if c0 == '\n' {
				return append(line, 0), count
			}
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
