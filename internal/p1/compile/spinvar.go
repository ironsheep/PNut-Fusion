package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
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
}

// variable reads the variable tok starts, and reports false when tok starts
// none (OpenSpin d1991aa CompileUtilities.cpp:128-249). The value of a
// variable is its offset among those of its size; the longs come first, then
// the words, then the bytes.
func (p *methodPass) variable(tok token.Token) (varRef, bool, *token.Error) {
	v := varRef{addr: tok.Value, index: noIndex}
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
	v.size = size.Value & 0xFF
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
		err = p.fail(errtext.ExpectedVariable)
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
	if v.kind != varReg {
		if v.kind == varSpr || v.kind == varMem {
			if err := p.outOfSequence(int(v.addr), p.expression); err != nil {
				return err
			}
		}
		if v.kind != varSpr && v.index != noIndex {
			if err := p.outOfSequence(v.index, p.expression); err != nil {
				return err
			}
		}
	}
	var c byte
	switch {
	case v.kind == varSpr:
		c = 0x24 | op
	case v.kind == varReg:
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
			c = 0x3D
			if isRange {
				c = 0x3E
			}
		}
		if err := p.put(c); err != nil {
			return err
		}
		c = 0x80 | (op&3)<<5 | byte(v.addr&0x1F)
	case (v.kind == varVar || v.kind == varLoc) && v.size == symbols.SizeLong && v.addr < 8*4 && v.index == noIndex:
		c = 0x40
		if v.kind == varLoc {
			c = 0x60
		}
		c |= byte(v.addr) | op
	default:
		c = 0x80 | byte(v.size)<<5 | op
		if v.index != noIndex {
			c |= 0x10
		}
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
			if v.addr > 0x7F {
				if err := p.put(byte(v.addr>>8) | 0x80); err != nil {
					return err
				}
			}
			c = byte(v.addr)
		}
	}
	if err := p.put(c); err != nil {
		return err
	}
	if op == opAssign {
		return p.put(operator)
	}
	return nil
}

// incDec compiles an increment or decrement of v, whose operator is
// operator with v's size in it.
func (p *methodPass) incDec(operator byte, v varRef) *token.Error {
	return p.compileVariable(opAssign, operator|byte((v.size+1)&3)<<1, v)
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
