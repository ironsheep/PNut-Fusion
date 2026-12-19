package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// methodPass is the compile of one method's body into Spin bytecode: where
// it reads, its open blocks and its strings. A block the body holds is
// compiled more than once (relax), from the same methodPass.
type methodPass struct {
	*reader
	o *Object
	// caller is the name, in upper case, of the method being compiled: the
	// caller of every edge it records.
	caller string
	blocks blockStack
	strs   stringPool
	// hasPost reports that a plain REPEAT has ended in a WHILE or UNTIL
	// line since the last plain REPEAT was entered (repeatPlain).
	hasPost bool
	// blockReach is, while the parameters of a BYTEFILL, WORDFILL, LONGFILL,
	// BYTEMOVE, WORDMOVE or LONGMOVE compile, the bytes each @name parameter
	// reaches from its name, by the token index of its @, when the count is
	// constant.
	blockReach map[int]int64
}

// compileBody compiles the body of the method m, whose declaration r has
// read: its statements, the return it ends with, and its strings
// (OpenSpin d1991aa InstructionBlockCompiler.cpp:38-56).
func (o *Object) compileBody(r *reader, m *Method) *token.Error {
	p := &methodPass{reader: r, o: o, caller: m.Key(), strs: newStringPool()}
	if err := p.block(0); err != nil {
		return err
	}
	p.beginReturn()
	if err := p.put(0x32); err != nil {
		return err
	}
	p.endLine()
	m.CodeEnd = o.Image.Len()
	return p.strs.place(p)
}

// put writes the byte c after the last.
func (p *methodPass) put(c byte) *token.Error {
	if err := p.o.Image.put(c); err != nil {
		return p.fail(p.o.Image.tooBig())
	}
	return nil
}

// emit writes the bytes bs after the last.
func (p *methodPass) emit(bs ...byte) *token.Error {
	for _, c := range bs {
		if err := p.put(c); err != nil {
			return err
		}
	}
	return nil
}

// address writes the jump to the offset target, relative to the byte after
// the jump's first: one byte for -64 to 63, else two, big-endian with the
// high bit set, of which the offset keeps 15 bits (OpenSpin d1991aa
// CompileUtilities.cpp:643-665).
func (p *methodPass) address(target int32) *token.Error {
	rel := target - int32(p.o.Image.Len()) - 1
	code := []byte{byte(rel & 0x7F)}
	if rel < -64 || rel >= 64 {
		rel--
		code = []byte{byte(rel>>8) | 0x80, byte(rel)}
	}
	if err := p.emit(code...); err != nil {
		return err
	}
	p.o.emittedForm(langform.Literal, symbols.BranchDistance, langform.ByteCounts[len(code)])
	return nil
}

// constant writes the bytecode that pushes v.
func (p *methodPass) constant(v int32) *token.Error {
	code, form := constantCode(v)
	if err := p.emit(code...); err != nil {
		return err
	}
	p.o.emittedForm(langform.Literal, symbols.ConstantCode, form)
	if edge, ok := symbols.ConstantEdgeForm(v); ok {
		p.o.emittedForm(langform.Literal, symbols.ConstantEdge, edge)
	}
	return nil
}

// maskForms are the forms of the constants that are masks, by the high bits of
// the mask's number.
var maskForms = [...]string{
	symbols.ConstantOneBit, symbols.ConstantLowBits, symbols.ConstantNotOneBit, symbols.ConstantNotLow,
}

// constantCode returns the bytecode that pushes v, in the shortest of OpenSpin's
// forms, tried in its order (OpenSpin d1991aa CompileUtilities.cpp:475-592):
// -1, 0 and 1 in one byte; a mask, by its number; a value whose high three or
// two bytes are all ones, as the complement of its low ones; and otherwise
// its low bytes up to the highest that is not zero, big-endian. It returns the
// name of the form too.
func constantCode(v int32) (code []byte, form string) {
	if -1 <= v && v <= 1 {
		return []byte{byte(v+1) | 0x34}, symbols.ConstantInCode
	}
	for i := range 128 {
		mask := int32(2) << (i & 0x1F)
		if i&0x20 != 0 {
			mask--
		}
		if i&0x40 != 0 {
			mask = ^mask
		}
		if mask == v {
			return []byte{0x37, byte(i)}, maskForms[i>>5]
		}
	}
	u := uint32(v)
	switch {
	case u&0xFFFFFF00 == 0xFFFFFF00:
		return []byte{0x38, ^byte(u), 0xE7}, symbols.ConstantNotByte
	case u&0xFFFF0000 == 0xFFFF0000:
		return []byte{0x39, ^byte(u >> 8), ^byte(u), 0xE7}, symbols.ConstantNotWord
	}
	size := 1
	switch {
	case u&0xFF000000 != 0:
		size = 4
	case u&0x00FF0000 != 0:
		size = 3
	case u&0x0000FF00 != 0:
		size = 2
	}
	code = []byte{0x37 + byte(size)}
	for i := size - 1; i >= 0; i-- {
		code = append(code, byte(u>>(8*i)))
	}
	return code, langform.ByteCounts[size]
}

// block compiles the statements of a block whose lines are indented past
// column, up to the first line that is not, the next block designator or
// the end of the text, which it leaves unread (OpenSpin d1991aa
// InstructionBlockCompiler.cpp:58-125). Column 0 takes every line.
func (p *methodPass) block(column int) *token.Error {
	for {
		tok, err := p.next()
		if err != nil {
			if !err.Lexical || p.o.Report == nil {
				return err
			}
			// A line that starts with an element the lexer went on past is a
			// statement that failed, whose error is the lexical one.
			if err = p.passOver(p.markStatement(), tok, err); err != nil {
				return err
			}
			continue
		}
		if tok.EOF || tok.Type == symbols.Block {
			break
		}
		if tok.Type == symbols.End {
			continue
		}
		col := tok.Pos.Col
		if col <= column {
			break
		}
		at := p.markStatement()
		switch tok.Type {
		case symbols.If, symbols.IfNot:
			err = p.ifBlock(tok, col)
		case symbols.Case:
			err = p.caseBlock(tok, col)
		case symbols.Repeat:
			err = p.repeatBlock(tok, col)
		default:
			p.beginLine(tok)
			if err = p.statement(tok); err == nil {
				err = p.expect(symbols.End, errtext.ExpectedEnd)
			}
			if err == nil {
				p.o.recordNames(at.next-1, p.cur.Mark())
			}
			p.endLine()
		}
		if err != nil {
			err = p.passOver(at, tok, err)
		}
		if err != nil {
			return err
		}
	}
	p.backup()
	return nil
}

// statementStart is the state of a method's compile where a statement begins,
// which a statement that fails is passed over from: the cursor's mark after
// its first token, and what the statement can change that a blank line in its
// place would not.
type statementStart struct {
	next int
	// image is the offset in the image, and lines the number of lines open in
	// its line table.
	image, lines int
	// blocks and passes are the open blocks and the passes taken so far.
	blocks, passes int
	hasPost        bool
	strs           poolMark
	// start, end and pending are the reader's.
	start, end int
	pending    errtext.Error
}

// markStatement is where the statement whose first token the cursor has just
// read begins.
func (p *methodPass) markStatement() statementStart {
	return statementStart{
		next: p.cur.Mark(), image: p.o.Image.Len(), lines: p.o.Image.openLines(),
		blocks: len(p.blocks), passes: len(p.o.passes), hasPost: p.hasPost, strs: p.strs.mark(),
		start: p.start, end: p.end, pending: p.pending,
	}
}

// passOver reports err, the error of the statement or block that began at at
// with the token tok, when the compile can go on from it, and returns the error
// the compile ends with otherwise. When it goes on, the statement is passed
// over as if its lines were blank: what it compiled is taken back, and the
// cursor is left at the end of its last line, from which the block it is in
// goes on with the next line, or ends there as the next line's indent says.
//
// A statement's lines are its own line; for IF, IFNOT, CASE and REPEAT, every
// line of the block it opens (constructEnd), so nothing inside a block whose
// header failed is compiled.
func (p *methodPass) passOver(at statementStart, tok token.Token, err *token.Error) *token.Error {
	if !p.o.report(err) {
		return err
	}
	toks := p.f.Tokens
	resume := lineEnd(toks, at.next)
	switch tok.Type {
	case symbols.If, symbols.IfNot, symbols.Case, symbols.Repeat:
		resume = constructEnd(toks, at.next, tok.Pos.Col, tok.Type)
	}
	p.o.Image.rewind(at.image)
	p.o.Image.unwindLines(at.lines)
	p.blocks = p.blocks[:at.blocks]
	p.o.passes = p.o.passes[:at.passes]
	p.hasPost = at.hasPost
	p.strs.restore(at.strs)
	p.start, p.end, p.pending = at.start, at.end, at.pending
	p.cur.Seek(resume)
	return nil
}

// lineEnd is the index of the end of the line toks[i] is on: its end, or the
// last element, which is the end of the file or an element in lexical error.
func lineEnd(toks []token.Token, i int) int {
	for i < len(toks)-1 && toks[i].Type != symbols.End {
		i++
	}
	return i
}

// constructEnd is the end of the last line of the flow-control block of kind
// typ whose first element, in column col, is just before toks[next], as the
// compile reads it: the lines indented past col, and, at col, the ELSEIF,
// ELSEIFNOT and ELSE lines of an IF or IFNOT and their blocks, up to and with an
// ELSE's, and the WHILE or UNTIL line after a REPEAT that has nothing after its
// keyword. A block designator, or the end of the file, ends it.
func constructEnd(toks []token.Token, next, col int, typ symbols.Type) int {
	isIf := typ == symbols.If || typ == symbols.IfNot
	plainRepeat := typ == symbols.Repeat && next < len(toks) && toks[next].Type == symbols.End
	last := len(toks) - 1
	end := lineEnd(toks, next)
	for end < last && !toks[end].EOF {
		i := end + 1
		for i < last && toks[i].Type == symbols.End && !toks[i].EOF {
			i++
		}
		t := toks[i]
		switch {
		case t.EOF || t.Type == symbols.Block:
			return end
		case t.Pos.Col > col:
			// a line of the block
		case t.Pos.Col < col:
			return end
		case isIf && (t.Type == symbols.ElseIf || t.Type == symbols.ElseIfNot):
		case isIf && t.Type == symbols.Else:
			isIf = false // the last arm
		case plainRepeat && (t.Type == symbols.While || t.Type == symbols.Until):
			return lineEnd(toks, i)
		default:
			return end
		}
		end = lineEnd(toks, i)
	}
	return end
}

// statement compiles the statement that starts with tok, which is not a
// block (OpenSpin d1991aa CompileInstruction.cpp:269-383). A call's result
// and an instruction's are not pushed.
func (p *methodPass) statement(tok token.Token) *token.Error {
	switch tok.Type {
	case symbols.Back:
		return p.try(0x03)
	case symbols.Sub:
		return p.call(0x01, tok)
	case symbols.Obj:
		return p.objCall(0x01, tok)
	case symbols.NextQuit:
		return p.nextQuit(tok)
	case symbols.AbortReturn:
		return p.abortReturn(tok)
	case symbols.Reboot:
		// CLKSET(0x80, 0).
		return p.emit(0x37, 0x06, 0x35, 0x20)
	case symbols.CogNew:
		return p.cogNew(tok.Value ^ 0x04)
	case symbols.CogInit:
		return p.cogInit(tok.Value)
	case symbols.MayReturn:
		if err := p.instruction(tok.Value ^ 0x04); err != nil {
			return err
		}
		p.o.emittedForm(langform.Method, tok.Name, symbols.AsStatement)
		return nil
	case symbols.NoReturn:
		return p.instruction(tok.Value)
	case symbols.Inc:
		return p.preIncDec(0x20)
	case symbols.Dec:
		return p.preIncDec(0x30)
	case symbols.Til:
		return p.preAssign(0x10)
	case symbols.TilTil:
		return p.preAssign(0x14)
	case symbols.Rnd:
		return p.preAssign(0x08)
	}
	if tok.Type == symbols.Binary && tok.Op == symbols.OpSub {
		tok.Type, tok.Op = symbols.Unary, symbols.OpNeg
	}
	if tok.Type == symbols.Unary {
		return p.preAssign(0x40 | byte(tok.Op))
	}
	v, ok, err := p.variable(tok)
	if err != nil {
		return err
	}
	if !ok {
		return p.missing(tok, errtext.ExpectedInstructionOrVariable)
	}
	post, err := p.next()
	if err != nil {
		return err
	}
	switch post.Type {
	case symbols.Inc:
		return p.incDec(0x28, v)
	case symbols.Dec:
		return p.incDec(0x38, v)
	case symbols.Rnd:
		return p.compileVariable(opAssign, 0x0C, v)
	case symbols.Til:
		return p.compileVariable(opAssign, 0x18, v)
	case symbols.TilTil:
		return p.compileVariable(opAssign, 0x1C, v)
	case symbols.Assign:
		if err := p.expression(); err != nil {
			return err
		}
		if err := p.compileVariable(opWrite, 0, v); err != nil {
			return err
		}
		p.o.emittedForm(langform.Operator, ":=", symbols.AsStatement)
		return nil
	case symbols.Binary:
		if p.check(symbols.Equal) {
			if err := p.expression(); err != nil {
				return err
			}
			return p.compileVariable(opAssign, 0x40|byte(post.Op), v)
		}
	}
	// The variable alone, which the error blames.
	p.backup()
	p.backup()
	if _, err := p.next(); err != nil {
		return err
	}
	return p.fail(errtext.VariableNeedsOperator)
}

// abortReturn compiles ABORT or RETURN, tok, whose value is its bytecode, with
// the value an expression after it gives, if one does.
func (p *methodPass) abortReturn(tok token.Token) *token.Error {
	after, err := p.next()
	if err != nil {
		return err
	}
	p.backup()
	code, form := byte(tok.Value), symbols.NoValue
	if after.Type != symbols.End {
		if err := p.expression(); err != nil {
			return err
		}
		code, form = code|0x01, symbols.WithValue
	}
	if err := p.put(code); err != nil {
		return err
	}
	p.o.emittedForm(langform.Keyword, tok.Name, form)
	return nil
}

// instruction compiles an instruction whose value is value: its parameters,
// as many as the value's top two bits say, then its bytecode, the value's
// low six bits (OpenSpin d1991aa CompileExpression.cpp:530-537).
func (p *methodPass) instruction(value int32) *token.Error {
	outer := p.blockReach
	p.blockReach = p.blockReaches(value)
	defer func() { p.blockReach = outer }()
	if err := p.parameters(int(value&0xFF) >> 6); err != nil {
		return err
	}
	return p.put(byte(value & 0x3F))
}

// blockReaches reads, without compiling, the parameters that follow a fill or a
// move whose value is value: for each address parameter that is @name alone,
// when the count is constant, the bytes the call reaches from the name, by the
// token index of its @.
func (p *methodPass) blockReaches(value int32) map[int]int64 {
	op := value & 0x3F
	fill, move := op >= 0x18 && op <= 0x1A, op >= 0x1C && op <= 0x1E
	if (!fill && !move) || !p.o.Record.recording() {
		return nil
	}
	size := int64(1) << (op & 3)
	toks := p.f.Tokens
	i := p.cur.Mark()
	if i >= len(toks) || toks[i].Type != symbols.Left {
		return nil
	}
	i++
	var names []int
	for param := 0; param < 3; param++ {
		end, closer := i, symbols.Comma
		if param == 2 {
			closer = symbols.Right
		}
		for depth := 0; end < len(toks) && (depth != 0 || toks[end].Type != closer); end++ {
			switch toks[end].Type {
			case symbols.Left, symbols.LeftB:
				depth++
			case symbols.Right, symbols.RightB:
				depth--
			case symbols.End:
				return nil
			}
		}
		if end >= len(toks) {
			return nil
		}
		if param < 2 {
			if end-i == 2 && toks[i].Type == symbols.At && toks[i+1].Name != "" && (param == 0 || move) {
				names = append(names, i)
			}
			i = end + 1
			continue
		}
		count, ok := p.constantUntil(i, symbols.Left, symbols.Right)
		if !ok || count <= 0 {
			return nil
		}
		reach := make(map[int]int64, len(names))
		for _, n := range names {
			reach[n] = count * size
		}
		return reach
	}
	return nil
}

// parameters compiles n parameters in parentheses, none and no parentheses
// for 0 (OpenSpin d1991aa CompileUtilities.cpp:445-473).
func (p *methodPass) parameters(n int) *token.Error {
	if n == 0 {
		return nil
	}
	if err := p.expect(symbols.Left, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	for i := range n {
		if err := p.expression(); err != nil {
			return err
		}
		if i < n-1 {
			if err := p.expect(symbols.Comma, errtext.ExpectedComma); err != nil {
				return err
			}
		}
	}
	return p.expect(symbols.Right, errtext.ExpectedRightParen)
}

// skip compiles what compile compiles and throws the bytes away, to read
// past it and find its errors: its strings take their places in the pool,
// but their uses are not patched (OpenSpin d1991aa
// CompileUtilities.cpp:24-65). What it compiles records nothing for dead-code
// removal: the method compiles it again where the bytes are kept.
func (p *methodPass) skip(compile func() *token.Error) *token.Error {
	at := p.o.Image.Len()
	patching := p.strs.patching
	p.strs.patching = false
	p.o.Record.mute()
	err := compile()
	p.o.Record.unmute()
	if err != nil {
		return err
	}
	p.strs.patching = patching
	p.o.Image.rewind(at)
	return nil
}

// outOfSequence compiles the expression at the token mark at, then reads on
// from where the cursor was (OpenSpin d1991aa CompileUtilities.cpp:594-616).
func (p *methodPass) outOfSequence(at int, compile func() *token.Error) *token.Error {
	back := p.cur.Mark()
	p.cur.Seek(at)
	if err := compile(); err != nil {
		return err
	}
	p.cur.Seek(back)
	return nil
}

// rangeOf compiles a value, or a range of two, low..high, and reports which
// (OpenSpin d1991aa CompileUtilities.cpp:619-640).
func (p *methodPass) rangeOf() (bool, *token.Error) {
	if err := p.expression(); err != nil {
		return false, err
	}
	if !p.check(symbols.DotDot) {
		return false, nil
	}
	return true, p.expression()
}
