package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// Limits of a CASE.
const (
	// maxCases is the most case lines a CASE may have, OTHER aside.
	maxCases = 64
)

// caseBlock compiles a CASE, tok, at column column, the block being relaxed
// as a whole (OpenSpin d1991aa InstructionBlockCompiler.cpp:271-489). Slot 0
// is the end of the block, an offset the CASE pushes, and slot i the start
// of case line i's body.
func (p *methodPass) caseBlock(tok token.Token, column int) *token.Error {
	b, err := p.openBlock(blockCase, maxCases+1)
	if err != nil {
		return err
	}
	if err := p.relax(func() *token.Error { return p.casePass(b, tok, column) }); err != nil {
		return err
	}
	p.blocks.close()
	return nil
}

// casePass is one pass of a CASE. It reads the case lines twice. The first
// reading compiles each line's values and ranges, each with the jump to its
// body, and reads past the bodies; the body of OTHER is compiled after the
// last value. The second compiles the bodies of the other lines, in order,
// each ended by the bytecode that leaves the CASE.
func (p *methodPass) casePass(b *block, tok token.Token, column int) *token.Error {
	first := p.last()
	p.beginLine(tok)
	if err := p.slotConstant(b); err != nil {
		return err
	}
	if err := p.expression(); err != nil {
		return err
	}
	if err := p.expect(symbols.End, errtext.ExpectedEnd); err != nil {
		return err
	}
	p.o.recordNames(first, p.cur.Mark())
	lines := p.cur.Mark()
	other := -1
	cases := 0
	for {
		line, col, ok, err := p.caseLine(column)
		if err != nil {
			return err
		}
		if !ok {
			break
		}
		if other >= 0 {
			return p.fail(errtext.OtherNotLast)
		}
		if line.Type == symbols.Other {
			if _, err := p.next(); err != nil {
				return err
			}
			other = p.cur.Mark() - 1
		} else {
			if cases++; cases > maxCases {
				return p.fail(errtext.TooManyCases)
			}
			first = p.cur.Mark()
			p.beginLine(line)
			for {
				isRange, err := p.rangeOf()
				if err != nil {
					return err
				}
				op, form := byte(0x0D), symbols.CaseValue
				if isRange {
					op, form = 0x0E, symbols.CaseRange
				}
				if err := p.put(op); err != nil {
					return err
				}
				if err := p.address(b.slots[cases]); err != nil {
					return err
				}
				p.o.emittedForm(langform.Keyword, "CASE", form)
				if !p.check(symbols.Comma) {
					break
				}
				p.o.emittedForm(langform.Keyword, "CASE", symbols.CaseSeveral)
			}
			p.o.recordNames(first, p.cur.Mark()+1) // the colon too
			p.endLine()
		}
		if err := p.expect(symbols.Colon, errtext.ExpectedColon); err != nil {
			return err
		}
		if err := p.skip(func() *token.Error { return p.block(col) }); err != nil {
			return err
		}
	}
	if cases == 0 {
		return p.fail(errtext.NoCases)
	}
	if other >= 0 {
		p.cur.Seek(other)
		otherTok, err := p.next()
		if err != nil {
			return err
		}
		if _, err := p.next(); err != nil {
			return err
		}
		if err := p.block(otherTok.Pos.Col); err != nil {
			return err
		}
		p.beginLine(otherTok)
		err = p.put(0x0C)
		p.o.recordNames(other, other+1)
		p.o.emittedForm(langform.Keyword, "CASE", symbols.CaseOther)
		p.endLine()
		if err != nil {
			return err
		}
	} else if err := p.put(0x0C); err != nil {
		return err
	}

	p.cur.Seek(lines)
	cases = 0
	for {
		line, col, ok, err := p.caseLine(column)
		if err != nil {
			return err
		}
		if !ok {
			break
		}
		if line.Type == symbols.Other {
			if err := p.skipTokens(2); err != nil {
				return err
			}
			if err := p.skip(func() *token.Error { return p.block(col) }); err != nil {
				return err
			}
			continue
		}
		for {
			if err := p.skip(func() *token.Error { _, err := p.rangeOf(); return err }); err != nil {
				return err
			}
			if !p.check(symbols.Comma) {
				break
			}
		}
		cases++
		b.slots[cases] = int32(p.o.Image.Len())
		if err := p.expect(symbols.Colon, errtext.ExpectedColon); err != nil {
			return err
		}
		if err := p.block(col); err != nil {
			return err
		}
		p.beginLine(line)
		err = p.put(0x0C)
		p.endLine()
		if err != nil {
			return err
		}
	}
	b.slots[0] = int32(p.o.Image.Len())
	p.endLine()
	return nil
}

// caseLine finds the next case line of a CASE at column column, past blank
// lines, and returns its first element, unread, and its column. It reports
// false at the end of the text, and at a line not indented past column.
func (p *methodPass) caseLine(column int) (token.Token, int, bool, *token.Error) {
	for {
		tok, err := p.next()
		if err != nil {
			return tok, 0, false, err
		}
		if tok.EOF {
			return tok, 0, false, nil
		}
		if tok.Type == symbols.End {
			continue
		}
		p.backup()
		col := tok.Pos.Col
		return tok, col, col > column, nil
	}
}

// skipTokens reads past n elements.
func (p *methodPass) skipTokens(n int) *token.Error {
	for range n {
		if _, err := p.next(); err != nil {
			return err
		}
	}
	return nil
}

// look compiles LOOKUP, LOOKUPZ, LOOKDOWN or LOOKDOWNZ, tok, as a block relaxed
// on its own (OpenSpin d1991aa CompileExpression.cpp:402-488): its base, 0 or 1,
// the offset of its end, the value looked for, then each value or range of its
// list with its bytecode, and the bytecode that ends the list. Slot 0 is the end.
func (p *methodPass) look(tok token.Token) *token.Error {
	b, err := p.openBlock(blockLook, 1)
	if err != nil {
		return err
	}
	if err := p.relax(func() *token.Error { return p.lookPass(b, tok) }); err != nil {
		return err
	}
	p.blocks.close()
	return nil
}

// lookPass is one pass of a LOOKUP or LOOKDOWN, tok.
func (p *methodPass) lookPass(b *block, tok token.Token) *token.Error {
	value := byte(tok.Value)
	base := byte(0x35) // 0
	if value < 0x80 {
		base = 0x36 // 1
	}
	if err := p.put(base); err != nil {
		return err
	}
	if err := p.slotConstant(b); err != nil {
		return err
	}
	if err := p.expect(symbols.Left, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	if err := p.expression(); err != nil {
		return err
	}
	if err := p.expect(symbols.Colon, errtext.ExpectedColon); err != nil {
		return err
	}
	for {
		isRange, err := p.rangeOf()
		if err != nil {
			return err
		}
		op, form := value, symbols.LookValue
		if isRange {
			op, form = op|2, symbols.LookRange
		}
		if err := p.put(op & 0x7F); err != nil {
			return err
		}
		p.o.emittedForm(langform.Method, tok.Name, form)
		more, err := commaOrRight(p.reader)
		if err != nil {
			return err
		}
		if !more {
			break
		}
	}
	if err := p.put(0x0F); err != nil {
		return err
	}
	b.slots[0] = int32(p.o.Image.Len())
	return nil
}
