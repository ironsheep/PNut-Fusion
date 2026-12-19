package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// The slots of a REPEAT block.
const (
	repeatNext    = 0 // where NEXT jumps
	repeatQuit    = 1 // where QUIT jumps: the end of the block
	repeatReverse = 2 // where the loop jumps back to
)

// repeatBlock compiles a REPEAT, tok, at column column, the block being
// relaxed as a whole (OpenSpin d1991aa InstructionBlockCompiler.cpp:758-825).
// The element after REPEAT says which form it is: the end of the line, a
// plain loop, which may end in a WHILE or UNTIL line; WHILE or UNTIL and a
// condition; an expression alone on the line, a count; or a variable and
// FROM, TO and an optional STEP.
func (p *methodPass) repeatBlock(tok token.Token, column int) *token.Error {
	b, err := p.openBlock(blockRepeat, 3)
	if err != nil {
		return err
	}
	line := p.last()
	form, err := p.next()
	if err != nil {
		return err
	}
	var pass func() *token.Error
	switch form.Type {
	case symbols.End:
		p.hasPost = false
		pass = func() *token.Error { return p.repeatPlain(b, column) }
	case symbols.While, symbols.Until:
		pass = func() *token.Error { return p.repeatPre(b, column, form.Type) }
	default:
		p.backup()
		start := p.cur.Mark()
		if err := p.skip(p.expression); err != nil {
			return err
		}
		after, err := p.next()
		if err != nil {
			return err
		}
		p.cur.Seek(start)
		if after.Type == symbols.End {
			b.kind = blockRepeatCount
			pass = func() *token.Error { return p.repeatCount(b, column) }
		} else {
			pass = func() *token.Error { return p.repeatVariable(b, column) }
		}
	}
	if err := p.relax(func() *token.Error {
		p.beginLine(tok)
		if err := pass(); err != nil {
			return err
		}
		p.o.recordNames(line, lineEnd(p.f.Tokens, line))
		p.endLine()
		return nil
	}); err != nil {
		return err
	}
	p.blocks.close()
	return nil
}

// repeatPlain is one pass of a plain REPEAT: its body, then the jump back,
// or a WHILE or UNTIL line's condition and the jump back on it
// (OpenSpin d1991aa InstructionBlockCompiler.cpp:491-554).
//
// Where NEXT goes depends on whether the loop ends in such a line, which the
// pass before found. OpenSpin keeps that in one flag for every plain REPEAT,
// which a REPEAT clears when it starts and a WHILE or UNTIL line sets, so a
// plain REPEAT inside the loop clears it on the loop's next pass; the flag is
// kept here as OpenSpin keeps it (hasPost).
func (p *methodPass) repeatPlain(b *block, column int) *token.Error {
	b.slots[repeatReverse] = int32(p.o.Image.Len())
	if !p.hasPost {
		b.slots[repeatNext] = int32(p.o.Image.Len())
	}
	if err := p.block(column); err != nil {
		return err
	}
	tok, err := p.next()
	if err != nil {
		return err
	}
	jump, form := byte(0x04), symbols.RepeatForever // jump back
	line := p.last()
	post := false
	if !tok.EOF {
		switch {
		case tok.Pos.Col < column:
			p.backup()
		case tok.Type == symbols.While || tok.Type == symbols.Until:
			post = true
			p.hasPost = true
			b.slots[repeatNext] = int32(p.o.Image.Len())
			p.beginLine(tok)
			if err := p.expression(); err != nil {
				return err
			}
			if err := p.expect(symbols.End, errtext.ExpectedEnd); err != nil {
				return err
			}
			jump, form = 0x0A, symbols.RepeatThenUntil // back if zero
			if tok.Type == symbols.While {
				jump, form = 0x0B, symbols.RepeatThenWhile
			}
		default:
			p.backup()
		}
	}
	if err := p.put(jump); err != nil {
		return err
	}
	if err := p.address(b.slots[repeatReverse]); err != nil {
		return err
	}
	if post {
		p.o.recordNames(line, p.cur.Mark())
		p.endLine()
	}
	p.o.emittedForm(langform.Keyword, "REPEAT", form)
	b.slots[repeatQuit] = int32(p.o.Image.Len())
	return nil
}

// repeatPre is one pass of REPEAT WHILE or REPEAT UNTIL, as typ, While or Until,
// says: the condition, the jump out, the body and the jump back (OpenSpin
// d1991aa InstructionBlockCompiler.cpp:556-589).
func (p *methodPass) repeatPre(b *block, column int, typ symbols.Type) *token.Error {
	jump, form := byte(0x0A), symbols.RepeatWhile // leave the loop if zero
	if typ == symbols.Until {
		jump, form = 0x0B, symbols.RepeatUntil
	}
	b.slots[repeatNext] = int32(p.o.Image.Len())
	if err := p.expression(); err != nil {
		return err
	}
	if err := p.expect(symbols.End, errtext.ExpectedEnd); err != nil {
		return err
	}
	if err := p.put(jump); err != nil {
		return err
	}
	if err := p.address(b.slots[repeatQuit]); err != nil {
		return err
	}
	if err := p.block(column); err != nil {
		return err
	}
	if err := p.put(0x04); err != nil {
		return err
	}
	if err := p.address(b.slots[repeatNext]); err != nil {
		return err
	}
	p.o.emittedForm(langform.Keyword, "REPEAT", form)
	b.slots[repeatQuit] = int32(p.o.Image.Len())
	return nil
}

// repeatCount is one pass of REPEAT n: the count, which stays on the stack,
// the jump out if it is zero, the body, and the jump back while the count,
// less one, is not zero (OpenSpin d1991aa
// InstructionBlockCompiler.cpp:591-627).
func (p *methodPass) repeatCount(b *block, column int) *token.Error {
	if err := p.expression(); err != nil {
		return err
	}
	if err := p.expect(symbols.End, errtext.ExpectedEnd); err != nil {
		return err
	}
	if err := p.put(0x08); err != nil {
		return err
	}
	if err := p.address(b.slots[repeatQuit]); err != nil {
		return err
	}
	b.slots[repeatReverse] = int32(p.o.Image.Len())
	if err := p.block(column); err != nil {
		return err
	}
	b.slots[repeatNext] = int32(p.o.Image.Len())
	if err := p.put(0x09); err != nil {
		return err
	}
	if err := p.address(b.slots[repeatReverse]); err != nil {
		return err
	}
	p.o.emittedForm(langform.Keyword, "REPEAT", symbols.RepeatCounted)
	b.slots[repeatQuit] = int32(p.o.Image.Len())
	return nil
}

// repeatVariable is one pass of REPEAT v FROM a TO b, with an optional STEP
// s (OpenSpin d1991aa InstructionBlockCompiler.cpp:629-756): a written to v,
// the body, then s if there is one, a and b, and the access of v that steps
// it and jumps back while it is in range. No STRING may be in a, b or s.
func (p *methodPass) repeatVariable(b *block, column int) *token.Error {
	v, err := p.nextVariable()
	if err != nil {
		return err
	}
	if tok, err := p.next(); err != nil {
		return err
	} else if tok.Type != symbols.From {
		return p.fail(errtext.ExpectedFrom)
	}
	from := p.cur.Mark()
	if err := p.withoutStrings(p.expression); err != nil {
		return err
	}
	if err := p.compileVariable(opWrite, 0, v); err != nil {
		return err
	}
	b.slots[repeatReverse] = int32(p.o.Image.Len())
	if tok, err := p.next(); err != nil {
		return err
	} else if tok.Type != symbols.To {
		return p.fail(errtext.ExpectedTo)
	}
	if err := p.withoutStrings(func() *token.Error { return p.skip(p.expression) }); err != nil {
		return err
	}
	tok, err := p.next()
	if err != nil {
		return err
	}
	op, form := byte(0x02), symbols.RepeatFrom // step the variable by one
	switch tok.Type {
	case symbols.Step:
		step := p.cur.Mark()
		if err := p.withoutStrings(func() *token.Error { return p.skip(p.expression) }); err != nil {
			return err
		}
		if err := p.expect(symbols.End, errtext.ExpectedEnd); err != nil {
			return err
		}
		if err := p.block(column); err != nil {
			return err
		}
		b.slots[repeatNext] = int32(p.o.Image.Len())
		if err := p.outOfSequence(step, p.expression); err != nil {
			return err
		}
		op, form = 0x06, symbols.RepeatStep // by the step
	case symbols.End:
		if err := p.block(column); err != nil {
			return err
		}
		b.slots[repeatNext] = int32(p.o.Image.Len())
	default:
		return p.fail(errtext.ExpectedStepOrEnd)
	}
	back := p.cur.Mark()
	p.cur.Seek(from)
	if err := p.expression(); err != nil {
		return err
	}
	if _, err := p.next(); err != nil {
		return err
	}
	if err := p.expression(); err != nil {
		return err
	}
	p.cur.Seek(back)
	if err := p.compileVariable(opAssign, op, v); err != nil {
		return err
	}
	if err := p.address(b.slots[repeatReverse]); err != nil {
		return err
	}
	p.o.emittedForm(langform.Keyword, "REPEAT", form)
	b.slots[repeatQuit] = int32(p.o.Image.Len())
	return nil
}

// withoutStrings compiles what compile compiles with STRING refused. A
// STRING is allowed again only when it succeeds, as the compile ends when
// it does not.
func (p *methodPass) withoutStrings(compile func() *token.Error) *token.Error {
	p.strs.allowed = false
	if err := compile(); err != nil {
		return err
	}
	p.strs.allowed = true
	return nil
}

// nextQuit compiles NEXT or QUIT, tok, whose value is 0 for NEXT. It
// jumps to the innermost REPEAT's next or quit slot, after popping what each
// CASE between leaves on the stack (OpenSpin d1991aa
// CompileInstruction.cpp:31-107). The QUIT of a REPEAT n jumps if not zero,
// which pops the count, which is not zero inside the loop.
func (p *methodPass) nextQuit(tok token.Token) *token.Error {
	jump, form := byte(0x04), symbols.LoopOfRepeat
	pop := int32(0)
	var loop *block
	for i := len(p.blocks) - 1; i >= 0 && loop == nil; i-- {
		switch b := p.blocks[i]; b.kind {
		case blockRepeat:
			loop = b
		case blockRepeatCount:
			loop, jump, form = b, 0x0B, symbols.LoopOfCount
		case blockCase:
			// A CASE leaves its end and its value: two longs.
			pop += 8
		}
		// An IF leaves nothing; a LOOKUP or LOOKDOWN is an expression, which
		// holds no statement.
	}
	if loop == nil {
		return p.fail(errtext.NotInRepeat)
	}
	if pop > 0 {
		if err := p.constant(pop); err != nil {
			return err
		}
		if err := p.put(0x14); err != nil { // pop
			return err
		}
		p.o.emittedForm(langform.Keyword, tok.Name, symbols.LoopFromACase)
	}
	slot := repeatQuit
	if tok.Value&0xFF == 0 {
		slot, jump, form = repeatNext, 0x04, symbols.LoopOfRepeat
	}
	if err := p.put(jump); err != nil {
		return err
	}
	if err := p.address(loop.slots[slot]); err != nil {
		return err
	}
	p.o.emittedForm(langform.Keyword, tok.Name, form)
	return nil
}
