package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// Limits of a method's flow-control blocks.
const (
	// maxBlocks is the most blocks that may be open at once, as the limit's
	// message says. OpenSpin refuses the tenth; it accepts a ninth, which
	// writes past its tables and miscompiles (ledger entry 18).
	maxBlocks = 8
	// maxBlockSlots is the number of slots all the open blocks share. The
	// slots in use may not reach it: a CASE takes 65, so four nested ones
	// overflow it.
	maxBlockSlots = 256
	// maxElseIfs is the most ELSEIF and ELSEIFNOT lines one IF may have.
	maxElseIfs = 16
	// maxForward is the address every slot of a block holds before a pass has
	// written it: far enough ahead that a jump to it takes two bytes.
	maxForward = 0xFFC0
)

// blockKind is the kind of an open block.
type blockKind uint8

const (
	blockIf blockKind = iota
	blockCase
	blockRepeat
	blockRepeatCount
	blockLook
)

// block is an open flow-control block: its kind, and its slots, the
// addresses and constants one pass of the block writes and the next pass
// reads. A block's slots are made when the block is entered, at maxForward,
// and live through every pass of it; a block entered again, on a pass of a
// block around it, starts with new slots.
type block struct {
	kind  blockKind
	slots []int32
}

// blockStack is the open blocks of a method, outermost first, which NEXT and
// QUIT look through for their loop.
type blockStack []*block

// open enters a block of the kind kind with n slots. It is refused when
// maxBlocks are open already (OpenSpin d1991aa BlockNestStackRoutines.cpp:28-55),
// or when the slots of the open blocks and the new one reach maxBlockSlots.
func (s *blockStack) open(kind blockKind, n int) (*block, errtext.Error) {
	if len(*s) >= maxBlocks {
		return nil, errtext.TooManyNestedBlocks
	}
	used := n
	for _, open := range *s {
		used += len(open.slots)
	}
	if used >= maxBlockSlots {
		return nil, errtext.BlockNestOverflow
	}
	b := &block{kind: kind, slots: make([]int32, n)}
	for i := range b.slots {
		b.slots[i] = maxForward
	}
	*s = append(*s, b)
	return b, ""
}

// close leaves the innermost block.
func (s *blockStack) close() { *s = (*s)[:len(*s)-1] }

// openBlock enters a block for the statement just read, or returns the
// limit's error, blaming it.
func (p *methodPass) openBlock(kind blockKind, n int) (*block, *token.Error) {
	b, msg := p.blocks.open(kind, n)
	if msg != "" {
		return nil, p.fail(msg)
	}
	return b, nil
}

// relax compiles a flow-control block pass after pass, from where the
// cursor and the image are, until two passes in a row end at the same
// offset (OpenSpin d1991aa InstructionBlockCompiler.cpp:827-855). The first
// pass reads its slots at maxForward, so every jump ahead takes two bytes;
// each pass after reads what the one before wrote, and a jump that now
// reaches takes one. The image keeps the last pass's bytes, and so its line
// records and its strings' places, as each pass writes over the one before.
// The last pass is not always the smallest: two passes of one size end the
// loop.
func (p *methodPass) relax(pass func() *token.Error) *token.Error {
	mark, at := p.cur.Mark(), p.o.Image.Len()
	end := 0
	for n := 1; ; n++ {
		p.cur.Seek(mark)
		p.o.Image.rewind(at)
		if err := pass(); err != nil {
			return err
		}
		if p.o.Image.Len() == end {
			p.o.passes = append(p.o.passes, n)
			return nil
		}
		end = p.o.Image.Len()
	}
}

// slotConstant writes the bytecode that pushes slot 0 of b, an offset in the
// object: two bytes from $100 on, else one (OpenSpin d1991aa
// BlockNestStackRoutines.cpp:89-115). On a block's first pass it is
// maxForward, two bytes.
func (p *methodPass) slotConstant(b *block) *token.Error {
	v := b.slots[0]
	code := []byte{0x38, byte(v)}
	if v >= 0x100 {
		code = []byte{0x39, byte(v >> 8), byte(v)}
	}
	if err := p.emit(code...); err != nil {
		return err
	}
	p.o.emittedForm(langform.Literal, symbols.BlockAddress, langform.ByteCounts[len(code)-1])
	return nil
}

// ifBlock compiles an IF or IFNOT, tok, at column column, with its ELSEIF,
// ELSEIFNOT and ELSE lines, the block being relaxed as a whole (OpenSpin
// d1991aa InstructionBlockCompiler.cpp:131-269). Slot 0 is the end of the
// block, and slot i the start of the line after condition i's body.
func (p *methodPass) ifBlock(tok token.Token, column int) *token.Error {
	b, err := p.openBlock(blockIf, maxElseIfs+3)
	if err != nil {
		return err
	}
	jump := byte(0x0A) // jump if zero
	if tok.Type == symbols.IfNot {
		jump = 0x0B // jump if not zero
	}
	if err := p.relax(func() *token.Error { return p.ifPass(b, tok, column, jump) }); err != nil {
		return err
	}
	p.blocks.close()
	return nil
}

// ifPass is one pass of an IF block.
func (p *methodPass) ifPass(b *block, tok token.Token, column int, jump byte) *token.Error {
	n := 1
	hasElseIf, hasElse := false, false
	name, line := tok.Name, p.last()
	p.beginLine(tok)
	if err := p.condition(b, n, jump); err != nil {
		return err
	}
	p.o.recordNames(line, p.cur.Mark())
	p.endLine()
	for {
		if err := p.block(column); err != nil {
			return err
		}
		tok, err := p.next()
		if err != nil {
			return err
		}
		if tok.EOF {
			break
		}
		if tok.Pos.Col < column {
			p.backup()
			break
		}
		line = p.last()
		switch tok.Type {
		case symbols.ElseIf, symbols.ElseIfNot:
			hasElseIf = true
			p.beginLine(tok)
			if err := p.finalJump(b, &n); err != nil {
				return err
			}
			if n >= maxElseIfs+2 {
				return p.fail(errtext.TooManyElseIfs)
			}
			jump := byte(0x0A)
			if tok.Type == symbols.ElseIfNot {
				jump = 0x0B
			}
			if err := p.condition(b, n, jump); err != nil {
				return err
			}
			p.o.recordNames(line, p.cur.Mark())
			p.endLine()
			continue
		case symbols.Else:
			hasElse = true
			p.beginLine(tok)
			if err := p.finalJump(b, &n); err != nil {
				return err
			}
			if err := p.expect(symbols.End, errtext.ExpectedEnd); err != nil {
				return err
			}
			p.o.recordNames(line, p.cur.Mark())
			p.endLine()
			if err := p.block(column); err != nil {
				return err
			}
		default:
			p.backup()
		}
		break
	}
	b.slots[n] = int32(p.o.Image.Len())
	b.slots[0] = int32(p.o.Image.Len())
	p.o.emittedForm(langform.Keyword, name, symbols.IfForm(hasElseIf, hasElse))
	return nil
}

// condition compiles the condition of an IF line, the end of its line, and
// the jump past its body to slot n.
func (p *methodPass) condition(b *block, n int, jump byte) *token.Error {
	if err := p.expression(); err != nil {
		return err
	}
	if err := p.expect(symbols.End, errtext.ExpectedEnd); err != nil {
		return err
	}
	if err := p.put(jump); err != nil {
		return err
	}
	return p.address(b.slots[n])
}

// finalJump compiles the jump from the end of a body to the end of the IF
// block, and sets slot n, the start of what follows the body, to the offset
// after it.
func (p *methodPass) finalJump(b *block, n *int) *token.Error {
	if err := p.put(0x04); err != nil {
		return err
	}
	if err := p.address(b.slots[0]); err != nil {
		return err
	}
	b.slots[*n] = int32(p.o.Image.Len())
	*n++
	return nil
}
