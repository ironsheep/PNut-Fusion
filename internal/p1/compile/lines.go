package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/distill"
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// The stages of an object enter their lines in the image's line table here,
// and nowhere else. A record holds where the line's bytes are, never the
// bytes. Each line is named by the file it came from and its number there
// (Object.LineOf), not by its number in the object's merged text.
//
// The object's first long is entered as the first long. Each method's entry
// in the method table is entered as the line of the method's declaration,
// and each entry of the object table as the line of the OBJ declaration it
// is an instance of. The zeros that end the object's own bytes at a long are
// fill, and the program of each child is entered as the child's own table
// placed where the program is linked.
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
// started, and may be negative after an ORG with a negative operand. In ORGX
// mode the cog address does not advance, as the code is run from the hub,
// and the record has none. The line is the line of the object's text the
// line's first element is on.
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
//
// When the distiller removes the duplicate children, the records move with
// the bytes they are in, and the records of bytes it removed go with them.

// replace sets the image's bytes to img, the bytes the distiller made of
// them, and moves the records of the line table with the bytes they are in;
// the records of bytes the distiller removed go with them.
func (m *Image) replace(img []byte, moves []distill.Move) {
	m.b = img
	if m.lines != nil {
		m.lines.Move(moves)
	}
}

// Lines returns the records of the image's line table, in the order of their
// offsets, or nil when the image keeps no table.
func (m *Image) Lines() []linetable.Record {
	if m.lines == nil {
		return nil
	}
	return m.lines.Records()
}

// ReserveFirstLong writes the room for the object's first long, which
// LinkChildren fills, and enters it in the line table as the first long.
func (m *Image) ReserveFirstLong() error {
	m.beginOther(linetable.FirstLong)
	err := m.Reserve(4)
	m.endOther()
	return err
}

// beginOther opens bytes of kind k, which no source line writes.
func (m *Image) beginOther(k linetable.Kind) {
	if m.lines != nil {
		m.lines.BeginOther(k, m.Len())
	}
}

// endOther closes the bytes beginOther opened.
func (m *Image) endOther() {
	if m.lines != nil {
		m.lines.End(m.Len(), linetable.NoCog)
	}
}

// place enters the records of a child's program, at their offsets in the
// program, at offset at, where the program's size bytes are linked.
func (m *Image) place(records []linetable.Record, at, size int) {
	if m.lines != nil {
		m.lines.Place(records, []distill.Move{{From: 0, To: at, Size: size}})
	}
}

// lineOf names line n of the object's text by its file and its number there.
func (o *Object) lineOf(n int) (file, line int) {
	if o.LineOf == nil {
		return o.Doc, n
	}
	return o.LineOf(n)
}

// beginLine opens line n of the object's text, whose bytes have no cog
// address: an entry of the method table or of the object table, or a line of
// a method.
func (o *Object) beginLine(n int) {
	if lines := o.Image.lines; lines != nil {
		file, line := o.lineOf(n)
		lines.Begin(file, line, o.Image.Len())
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
	file, line := p.o.lineOf(tok.Pos.Line)
	lines.Begin(file, line, p.o.Image.Len())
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
func (p *methodPass) beginLine(tok token.Token) { p.o.beginLine(tok.Pos.Line) }

// beginReturn opens the return that ends a method.
func (p *methodPass) beginReturn() { p.o.Image.beginOther(linetable.MethodReturn) }

// endLine closes the line, or the return, opened last.
func (p *methodPass) endLine() { p.o.Image.endOther() }
