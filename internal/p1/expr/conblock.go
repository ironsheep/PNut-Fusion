package expr

import (
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// Pass is one of the two readings of an object's CON blocks.
type Pass uint8

const (
	// FirstPass defines the constants whose expressions can be resolved with
	// what is defined so far. A name that is not yet defined makes its
	// expression undefined, and the constant it is for is left to the second
	// pass. A name that is defined is an error, for no constant is defined
	// twice.
	FirstPass Pass = iota
	// SecondPass resolves every expression, and defines the constants the first
	// pass left. A name defined by the first pass is read again, and must come
	// to the value it has.
	SecondPass
)

// Constant is a constant a CON block defines.
type Constant struct {
	// Name is the constant's name, in upper case.
	Name string
	// Float is set for a float constant.
	Float bool
	// Value is the constant's value, or the bits of its value when Float is set.
	Value int32
	// Start and End are the bytes of the name where the constant is defined.
	Start, End int
}

// Constants reads the CON blocks of f in one pass, defining each constant in
// syms as it is met, and returns the constants it defined, in the order it
// defined them. A constant the pass reads again, because the first pass has
// defined it, is not among them.
//
// Text before the first block is read as a CON block, as OpenSpin does
// (OpenSpin d1991aa PropellerCompiler.cpp:350-462). A block designator of
// another kind ends the block, and the next CON designator starts the next.
// Each block starts its enumeration at 0.
//
// The error is the first one the pass meets, with the bytes it blames.
func Constants(f *token.File, syms *symbols.Table, pass Pass) ([]Constant, *token.Error) {
	return ConstantsWith(f, syms, pass, ConOptions{})
}

// ConOptions are what a reading of the CON blocks is given besides the text.
type ConOptions struct {
	// Room, for an object whose interface lists each constant it defines, is
	// asked, before a constant is defined, whether the list has room for the
	// bytes the constant takes there, its name's length and five more. When it
	// says no, the pass fails with "PUB/CON list overflow" (OpenSpin d1991aa
	// Utilities.cpp:650-722), blaming the bytes the pass read last. A nil Room
	// has room for every constant.
	Room func(n int) bool
	// Absent, when set, makes the second pass go on past a name no table has,
	// or a constant a child lacks, which Absent is told of: the constant whose
	// expression uses it is left with no value (Absences.NoValue), and so is
	// each name of an enumeration after an item with none. An item that fails
	// is reported to Absent (Absences.Failed), and the pass goes on at the next
	// one.
	Absent Absences
	// Unnamed is that of Options for each expression of the pass.
	Unnamed func(at int)
	// Value, when set, is told how each constant the pass finds a value for got
	// it. The second pass tells it again of those the first found, with the forms
	// of their expressions, which only an expression that must resolve has.
	Value func(name string, v ConValue)
}

// ConValue is how a constant of a CON block got its value.
type ConValue struct {
	// From and To are the elements of its expression, from index From up to To
	// among the tokens. Both are 0 for a name of an enumeration.
	From, To int
	// Forms are the forms of the language the value is made of. The slice is valid
	// while Value is called.
	Forms []langform.Key
}

// ConstantsWith is Constants with the options o.
func ConstantsWith(f *token.File, syms *symbols.Table, pass Pass, o ConOptions) ([]Constant, *token.Error) {
	c := &conPass{
		r: NewResolver(f, f.Cursor(), syms), syms: syms, second: pass == SecondPass,
		o: o,
	}
	if !c.blocks() {
		return nil, c.r.fail()
	}
	return c.defined, nil
}

// conPass is one reading of the CON blocks.
type conPass struct {
	r       *Resolver
	syms    *symbols.Table
	second  bool
	defined []Constant
	o       ConOptions

	// The enumeration a block is in: the value its next name takes, and whether
	// the value is known. It is not when an expression of the enumeration
	// could not be resolved yet.
	enumValid bool
	enumValue int32
	// enumFailed is set when an item of the block failed: the enumeration then
	// has no known value until its next "#", in the first pass as in the second,
	// since no later pass will find one.
	enumFailed bool

	// verify is set while the item being read starts with a constant that is
	// already defined, whose type and value are those verified.
	verify      bool
	verifyType  symbols.Type
	verifyValue int32

	// forms are the forms of the expression being read, and enumForms those of the
	// enumeration so far, which its next name's value is made of. Both are for
	// ConOptions.Value.
	forms, enumForms []langform.Key
}

// blocks reads every CON block of the text.
func (c *conPass) blocks() bool {
	r := c.r
	var eof, ok bool
	for !eof {
		c.enumValid, c.enumValue, c.enumFailed = true, 0, false
		c.enumForms = append(c.enumForms[:0], conForm(symbols.ConEnumerated))
		blockEnded := false
		for !eof && !blockEnded {
			if eof, ok = r.next(); !ok {
				return false
			}
			if r.tok.Type == symbols.End {
				continue
			}
			for !eof {
				more, ended, ok := c.listItem()
				if !ok {
					return false
				}
				if ended {
					blockEnded = true
					break
				}
				if !more {
					break
				}
				if eof, ok = r.next(); !ok {
					return false
				}
			}
		}
		if !eof {
			if eof, ok = c.nextBlock(); !ok {
				return false
			}
		}
	}
	return true
}

// listItem reads the item that starts with the element read last, and the comma
// or the end of the line after it. more reports that another item follows on the
// line, and ended that the element is a block designator, which is left to be
// read again. ok is false when the pass ends at an error.
//
// In a pass that goes on past errors, an item that fails is reported, and the
// pass goes on at the next item: the names the item defines or may have hidden
// have no value, and nor has the enumeration until its next "#". Every pass after
// it passes the item over in the same way.
func (c *conPass) listItem() (more, ended, ok bool) {
	r := c.r
	r.BeginItem()
	at := r.cur.Mark() - 1
	if c.o.Absent != nil {
		if end, failed := c.o.Absent.Failure(at); failed {
			c.enumFailed, c.enumValid = true, false
			return c.resume(end)
		}
	}
	name, free := r.tok.Name, r.tok.Type == symbols.Undefined
	defined := len(c.defined)
	more, ended, ok = c.readItem()
	if ok || c.o.Absent == nil || r.skippable || !errtext.PerItem(r.err) {
		return more, ended, ok
	}
	err := r.fail()
	end, names := r.f.FailedItem(at, r.cur.Mark()-1)
	if free && name != "" {
		names = append(names, name)
	}
	if len(c.defined) > defined {
		// The item gave its name a value before it failed, which is not the
		// source's: the name is no more defined than before.
		c.defined = c.defined[:defined]
		c.syms.Add(name, symbols.Undefined, 0, 0)
	}
	if !c.o.Absent.Failed(err, at, end, names) {
		return false, false, false
	}
	r.err, r.cause = "", nil
	c.enumFailed, c.enumValid = true, false
	return c.resume(end)
}

// resume goes on after an item that failed, whose comma or end of line is the
// token at index end.
func (c *conPass) resume(end int) (more, ended, ok bool) {
	c.r.cur.Seek(end)
	more, ok = c.commaOrEnd()
	return more, false, ok
}

// readItem reads the item that starts with the element read last, and the comma
// or the end of the line after it.
func (c *conPass) readItem() (more, ended, ok bool) {
	r := c.r
	c.verify = false
	switch r.tok.Type {
	case symbols.Con, symbols.ConFloat:
		if !c.second {
			r.err = errtext.ExpectedUniqueConstantName
			return false, false, false
		}
		c.verify, c.verifyType, c.verifyValue = true, r.tok.Type, r.tok.Value
		if !c.item() {
			return false, false, false
		}
	case symbols.Undefined:
		if !c.item() {
			return false, false, false
		}
	case symbols.Pound:
		res, ok := r.resolve(c.options(true))
		if !ok {
			return false, false, false
		}
		c.enumValid, c.enumFailed = !res.Undefined, res.Gone
		if c.enumValid {
			c.enumValue = res.Value
		}
		c.enumForms = append(append(c.enumForms[:0], c.forms...), conForm(symbols.ConFromStart))
	case symbols.Block:
		r.cur.Backup()
		return false, true, true
	default:
		r.err = errtext.ExpectedUniqueConstantName
		return false, false, false
	}
	more, ok = c.commaOrEnd()
	return more, false, ok
}

// nextBlock reads on to the next CON designator, which must start its line, and
// stops after it. At the end of the text it stops with eof set. ok is false for
// a designator not in the first column and for a lexical error.
func (c *conPass) nextBlock() (eof, ok bool) {
	r := c.r
	for {
		var lexOK bool
		eof, lexOK = r.next()
		if !lexOK {
			if r.skippable {
				r.err = ""
				continue
			}
			return false, false
		}
		if eof {
			return true, true
		}
		if r.tok.Type == symbols.Block && r.tok.Value == symbols.BlockCon {
			if r.tok.Pos.Col != 1 {
				r.err = errtext.BlockNotInFirstColumn
				return false, false
			}
			return false, true
		}
	}
}

// commaOrEnd reads the element that follows an item: a comma, or the end of
// the line.
func (c *conPass) commaOrEnd() (comma, ok bool) {
	r := c.r
	r.next()
	switch r.tok.Type {
	case symbols.Comma:
		return true, true
	case symbols.End:
		return false, true
	}
	r.err = errtext.ExpectedCommaOrEnd
	return false, false
}

// item reads the rest of an item that starts with a name: "name = expression",
// "name[expression]", or the name alone, the last two being names of an
// enumeration.
func (c *conPass) item() bool {
	r := c.r
	name, at := r.tok.Name, r.at
	r.next()
	switch r.tok.Type {
	case symbols.Equal:
		from := r.cur.Mark()
		res, ok := r.resolve(c.options(false))
		if !ok {
			return false
		}
		if !res.Undefined {
			form := symbols.ConInteger
			if res.Float {
				form = symbols.ConFloatValue
			}
			c.tell(name, from, r.cur.Mark(), append(c.forms, conForm(form)))
			return c.assign(name, at, res.Float, res.Value)
		}
		c.noValue(name, res.Gone)
	case symbols.LeftB:
		res, ok := r.resolve(c.options(true))
		if !ok || !r.expect(symbols.RightB) {
			return false
		}
		if res.Undefined {
			c.enumValid = false
			c.enumFailed = c.enumFailed || res.Gone
		} else if c.enumValid {
			value := c.enumValue
			c.enumValue = res.Value + value
			c.tell(name, 0, 0, c.enumForms)
			c.enumForms = append(append(c.enumForms, c.forms...), conForm(symbols.ConAfterStep))
			return c.assign(name, at, false, value)
		}
		c.noValue(name, c.enumFailed)
	case symbols.Comma, symbols.End:
		r.cur.Backup()
		if c.enumValid {
			value := c.enumValue
			c.enumValue = 1 + value
			c.tell(name, 0, 0, c.enumForms)
			return c.assign(name, at, false, value)
		}
		c.noValue(name, c.enumFailed)
	default:
		r.err = errtext.ExpectedConItemEnd
		return false
	}
	return true
}

// options are the options of an expression of the pass: it must resolve on the
// second pass, and goes on past what is not there when the pass is told of it.
func (c *conPass) options(integer bool) Options {
	o := Options{MustResolve: c.second, Integer: integer, Absent: c.o.Absent, Unnamed: c.o.Unnamed}
	if c.o.Value != nil {
		c.forms = c.forms[:0]
		o.Forms = func(keys []langform.Key) { c.forms = append(c.forms, keys...) }
	}
	return o
}

// tell tells ConOptions.Value, if set, of the constant name, whose value is that
// of the elements from index from up to to, if any, and made of forms.
func (c *conPass) tell(name string, from, to int, forms []langform.Key) {
	if c.o.Value == nil {
		return
	}
	if c.second && !c.verify {
		forms = append(forms[:len(forms):len(forms)], conForm(symbols.ConSecondPass))
	}
	c.o.Value(name, ConValue{From: from, To: to, Forms: forms})
}

// conForm is the key of a form of a constant a CON block declares.
func conForm(form string) langform.Key {
	return langform.Key{Chip: langform.P1, Kind: langform.Declaration, Name: symbols.ConDeclaration, Form: form}
}

// noValue tells the pass's Absences that the constant name has no value. Before
// the second pass a later one may find it; on the second none will. gone is set
// when none will in the first pass either: the value depends on a name whose
// definition failed, or on an enumeration whose item did.
func (c *conPass) noValue(name string, gone bool) {
	if (c.second || gone) && c.o.Absent != nil {
		c.o.Absent.NoValue(name)
	}
}

// definedAgain is where a CON item after the one at at defines name again, or
// nil when none does. The first pass passes over a constant whose value it does
// not know yet and takes the later definition, so the second meets the earlier
// one as the repeat, which to a reader is the later.
func (c *conPass) definedAgain(name string, at span) *token.Span {
	inCon, starts := true, true
	for _, t := range c.r.f.Tokens {
		if inCon && starts && t.Start > at.start && t.Name == name {
			return &token.Span{Start: t.Start, End: t.End}
		}
		if t.Type == symbols.Block {
			inCon = t.Value == symbols.BlockCon
		}
		starts = t.Type == symbols.End || t.Type == symbols.Comma || t.Type == symbols.Block
	}
	return nil
}

// assign defines the constant name, whose name is the bytes at, as value: or,
// for a constant that is already defined, checks that it has that type and
// value.
func (c *conPass) assign(name string, at span, float bool, value int32) bool {
	typ := symbols.Con
	if float {
		typ = symbols.ConFloat
	}
	if c.verify {
		c.r.at = at
		if c.verifyType != typ || c.verifyValue != value {
			c.r.err, c.r.cause = errtext.SymbolDefined, c.definedAgain(name, at)
			return false
		}
		return true
	}
	// The list takes the name, a type byte and the four bytes of the value.
	if c.o.Room != nil && !c.o.Room(len(name)+5) {
		c.r.err = errtext.PubConListOverflow
		return false
	}
	c.syms.Add(name, typ, value, 0)
	c.defined = append(c.defined, Constant{Name: name, Float: float, Value: value, Start: at.start, End: at.end})
	return true
}
