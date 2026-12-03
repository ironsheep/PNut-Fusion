package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// getObj reads the next token as get does, except that a child object's
// constant or structure, obj.NAME, is read as one token: the constant's
// type and value at the object name's position. The cursor's back steps
// over it as a unit. obj.METHOD is left for the compiler to read: getObj
// then returns the object name.
func (o *object) getObj() (token.Token, error) {
	c := o.cur
	obj := c.get()
	if obj.Type != spin2.TypeObj {
		return obj, nil
	}
	if c.get().Type != spin2.TypeDot {
		c.back()
		c.back()
		return c.get(), nil
	}
	dot := c.mark() - 1
	typ, v, err := o.objMember(obj)
	if err != nil {
		return token.Token{}, err
	}
	if typ == spin2.TypeObjPub {
		c.back()
		c.back()
		c.back()
		return c.get(), nil
	}
	c.markObjDot(dot)
	t := c.cur
	t.Type, t.Value = typ, int64(v)
	t.Pos.Line, t.Pos.Offset, t.Pos.Col = obj.Pos.Line, obj.Pos.Offset, obj.Pos.Col
	c.cur = t
	return t, nil
}

// objMember reads the name after obj. and returns what it is in the child
// object: a method, a constant or a structure.
func (o *object) objMember(obj token.Token) (spin2.ElementType, uint32, error) {
	if name, ok := o.getSymbol(); ok {
		id := int(obj.Bits() >> 24)
		if sym, ok := o.lookupIn(name, id); ok {
			switch sym.Type {
			case spin2.TypeObjPub:
				return spin2.TypeObjPub, sym.Value, nil
			case spin2.TypeObjConInt:
				return spin2.TypeConInt, sym.Value, nil
			case spin2.TypeObjConFloat:
				return spin2.TypeConFloat, sym.Value, nil
			case spin2.TypeObjConStruct:
				return spin2.TypeConStruct, sym.Value, nil
			}
		}
	}
	return 0, 0, errtext.ExpectedObjectMember
}

// getSymbol reads the next token, with no symbol in a name's place, and
// returns the name it starts with, upper-cased. A string character that is
// a letter or an underscore is a name of one character; no other token is
// a name.
func (o *object) getSymbol() (string, bool) {
	t := o.cur.getRaw()
	switch {
	case t.Type == spin2.TypeUndefined:
		return t.Name, true
	case t.Type == spin2.TypeConInt && t.Len == 0:
		c := t.Value
		switch {
		case c >= 'a' && c <= 'z':
			return string(rune(c - 'a' + 'A')), true
		case c >= 'A' && c <= 'Z', c == '_':
			return string(rune(c)), true
		}
	}
	return "", false
}

// lookupIn returns the symbol name stands for in object id's names: Own
// for the object's own, or a child's index.
func (o *object) lookupIn(name string, id int) (symbol, bool) {
	for _, t := range [...]*symbols.Table[symbol]{o.main, o.local, o.inline} {
		if s, ok := t.Lookup(name, id); ok {
			return s.Value, true
		}
	}
	return symbol{}, false
}
