package token

// FromUTF8 returns the text the lexer reads for text, the UTF-8 a preprocess
// produces. The text is Parallax's character set, one byte a character: a
// character of the Parallax font is its byte, and any other character is 0xFF.
// A "\n" becomes "\r" unless it follows a "\r", where it is dropped, and the
// byte order mark is dropped wherever it is.
//
// The characters are decoded as 16-bit units. A sequence of four to six bytes
// keeps the low 16 bits of the code point it spells, a byte that cannot start a
// sequence is a character of its own value read as two bytes, and a sequence
// cut short by the end of the text reads 0 for its missing bytes.
func FromUTF8(text string) []byte {
	out := make([]byte, 0, len(text))
	var prev uint16
	for i := 0; i < len(text); {
		c, size := decodeUnit(text, i)
		i += size
		switch c {
		case '\n':
			if prev != '\r' {
				out = append(out, '\r')
			}
		case 0xFEFF:
		default:
			out = append(out, pasciiOf(c))
		}
		prev = c
	}
	return out
}

// decodeUnit decodes the character at text[i] and returns it, cut to 16 bits,
// and the number of bytes it takes.
func decodeUnit(text string, i int) (uint16, int) {
	b := func(k int) uint32 {
		if i+k < len(text) {
			return uint32(text[i+k])
		}
		return 0
	}
	c := b(0)
	switch {
	case c < 0x80:
		return uint16(c), 1
	case 0xC0 <= c && c <= 0xDF:
		return uint16((c&0x1F)<<6 | b(1)&0x3F), 2
	case 0xE0 <= c && c <= 0xEF:
		return uint16((c&0x0F)<<12 | (b(1)&0x3F)<<6 | b(2)&0x3F), 3
	case 0xF0 <= c && c <= 0xF7:
		return uint16((c&0x07)<<18 | (b(1)&0x3F)<<12 | (b(2)&0x3F)<<6 | b(3)&0x3F), 4
	case 0xF8 <= c && c <= 0xFB:
		return uint16((c&0x03)<<24 | (b(1)&0x3F)<<18 | (b(2)&0x3F)<<12 | (b(3)&0x3F)<<6 | b(4)&0x3F), 5
	case 0xFC <= c && c <= 0xFD:
		return uint16((c&0x01)<<30 | (b(1)&0x3F)<<24 | (b(2)&0x3F)<<18 | (b(3)&0x3F)<<12 | (b(4)&0x3F)<<6 | b(5)&0x3F), 6
	}
	return uint16(c), 2
}

// pasciiOf returns the byte of character c. The table is indexed by the low
// 11 bits of c, with the characters 0x20xx moved to 0x1xx and 0x22xx to 0x3xx
// so that they do not land on the Latin-1 ones.
func pasciiOf(c uint16) byte {
	u := uint32(c)
	return pasciiMap[(u|(u>>5)&^(u>>4)&0x100)&0x7FF]
}

// pasciiMap is the byte of each character the font has, by the index
// pasciiOf makes of it; 0xFF for every other.
var pasciiMap = func() (m [0x800]byte) {
	for i := range m {
		m[i] = 0xFF
	}
	for _, r := range [][2]int{{0x16, 0x8F}, {0xA0, 0xA3}, {0xA5, 0xFE}} {
		for c := r[0]; c <= r[1]; c++ {
			m[c] = byte(c)
		}
	}
	m['\t'], m['\n'], m['\r'] = '\t', '\n', '\r'
	for _, p := range [][2]int{
		{0x122, 0x0F}, {0x123, 0x0E}, // bullets
		{0x190, 0x02}, {0x191, 0x04}, {0x192, 0x03}, {0x193, 0x05}, // arrows
		{0x1AC, 0xA4},                // euro sign
		{0x31A, 0x15}, {0x348, 0x14}, // square root, almost equal
		{0x394, 0x10}, {0x3A3, 0x12}, {0x3A9, 0x13}, {0x3C0, 0x11}, // Greek
		{0x500, 0x90}, {0x502, 0x91}, {0x50C, 0x9F}, {0x510, 0x9E}, // box drawing
		{0x514, 0x9D}, {0x518, 0x9C}, {0x51C, 0x95}, {0x523, 0x99},
		{0x524, 0x94}, {0x52B, 0x98}, {0x52C, 0x97}, {0x533, 0x9B},
		{0x534, 0x96}, {0x53B, 0x9A}, {0x53C, 0x92}, {0x54B, 0x93},
		{0x5B6, 0x07}, {0x5C0, 0x06}, // triangles
	} {
		m[p[0]] = byte(p[1])
	}
	return m
}()
