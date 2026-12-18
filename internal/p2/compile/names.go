package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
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
	o.unknownMember = false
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
	if typ == spin2.TypeObjPub && wildMethod(v) && !o.callFollows(dot) {
		// A member of a child that is not there, which is not called, is a
		// constant whose value is not known.
		typ, v = spin2.TypeConInt, 0
		o.unknownMember = true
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
	typ, v, _, err := o.objMemberNamed(obj)
	return typ, v, err
}

// objMemberNamed is objMember with the member's name, upper case. A
// constant or structure it reads is a use of the child's interface.
//
// A member a child does not have is reported once, for the child and the
// member, with the error the compile ends with when it can go on no further;
// any member of a child whose file is missing is there, and so is a member
// whose definition in the child failed, which the child reported. Each is then
// a method that takes the parameters it is given, which getObj reads as an
// unknown constant when it is not called.
func (o *object) objMemberNamed(obj token.Token) (spin2.ElementType, uint32, string, error) {
	if name, ok := o.getSymbol(); ok {
		id := int(obj.Bits() >> 24)
		if _, gone := o.gone.members[memberRef{child: id, name: name}]; gone || o.absentChild(id) {
			return spin2.TypeObjPub, anyParams, name, nil
		}
		if sym, ok := o.lookupIn(name, id); ok && !o.keyTaken(name, id) {
			switch sym.Type {
			case spin2.TypeObjPub:
				return spin2.TypeObjPub, sym.Value, name, nil
			case spin2.TypeObjConInt:
				o.rec.constantUse(obj)
				o.noteCurrent(useObjectInteger)
				return spin2.TypeConInt, sym.Value, name, nil
			case spin2.TypeObjConFloat:
				o.rec.constantUse(obj)
				o.noteCurrent(useObjectFloat)
				return spin2.TypeConFloat, sym.Value, name, nil
			case spin2.TypeObjConStruct:
				o.rec.constantUse(obj)
				o.noteCurrent(useObjectStruct)
				return spin2.TypeConStruct, sym.Value, name, nil
			}
		}
		if err := o.missingMember(id, name); err != nil {
			return 0, 0, "", err
		}
		return spin2.TypeObjPub, anyParams, name, nil
	}
	return 0, 0, "", errtext.ExpectedObjectMember
}

// callFollows reports whether the member of a child that the dot at index dot
// of the tokens introduces is called, or has its address taken: a parenthesis
// follows its name, or an @ comes before the child.
func (o *object) callFollows(dot int) bool {
	c := o.cur
	if c.peek() == spin2.TypeLeft {
		return true
	}
	return dot >= 2 && c.toks[dot-2].Type == spin2.TypeAt
}

// keyTaken reports whether a name other than the member name of child id
// takes its place in a lookup. PNut keeps a child's member under its upper-case
// name followed by the one character id+1, in the table that holds every other
// name, and compares the names byte for byte. A built-in name that spells the
// key, such as PIN followed by character 87 (PINW), is found first, as is a
// name of the object itself that spells it and was entered before the member,
// such as GO000A for member GO000 of child 64. Either is not a member, so the
// lookup fails.
func (o *object) keyTaken(name string, id int) bool {
	key := jsstr.ToUpper(name) + string(rune(id+1))
	if _, ok := symbols.Lookup(key, o.sourceVersion()); ok {
		return true
	}
	// A name is compared as written but a key is not upper-cased, so a key
	// ending in a lower-case letter is spelled by no name.
	if key != jsstr.ToUpper(key) {
		return false
	}
	plain, ok := o.main.Lookup(key, symbols.Own)
	if !ok {
		return false
	}
	member, ok := o.main.Lookup(name, id)
	return !ok || plain.Seq < member.Seq
}

// getSymbol reads the next token, with no symbol in a name's place, and
// returns the name it starts with, upper-cased. A string character that is
// a letter or an underscore is a name of one character; no other token is
// a name.
func (o *object) getSymbol() (string, bool) {
	t := o.cur.getRaw()
	switch {
	case t.Type == spin2.TypeUndefined:
		o.noteCurrent(useNone) // whatever else has the name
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
