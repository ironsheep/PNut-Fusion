package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/expr"
	"github.com/ironsheep/PNut-Fusion/internal/p1/listing"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// Limits of a method's declaration.
const (
	// maxParams is the most parameters a method may have.
	maxParams = 15
	// localLimit is the most bytes a method's locals may take, as its
	// declaration counts them: the locals after its parameters.
	localLimit = 0x8000
	// tableLimit is the offset in the image the method table may not reach:
	// an object holds at most 255 methods.
	tableLimit = 256 * 4
)

// Method is one PUB or PRI method of an object.
type Method struct {
	// Name is the method's name as the declaration spells it.
	Name string
	// Pub is set for a PUB, and clear for a PRI.
	Pub bool
	// Params is the number of the method's parameters.
	Params int
	// Locals is the bytes the locals after the parameters take, as the
	// declaration counts them: the high word of the method's table entry.
	Locals int32
	// Index is the method's entry in the object's method table, from 1, by
	// which a call names it; 0 for a method the object does not keep.
	Index int
	// Start and End are where the method's bytes are in the image: its code,
	// its return and its strings. Both are 0 for a method not compiled.
	Start, End int
	// CodeEnd is where the method's code, its return included, ends and its
	// strings begin: End for a method with no string, 0 for a method not
	// compiled.
	CodeEnd int

	// decl is the place of the method's designator among the tokens.
	decl int
	// counted is set once the declaration has been read through its parameters'
	// closing parenthesis: Params is then the method's count.
	counted bool
	// failed is set when the declaration failed, in a compile that goes on past
	// errors: the method's body is not compiled.
	failed bool
}

// anyParams is the parameter count of a method whose declaration failed before
// its parameters were counted, in the field of the method's symbol that holds
// the count: a call of the method takes any parameters.
const anyParams = 0xFF

// symbolParams is the parameter count the method's symbol holds.
func (m *Method) symbolParams() int32 {
	if m.failed && !m.counted {
		return anyParams
	}
	return int32(m.Params)
}

// Key is the method's name in upper case: its name among the object's
// symbols and in the object's edges.
func (m *Method) Key() string { return symbols.Fold(m.Name) }

// DeclareMethods reads the declaration of every method, PUBs first, then
// PRIs, each in the order of the text, and sets Methods. Each method the
// object keeps is defined as a symbol whose value is its parameter count
// and its index, and, unless the compile is of DAT blocks alone, enters the
// method table after what the image holds: a long whose high word is the
// bytes its locals take, and whose low word CompileMethods fills with where
// its code starts (OpenSpin d1991aa PropellerCompiler.cpp:464-708).
//
// It runs after the CON blocks' first reading, so the names it defines are
// taken in their second, and before the object table is entered. The image
// holds the object's first long.
func (o *Object) DeclareMethods() *token.Error {
	r := o.newReader()
	o.Methods = o.Methods[:0]
	first, failedPub := false, false
	for _, kind := range []int32{symbols.BlockPub, symbols.BlockPri} {
		r.cur.Seek(0)
		for {
			found, err := nextBlockOf(r, kind)
			if err != nil {
				return err
			}
			if !found {
				break
			}
			decl := r.cur.Mark() - 1
			m, err := o.declareMethod(r, kind == symbols.BlockPub)
			if err != nil {
				// A header that fails is reported, and its method is the one the
				// source declares: its body is not compiled.
				if !o.failure(err) {
					return err
				}
				o.gone.skipped, failedPub = true, failedPub || kind == symbols.BlockPub
				if m.Name == "" {
					continue
				}
				m.failed = true
			}
			m.decl = decl
			if o.Record != nil {
				o.Record.declareMethod(m.Key(), o.Text.Tokens[decl].Pos.Line, o.blockEnd(decl))
			}
			drop, uerr := o.dropsMethod(m.Key())
			if uerr != nil {
				return r.failUsed(uerr)
			}
			if !drop {
				// The index is the long the entry takes in the image, after
				// the object's first; without a table every method has the
				// first entry's.
				m.Index = o.Image.Len() >> 2 & 0xFF
				o.Symbols.Add(m.Key(), symbols.Sub, m.symbolParams()<<8|int32(m.Index), kind)
				if !o.Options.DatOnly {
					o.beginLine(o.Text.Tokens[decl].Pos.Line)
					err := o.Image.putLong(uint32(m.Locals) << 16)
					o.Image.endOther()
					if err != nil {
						return r.fail(o.Image.tooBig())
					}
				}
				if m.Pub && !o.listRoom(len(m.Name)+1) {
					return r.fail(errtext.PubConListOverflow)
				}
				if m.Pub && !first {
					o.FirstPubParams, first = m.Params, true
					o.Record.root(m.Key())
				}
			}
			o.Methods = append(o.Methods, m)
		}
		if kind == symbols.BlockPub && !first && !failedPub {
			r.start = r.end
			return r.fail(errtext.NoPubMethods)
		}
	}
	return nil
}

// blockEnd is the line of the last element of the block whose designator is
// the token at index i, ends of lines aside: the element before the next
// designator that starts a line, or before the end of the text.
func (o *Object) blockEnd(i int) int {
	toks := o.Text.Tokens
	end := toks[i].Pos.Line
	for j := i + 1; j < len(toks); j++ {
		t := toks[j]
		if t.EOF || t.Type == symbols.Block && t.Pos.Col == 1 {
			break
		}
		if t.Type != symbols.End {
			end = t.Pos.Line
		}
	}
	return end
}

// declareMethod reads the declaration of a method after its designator: its
// name, its parameters, its result and its locals, and counts them. The
// names of the parameters, the result and the locals are only required to be
// names no symbol has yet; CompileMethods defines them.
func (o *Object) declareMethod(r *reader, pub bool) (Method, *token.Error) {
	tok, err := r.next()
	if err != nil {
		return Method{}, err
	}
	if tok.Type != symbols.Undefined {
		return Method{}, r.fail(errtext.ExpectedUniqueSubroutineName)
	}
	m := Method{Name: string(o.Text.Src[tok.Start:tok.End]), Pub: pub}
	if o.Image.Len() >= tableLimit {
		return m, r.fail(errtext.TooManySubroutines)
	}
	if r.check(symbols.Left) {
		for {
			tok, err := r.next()
			if err != nil {
				return m, err
			}
			if tok.Type != symbols.Undefined {
				return m, r.fail(errtext.ExpectedUniqueParameterName)
			}
			if m.Params == maxParams {
				return m, r.fail(errtext.TooManyParameters)
			}
			m.Params++
			more, err := commaOrRight(r)
			if err != nil {
				return m, err
			}
			if !more {
				break
			}
		}
	}
	m.counted = true
	if r.check(symbols.Colon) {
		tok, err := r.next()
		if err != nil {
			return m, err
		}
		if tok.Type != symbols.Undefined && tok.Type != symbols.LocLong {
			return m, r.fail(errtext.ExpectedUniqueResultName)
		}
	}
	pipe, err := pipeOrEnd(r)
	if err != nil || !pipe {
		return m, err
	}
	for {
		tok, err := r.next()
		if err != nil {
			return m, err
		}
		if tok.Type != symbols.Undefined {
			return m, r.fail(errtext.ExpectedUniqueVariableName)
		}
		if r.check(symbols.LeftB) {
			n, err := r.valueOrUnknown(expr.Options{MustResolve: true, Integer: true})
			if err != nil {
				return m, err
			}
			// A negative count is refused with the limit's message; OpenSpin
			// checks the top alone, and gives the locals after it negative
			// offsets (ledger entry 11). A count not known takes no room, and is
			// not judged.
			size := n.Value << 2
			if !n.Undefined && (n.Value < 0 || size > localLimit) {
				return m, r.fail(errtext.TooManyLocals)
			}
			m.Locals += size
			if m.Locals <= localLimit {
				if err := r.expect(symbols.RightB, errtext.ExpectedRightBracket); err != nil {
					return m, err
				}
			}
		} else {
			m.Locals += 4
		}
		if m.Locals > localLimit {
			return m, r.fail(errtext.TooManyLocals)
		}
		more, err := r.commaOrEnd()
		if err != nil || !more {
			return m, err
		}
	}
}

// commaOrRight reads the element after an item of a list in parentheses: a
// comma, which reports that another item follows, or ")".
func commaOrRight(r *reader) (bool, *token.Error) {
	tok, err := r.next()
	switch {
	case err != nil:
	case tok.Type == symbols.Comma:
		return true, nil
	case tok.Type == symbols.Right:
		return false, nil
	}
	return false, r.fail(errtext.ExpectedCommaOrRightParen)
}

// pipeOrEnd reads the element after a method's parameters and result: "|",
// which reports that locals follow, or the end of the line.
func pipeOrEnd(r *reader) (bool, *token.Error) {
	tok, err := r.next()
	switch {
	case err != nil:
	case tok.Type == symbols.Binary && tok.Op == symbols.OpOr:
		return true, nil
	case tok.Type == symbols.End:
		return false, nil
	}
	return false, r.fail(errtext.ExpectedPipeOrEnd)
}

// CompileMethods compiles the body of every method the object keeps, PUBs
// first, then PRIs, each in the order of the text, after what the image
// holds, and fills each one's entry of the method table with where its code
// starts (OpenSpin d1991aa PropellerCompiler.cpp:1185-1447). It records the
// object's edges and the methods' lines. A compile of DAT blocks alone
// compiles no method.
func (o *Object) CompileMethods() *token.Error {
	if o.Options.DatOnly {
		return nil
	}
	r := o.newReader()
	if o.Record != nil {
		r.label = o.Record.labelTerm
		defer o.Record.enter("")
	}
	entry := 0
	for i := range o.Methods {
		if err := o.compileMethod(r, &o.Methods[i], &entry); err != nil {
			return err
		}
	}
	return nil
}

// compileMethod compiles the method m, read by r, whose entry in the method
// table is the entry'th; entry is advanced when the object keeps the method.
// The method's locals are forgotten however the compile ends.
func (o *Object) compileMethod(r *reader, m *Method, entry *int) *token.Error {
	defer o.Symbols.ResetLocals()
	if m.failed {
		// Its declaration is reported already, and its body is not compiled.
		if m.Index != 0 {
			*entry++
		}
		return nil
	}
	r.cur.Seek(m.decl + 1)
	o.Record.enter(m.Key())
	if err := o.defineLocals(r, m, *entry); err != nil {
		// A name the declaration takes that the source defines elsewhere: the
		// declaration is reported, and the body is not compiled.
		if !o.failure(err) {
			return err
		}
		o.gone.skipped, m.failed = true, true
		if m.Index != 0 {
			*entry++
		}
		return nil
	}
	if m.Index == 0 {
		return nil
	}
	start := o.Image.Len()
	o.Image.setWord(4+4*(*entry), uint16(start))
	// The header's names and forms go before the body, whose first block may be
	// compiled from its start more than once.
	o.recordNames(m.decl, r.cur.Mark())
	o.Image.forms.Settle(start)
	if err := o.compileBody(r, m); err != nil {
		return err
	}
	m.Start, m.End = start, o.Image.Len()
	kind := listing.Pri
	if m.Pub {
		kind = listing.Pub
	}
	o.Info.Add(listing.Info{Kind: kind, Name: m.Name, Index: *entry, Params: m.Params})
	*entry++
	return nil
}

// defineLocals reads a method's declaration again, after its designator,
// and defines its parameters, its result and its locals as locals: the
// result at 0, then the parameters, then the locals, a long each, or a long
// for each element of an array. Each parameter also enters a record in Info,
// where m is the method and sub the place it has among the methods the object
// keeps.
func (o *Object) defineLocals(r *reader, m *Method, sub int) *token.Error {
	if _, err := r.next(); err != nil {
		return err
	}
	record := func(form string) {
		if m.Index != 0 {
			o.Image.emitted(formKey(langform.Declaration, symbols.MethodDeclaration, form))
		}
	}
	at := int32(4)
	if r.check(symbols.Left) {
		record(symbols.MethodParameters)
		for param := 0; ; param++ {
			tok, err := r.next()
			if err != nil {
				return err
			}
			if tok.Type != symbols.Undefined {
				return r.fail(errtext.ExpectedUniqueParameterName)
			}
			o.Symbols.AddLocal(tok.Name, symbols.LocLong, at, 0)
			kind := listing.PriParam
			if m.Pub {
				kind = listing.PubParam
			}
			o.Info.Add(listing.Info{Kind: kind, Name: string(o.Text.Src[tok.Start:tok.End]), Method: m.Name, Index: sub, Param: param})
			at += 4
			more, err := commaOrRight(r)
			if err != nil {
				return err
			}
			if !more {
				break
			}
		}
	}
	if r.check(symbols.Colon) {
		tok, err := r.next()
		if err != nil {
			return err
		}
		o.noteUse(r.last(), useNone)
		// RESULT names the result already; a local of another offset does not.
		if tok.Type != symbols.Undefined && tok.Type != symbols.LocLong || tok.Type == symbols.LocLong && tok.Value != 0 {
			return r.fail(errtext.ExpectedUniqueResultName)
		}
		if tok.Type != symbols.LocLong {
			o.Symbols.AddLocal(tok.Name, symbols.LocLong, 0, 0)
		}
		record(symbols.MethodResult)
	}
	pipe, err := pipeOrEnd(r)
	if err != nil || !pipe {
		return err
	}
	o.noteUse(r.last(), useNone) // the |, which is no operator here
	record(symbols.MethodLocals)
	for {
		tok, err := r.next()
		if err != nil {
			return err
		}
		if tok.Type != symbols.Undefined {
			return r.fail(errtext.ExpectedUniqueVariableName)
		}
		size := int32(4)
		if r.check(symbols.LeftB) {
			n, err := r.valueOrUnknown(expr.Options{MustResolve: true, Integer: true})
			if err != nil {
				return err
			}
			size = n.Value * 4
			if err := r.expect(symbols.RightB, errtext.ExpectedRightBracket); err != nil {
				return err
			}
			record(symbols.WithCount)
		}
		o.Symbols.AddLocal(tok.Name, symbols.LocLong, at, 0)
		at += size
		more, err := r.commaOrEnd()
		if err != nil || !more {
			return err
		}
	}
}
