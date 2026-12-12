package token

// tracker finds the line and column of places in a text, read from start to
// end.
type tracker struct {
	src  []byte
	off  int // the bytes before off are counted
	line int
	col  int // the column of off, less one
}

// newTracker returns a tracker at the start of src, where line 1 begins.
// Every line's columns are counted from its first byte, line 1's as every
// other's.
func newTracker(src []byte) *tracker {
	return &tracker{src: src, line: 1}
}

// at returns the position of offset off, which must not be before the offset
// of the previous call.
func (t *tracker) at(off int) Pos {
	for ; t.off < off && t.off < len(t.src); t.off++ {
		switch t.src[t.off] {
		case '\r':
			t.line++
			t.col = 0
		case '\t':
			t.col |= 7
			t.col++
		default:
			t.col++
		}
	}
	p := Pos{Line: t.line, Col: t.col + 1}
	if off < len(t.src) && t.src[off] == '\r' {
		p.Col = 1
	}
	return p
}
