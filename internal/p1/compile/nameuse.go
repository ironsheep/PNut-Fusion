package compile

import (
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/expr"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
)

// The names of the language a program uses are recorded a statement at a time,
// once the statement's bytes are written: every built-in name among its
// elements, as the kind its symbol says it is. The code that compiles a
// statement notes the elements this is not true of (nameUse): a name that is an
// instruction where it stands, say, or a local label's. So a name the compile
// reads past is not recorded for being there. The forms of the numbers and
// strings among the elements are recorded with them.

// nameUse is what an element names where it stands, if its symbol alone does
// not say.
type nameUse uint8

const (
	// useByType is an element that names what its symbol says.
	useByType nameUse = iota
	// useNone is an element that names nothing the language defines, whatever
	// else has its name, or that is no more than a character of a file's name.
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
// use, and of the forms of their numbers and strings; none in a compile that
// records no forms. A constant of the object's own stands for what its value was
// made of.
func (o *Object) namesOf(from, to int) []langform.Key {
	if o.Image.forms == nil {
		return nil
	}
	var keys []langform.Key
	for i := from; i < min(to, len(o.Text.Tokens)); i++ {
		tok, use := o.Text.Tokens[i], useByType
		if o.uses != nil {
			use = o.uses[i]
		}
		switch {
		case use == useNone:
		case tok.Name == "":
			keys = append(keys, o.literalForms(i)...)
		case use == useInstruction:
			keys = append(keys, nameKey(langform.Instruction, tok.Name))
		case tok.Type == symbols.Undefined:
			keys = append(keys, o.constantKeys(tok.Name)...)
		default:
			if kind, ok := symbols.NameKind(tok.Entry); ok {
				keys = append(keys, nameKey(kind, tok.Name))
			}
		}
	}
	return keys
}

// literalForms returns the keys of the forms of the element at index i, if it is
// a number or the first character of a string. The lexer makes the other
// characters elements too, each after a comma the text does not have.
func (o *Object) literalForms(i int) []langform.Key {
	tok := o.Text.Tokens[i]
	if tok.Type != symbols.Con && tok.Type != symbols.ConFloat {
		return nil
	}
	if i > 0 {
		if before := o.Text.Tokens[i-1]; before.Type == symbols.Comma && before.Start == before.End {
			return nil
		}
	}
	text := string(o.Text.Src[tok.Start:tok.End])
	if strings.HasPrefix(text, `"`) {
		form := symbols.StringOne
		if !strings.HasSuffix(text[1:], `"`) {
			form = symbols.StringSeveral
		}
		return []langform.Key{formKey(langform.Literal, symbols.String, form)}
	}
	var keys []langform.Key
	name, forms := langform.NumberForms(strings.ToUpper(text))
	for _, form := range forms {
		keys = append(keys, formKey(langform.Literal, name, form))
	}
	return keys
}

// nameKey is the key of the use of a name.
func nameKey(kind langform.Kind, name string) langform.Key {
	return langform.Key{Chip: langform.P1, Kind: kind, Name: name}
}

// formKey is the key of a form of a name.
func formKey(kind langform.Kind, name, form string) langform.Key {
	return langform.Key{Chip: langform.P1, Kind: kind, Name: name, Form: form}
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

// emittedForm records a form of a name whose last byte is the one just written.
func (o *Object) emittedForm(kind langform.Kind, name, form string) {
	o.Image.emitted(formKey(kind, name, form))
}

// placeForm records a form of a name where the next byte goes, for what may
// write none.
func (o *Object) placeForm(kind langform.Kind, name, form string) {
	o.Image.forms.Place(formKey(kind, name, form), o.Image.Len())
}

// declareNames records the names of a declaration, the elements from index from
// up to to, which write no code of their own.
func (o *Object) declareNames(from, to int) {
	for _, k := range o.namesOf(from, to) {
		o.Image.forms.Declare(k)
	}
}

// declareForm records a form of a declaration, which writes no code of its own.
func (o *Object) declareForm(name, form string) {
	o.Image.forms.Declare(formKey(langform.Declaration, name, form))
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

// keepConstant returns what the CON blocks are to tell of how each constant got
// its value (expr.ConOptions.Value), nil for a compile that records no forms.
// What the value was made of is used where the constant is.
func (o *Object) keepConstant() func(string, expr.ConValue) {
	if o.Image.forms == nil {
		return nil
	}
	if o.constantValues == nil {
		o.constantValues = make(map[string]expr.ConValue)
	}
	return func(name string, v expr.ConValue) {
		v.Forms = langform.Union(v.Forms)
		o.constantValues[name] = v
	}
}

// constantKeys returns the keys of what the value of the constant name was made
// of, the constants in it included; none for a name that is no constant of the
// object's. They are gathered the first time they are asked for.
func (o *Object) constantKeys(name string) []langform.Key {
	v := o.constantValues[name]
	if v.From < v.To {
		v = expr.ConValue{Forms: langform.Union(v.Forms, o.namesOf(v.From, v.To))}
		o.constantValues[name] = v
	}
	return v.Forms
}

// ClockForms are the constants that set the clock and the stack of a program
// whose top object this is, and what their values were made of; nil in a compile
// that records no forms.
func (o *Object) ClockForms() []langform.Key {
	if o.Image.forms == nil {
		return nil
	}
	var keys []langform.Key
	for _, name := range []string{"_CLKMODE", "_CLKFREQ", "_XINFREQ", "_STACK", "_FREE"} {
		e, ok := o.Symbols.Find(name)
		form := symbols.SettingSet
		switch {
		case name == "_CLKMODE" && ok:
			form = symbols.ClockModeForm(e.Value)
		case name == "_CLKMODE":
			form = symbols.ClockNotSet
		case !ok:
			continue
		}
		keys = append(append(keys, formKey(langform.Constant, name, form)), o.constantKeys(name)...)
	}
	return keys
}
