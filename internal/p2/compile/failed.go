package compile

import (
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// A definition that fails, in a compile that goes on past its errors, is one
// error: its line is reported, and the compile goes on as if the definition
// were repaired in place, with a value no part of the compile knows. Its name
// is recorded as failed (markFailed): every use of it is unknown and silent,
// and a later definition of the name is reported as a second one, as the
// repaired source would have it. Each kind of definition goes on in its own
// way: a CON item at the next item (conListItem), a VAR item at the next item
// (varLine), an OBJ line as a child that is not there (objBlocksID), a method
// header as a method that takes what it is given (methodIDs), and a STRUCT
// with the id a repaired one would take.

// markFailed records that the definition of name failed: its uses are unknown
// and silent.
func (o *object) markFailed(name string) {
	o.markGone(name)
	if o.gone.failed == nil {
		o.gone.failed = make(map[string]struct{})
	}
	o.gone.failed[name] = struct{}{}
}

// isFailed reports whether the definition of name failed.
func (o *object) isFailed(name string) bool {
	_, failed := o.gone.failed[name]
	return failed
}

// markFailedLocal records that the method being compiled declares name with a
// type whose definition failed.
func (o *object) markFailedLocal(name string) {
	if o.gone.locals == nil {
		o.gone.locals = make(map[string]struct{})
	}
	o.gone.locals[name] = struct{}{}
}

// failedName reports whether name is a name whose definition failed, the
// object's or the method's, which the object does not define, or a constant set
// from a clock setting that is not known.
func (o *object) failedName(name string) bool {
	if o.clockGone && slices.Contains(clockSettings[:], name) {
		// Set from a clock setting that is not known.
		return true
	}
	_, local := o.gone.locals[name]
	if !local && !o.isFailed(name) {
		return false
	}
	_, defined := o.lookupIn(name, symbols.Own)
	return !defined
}

// taken reports whether t, the name a definition gives, is not free: it stands
// for a symbol, or its definition failed, which the source makes all the same.
func (o *object) taken(t token.Token) bool {
	return t.Type != spin2.TypeUndefined || o.isFailed(t.Name)
}

// failedUse reports whether the tokens from from to to, short of to, use a name
// whose definition failed, other than the token at except (-1 for none). An
// error of a construct that holds one is that failure's: the construct is not
// what the source makes of it once the definition is repaired.
func (o *object) failedUse(from, to, except int) bool {
	if o.s.errs == nil {
		return false
	}
	toks := o.cur.toks
	for i := max(from, 0); i < min(to, len(toks)); i++ {
		if t := toks[i]; i != except && t.Type == spin2.TypeUndefined && o.failedName(t.Name) {
			return true
		}
	}
	return false
}

// definitionFailed reports err, the error of the definition whose first token
// is at from, to the compile's errors, unless the definition uses a name whose
// own definition failed: the token at except, the name it defines (-1 for
// none), is not such a use. It returns the error the compile ends with, if it
// ends there. The definition's tokens are taken to its line's end, where the
// error was found.
func (o *object) definitionFailed(err error, from, except int) error {
	if o.s.errs == nil {
		return err
	}
	at := max(from, o.cur.mark()-1)
	if o.failedUse(from, lineEnd(o.cur.toks, at), except) {
		return nil
	}
	return o.report(err)
}

// exceptAt is where a definition's error that says its name is taken was
// found: the cursor's current token, for an error that is one of names; -1
// for any other error.
func (o *object) exceptAt(err error, names ...errtext.Error) int {
	for _, n := range names {
		if err.Error() == string(n) {
			return o.cur.mark() - 1
		}
	}
	return -1
}

// itemEnd is the index of the comma that ends the list item whose first token
// is toks[from], outside parentheses and brackets, or of the end of its line.
// balanced is false when the line ended inside them.
func itemEnd(toks []token.Token, from int) (end int, balanced bool) {
	depth := 0
	for i := from; ; i++ {
		switch toks[i].Type {
		case spin2.TypeEnd, spin2.TypeEndFile:
			return i, depth <= 0
		case spin2.TypeComma:
			if depth <= 0 {
				return i, true
			}
		case spin2.TypeLeft, spin2.TypeLeftb:
			depth++
		case spin2.TypeRight, spin2.TypeRightb:
			depth--
		}
	}
}

// failedItemEnd is where the list item that began at from and failed ends: at
// its comma or its line's end, or past the token the error was found at, when
// that is further on. A line that ended inside parentheses or brackets may
// have held further items: the names after its commas are unknown, so that no
// use of one is reported for a definition the item hid.
func (o *object) failedItemEnd(from int) int {
	toks := o.cur.toks
	end, balanced := itemEnd(toks, from)
	if at := o.cur.mark() - 1; at > end {
		end, balanced = itemEnd(toks, at)
	}
	if !balanced {
		for i := from + 1; i < end; i++ {
			if toks[i-1].Type == spin2.TypeComma && toks[i].Type == spin2.TypeUndefined {
				if _, defined := o.lookupIn(toks[i].Name, symbols.Own); !defined {
					o.markGone(toks[i].Name)
				}
			}
		}
	}
	return end
}

// resumeItem goes on after a list item that failed, whose comma or line end is
// at end: it reads it, and reports whether another item follows.
func (o *object) resumeItem(end int) bool {
	o.cur.reset(end)
	return o.cur.get().Type == spin2.TypeComma
}

// failedType reports whether the current token is the type of a declaration
// whose definition failed, with the declared name next: a name whose
// definition failed, or a child's member that is not there, or ^ and a name
// that failed. A ^ is read past, so the type is the current token.
func (o *object) failedType() bool {
	if o.s.errs == nil {
		return false
	}
	c := o.cur
	t := c.cur
	if op, ok := operatorOf(t); ok && op.Op == spin2.OpBitxor {
		next := c.peekToken()
		if next.Type != spin2.TypeUndefined || !o.failedName(next.Name) || c.toks[c.mark()+1].Type != spin2.TypeUndefined {
			return false
		}
		c.get()
		return true
	}
	if c.peek() != spin2.TypeUndefined {
		return false
	}
	return t.Type == spin2.TypeUndefined && o.failedName(t.Name) || t.Type == spin2.TypeConInt && o.unknownMember
}

// conItemName is the index of the name the CON item whose first token is at
// start defines, and whether the name was free when the item began; -1 for an
// item that names none.
func (o *object) conItemName(start int) (int, bool) {
	toks := o.cur.toks
	i := start
	if toks[i].Type == spin2.TypeStruct {
		i++
	}
	if toks[i].Type != spin2.TypeUndefined {
		return -1, false
	}
	_, defined := o.lookupIn(toks[i].Name, symbols.Own)
	return i, !defined
}

// conListItem compiles one item of a CON line, and the comma or the end of the
// line after it, and reports whether another item follows; atBlock is set at a
// block keyword, which is left to be read again.
//
// In a compile that goes on past its errors, an item that fails is reported,
// once, and its name, when the item defines one, is failed. The line goes on
// at its next item, in this pass and every pass after it, which pass the item
// over (passConItem).
func (o *object) conListItem(p conPass, en *enumeration) (more, atBlock bool, err error) {
	c := o.cur
	start := c.mark()
	if end, failed := o.conFailed[start]; failed {
		o.passConItem(p, en, start)
		return o.resumeItem(end), false, nil
	}
	name, free := o.conItemName(start)
	structBytes := o.structBytes
	if atBlock, err = o.conItem(p, en); err == nil && !atBlock {
		more, err = o.commaOrEnd()
	}
	if err == nil || o.s.errs == nil {
		return more, atBlock, err
	}
	if o.clockPending && o.usesClock(start, lineEnd(c.toks, max(start, c.mark()-1))) {
		// Not known to be the source's until the clock is settled.
		o.clockHeld = append(o.clockHeld, c.at(err))
	} else if err := o.definitionFailed(err, start, name); err != nil {
		return false, false, err
	}
	o.structBytes = structBytes
	end := o.failedItemEnd(start)
	if o.conFailed == nil {
		o.conFailed = make(map[int]int)
	}
	o.conFailed[start] = end
	if free {
		// A value the item gave its name before it failed is not the source's.
		o.main.Remove(c.toks[name].Name, symbols.Own)
		o.markFailed(c.toks[name].Name)
	}
	o.passConItem(p, en, start)
	return o.resumeItem(end), false, nil
}

// passConItem passes over the CON item at start, which failed. An enumeration
// it is in has no known value from there to its next #. The last pass gives a
// STRUCT the id the definition would take, repaired, so the structures after
// it are numbered as the source numbers them.
func (o *object) passConItem(p conPass, en *enumeration, start int) {
	toks := o.cur.toks
	if toks[start].Type != spin2.TypeStruct {
		en.valid, en.failed = false, true
		return
	}
	if p.resolve != resolveMust {
		return
	}
	if name := toks[start+1]; name.Type == spin2.TypeUndefined {
		if _, defined := o.lookupIn(name.Name, symbols.Own); defined {
			return
		}
	}
	// The structure of one LONG, which no name reads.
	o.addStruct(&structRecord{size: 4, members: []structMember{{size: 2}}, recLen: 13})
}

// The constants that set the clock, which the clock setting reads.
var clockConstants = [...]string{"_CLKFREQ", "_XTLFREQ", "_XINFREQ", "_RCFAST", "_RCSLOW", "_ERRFREQ"}

// clockSettingFailed reports whether the definition of a constant that sets the
// clock, or of one the compiler sets, failed.
func (o *object) clockSettingFailed() bool {
	for _, name := range clockConstants {
		if o.isFailed(name) {
			return true
		}
	}
	return o.isFailed("CLKMODE_") || o.isFailed("CLKFREQ_")
}

// clockSettingPending reports whether a constant that sets the clock was left
// with no value by the CON passes before the clock setting.
func (o *object) clockSettingPending() bool {
	for _, name := range clockConstants {
		if _, pending := o.unresolved[name]; pending {
			return true
		}
	}
	return false
}

// clockNotKnown makes the clock setting one no part of the compile knows: the
// constants the compiler would set from it are unknown and silent, and the
// size of ASMCLK, which assembles it, is not known.
func (o *object) clockNotKnown() {
	o.unknownClock = true
	o.markGone("CLKMODE_")
	o.markGone("CLKFREQ_")
}

// The constants the compiler sets from the clock setting.
var clockSettings = [...]string{"CLKMODE_", "CLKFREQ_"}

// usesClock reports whether the tokens from from to to, short of to, use a
// constant the compiler sets from the clock setting.
func (o *object) usesClock(from, to int) bool {
	for _, t := range o.cur.toks[from:min(to, len(o.cur.toks))] {
		if t.Type == spin2.TypeUndefined && slices.Contains(clockSettings[:], t.Name) {
			return true
		}
	}
	return false
}

// settleClock decides, after the last CON pass, the errors of a clock setting
// made without a constant the passes before it left with no value: the
// setting's own (clockDoubt), and those of the constants that read the setting
// (clockHeld). If the constant then has no value at all, its value depends on
// a name that is not there, which is reported, and the errors are not the
// source's: the setting is not known. If it was found after the setting, as
// the reference finds it, the errors are, in the order they were found.
func (o *object) settleClock() error {
	held := o.clockHeld
	if o.clockDoubt != nil {
		held = append([]error{o.clockDoubt}, held...)
	}
	o.clockDoubt, o.clockHeld = nil, nil
	if !o.clockPending && len(held) == 0 {
		return nil
	}
	o.clockPending = false
	for _, name := range clockConstants {
		if o.isGone(name) {
			o.unknownClock, o.clockGone = true, true
			return nil
		}
	}
	for _, err := range held {
		if end := o.s.errs.Add(err); end != nil {
			return end
		}
	}
	return nil
}
