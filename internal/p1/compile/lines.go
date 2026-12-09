package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/distill"
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// The DAT assembler and the method compiler enter their lines in the image's
// line table here, and nowhere else. A record holds where the line's bytes
// are, never the bytes.
//
// The DAT assembler enters a line on its last pass only, whose bytes are
// those the image keeps: the first pass's bytes are written again at the
// same offsets, and the image's rewind has dropped any record of them. A
// line's bytes include the zeros that align its data or instruction, so the
// records of a pass leave no byte out; a line that writes no byte, a label
// alone or a RES, leaves no record.
//
// The cog address of a DAT record is OpenSpin's: a byte address, a long's
// being four times the long's number in the cog, which is what the table's
// Cog holds. It is the address of the line's first byte, where the line
// started. In ORGX mode the cog address does not advance, as the code is run
// from the hub, and the record has none. The line is the line of the
// object's text the line's first element is on.
//
// The method compiler enters every line on every pass. A pass that is
// compiled again starts by rewinding the image to where it started, which
// drops the records of the pass before, so the table keeps the lines of the
// pass the image keeps: the last pass of each relaxed block, and no line of
// a compile thrown away. A statement's line holds the bytes the statement
// writes before the lines of the block it opens: an IF, ELSEIF or ELSE line
// holds its condition and its jumps. The return that ends a method is
// entered as the method's return, and the characters of each STRING, which
// follow it, as the STRING's line. Method code is hub code, with no cog
// address.

// replace sets the image's bytes to img, the bytes the distiller made of
// them, and moves the records of the line table with the bytes they are in;
// the records of bytes the distiller removed go with them.
func (m *Image) replace(img []byte, moves []distill.Move) {
	m.b = img
	if m.lines != nil {
		m.lines.Move(moves)
	}
}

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

// beginLine opens the line of the statement that starts with tok.
func (p *methodPass) beginLine(tok token.Token) { p.beginLineNumber(tok.Pos.Line) }

// beginLineNumber opens the line numbered line of the object's text.
func (p *methodPass) beginLineNumber(line int) {
	if lines := p.o.Image.lines; lines != nil {
		lines.Begin(p.o.Doc, line, p.o.Image.Len())
	}
}

// beginReturn opens the return that ends a method.
func (p *methodPass) beginReturn() {
	if lines := p.o.Image.lines; lines != nil {
		lines.BeginOther(linetable.MethodReturn, p.o.Image.Len())
	}
}

// endLine closes the line, or the return, opened last.
func (p *methodPass) endLine() {
	if lines := p.o.Image.lines; lines != nil {
		lines.End(p.o.Image.Len(), linetable.NoCog)
	}
}
