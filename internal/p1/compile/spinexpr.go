package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/expr"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// loosest is the precedence of the loosest binary operators.
const loosest = 10

// expression compiles an expression: its terms, then each operator after
// its operands, the tightest first (OpenSpin d1991aa
// CompileExpression.cpp:52-188). It stops before the first element that is
// not part of it.
func (p *methodPass) expression() *token.Error { return p.level(loosest) }

// level compiles the operators of precedence prec and those tighter, down to
// the terms. A binary operator of another precedence ends the level, unread.
func (p *methodPass) level(prec int) *token.Error {
	if prec < 0 {
		return p.operand()
	}
	if err := p.level(prec - 1); err != nil {
		return err
	}
	for {
		tok, err := p.next()
		if err != nil {
			return err
		}
		if tok.Type != symbols.Binary || int(tok.Value) != prec {
			p.backup()
			return nil
		}
		if err := p.level(prec - 1); err != nil {
			return err
		}
		if err := p.operator(tok.Op); err != nil {
			return err
		}
	}
}

// operator writes the math bytecode of op, whose operands are on the stack.
func (p *methodPass) operator(op symbols.Operator) *token.Error {
	if err := p.put(byte(op) | 0xE0); err != nil {
		return err
	}
	p.o.emittedForm(langform.Operator, symbols.Spelling(op), symbols.OpRunTime)
	return nil
}

// operand compiles a term, a unary operator with its operand, @@ with its
// operand, or an expression in parentheses. A "+" before it is read past, and
// a "-" before a number makes the number negative.
func (p *methodPass) operand() *token.Error {
	tok, err := p.next()
	for err == nil && tok.Type == symbols.Binary && tok.Op == symbols.OpAdd {
		p.o.noteUse(p.last(), useNone)
		tok, err = p.next()
	}
	if err != nil {
		return err
	}
	if tok, err = p.negative(tok); err != nil {
		return err
	}
	switch tok.Type {
	case symbols.AtAt:
		if err := p.level(-1); err != nil {
			return err
		}
		p.o.Record.objectOffset(tok.Pos.Line)
		// The byte at the object's base plus the operand.
		return p.emit(0x97, 0)
	case symbols.Unary:
		if err := p.level(int(tok.Value) - 1); err != nil {
			return err
		}
		return p.operator(tok.Op)
	case symbols.Left:
		if err := p.expression(); err != nil {
			return err
		}
		return p.expect(symbols.Right, errtext.ExpectedRightParen)
	}
	return p.term(tok)
}

// negative makes tok, a "-" before a number, the negative number, which is
// read; a "-" before anything else becomes the unary minus (OpenSpin d1991aa
// Elementizer.cpp:735-777). A float is made negative by its sign bit.
func (p *methodPass) negative(tok token.Token) (token.Token, *token.Error) {
	if tok.Type != symbols.Binary || tok.Op != symbols.OpSub {
		return tok, nil
	}
	num, err := p.next()
	if err != nil {
		return tok, err
	}
	switch num.Type {
	case symbols.Con:
		num.Value = -num.Value
		p.o.placeForm(langform.Literal, symbols.Negative, symbols.IntegerRunTime)
		return num, nil
	case symbols.ConFloat:
		num.Value |= -0x80000000
		p.o.placeForm(langform.Literal, symbols.Negative, symbols.FloatRunTime)
		return num, nil
	}
	p.backup()
	tok.Type, tok.Op, tok.Value = symbols.Unary, symbols.OpNeg, 0
	return tok, nil
}

// term compiles the term tok starts (OpenSpin d1991aa
// CompileExpression.cpp:619-734): a value pushed, a call whose result is
// pushed, or a variable read, or written with its new value pushed.
func (p *methodPass) term(tok token.Token) *token.Error {
	switch tok.Type {
	case symbols.Con, symbols.ConFloat:
		return p.constant(tok.Value)
	case symbols.ConExp:
		if err := p.expect(symbols.Left, errtext.ExpectedLeftParen); err != nil {
			return err
		}
		v, err := p.value(expr.Options{MustResolve: true})
		if err != nil {
			return err
		}
		if err := p.constant(v.Value); err != nil {
			return err
		}
		return p.expect(symbols.Right, errtext.ExpectedRightParen)
	case symbols.ConStr:
		return p.stringTerm(tok)
	case symbols.Float, symbols.Round, symbols.Trunc:
		p.backup()
		v, err := p.value(expr.Options{MustResolve: true})
		if err != nil {
			return err
		}
		return p.constant(v.Value)
	case symbols.Back:
		return p.try(0x02)
	case symbols.Sub:
		return p.call(0x00, tok)
	case symbols.Obj:
		if !p.check(symbols.Pound) {
			return p.objCall(0x00, tok)
		}
		con, err := p.objSymbol(tok, false)
		if err != nil {
			return err
		}
		if err := p.constant(con.Value); err != nil {
			return err
		}
		form := symbols.IntegerRunTime
		if con.Type == symbols.ConFloat {
			form = symbols.FloatRunTime
		}
		p.o.emittedForm(langform.Constant, symbols.ObjectConstant, form)
		return nil
	case symbols.Look:
		return p.look(tok)
	case symbols.ClkMode:
		// BYTE[4].
		return p.emit(0x38, 0x04, 0x80)
	case symbols.ClkFreq:
		// LONG[0].
		return p.emit(0x35, 0xC0)
	case symbols.ChipVer:
		// BYTE[-1].
		return p.emit(0x34, 0x80)
	case symbols.CogID:
		return p.emit(0x3F, 0x89)
	case symbols.CogNew:
		return p.cogNew(tok.Value)
	case symbols.AlwaysReturns:
		return p.instruction(tok.Value)
	case symbols.MayReturn:
		if err := p.instruction(tok.Value); err != nil {
			return err
		}
		p.o.emittedForm(langform.Method, tok.Name, symbols.AsTerm)
		return nil
	case symbols.At:
		at := p.cur.Mark() - 1
		v, err := p.nextVariable()
		if err != nil {
			return err
		}
		if v.kind == varReg || v.kind == varSpr {
			return p.fail(errtext.ExpectedMemoryAfterAt)
		}
		v.launch = p.o.Record.isLaunch(at) && v.kind == varDat && v.index == noIndex && !v.override && p.nextIs(symbols.Comma)
		v.block = p.blockReach[at]
		if err := p.compileVariable(opAddress, 0, v); err != nil {
			return err
		}
		p.o.emittedForm(langform.Operator, "@", symbols.AtVariable)
		return nil
	case symbols.Inc:
		return p.preIncDec(0xA0)
	case symbols.Dec:
		return p.preIncDec(0xB0)
	case symbols.Til:
		return p.preAssign(0x90)
	case symbols.TilTil:
		return p.preAssign(0x94)
	case symbols.Rnd:
		return p.preAssign(0x88)
	}
	v, ok, err := p.variable(tok)
	if err != nil {
		return err
	}
	if !ok {
		return p.missing(tok, errtext.ExpectedExpressionTerm)
	}
	post, err := p.next()
	if err != nil {
		return err
	}
	switch post.Type {
	case symbols.Inc:
		return p.incDec(0xA8, v)
	case symbols.Dec:
		return p.incDec(0xB8, v)
	case symbols.Rnd:
		return p.compileVariable(opAssign, 0x8C, v)
	case symbols.Til:
		return p.compileVariable(opAssign, 0x98, v)
	case symbols.TilTil:
		return p.compileVariable(opAssign, 0x9C, v)
	case symbols.Assign:
		if err := p.expression(); err != nil {
			return err
		}
		return p.compileVariable(opAssign, 0x80, v)
	case symbols.Binary:
		if p.check(symbols.Equal) {
			if err := p.expression(); err != nil {
				return err
			}
			return p.compileVariable(opAssign, 0xC0|byte(post.Op), v)
		}
	}
	p.backup()
	return p.compileVariable(opRead, 0, v)
}

// call compiles a call of the method sub of this object, after the anchor
// anchor: 0 pushes its result, 1 drops it, and 2 and 3 do the same and catch
// an ABORT. It records the call's edge where it writes the method's index
// (OpenSpin d1991aa CompileExpression.cpp:291-306).
func (p *methodPass) call(anchor byte, sub token.Token) *token.Error {
	if err := p.put(anchor); err != nil {
		return err
	}
	if err := p.callParameters(sub); err != nil {
		return err
	}
	p.edge(Call, sub)
	if err := p.emit(0x05, byte(sub.Value)); err != nil {
		return err
	}
	p.o.emittedForm(langform.Method, symbols.OwnMethod, symbols.CallForm(anchor))
	return nil
}

// callParameters compiles the parameters of a call of the method of this object
// sub, as many as its declaration counts: or, for a method whose declaration
// failed before it counted them, as many as the call gives, in parentheses or
// none.
func (p *methodPass) callParameters(sub token.Token) *token.Error {
	n := int(sub.Value&0xFF00) >> 8
	if n == anyParams {
		return p.anyParameters()
	}
	return p.parameters(n)
}

// try compiles \sub or \obj.pub, a call that catches an ABORT, after the
// anchor anchor (OpenSpin d1991aa CompileExpression.cpp:381-400).
func (p *methodPass) try(anchor byte) *token.Error {
	tok, err := p.next()
	if err != nil {
		return err
	}
	switch tok.Type {
	case symbols.Sub:
		return p.call(anchor, tok)
	case symbols.Obj:
		return p.objCall(anchor, tok)
	}
	return p.fail(errtext.ExpectedSubroutineOrObject)
}

// edge records that the method being compiled names the method of this
// object sub with the call kind kind.
func (p *methodPass) edge(kind CallKind, sub token.Token) {
	p.o.Edges.record(Edge{Caller: p.caller, Child: OwnObject, Callee: sub.Name, Kind: kind})
	p.o.Record.callEdge(kind, "", OwnObject, sub.Name)
}

// objCall compiles a call of a method of the child object obj, obj.pub or
// obj[index].pub, after the anchor anchor (OpenSpin d1991aa
// CompileExpression.cpp:308-362): the parameters, then the index if there is
// one, then the call, the object's place in the object table, and the
// method's number in the child. It records the call's edge where it writes
// them: a call through an index may reach any instance in the object's
// array.
func (p *methodPass) objCall(anchor byte, obj token.Token) *token.Error {
	if err := p.put(anchor); err != nil {
		return err
	}
	at, err := p.index(false)
	if err != nil {
		return err
	}
	if err := p.expect(symbols.Dot, errtext.ExpectedDot); err != nil {
		return err
	}
	pub, err := p.objSymbol(obj, true)
	if err != nil {
		return err
	}
	if p.o.absentChild(objFile(obj)) {
		// A method of a child that is not there takes the parameters it is
		// given, and its call has no bytecode to write.
		if err := p.anyParameters(); err != nil {
			return err
		}
		if at != noIndex {
			return p.outOfSequence(at, p.expression)
		}
		return nil
	}
	if err := p.parameters(int(pub.Value&0xFF00) >> 8); err != nil {
		return err
	}
	op, kind, name := byte(0x06), CallChild, symbols.ObjectMethod
	if at != noIndex {
		if err := p.outOfSequence(at, p.expression); err != nil {
			return err
		}
		op, kind, name = 0x07, CallChildIndexed, symbols.IndexedMethod
	}
	p.o.Edges.record(Edge{Caller: p.caller, Child: objFile(obj), Callee: pub.Name, Kind: kind})
	p.o.Record.callEdge(kind, obj.Name, objFile(obj), pub.Name)
	if err := p.emit(op, byte(obj.Value), byte(pub.Value)); err != nil {
		return err
	}
	p.o.emittedForm(langform.Method, name, symbols.CallForm(anchor))
	return nil
}

// objFile is the index, in the object's files, of the child object obj
// names: the second byte of its value.
func objFile(obj token.Token) int { return int(obj.Value>>8) & 0xFF }

// objSymbol reads the name of a symbol of the child object obj, after the
// "." or "#" before it, and returns the symbol: a method of the child for pub,
// else a constant, of either type, which comes back as a Con or ConFloat
// (OpenSpin d1991aa Utilities.cpp:366-411). The symbol's Name is the name
// read, in upper case.
func (p *methodPass) objSymbol(obj token.Token, pub bool) (symbols.Entry, *token.Error) {
	tok, err := p.next()
	if err != nil {
		return symbols.Entry{}, err
	}
	name := ""
	if isName(tok) {
		p.o.noteUse(p.last(), useNone)
		name = symbols.Fold(tok.Name)
		if e, ok := p.syms.Find(symbols.ObjectName(name, objFile(obj))); ok {
			e.Name = name
			switch {
			case pub && e.Type == symbols.ObjPub:
				return e, nil
			case !pub && e.Type == symbols.ObjCon:
				e.Type = symbols.Con
				return e, nil
			case !pub && e.Type == symbols.ObjConFloat:
				e.Type = symbols.ConFloat
				return e, nil
			}
		}
	}
	msg := errtext.ExpectedConstantName
	if pub {
		msg = errtext.ExpectedSubroutineName
	}
	if name != "" && p.o.seenMember(objFile(obj), name) {
		if p.o.absentChild(objFile(obj)) {
			// Every member of a child that is not there is there: a method, or a
			// constant of no known value.
			return symbols.Entry{Name: name, Type: symbols.Con}, nil
		}
		return symbols.Entry{}, p.unknown()
	}
	return symbols.Entry{}, p.fail(msg)
}

// anyParameters compiles the parameters a call of a method of a child that is
// not there is written with, as many as it gives, in parentheses or none.
func (p *methodPass) anyParameters() *token.Error {
	if !p.check(symbols.Left) || p.check(symbols.Right) {
		return nil
	}
	for {
		if err := p.expression(); err != nil {
			return err
		}
		more, err := commaOrRight(p.reader)
		if err != nil || !more {
			return err
		}
	}
}

// cogNew compiles COGNEW, whose value is value: of a Spin method,
// COGNEW(sub(params), stack), as the method's parameters, the constant of its
// parameter count and index, which names the method, the stack, and the
// start of a cog; of PASM, COGNEW(address, parameter), as COGINIT with a cog
// number of -1 (OpenSpin d1991aa CompileExpression.cpp:539-597). value's bit
// 2 is set for a statement, which drops the cog number.
func (p *methodPass) cogNew(value int32) *token.Error {
	if err := p.expect(symbols.Left, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	sub, err := p.next()
	if err != nil {
		return err
	}
	if err := p.startCog(value, sub); err != nil {
		return err
	}
	use, starts := symbols.AsTerm, symbols.StartsCode
	if value&0x04 != 0 {
		use = symbols.AsStatement
	}
	if sub.Type == symbols.Sub {
		starts = symbols.StartsMethod
	}
	p.o.emittedForm(langform.Method, "COGNEW", use)
	p.o.emittedForm(langform.Method, "COGNEW", starts)
	return nil
}

// startCog compiles a COGNEW whose value is value, past its "(" and its first
// element, sub.
func (p *methodPass) startCog(value int32, sub token.Token) *token.Error {
	if sub.Type != symbols.Sub {
		// The code address: an @label alone there is the entry of a cog launch.
		p.o.Record.launchAt(p.cur.Mark() - 1)
		p.backup()
		p.backup()
		if err := p.put(0x34); err != nil {
			return err
		}
		return p.instruction(value)
	}
	if err := p.spinCog(sub); err != nil {
		return err
	}
	return p.put(byte(value & 0x3F))
}

// spinCog compiles what starts a Spin method, sub, in a cog, after its name:
// its parameters, the constant that names it, which records the edge, the
// stack after a comma, and the ")" and the start of the cog, 0x15.
func (p *methodPass) spinCog(sub token.Token) *token.Error {
	if err := p.callParameters(sub); err != nil {
		return err
	}
	p.edge(CogSpin, sub)
	if err := p.constant(sub.Value); err != nil {
		return err
	}
	p.o.emittedForm(langform.Method, symbols.OwnMethod, symbols.CallStart)
	if err := p.expect(symbols.Comma, errtext.ExpectedComma); err != nil {
		return err
	}
	if err := p.expression(); err != nil {
		return err
	}
	if err := p.expect(symbols.Right, errtext.ExpectedRightParen); err != nil {
		return err
	}
	return p.put(0x15)
}

// cogInit compiles the statement COGINIT, whose value is value: of a Spin
// method, COGINIT(id, sub(params), stack), as COGNEW's start of a Spin
// method, then the cog's number id, put where the stack's start says; of
// PASM, COGINIT(id, address, parameter), as an instruction (OpenSpin d1991aa
// CompileInstruction.cpp:155-247). The cog number is read past first, to
// find what follows it, and compiled after.
func (p *methodPass) cogInit(value int32) *token.Error {
	back := p.cur.Mark()
	if err := p.expect(symbols.Left, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	id := p.cur.Mark()
	if err := p.skip(p.expression); err != nil {
		return err
	}
	if err := p.expect(symbols.Comma, errtext.ExpectedComma); err != nil {
		return err
	}
	sub, err := p.next()
	if err != nil {
		return err
	}
	if sub.Type != symbols.Sub {
		// The code address: an @label alone there is the entry of a cog launch.
		p.o.Record.launchAt(p.cur.Mark() - 1)
		p.cur.Seek(back)
		if err := p.instruction(value); err != nil {
			return err
		}
		p.o.emittedForm(langform.Method, "COGINIT", symbols.StartsCode)
		return nil
	}
	if err := p.spinCog(sub); err != nil {
		return err
	}
	if err := p.outOfSequence(id, p.expression); err != nil {
		return err
	}
	// LONG[DCURR][-4] := id, then COGINIT.
	if err := p.emit(0x3F, 0x8F, 0x37, 0x61, 0xD1, 0x2C); err != nil {
		return err
	}
	p.o.emittedForm(langform.Method, "COGINIT", symbols.StartsMethod)
	return nil
}

// stringTerm compiles STRING(characters), tok, as the address of the
// characters in the method's string pool, which is patched in when the pool
// is placed after the method's code (OpenSpin d1991aa
// CompileExpression.cpp:215-277). Each character is a constant from 1 to 255.
func (p *methodPass) stringTerm(tok token.Token) *token.Error {
	if !p.strs.allowed {
		return p.fail(errtext.StringNotAllowed)
	}
	if err := p.expect(symbols.Left, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	s, err := p.strs.site(p.cur.Mark(), tok.Pos.Line)
	if err != "" {
		return p.fail(err)
	}
	for {
		v, err := p.value(expr.Options{MustResolve: true})
		if err != nil {
			return err
		}
		if v.Float || v.Value == 0 || v.Value > 0xFF {
			return p.fail(errtext.StringCharRange)
		}
		if msg := p.strs.add(byte(v.Value)); msg != "" {
			return p.fail(msg)
		}
		more, err := commaOrRight(p.reader)
		if err != nil {
			return err
		}
		if !more {
			break
		}
	}
	p.terminateString()
	if err := p.put(0x87); err != nil {
		return err
	}
	p.strs.patch(s, p.o.Image.Len())
	return p.emit(0x80, 0x00)
}

// terminateString enters the 0 that ends a string in the pool. A full pool
// has no room for it, and OpenSpin carries on without it, but leaves its
// error set (OpenSpin d1991aa CompileExpression.cpp:262,
// StringConstantRoutines.cpp:66-76). Nothing fails until a constant
// expression is next resolved, which starts with the error set and fails
// once it has read its first constant (expr.Options.Pending): the error is
// left pending in the reader, which hands it to every constant expression of
// the rest of the object's methods.
func (p *methodPass) terminateString() {
	if msg := p.strs.add(0); msg != "" {
		p.pending = msg
	}
}
