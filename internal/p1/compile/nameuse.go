package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
)

// The names of the language a program uses are recorded a statement at a time,
// once the statement's bytes are written: every built-in name among its
// elements, as the kind its symbol says it is. The code that compiles a
// statement notes the elements this is not true of (nameUse): a name that is an
// instruction where it stands, say, or a local label's. So a name the compile
// reads past is not recorded for being there.

// nameUse is what an element names where it stands, if its symbol alone does
// not say.
type nameUse uint8

const (
	// useByType is an element that names what its symbol says.
	useByType nameUse = iota
	// useNone is an element that names nothing the language defines, whatever
	// else has its name.
	useNone
	// useInstruction is the name of a PASM instruction, which may be a Spin
	// instruction's or an operator's too.
	useInstruction
)

// noteUse notes what the element at index i names.
func (o *Object) noteUse(i int, use nameUse) {
	if o.Image.forms == nil {
		return
	}
	if o.uses == nil {
		o.uses = make([]nameUse, len(o.Text.Tokens))
	}
	o.uses[i] = use
}

// unnamed returns what an expression is to tell of the elements whose names it
// does not use (expr.Options.Unnamed), nil for a compile that records no forms.
func (o *Object) unnamed() func(int) {
	if o.Image.forms == nil {
		return nil
	}
	return func(i int) { o.noteUse(i, useNone) }
}

// namesOf returns the keys of the names the elements from index from up to to
// use, none in a compile that records no forms. A constant of the object's own
// stands for the names its value was made of.
func (o *Object) namesOf(from, to int) []langform.Key {
	if o.Image.forms == nil {
		return nil
	}
	var keys []langform.Key
	for i, tok := range o.Text.Tokens[from:min(to, len(o.Text.Tokens))] {
		use := useByType
		if o.uses != nil {
			use = o.uses[from+i]
		}
		switch {
		case use == useNone || tok.Name == "":
		case use == useInstruction:
			keys = append(keys, nameKey(langform.Instruction, tok.Name))
		case tok.Type == symbols.Undefined:
			keys = append(keys, o.constantNames[tok.Name]...)
		default:
			if kind, ok := symbols.NameKind(tok.Entry); ok {
				keys = append(keys, nameKey(kind, tok.Name))
			}
		}
	}
	return keys
}

// nameKey is the key of the use of a name.
func nameKey(kind langform.Kind, name string) langform.Key {
	return langform.Key{Chip: langform.P1, Kind: kind, Name: name}
}

// recordNames records the names the elements from index from up to to use,
// whose last byte is the one just written.
func (o *Object) recordNames(from, to int) {
	for _, k := range o.namesOf(from, to) {
		o.Image.emitted(k)
	}
}

// recordDatLine records the names of the assembled line of the elements from
// index from up to to. They are where the next byte goes, for a line may write
// none, as ORG does.
func (o *Object) recordDatLine(from, to int) {
	for _, k := range o.namesOf(from, to) {
		o.Image.forms.Place(k, o.Image.Len())
	}
}

// declareNames records the names of a declaration, the elements from index from
// up to to, which write no code of their own.
func (o *Object) declareNames(from, to int) {
	for _, k := range o.namesOf(from, to) {
		o.Image.forms.Declare(k)
	}
}

// declareBlocks records the text's block designators. Every block is read by a
// compile that ends with no error.
func (o *Object) declareBlocks() {
	for i, tok := range o.Text.Tokens {
		if tok.Type == symbols.Block {
			o.declareNames(i, i+1)
		}
	}
}

// keepConstantNames keeps the names the value of the constant name is made of,
// which are the elements from index from up to to. They are used where the
// constant is.
func (o *Object) keepConstantNames(name string, from, to int) {
	keys := langform.Union(o.namesOf(from, to))
	if len(keys) == 0 {
		return
	}
	if o.constantNames == nil {
		o.constantNames = make(map[string][]langform.Key)
	}
	o.constantNames[name] = keys
}

// ClockNames are the names the values of the constants that set the clock are
// made of, which a program whose top object this is holds in its header.
func (o *Object) ClockNames() []langform.Key {
	return langform.Union(o.constantNames["_CLKMODE"], o.constantNames["_CLKFREQ"], o.constantNames["_XINFREQ"])
}
