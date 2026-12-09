package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// The DAT assembler enters its lines in the image's line table here, and
// nowhere else.
//
// A line is entered on the last pass only, whose bytes are those the image
// keeps: the first pass's bytes are written again at the same offsets, and
// the image's rewind has dropped any record of them. A record holds where the
// line's bytes are, never the bytes. A line's bytes include the zeros that
// align its data or instruction, so the records of a pass leave no byte out;
// a line that writes no byte, a label alone or a RES, leaves no record.
//
// The cog address of a record is OpenSpin's: a byte address, a long's being
// four times the long's number in the cog, which is what the table's Cog
// holds. It is the address of the line's first byte, where the line started.
// In ORGX mode the cog address does not advance, as the code is run from the
// hub, and the record has none. The line is the line of the object's text
// the line's first element is on.

// beginLine opens the line that starts with tok in the line table, on the
// last pass.
func (p *datPass) beginLine(tok token.Token) {
	lines := p.o.Image.lines
	if lines == nil || !p.final {
		return
	}
	p.lineCog = linetable.NoCog
	if !p.orgx {
		p.lineCog = int(p.cog)
	}
	lines.Begin(p.o.Doc, tok.Pos.Line, p.o.Image.Len())
}

// endLine closes the line beginLine opened, after the line's bytes.
func (p *datPass) endLine() {
	lines := p.o.Image.lines
	if lines == nil || !p.final {
		return
	}
	lines.End(p.o.Image.Len(), p.lineCog)
}
