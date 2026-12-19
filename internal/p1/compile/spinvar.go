package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/expr"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// varKind is where a variable is.
type varKind uint8

const (
	varVar varKind = iota // among the object's variables
	varDat                // in the object's DAT bytes
	varLoc                // among the method's locals
	varMem                // BYTE, WORD or LONG [address]: in main memory
	varSpr                // SPR[address]: a cog register by number
	varReg                // a cog register by name
)

// The operations of a variable access.
const (
	opRead    byte = 0
	opWrite   byte = 1
	opAssign  byte = 2 // an operation on the variable, named by a byte after
	opAddress byte = 3
)

// noIndex is the index of a variable that has none.
const noIndex = -1

// varRef is a variable a statement or a term names, read as far as the
// method compiler needs to compile its access: the expressions of its
// address and its index are read past, and compiled where the access needs
// them.
type varRef struct {
	kind varKind
	// size is the size of what is accessed, symbols.SizeByte to
	// symbols.SizeLong; 3 for a register's bits.
	size int32
	// addr is the variable's offset: among the object's variables, in the
	// DAT bytes or among the locals; for a register, its number. For
	// varMem and varSpr it is the token mark of the address expression.
	addr int32
	// index is the token mark of the index expression, or of a register's
	// bits, or noIndex.
	index int

	// What dead-code removal records of the access: the name of the variable
	// or DAT label, as the symbols hold it, the line of the object's text it
	// is on, whether a size override gave its size, and whether it is the
	// @label of a cog launch's entry.
	name     string
	line     int
	override bool
	launch   bool
	// block is the number of bytes the @ of a fill or move reaches from the
	// address, when its count is constant; 0 for any other address.
	block int64
}

// variable reads the variable tok starts, and reports false when tok starts
// none (OpenSpin d1991aa CompileUtilities.cpp:128-249). The value of a
// variable is its offset among those of its size; the longs come first, then
// the words, then the bytes.
func (p *methodPass) variable(tok token.Token) (varRef, bool, *token.Error) {
	v := varRef{addr: tok.Value, index: noIndex, name: tok.Name, line: tok.Pos.Line}
	switch {
	case symbols.VarByte <= tok.Type && tok.Type <= symbols.VarLong:
		v.kind, v.size = varVar, int32(tok.Type-symbols.VarByte)
		v.addr = p.o.Vars.offset(v.size, tok.Value)
	case symbols.DatByte <= tok.Type && tok.Type <= symbols.DatLong:
		v.kind, v.size = varDat, int32(tok.Type-symbols.DatByte)
	case symbols.LocByte <= tok.Type && tok.Type <= symbols.LocLong:
		v.kind, v.size = varLoc, int32(tok.Type-symbols.LocByte)
	case tok.Type == symbols.Size:
		v.kind, v.size = varMem, tok.Value&0xFF
		at, err := p.addressExpression()
		if err != nil {
			return v, false, err
		}
		v.addr = int32(at)
		v.index, err = p.index(false)
		return v, err == nil, err
	case tok.Type == symbols.Spr:
		v.kind, v.size = varSpr, symbols.SizeLong
		at, err := p.addressExpression()
		v.addr = int32(at)
		return v, err == nil, err
	case tok.Type == symbols.Reg:
		v.kind, v.size = varReg, symbols.SizeLong
		var err *token.Error
		if v.index, err = p.index(true); err != nil {
			return v, false, err
		}
		if v.index != noIndex {
			v.size = 3
		}
		return v, true, nil
	default:
		return v, false, nil
	}
	var err *token.Error
	if v.index, err = p.index(false); err != nil || v.index != noIndex {
		return v, err == nil, err
	}
	if !p.check(symbols.Dot) {
		return v, true, nil
	}
	size, err := p.next()
	if err != nil {
		return v, false, err
	}
	if size.Type != symbols.Size {
		return v, false, p.fail(errtext.ExpectedSize)
	}
	if v.size < size.Value&0xFF {
		return v, false, p.fail(errtext.SizeOverrideSmaller)
	}
	v.size, v.override = size.Value&0xFF, true
	v.index, err = p.index(false)
	return v, err == nil, err
}

// nextVariable reads the next element as a variable, which it must be.
func (p *methodPass) nextVariable() (varRef, *token.Error) {
	tok, err := p.next()
	if err != nil {
		return varRef{}, err
	}
	v, ok, err := p.variable(tok)
	if err == nil && !ok {
		err = p.missing(tok, errtext.ExpectedVariable)
	}
	return v, err
}

// index reads an index in brackets, if one follows, and returns the token
// mark of its expression, or noIndex. With bits set, the index may be a
// range, low..high, as a register's bits are.
func (p *methodPass) index(bits bool) (int, *token.Error) {
	if !p.check(symbols.LeftB) {
		return noIndex, nil
	}
	at := p.cur.Mark()
	if err := p.skip(p.expression); err != nil {
		return noIndex, err
	}
	if bits && p.check(symbols.DotDot) {
		if err := p.skip(p.expression); err != nil {
			return noIndex, err
		}
	}
	return at, p.expect(symbols.RightB, errtext.ExpectedRightBracket)
}

// addressExpression reads the address in brackets after BYTE, WORD, LONG or
// SPR, and returns the token mark of its expression.
func (p *methodPass) addressExpression() (int, *token.Error) {
	at, err := p.index(false)
	if err == nil && at == noIndex {
		err = p.fail(errtext.ExpectedLeftBracket)
	}
	return at, err
}

// compileVariable compiles the access op of v, with the byte operator after
// it for opAssign (OpenSpin d1991aa CompileUtilities.cpp:272-396): the
// address and the index, compiled where they were read past, then the
// access. A long of the object's variables or the locals in the first eight
// longs, with no index, takes one byte.
func (p *methodPass) compileVariable(op, operator byte, v varRef) *token.Error {
	base, isBase := p.baseOf(v)
	if v.kind != varReg {
		if v.kind == varSpr || v.kind == varMem {
			p.o.Record.openBase(isBase)
			err := p.outOfSequence(int(v.addr), p.expression)
			p.o.Record.closeBase()
			if err != nil {
				return err
			}
		}
		if v.kind != varSpr && v.index != noIndex {
			if err := p.outOfSequence(v.index, p.expression); err != nil {
				return err
			}
		}
	}
	p.record(op, v, base, isBase)
	var c byte
	// What the access is, for the record of forms: how the variable is reached
	// (symbols.VariableForm), whether the bytecode holds its size, and the bytes
	// of its offset.
	var way string
	var sized bool
	var offset int
	switch {
	case v.kind == varSpr:
		way = symbols.Unindexed
		c = 0x24 | op
	case v.kind == varReg:
		way = symbols.WholeRegister
		c = 0x3F
		if v.size != symbols.SizeLong {
			var isRange bool
			err := p.outOfSequence(v.index, func() *token.Error {
				var err *token.Error
				isRange, err = p.rangeOf()
				return err
			})
			if err != nil {
				return err
			}
			way = symbols.RegisterBit
			c = 0x3D
			if isRange {
				way = symbols.RegisterBits
				c = 0x3E
			}
		}
		if err := p.put(c); err != nil {
			return err
		}
		c = 0x80 | (op&3)<<5 | byte(v.addr&0x1F)
	case (v.kind == varVar || v.kind == varLoc) && v.size == symbols.SizeLong && v.addr < 8*4 && v.index == noIndex:
		way = symbols.First8
		c = 0x40
		if v.kind == varLoc {
			c = 0x60
		}
		c |= byte(v.addr) | op
	default:
		indexed := v.index != noIndex
		c = 0x80 | byte(v.size)<<5 | op
		if indexed {
			c |= 0x10
		}
		way = wayOf(v.kind == varMem, indexed)
		if v.kind != varMem {
			switch v.kind {
			case varDat:
				c += 4
			case varVar:
				c += 8
			case varLoc:
				c += 12
			}
			if err := p.put(c); err != nil {
				return err
			}
			offset = 1
			if v.addr > 0x7F {
				offset = 2
				if err := p.put(byte(v.addr>>8) | 0x80); err != nil {
					return err
				}
			}
			c = byte(v.addr)
		}
		sized = true
	}
	if err := p.put(c); err != nil {
		return err
	}
	if op == opAssign {
		if err := p.put(operator); err != nil {
			return err
		}
		if name, form := symbols.ChangeForm(operator); name != "" {
			p.o.emittedForm(langform.Operator, name, form)
		}
	}
	p.o.emittedForm(langform.Variable, holders[v.kind], symbols.VariableForm(way, op))
	if sized {
		p.o.emittedForm(langform.Variable, symbols.AccessSize, symbols.SizeNames[v.size])
	}
	if offset > 0 {
		p.o.emittedForm(langform.Variable, symbols.AccessOffset, langform.ByteCounts[offset])
	}
	if v.override {
		p.o.emittedForm(langform.Variable, symbols.SizeOverride, symbols.SizeNames[v.size])
	}
	return nil
}

// holders are the names of the kinds of variable in the list of the language's
// forms.
var holders = [...]string{
	varVar: symbols.VarHolder, varDat: symbols.DatHolder, varLoc: symbols.LocalHolder,
	varMem: symbols.MemoryHolder, varSpr: symbols.SprHolder, varReg: symbols.RegisterHolder,
}

// wayOf is how a variable with a size in its bytecode is reached: at an address,
// in memory, or at an offset, and either with an index or without.
func wayOf(memory, indexed bool) string {
	switch {
	case memory && indexed:
		return symbols.Indexed
	case memory:
		return symbols.Unindexed
	case indexed:
		return symbols.OffsetAndIndex
	}
	return symbols.AtOffset
}

// record records, for dead-code removal, the access op of v, when it is to
// one of the object's variables or DAT labels: by name, at an index, through
// a size override, or its address; or when v is BYTE, WORD or LONG[@base]
// (isBase), a reach from base's address.
func (p *methodPass) record(op byte, v varRef, base symbols.Entry, isBase bool) {
	rec := p.o.Record
	if !rec.recording() {
		return
	}
	a := access{name: v.name, base: int64(v.addr), line: v.line, launch: v.launch, reason: dce.ConstantIndex}
	if v.override {
		a.reason = dce.SizeOverride
	}
	label := v.kind == varDat
	switch {
	case isBase:
		a.kind, a.name, a.base = accessBase, base.Name, int64(base.Value)
		if label = isDatSymbol(base.Type); !label {
			a.base = int64(p.o.Vars.offset(int32(base.Type-symbols.VarByte), base.Value))
		}
	case v.kind != varVar && v.kind != varDat:
		return
	case op == opAddress && v.block > 0 && v.index == noIndex && !v.override:
		a.kind, a.start, a.length = accessBase, a.base, v.block
		if label {
			rec.labelAccess(a)
		} else {
			rec.varAccess(a)
		}
		return
	case op == opAddress:
		a.kind = accessAddress
	default:
		a.kind = accessData
	}
	index, constant := int64(0), true
	if v.index != noIndex {
		index, constant = p.constantIndex(v.index)
	}
	switch {
	case !constant && a.kind == accessData:
		a.kind = accessRunTime
	case !constant, a.kind == accessAddress && v.index == noIndex:
		// The reach is not known, or is the code's to decide.
	default:
		a.start, a.length = a.base+index<<v.size, 1<<v.size
	}
	if label {
		rec.labelAccess(a)
	} else {
		rec.varAccess(a)
	}
}

// baseOf returns the variable or DAT label whose address alone is the
// address of v, BYTE, WORD or LONG[@base], and false for any other access.
func (p *methodPass) baseOf(v varRef) (symbols.Entry, bool) {
	if v.kind != varMem || !p.o.Record.recording() {
		return symbols.Entry{}, false
	}
	toks, at := p.f.Tokens, int(v.addr)
	if at+2 >= len(toks) || toks[at].Type != symbols.At || toks[at+2].Type != symbols.RightB || toks[at+1].Name == "" {
		return symbols.Entry{}, false
	}
	e, ok := p.syms.Find(toks[at+1].Name)
	isVar := symbols.VarByte <= e.Type && e.Type <= symbols.VarLong
	isDat := symbols.DatByte <= e.Type && e.Type <= symbols.DatLong
	if !ok || !isVar && !isDat {
		return symbols.Entry{}, false
	}
	return e, true
}

// constantIndex returns the value of the index expression at the token mark
// mark, and false when the value is known only at run time: the expression
// names a variable, a method, a DAT label or anything else no constant
// expression resolves. A DAT label is a constant of a constant expression,
// its offset, but the method reads the value at the label.
func (p *methodPass) constantIndex(mark int) (int64, bool) {
	return p.constantUntil(mark, symbols.LeftB, symbols.RightB)
}

// constantUntil is constantIndex for an expression that ends at the closer,
// of a pair of brackets with the opener, that closes the one before it.
func (p *methodPass) constantUntil(mark int, opener, closer symbols.Type) (int64, bool) {
	toks := p.f.Tokens
	end, depth := mark, 0
	for ; end < len(toks); end++ {
		t := toks[end]
		if t.EOF || t.Type == symbols.End || t.Type == symbols.At || t.Type == symbols.AtAt {
			return 0, false
		}
		if t.Type == opener {
			depth++
		} else if t.Type == closer {
			if depth == 0 {
				break
			}
			depth--
		}
		if t.Name == "" {
			continue
		}
		if e, ok := p.syms.Find(t.Name); ok && isDatSymbol(e.Type) {
			return 0, false
		}
	}
	if end == mark || end == len(toks) {
		return 0, false
	}
	cur := p.f.Cursor()
	cur.Seek(mark)
	res, err := expr.NewResolver(p.f, cur, p.syms).Resolve(expr.Options{MustResolve: true, Integer: true})
	if err != nil || res.Undefined || res.End != toks[end-1].End {
		return 0, false
	}
	return int64(res.Value), true
}

// nextIs reports whether the element after the last read is a typ, without
// reading it.
func (p *methodPass) nextIs(typ symbols.Type) bool {
	i := p.cur.Mark()
	return i < len(p.f.Tokens) && p.f.Tokens[i].Type == typ
}

// incDec compiles an increment or decrement of v, whose operator is
// operator with v's size in it.
func (p *methodPass) incDec(operator byte, v varRef) *token.Error {
	if err := p.compileVariable(opAssign, operator|byte((v.size+1)&3)<<1, v); err != nil {
		return err
	}
	size := symbols.SizeBits
	if int(v.size) < len(symbols.SizeNames) {
		size = symbols.SizeNames[v.size]
	}
	p.o.emittedForm(langform.Variable, symbols.IncrementSize, size)
	return nil
}

// preIncDec compiles ++ or -- before the variable that follows.
func (p *methodPass) preIncDec(operator byte) *token.Error {
	v, err := p.nextVariable()
	if err != nil {
		return err
	}
	return p.incDec(operator, v)
}

// preAssign compiles an operation, operator, on the variable that follows.
func (p *methodPass) preAssign(operator byte) *token.Error {
	v, err := p.nextVariable()
	if err != nil {
		return err
	}
	return p.compileVariable(opAssign, operator, v)
}
