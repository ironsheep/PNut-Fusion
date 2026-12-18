package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/trace"
)

// The CON blocks are compiled in up to four passes, because a constant may
// be defined after its first use:
//
//	A  always               names not yet defined leave a constant unresolved
//	B  if A left one        the same
//	C  if B left one        the same, once the child objects' constants are known
//	D  always               every name must be defined; structures are defined
//
// A and B run before the object's OBJ and DAT blocks are first read, C and
// D after its child objects are compiled. A constant is defined, and
// entered in the object's interface, by the pass that first resolves it,
// so the interface lists constants in that order rather than in source
// order. A later pass that meets a defined constant's line again requires
// the line to give the same type and value.

// conPass is one pass over the CON blocks.
type conPass struct {
	number  int         // 1 for pass A to 4 for pass D
	resolve resolveMode // resolveMust on the last pass
}

// first reports whether p is the first pass: a defined name starting a line is
// a duplicate.
func (p conPass) first() bool { return p.number == 1 }

// conFirst runs passes A and B.
func (o *object) conFirst() error {
	if err := o.conBlocks(conPass{number: 1, resolve: resolveTry}); err != nil {
		return err
	}
	o.traceConPass("A")
	if o.conUnresolved {
		err := o.conBlocks(conPass{number: 2, resolve: resolveTry})
		if err == nil {
			o.traceConPass("B")
		}
		return err
	}
	return nil
}

// conSecond runs passes C and D.
func (o *object) conSecond() error {
	if o.conUnresolved {
		if err := o.conBlocks(conPass{number: 3, resolve: resolveTry}); err != nil {
			return err
		}
		o.traceConPass("C")
	}
	err := o.conBlocks(conPass{number: 4, resolve: resolveMust})
	if err == nil {
		o.traceConPass("D")
	}
	return err
}

// traceConPass reports a CON pass that ran to its end: whether it left a
// constant unresolved, for the pass after it.
func (o *object) traceConPass(pass string) {
	if tr := o.s.opts.Trace; tr.On(trace.Resolver) {
		name := o.name
		if name == "" {
			name = "top object"
		}
		tr.Printf(trace.Resolver, "%s: CON pass %s done, constants left unresolved: %t", name, pass, o.conUnresolved)
	}
}

// enumeration is the counter of a CON block's #start[step] enumeration.
type enumeration struct {
	valid bool // false while its start or step is unresolved
	// failed is set from an item of the enumeration that failed to its next
	// #: the names after it have no value any pass will find.
	failed      bool
	value, step uint32
	form        string // the form of the constants it numbers
}

// conBlocks makes one pass over the object's CON blocks. The lines before
// the first block keyword are a CON block too.
func (o *object) conBlocks(p conPass) error {
	c := o.cur
	o.block = inConBlock
	o.conUnresolved = false
	clear(o.unresolved)
	c.reset(0)
	if t := c.peekToken(); t.Type == spin2.TypeBlock && spin2.Block(t.Value) == spin2.BlockCon {
		c.get()
		o.image.forms.Declare(nameKey(langform.Keyword, t.Name))
		c.accept(spin2.TypeEnd)
	}
	if c.peek() == spin2.TypeEndFile {
		o.block = inOtherBlock
		return nil
	}
	for {
		if err := o.conBlock(p); err != nil {
			return err
		}
		found, err := o.nextBlock(spin2.BlockCon)
		if err != nil {
			return err
		}
		if !found {
			break
		}
	}
	o.block = inOtherBlock
	return nil
}

// conBlock compiles the lines of one CON block, up to the next block
// keyword or the end of the file.
func (o *object) conBlock(p conPass) error {
	c := o.cur
	en := enumeration{valid: true, step: 1, form: symbols.ConEnumerated}
	for {
		c.accept(spin2.TypeEnd)
		if t := c.peekToken(); t.Type == spin2.TypeEndFile ||
			t.Type == spin2.TypeBlock && spin2.Block(t.Value) != spin2.BlockCon {
			return nil
		}
		for {
			more, atBlock, err := o.conListItem(p, &en)
			if err != nil || atBlock {
				return err
			}
			if !more {
				break
			}
		}
		if typ := c.peek(); typ == spin2.TypeEndFile || typ == spin2.TypeBlock {
			return nil
		}
	}
}

// conItem compiles one item of a CON line: an enumeration start, or a
// constant. It reports a block keyword, and leaves it to be read again.
func (o *object) conItem(p conPass, en *enumeration) (atBlock bool, err error) {
	c := o.cur
	switch t := c.get(); t.Type {
	case spin2.TypePound:
		return false, o.enumStart(p, en)
	case spin2.TypeConInt, spin2.TypeConFloat:
		if p.first() {
			return false, errtext.ConstantDefined
		}
		return false, o.conSeenAgain(t.Name, symbol{Type: t.Type, Value: t.Bits()}, en)
	case spin2.TypeUndefined:
		if p.first() && o.isFailed(t.Name) {
			// A constant whose definition failed, which the source defines.
			return false, errtext.ConstantDefined
		}
		return false, o.conNew(p, t.Name, en)
	case spin2.TypeStruct:
		return false, o.conStruct(p)
	case spin2.TypeBlock:
		c.back()
		return true, nil
	}
	c.back()
	c.get()
	return false, errtext.ExpectedConstantItem
}

// enumStart compiles #start, and an optional [step].
func (o *object) enumStart(p conPass, en *enumeration) error {
	c := o.cur
	v, err := o.getValue(exprInt, p.resolve)
	if err != nil {
		return err
	}
	en.valid, en.failed = false, false
	en.form = symbols.ConFromStart
	if v.resolved {
		en.valid, en.value, en.step = true, v.v, 1
	} else {
		o.conUnresolved = true
	}
	if !c.accept(spin2.TypeLeftb) {
		return nil
	}
	step, err := o.getValue(exprInt, p.resolve)
	if err != nil {
		return err
	}
	en.form = symbols.ConByStep
	if step.resolved {
		en.step = step.v
	} else {
		en.valid = false
		o.conUnresolved = true
	}
	return c.expect(spin2.TypeRightb, errtext.ExpectedRightBrack)
}

// next returns the enumeration's value, and steps it count times.
func (en *enumeration) next(count uint32) uint32 {
	v := en.value
	en.value += en.step * count
	return v
}

// conNew compiles a constant not yet defined: name = value, name[count] or
// name alone, the last two taking the enumeration's value.
func (o *object) conNew(p conPass, name string, en *enumeration) error {
	c := o.cur
	sign := c.get()
	from := c.mark()
	switch sign.Type {
	case spin2.TypeEqual:
		v, err := o.getValue(exprIntOrFloat, p.resolve)
		if err != nil {
			return err
		}
		if v.resolved {
			form := symbols.ConInteger
			if v.float {
				form = symbols.ConFloat
			}
			o.keepConstant(p, name, from, form)
			return o.defineConstant(name, v)
		}
		o.conUnresolved = true
		o.noValue(p, name, false)
	case spin2.TypeLeftb:
		count, err := o.getValue(exprInt, p.resolve)
		if err != nil {
			return err
		}
		if err := c.expect(spin2.TypeRightb, errtext.ExpectedRightBrack); err != nil {
			return err
		}
		if count.resolved && en.valid {
			o.keepConstant(p, name, from, en.form, symbols.ConCount)
			return o.defineConstant(name, value{v: en.next(count.v), resolved: true})
		}
		en.valid = false
		o.conUnresolved = true
		o.noValue(p, name, en.failed)
	case spin2.TypeComma, spin2.TypeEnd:
		c.back()
		if en.valid {
			o.keepConstant(p, name, c.mark(), en.form)
			return o.defineConstant(name, value{v: en.next(1), resolved: true})
		}
		o.noValue(p, name, en.failed)
	default:
		if v := symbols.RequiredVersion(name); v > 0 {
			return errtext.RequiresVersion(name, v)
		}
		return errtext.ExpectedAfterName
	}
	return nil
}

// noValue notes that the constant name has no value the compile knows. Before
// the last pass a later one may find it; on the last pass none will, because the
// value depends on a name that is not there, and the constant's uses are
// unknown and silent. Nor will any pass find the value of an item of an
// enumeration after one that failed (failed).
func (o *object) noValue(p conPass, name string, failed bool) {
	if p.resolve == resolveMust || failed {
		o.markGone(name)
	}
	if o.s.errs != nil {
		if o.unresolved == nil {
			o.unresolved = make(map[string]struct{})
		}
		o.unresolved[name] = struct{}{}
	}
}

// conSeenAgain compiles, on a pass after the first, the line of a constant
// an earlier pass defined. The value is evaluated again, every name now
// required, and must be the one defined. Its enumeration value is compared
// whether or not the enumeration is valid.
func (o *object) conSeenAgain(name string, defined symbol, en *enumeration) error {
	c := o.cur
	switch c.get().Type {
	case spin2.TypeEqual:
		v, err := o.getValue(exprIntOrFloat, resolveMust)
		if err != nil || !v.resolved {
			return err
		}
		return o.verifyConstant(name, defined, v)
	case spin2.TypeLeftb:
		count, err := o.getValue(exprInt, resolveMust)
		if err != nil {
			return err
		}
		if err := c.expect(spin2.TypeRightb, errtext.ExpectedRightBrack); err != nil {
			return err
		}
		if !count.resolved {
			return nil
		}
		return o.verifyConstant(name, defined, value{v: en.next(count.v), resolved: true})
	case spin2.TypeComma, spin2.TypeEnd:
		if err := o.verifyConstant(name, defined, value{v: en.next(1), resolved: true}); err != nil {
			return c.at(err)
		}
		c.back()
	}
	return nil
}

// conStruct compiles a STRUCT definition. Before the last pass it is only
// stepped over; the last pass defines the structure.
func (o *object) conStruct(p conPass) error {
	c := o.cur
	from := c.mark() - 1
	name := c.get()
	if o.taken(name) {
		return errtext.ExpectedStructName
	}
	if p.resolve == resolveMust {
		id, err := o.buildStruct()
		if err != nil {
			return err
		}
		o.declareNames(from)
		o.main.Add(name.Name, symbols.Own, symbol{Type: spin2.TypeConStruct, Value: id})
		return o.addExport(export{name: name.Name, record: o.structRecords[id].bytes()})
	}
	switch c.peek() {
	case spin2.TypeLeft:
		c.get()
		return o.scanToRightParen()
	case spin2.TypeEqual:
		o.skipToCommaOrEnd()
		return nil
	}
	return errtext.ExpectedStructBody
}

// defineConstant defines a constant the CON blocks resolved, and enters it
// in the object's interface. A constant the parent object overrides takes
// the parent's type and value; its interface entry keeps the float flag of
// its own definition.
func (o *object) defineConstant(name string, v value) error {
	sym := conSymbol(v)
	if over, ok := o.override(name); ok {
		sym = over
	}
	o.main.Add(name, symbols.Own, sym)
	return o.addExport(export{name: name, float: v.float, value: sym.Value})
}

// interfaceLimit is the room PNut keeps for an object's interface.
const interfaceLimit = 0x10000

// addExport enters a constant or a structure in the object's interface.
func (o *object) addExport(e export) error {
	n := 1 + len(e.name) + 4
	if e.record != nil {
		n = 1 + len(e.name) + len(e.record)
	}
	if err := o.reserveInterface(n); err != nil {
		return err
	}
	o.exports = append(o.exports, e)
	return nil
}

// reserveInterface takes n bytes of the room for the object's interface.
func (o *object) reserveInterface(n int) error {
	if o.interfaceSize+n > interfaceLimit {
		return errtext.InterfaceOverflow
	}
	o.interfaceSize += n
	return nil
}

// verifyConstant requires a defined constant's line, met again, to give
// the type and value it has.
func (o *object) verifyConstant(name string, defined symbol, v value) error {
	want := conSymbol(v)
	if over, ok := o.override(name); ok {
		want = over
	}
	if defined != want {
		return errtext.SymbolDefined
	}
	return nil
}

func conSymbol(v value) symbol {
	if v.float {
		return symbol{Type: spin2.TypeConFloat, Value: v.v}
	}
	return symbol{Type: spin2.TypeConInt, Value: v.v}
}

// override returns the parent object's setting of the constant name.
func (o *object) override(name string) (symbol, bool) {
	if o.overrides == nil {
		return symbol{}, false
	}
	s, ok := o.overrides.Lookup(name, symbols.Own)
	return s.Value, ok
}

// commaOrEnd reads a comma, which reports more to come, or the end of the
// line.
func (o *object) commaOrEnd() (bool, error) {
	switch o.cur.get().Type {
	case spin2.TypeComma:
		return true, nil
	case spin2.TypeEnd:
		return false, nil
	}
	return false, errtext.ExpectedCommaOrEnd
}

// nextBlock reads on to the next block keyword of the given kind, and the
// end of its line, and reports whether there is one. The keyword must
// start its line.
func (o *object) nextBlock(kind spin2.Block) (bool, error) {
	c := o.cur
	for {
		t := c.get()
		if t.Type == spin2.TypeEndFile {
			return false, nil
		}
		if t.Type == spin2.TypeBlock && spin2.Block(t.Value) == kind {
			break
		}
	}
	c.column()
	if c.lineColumn != 1 {
		return false, errtext.BlockNotInFirstColumn
	}
	o.image.forms.Declare(nameKey(langform.Keyword, c.cur.Name))
	c.accept(spin2.TypeEnd)
	return true, nil
}

// scanToRightParen reads on to the ) that closes a ( already read, which
// must be on the same line.
func (o *object) scanToRightParen() error {
	for depth := 1; depth > 0; {
		switch o.cur.get().Type {
		case spin2.TypeEnd, spin2.TypeEndFile:
			return errtext.StructUnclosed
		case spin2.TypeLeft:
			depth++
		case spin2.TypeRight:
			depth--
		}
	}
	return nil
}

// skipToCommaOrEnd reads on to the next comma or the end of the line,
// leaving it to be read.
func (o *object) skipToCommaOrEnd() {
	for {
		switch o.cur.peek() {
		case spin2.TypeComma, spin2.TypeEnd, spin2.TypeEndFile:
			return
		}
		o.cur.get()
	}
}
