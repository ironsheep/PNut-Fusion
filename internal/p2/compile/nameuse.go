package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
)

// The names of the language a program uses are recorded a statement at a time,
// once the statement's bytes are written: every built-in name and operator
// symbol among its tokens, as the kind of element its type says it is. The code
// that compiles a statement notes the tokens this is not true of (nameUse): the
// text of a DEBUG string, say, or a name that is an instruction where it
// stands. So a name the compile reads past is not recorded for being there.

// nameUse is what a token names where it stands, if its type alone does not say.
type nameUse uint8

const (
	// useByType is a token that names what its type says.
	useByType nameUse = iota
	// useNone is a token nothing the compile emits came from.
	useNone
	// useInstruction is the name of an instruction, which may be an operator's
	// or a method's too.
	useInstruction
	// useDebugCommand is a word that is a command of a DEBUG statement.
	useDebugCommand
	// useObjectInteger, useObjectFloat and useObjectStruct are the name of a
	// child object's constant or structure after the object's name.
	useObjectInteger
	useObjectFloat
	useObjectStruct
)

// noteUse notes what the tokens from index from up to to name.
func (o *object) noteUse(from, to int, use nameUse) {
	if o.image.forms == nil {
		return
	}
	if o.uses == nil {
		o.uses = make([]nameUse, len(o.cur.toks))
	}
	for i := from; i < to; i++ {
		o.uses[i] = use
	}
}

// noteCurrent notes what the current token names.
func (o *object) noteCurrent(use nameUse) {
	next := o.cur.mark()
	o.noteUse(next-1, next, use)
}

// namesOf returns the keys of the names the tokens from index from up to to
// use. A constant of the program's own stands for the names its value was made
// of. The uses noted of the tokens are forgotten, since a line is read again by
// the next pass of the assembler, and the next time round a DITTO block, and may
// then use others.
func (o *object) namesOf(from, to int) []langform.Key {
	var keys []langform.Key
	for i := from; i < to; i++ {
		use := useByType
		if o.uses != nil {
			use, o.uses[i] = o.uses[i], useByType
		}
		t := o.cur.toks[i]
		switch {
		case use == useNone:
			continue
		case use == useObjectInteger:
			keys = append(keys, formKey(langform.Constant, symbols.ObjectConstant, symbols.IntegerType))
			continue
		case use == useObjectFloat:
			keys = append(keys, formKey(langform.Constant, symbols.ObjectConstant, symbols.FloatType))
			continue
		case use == useObjectStruct:
			keys = append(keys, formKey(langform.Keyword, "STRUCT", symbols.StructOfObject))
			continue
		case isStringCharacter(t):
			form := symbols.StringOne
			if i > from && o.cur.toks[i-1].MidString || i+1 < to && o.cur.toks[i+1].MidString {
				form = symbols.StringSeveral
			}
			keys = append(keys, formKey(langform.Literal, symbols.String, form))
			continue
		case t.Name == "":
			continue
		case t.Type == spin2.TypeUndefined:
			keys = append(keys, o.constantKeys[t.Name]...)
			continue
		case isNumber(t.Type) && !isNameStart(t.Name[0]):
			name, forms := symbols.LiteralForms(t.Name, t.Len-len(`%""`))
			for _, form := range forms {
				keys = append(keys, formKey(langform.Literal, name, form))
			}
			continue
		case o.punctuates(i):
			continue
		}
		kind, ok := symbols.NameKind(t.Type)
		switch use {
		case useInstruction:
			kind, ok = langform.Instruction, true
		case useDebugCommand:
			kind, ok = langform.DebugCommand, true
		}
		if ok {
			keys = append(keys, nameKey(kind, t.Name))
		}
	}
	return keys
}

// punctuates reports whether the token at index i is an operator symbol that is
// part of how a pointer or an address is written: the ++ or -- of a method's
// pointer[++], or the ++, -- or \ of an operand of PASM2.
func (o *object) punctuates(i int) bool {
	toks := o.cur.toks
	switch toks[i].Type {
	case spin2.TypeInc, spin2.TypeDec:
		return o.dat != nil || toks[i-1].Type == spin2.TypeLeftb && toks[i+1].Type == spin2.TypeRightb
	case spin2.TypeBack:
		return o.dat != nil
	}
	return false
}

// nameKey is the key of the use of a name.
func nameKey(kind langform.Kind, name string) langform.Key {
	return langform.Key{Chip: langform.P2, Kind: kind, Name: name}
}

// formKey is the key of a form of a name.
func formKey(kind langform.Kind, name, form string) langform.Key {
	key := nameKey(kind, name)
	key.Form = form
	return key
}

// isNumber reports whether a token of type typ is a number, which a built-in
// constant is too.
func isNumber(typ spin2.ElementType) bool {
	return typ == spin2.TypeConInt || typ == spin2.TypeConFloat
}

// isNameStart reports whether a name, upper-cased, can start with ch.
func isNameStart(ch byte) bool { return ch == '_' || 'A' <= ch && ch <= 'Z' }

// recordNames records the names the tokens from index from up to to use, whose
// last byte is the one just written.
func (o *object) recordNames(from, to int) {
	if o.image.forms == nil {
		return
	}
	for _, k := range o.namesOf(from, to) {
		o.image.emitted(k)
	}
}

// recordStatement records the names of the statement whose first token is at
// index from and whose code starts at offset start, the cursor being past it. A
// statement that wrote nothing, as DEBUG in a build without it, uses none.
func (o *object) recordStatement(from, start int) {
	if o.image.offset() > start {
		o.recordNames(from, o.cur.mark())
	}
}

// recordDatLine records the names and the forms of the assembled line whose first
// token is at index from and whose bytes start at offset start, the cursor being
// past it. A line that wrote none, as ORG, is where the next byte goes.
func (o *object) recordDatLine(from, start int) {
	if o.image.forms == nil {
		return
	}
	at := o.image.offset()
	if at > start {
		at--
	}
	for _, k := range append(o.namesOf(from, o.cur.mark()), o.dat.line.forms...) {
		o.image.forms.Place(k, at)
	}
}

// declareNames records the names of a declaration, the tokens from index from
// up to the cursor, which write no code of their own.
func (o *object) declareNames(from int) {
	if o.image.forms == nil {
		return
	}
	for _, k := range o.namesOf(from, o.cur.mark()) {
		o.image.forms.Declare(k)
	}
}

// declareForm records a form of a declaration.
func (o *object) declareForm(name, form string) {
	o.image.forms.Declare(formKey(langform.Declaration, name, form))
}

// keepConstant keeps what the constant name, whose value pass p found, is made
// of: the names of its value, which are the tokens from index from up to the
// cursor, and the forms of its definition. They are used where the constant is.
func (o *object) keepConstant(p conPass, name string, from int, forms ...string) {
	if o.image.forms == nil {
		return
	}
	var keys []langform.Key
	if _, ok := o.override(name); ok {
		forms = []string{symbols.ConOverridden} // the definition gives no value
	} else {
		keys = o.namesOf(from, o.cur.mark())
		if p.number > 1 {
			forms = append(forms, symbols.ConPassForm(p.number))
		}
	}
	for _, form := range forms {
		keys = append(keys, formKey(langform.Declaration, symbols.ConDeclaration, form))
	}
	if o.constantKeys == nil {
		o.constantKeys = make(map[string][]langform.Key)
	}
	o.constantKeys[name] = langform.Union(keys)
}
