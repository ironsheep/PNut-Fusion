package compile

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/debugdata"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// A DEBUG statement compiles to a record the debugger reads, and, in a
// method, to the bytecode that hands the debugger the statement's values.
//
// The record is a run of commands, each a byte that says what to show and
// then what it shows: text, the source text of an expression that is shown
// with its value, or the number of a value the statement pushed on the stack.
// The first command of each kind a statement shows is flagged, so the
// debugger knows where a new line of values starts; debugFirst says the next
// command is that one. Every value a method's DEBUG pushes costs four bytes
// of stack, which the bytecode pops.

// debugBackTickCmd is the command a character after a ` stands for.
const (
	debugBool = 0b00100011 // ? shows a value as BOOL_
	debugFdec = 0b00101111 // . shows a value as FDEC_
	debugSdec = 0b01100011 // ( shows a value as SDEC_
	debugUhex = 0b10100011 // $ shows a value as UHEX_
	debugUbin = 0b11000011 // % shows a value as UBIN_
)

// stackLimit is the most bytes of values a DEBUG statement pushes: the byte
// that pops them is a one-byte rfvar.
const stackLimit = 127

// braceComment is a { } comment of a line.
var braceComment = regexp.MustCompile(`\{[^}]*\}`)

// debugByte adds a byte to the DEBUG record.
func (o *object) debugByte(v int) error { return o.record.Append(v) }

// noteDebug notes a form of the DEBUG being compiled: an instruction's is the
// assembled line's, and a method's is recorded once the statement is written
// (emittedDebug).
func (o *object) noteDebug(form string) {
	switch {
	case o.dat != nil:
		o.noteForm(langform.Instruction, "DEBUG", form)
	case o.image.forms != nil:
		o.debugForms = append(o.debugForms, form)
	}
}

// emittedDebug records the forms of a method's DEBUG statement, all of which is
// written.
func (o *object) emittedDebug() {
	for _, form := range o.debugForms {
		o.emittedStatement("DEBUG", form)
	}
}

// debugWillEmit reports whether a DEBUG statement compiles to anything: the
// build must be a DEBUG build, DEBUG_DISABLE must not be set, and the
// statement's DEBUG[n] mask bit, if it has one, must be set in DEBUG_MASK.
// The bracket is read.
func (o *object) debugWillEmit() (bool, error) {
	if !o.s.opts.Debug || o.debug.disable {
		return false, nil
	}
	c := o.cur
	if !c.accept(spin2.TypeLeftb) {
		return true, nil
	}
	bit, err := o.getValue(exprInt, resolveMust)
	if err != nil {
		return false, err
	}
	if !bit.resolved {
		// Whether the statement compiles to anything depends on the bit.
		return false, unknownValue
	}
	if bit.v > 31 {
		return false, errtext.DebugMaskBit
	}
	if !o.debug.maskDefined {
		return false, errtext.DebugMaskUndefined
	}
	if err := c.expect(spin2.TypeRightb, errtext.ExpectedRightBrack); err != nil {
		return false, err
	}
	if o.debug.mask&(1<<bit.v) == 0 {
		o.image.forms.Truncate(o.image.offset()) // nothing holds the bit's value
		return false, nil
	}
	o.noteDebug(symbols.DebugMask)
	return true, nil
}

// skipToEnd reads to the end of the line, which it leaves unread. The line
// compiles to nothing.
func (o *object) skipToEnd() {
	o.rec.skip(true)
	defer o.rec.skip(false)
	from := o.cur.mark()
	for t := o.cur.peek(); t != spin2.TypeEnd && t != spin2.TypeEndFile; t = o.cur.peek() {
		o.cur.get()
	}
	o.noteUse(from, o.cur.mark(), useNone)
}

// ciDebug compiles a DEBUG statement of a method: DEBUG alone, DEBUG(), or
// DEBUG with a list of things to show or a ` string. A build without DEBUG
// compiles nothing for it, but the statement still starts a new record.
func (o *object) ciDebug() error {
	c := o.cur
	o.debugFirst = true
	o.record.Clear()
	o.debugForms = o.debugForms[:0]
	o.debugDepth = 0
	o.debugEnd = 0
	emit, err := o.debugWillEmit()
	if err != nil {
		return err
	}
	if !emit {
		o.skipToEnd()
		return nil
	}
	switch {
	case !c.accept(spin2.TypeLeft):
		// DEBUG with no list: the debugger is stopped with no record.
		if err := c.expect(spin2.TypeEnd, errtext.ExpectedEndOfLine); err != nil {
			return err
		}
		c.back()
		o.emit(spin2.BcDebug)
		o.image.put(0)
		o.image.put(0)
		o.noteDebug(symbols.DebugAlone)
		o.emittedDebug()
		return nil
	case c.accept(spin2.TypeRight):
		o.noteDebug(symbols.DebugEmpty)
		_, err = o.enterDebug(false)
		return err
	}
	c.get()
	if c.cur.Type == spin2.TypeTick {
		_, err = o.debugTick(false)
	} else {
		_, err = o.debugList(false)
	}
	return err
}

// ciDebugAsm compiles the list of a DEBUG instruction, after its (, and
// returns the number of its record, which the instruction holds.
func (o *object) ciDebugAsm() (int, error) {
	c := o.cur
	o.debugFirst = true
	o.record.Clear()
	if c.accept(spin2.TypeRight) {
		o.noteDebug(symbols.DebugEmpty)
		return o.enterDebug(true)
	}
	if err := o.debugByte(int(spin2.DcAsm)); err != nil {
		return 0, err
	}
	c.get()
	if c.cur.Type == spin2.TypeTick {
		return o.debugTick(true)
	}
	return o.debugList(true)
}

// enterDebug ends the statement: its record is entered in the table, and a
// method gets the bytecode that calls the debugger with the record's number.
// It returns the record's number, which an instruction holds.
func (o *object) enterDebug(asm bool) (int, error) {
	if asm {
		return o.debugEnterRecord()
	}
	o.emit(spin2.BcDebug)
	o.image.put(byte(o.debugDepth))
	brk, err := o.debugEnterRecord()
	if err != nil {
		return 0, err
	}
	at := o.image.offset()
	o.image.put(byte(brk))
	if brk > 0 {
		o.image.addBrk(BrkSite{Offset: at, Kind: BrkSpin, Index: brk})
	}
	o.emittedDebug()
	return brk, nil
}

// debugEnterRecord ends the record with a zero and enters it in the table.
func (o *object) debugEnterRecord() (int, error) {
	if err := o.debugByte(0); err != nil {
		return 0, err
	}
	n, err := o.s.debug.Inject(o.record.Bytes())
	if (o.s.defersLimits() || o.s.errs.Held()) && (errors.Is(err, errtext.DebugRecordsFull) || errors.Is(err, errtext.DebugDataFull)) {
		// Removing code may bring the records within the table, and a table is
		// not reported full once the compile holds an error.
		n, err = 0, nil
	}
	if err == nil && o.s.opts.Cache != nil {
		o.s.injects = append(o.s.injects, injection{record: slices.Clone(o.record.Bytes()), index: n})
	}
	o.record.Clear()
	return n, err
}

// collapseDebug makes the debugger's table of the top object's records,
// which a DEBUG build holds the program's records in.
func (o *object) collapseDebug(top bool) error {
	if !o.s.opts.Debug || !top {
		return nil
	}
	data := o.s.debug.Collapse()
	if len(data) > debugdata.MaxCollapsed && !o.s.defersLimits() {
		return errtext.DebugDataTooLong
	}
	o.s.debugData = data
	return nil
}

// incStack counts a long a DEBUG statement pushes.
func (o *object) incStack() error {
	if o.debugDepth += 4; o.debugDepth > stackLimit {
		return errtext.DebugStackTooLong
	}
	return nil
}

// debugTick compiles a statement that starts with a `: a string of text the
// debugger shows, with commands in it after more `. It returns the number of
// the statement's record, for an instruction.
func (o *object) debugTick(asm bool) (int, error) {
	c := o.cur
	another, err := o.debugTickString()
	if err != nil {
		return 0, err
	}
	if !another {
		o.skipToEnd()
		return o.enterDebug(asm)
	}
	for o.skipToTick() {
		t := c.get()
		switch {
		case t.Type == spin2.TypeDebugCmd:
			o.noteDebug(symbols.DebugTickCommand)
			err = o.tickCmd(int(t.Value), asm, true)
		case t.Type == spin2.TypeIf:
			o.noteDebug(symbols.DebugTickIf)
			err = o.singleParam(int(spin2.DcIf), asm)
		case t.Type == spin2.TypeIfnot:
			o.noteDebug(symbols.DebugTickIf)
			err = o.singleParam(int(spin2.DcIfnot), asm)
		case isTernary(t):
			o.noteCurrent(useNone) // the command's ?, not the operator
			o.noteDebug(symbols.DebugTickBool)
			err = o.tickCmd(debugBool, asm, false)
		case t.Type == spin2.TypeDot:
			o.noteDebug(symbols.DebugTickFloat)
			err = o.tickCmd(debugFdec, asm, false)
		case t.Type == spin2.TypeLeft:
			c.back() // the ( is the command's own
			o.noteDebug(symbols.DebugTickDecimal)
			err = o.tickCmd(debugSdec, asm, false)
		case t.Type == spin2.TypeDollar:
			o.noteDebug(symbols.DebugTickHex)
			err = o.tickCmd(debugUhex, asm, false)
		case t.Type == spin2.TypePercent:
			o.noteDebug(symbols.DebugTickBinary)
			err = o.tickCmd(debugUbin, asm, false)
		case t.Type == spin2.TypePound:
			o.noteDebug(symbols.DebugTickCharacters)
			err = o.tickChars(asm)
		default:
			err = errtext.DebugBackTickCommand
		}
		if err != nil {
			return 0, err
		}
		// Text between this command and the next ` is a string. Step back
		// and read again, to compile what follows an IF.
		c.back()
		if c.get().Type == spin2.TypeRight {
			if err := o.debugWhiteSpace(); err != nil {
				return 0, err
			}
		}
	}
	return o.enterDebug(asm)
}

// isTernary reports whether t is the ? operator.
func isTernary(t token.Token) bool {
	op, ok := operatorOf(t)
	return t.Type == spin2.TypeOp && ok && op.Op == spin2.OpTernary
}

// skipToTick reads up to the next `, which it reads too, and reports whether
// there is one on the line. What it reads is a string's text.
func (o *object) skipToTick() bool {
	c := o.cur
	from := c.mark()
	defer func() { o.noteUse(from, c.mark(), useNone) }()
	for t := c.peek(); t != spin2.TypeEnd && t != spin2.TypeEndFile; t = c.peek() {
		if c.get().Type == spin2.TypeTick {
			return true
		}
	}
	return false
}

// tickChars compiles `#(values): each value shown as a character.
func (o *object) tickChars(asm bool) error {
	c := o.cur
	if err := c.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	for {
		if err := o.debugByte(int(spin2.DcChr)); err != nil {
			return err
		}
		if err := o.debugValue(asm); err != nil {
			return err
		}
		o.debugFirst = true
		more, err := o.commaOrRightParen()
		if err != nil || !more {
			return err
		}
	}
}

// debugValue compiles a value the statement shows: an expression of a
// method, whose result stays on the stack, or an operand of an instruction,
// which the record holds.
func (o *object) debugValue(asm bool) error {
	if asm {
		return o.debugOperand()
	}
	if err := o.compileExpression(); err != nil {
		return err
	}
	return o.incStack()
}

// debugList compiles a statement that does not start with a `: a list of
// commands, IF and IFNOT conditions, strings and expressions, each shown as
// it is.
func (o *object) debugList(asm bool) (int, error) {
	c := o.cur
	t := c.cur
	first := false
	switch t.Type {
	case spin2.TypeIf:
		if err := o.singleParam(int(spin2.DcIf), asm); err != nil {
			return 0, err
		}
		first = true
	case spin2.TypeIfnot:
		if err := o.singleParam(int(spin2.DcIfnot), asm); err != nil {
			return 0, err
		}
		first = true
	default:
		c.back()
	}
	if first {
		o.noteDebug(symbols.DebugIfFirst)
	}
	if err := o.debugByte(int(spin2.DcCogn)); err != nil {
		return 0, err
	}
	for {
		if !first {
			if err := o.debugListItem(asm); err != nil {
				return 0, err
			}
		}
		first = false
		more, err := o.commaOrRightParen()
		if err != nil {
			return 0, err
		}
		if !more {
			return o.enterDebug(asm)
		}
	}
}

// debugListItem compiles one item of a list.
func (o *object) debugListItem(asm bool) error {
	c := o.cur
	switch t := c.get(); t.Type {
	case spin2.TypeIf:
		o.noteDebug(symbols.DebugIfLater)
		return o.singleParam(int(spin2.DcIf), asm)
	case spin2.TypeIfnot:
		o.noteDebug(symbols.DebugIfLater)
		return o.singleParam(int(spin2.DcIfnot), asm)
	case spin2.TypeDebugCmd:
		return o.tickCmd(int(t.Value), asm, true)
	}
	found, err := o.debugCheckString()
	if err != nil || found {
		return err
	}
	if err := o.debugByte(int(spin2.DcChr)); err != nil {
		return err
	}
	if err := o.debugValue(asm); err != nil {
		return err
	}
	o.noteDebug(symbols.DebugValue)
	o.debugFirst = true
	return nil
}

// tickCmd compiles a command of a DEBUG statement: its parameters, and, for
// a command of a method, the values it shows. inList says the command is an
// item of a list, which a DLY, PC_KEY or PC_MOUSE ends: its statement's ) is
// then left for the list to read.
func (o *object) tickCmd(cmd int, asm, inList bool) error {
	switch {
	case cmd == int(spin2.DcDly) || cmd == int(spin2.DcPcKey) || cmd == int(spin2.DcPcMouse):
		// These end the statement.
		o.noteDebug(symbols.DebugLast)
		if err := o.singleParam(cmd, asm); err != nil {
			return err
		}
		if err := o.cur.expect(spin2.TypeRight, errtext.ExpectedRightParen); err != nil {
			return err
		}
		if inList {
			o.cur.back()
		}
		return nil
	case asm:
		o.noteDebug(symbols.DebugCommandForm(cmd))
		return o.tickCmdAsm(cmd)
	case cmd == int(spin2.DcCZPre):
		o.noteDebug(symbols.DebugFlags)
		if o.debugFirst {
			cmd++
		}
		_, err := o.debugByteFlag(cmd)
		o.debugFirst = false
		return err
	}
	o.noteDebug(symbols.DebugCommandForm(cmd))
	if cmd&0x10 != 0 {
		return o.dualParam(cmd)
	}
	return o.singleParamCheck(cmd)
}

// debugByteFlag enters a command byte, flagged when it is the first of its
// kind in the statement, and returns the command for the next of its values,
// which is not.
func (o *object) debugByteFlag(cmd int) (int, error) {
	flag := 0
	if o.debugFirst {
		flag = 1
	} else {
		o.noteDebug(symbols.DebugAfter)
	}
	err := o.debugByte(cmd | flag)
	o.debugFirst = false
	return cmd &^ 1, err
}

// singleParam compiles a command that takes one parameter, in parentheses:
// IF, IFNOT, DLY, PC_KEY and PC_MOUSE.
func (o *object) singleParam(cmd int, asm bool) error {
	o.noteCurrent(useDebugCommand)
	if err := o.debugByte(cmd); err != nil {
		return err
	}
	c := o.cur
	if !asm {
		if err := o.compileParameters(1); err != nil {
			return err
		}
		return o.incStack()
	}
	if err := c.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	if err := o.debugOperand(); err != nil {
		return err
	}
	return c.expect(spin2.TypeRight, errtext.ExpectedRightParen)
}

// singleParamCheck compiles a command of a method that shows values one at a
// time. A command whose name ends in _ shows its parameters as they are; any
// other shows each with the source text of its expression.
func (o *object) singleParamCheck(cmd int) error {
	c := o.cur
	if cmd&2 != 0 {
		n, err := o.compileParametersMethodPtr()
		if err != nil {
			return err
		}
		if n == 0 {
			return errtext.DebugSimpleNoParams
		}
		for range n {
			if cmd, err = o.debugByteFlag(cmd); err != nil {
				return err
			}
			if err := o.incStack(); err != nil {
				return err
			}
		}
		return nil
	}
	if err := c.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	for {
		start, end, err := o.debugExpSource(false)
		if err != nil {
			return err
		}
		n, err := o.compileParameter()
		if err != nil {
			return err
		}
		if cmd, err = o.debugByteFlag(cmd); err != nil {
			return err
		}
		if err := o.incStack(); err != nil {
			return err
		}
		if err := o.debugVerbose(start, end); err != nil {
			return err
		}
		if n--; n > 0 {
			// A parameter that gives several values shows the rest as plain
			// values of the same command.
			o.noteDebug(symbols.DebugResults)
			cmd |= 2
			for ; n > 0; n-- {
				if cmd, err = o.debugByteFlag(cmd); err != nil {
					return err
				}
				if err := o.incStack(); err != nil {
					return err
				}
			}
			cmd &= 0xFC
		}
		more, err := o.commaOrRightParen()
		if err != nil || !more {
			return err
		}
	}
}

// dualParam compiles a command of a method that shows values in pairs.
func (o *object) dualParam(cmd int) error {
	c := o.cur
	if cmd&2 != 0 {
		n, err := o.compileParametersMethodPtr()
		if err != nil {
			return err
		}
		switch {
		case n == 0:
			return errtext.DebugDualNoParams
		case n&1 != 0:
			return errtext.DebugDualOdd
		}
		for ; n > 0; n -= 2 {
			if cmd, err = o.debugByteFlag(cmd); err != nil {
				return err
			}
			if err := o.incStack(); err != nil {
				return err
			}
			if err := o.incStack(); err != nil {
				return err
			}
		}
		return nil
	}
	if err := c.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	for {
		start, end, err := o.debugExpSource(false)
		if err != nil {
			return err
		}
		if err := o.compileParametersNoParens(2); err != nil {
			return err
		}
		if cmd, err = o.debugByteFlag(cmd); err != nil {
			return err
		}
		if err := o.incStack(); err != nil {
			return err
		}
		if err := o.incStack(); err != nil {
			return err
		}
		if err := o.debugVerbose(start, end); err != nil {
			return err
		}
		more, err := o.commaOrRightParen()
		if err != nil || !more {
			return err
		}
	}
}

// tickCmdAsm compiles a command of an instruction: its parameters are
// operands the record holds, and a command whose name does not end in _ is
// given the source text of each.
func (o *object) tickCmdAsm(cmd int) error {
	c := o.cur
	if err := c.expect(spin2.TypeLeft, errtext.ExpectedLeftParen); err != nil {
		return err
	}
	for {
		var err error
		if cmd, err = o.debugByteFlag(cmd); err != nil {
			return err
		}
		if cmd&2 == 0 {
			start, end, err := o.debugExpSource(true)
			if err != nil {
				return err
			}
			if err := o.debugVerbose(start, end); err != nil {
				return err
			}
		}
		if cmd&0x10 != 0 {
			if err := o.debugOperand(); err != nil {
				return err
			}
			if err := c.expect(spin2.TypeComma, errtext.ExpectedComma); err != nil {
				return err
			}
		}
		if err := o.debugOperand(); err != nil {
			return err
		}
		more, err := o.commaOrRightParen()
		if err != nil || !more {
			return err
		}
	}
}

// debugOperand compiles an operand of a DEBUG instruction into the record: a
// register, as its number with the top bit set, or a constant after a #, in
// two bytes when it fits 14 bits and in five when it does not.
func (o *object) debugOperand() error {
	c := o.cur
	imm := c.accept(spin2.TypePound)
	v, err := o.getValue(exprOperandInt, resolveMust)
	if err != nil {
		return err
	}
	n := int(v.v)
	if imm {
		if v.v&0xFFFFC000 != 0 {
			o.noteDebug(symbols.DebugLongConstant)
			for _, b := range []int{0x40, n, n >> 8, n >> 16, n >> 24} {
				if err := o.debugByte(b); err != nil {
					return err
				}
			}
			return nil
		}
		o.noteDebug(symbols.DebugConstant)
		if err := o.debugByte(n >> 8); err != nil {
			return err
		}
		return o.debugByte(n)
	}
	if v.v > 0x3FF {
		return errtext.DebugRegisterRange
	}
	o.noteDebug(symbols.DebugRegister)
	if err := o.debugByte(n>>8 | 0x80); err != nil {
		return err
	}
	return o.debugByte(n)
}

// debugExpSource finds the source text of the parameter that comes next, the
// offsets in its line of its first and last characters, without compiling it:
// the parameter is read, and the cursor and the image put back where they
// were. The cursor is at the ( or , before the parameter.
func (o *object) debugExpSource(asm bool) (start, end int, err error) {
	c := o.cur
	saved := c.mark()
	first, err := o.getObj()
	if err != nil {
		return 0, 0, err
	}
	start = first.Pos.Offset
	c.back()
	if asm {
		c.accept(spin2.TypePound)
		_, err = o.getValue(exprOperandInt, resolveMust)
	} else {
		at := o.image.offset()
		_, err = o.compileParameter()
		o.image.setOffset(at)
	}
	if err != nil {
		return 0, 0, err
	}
	end = c.cur.Pos.Offset + c.cur.Len - 1
	c.reset(saved)
	return start, end, nil
}

// debugVerbose enters the source text from start to end of the current
// token's line in the record, and a zero. A parameter that starts with a
// string is cut at the string's closing quote.
func (o *object) debugVerbose(start, end int) error {
	line := o.lineUnits(o.cur.cur)
	if len(line) == 0 {
		return nil
	}
	sel := jsSubstring(line, start, end+1)
	for i := 0; i < 3 && i < len(sel); i++ {
		if sel[i] != '"' {
			continue
		}
		from := min(max(start+i+1, 0), len(line))
		if end = slices.Index(line[from:], '"'); end >= 0 {
			end += from
		}
		break
	}
	for i := start; i <= end; i++ {
		v := 0
		if i >= 0 && i < len(line) {
			v = int(line[i])
		}
		if err := o.debugByte(v); err != nil {
			return err
		}
	}
	return o.debugByte(0)
}

// debugCheckString enters, as a string, the characters the list gives as
// constants from 1 to 255 in a row, and reports whether it did. The first of
// them is the token before the cursor. A run that has a constant out of that
// range in it is entered up to the constant, and not reported: what comes
// after is then read as an expression.
func (o *object) debugCheckString() (bool, error) {
	c := o.cur
	c.back()
	n, found := 0, true
	saved := c.mark()
	for {
		t, err := o.getObj()
		if err != nil {
			return false, err
		}
		if t.Type != spin2.TypeConInt {
			break
		}
		if v := int(t.Value); v < 1 || v > 0xFF {
			found = false
			break
		}
		n++
		if !c.accept(spin2.TypeComma) {
			break
		}
	}
	c.reset(saved)
	if n == 0 {
		return false, nil
	}
	if err := o.debugByte(int(spin2.DcStr)); err != nil {
		return false, err
	}
	for i := range n {
		t, err := o.getObj()
		if err != nil {
			return false, err
		}
		if err := o.debugByte(int(t.Value)); err != nil {
			return false, err
		}
		if i < n-1 {
			if err := c.expect(spin2.TypeComma, errtext.ExpectedComma); err != nil {
				return false, err
			}
		}
	}
	o.noteDebug(symbols.DebugString)
	o.debugFirst = true
	return found, o.debugByte(0)
}

// debugWhiteSpace enters, as a string, the characters of the text after a
// command's ) that the lexer made constants of, up to the next `.
func (o *object) debugWhiteSpace() error {
	c := o.cur
	n := 0
	saved := c.mark()
	for {
		t := c.get()
		if t.Type != spin2.TypeConInt || t.Value < 1 || t.Value > 0xFF {
			break
		}
		n++
		if !c.accept(spin2.TypeComma) {
			break
		}
	}
	c.reset(saved)
	if n == 0 {
		return nil
	}
	if err := o.debugByte(int(spin2.DcStr)); err != nil {
		return err
	}
	for i := range n {
		if err := o.debugByte(int(c.get().Value)); err != nil {
			return err
		}
		if i < n-1 {
			if err := c.expect(spin2.TypeComma, errtext.ExpectedComma); err != nil {
				return err
			}
		}
	}
	o.noteDebug(symbols.DebugTickText)
	o.debugFirst = true
	return o.debugByte(0)
}

// debugTickString enters the string a statement starts with, from its ` to
// the next ` or to a ) that ends its line, which may be some lines on; the
// lines it runs through are joined with a carriage return. It reads the
// tokens of those lines, which are the string's text and not statements, and
// reports whether a ` ended the string, so that commands follow, rather than
// a ).
func (o *object) debugTickString() (bool, error) {
	c := o.cur
	tick := c.cur
	line := o.lineUnits(tick)
	if len(line) == 0 {
		return false, nil
	}
	endLine, endText := tick.Pos.Line-1, line
	end := tickStringEnd(line, tick.Pos.Offset+1)
	var text []uint16
	if end >= 0 {
		text = jsSubstring(line, tick.Pos.Offset, end)
	} else {
		text = slices.Clone(jsSubstring(line, tick.Pos.Offset, len(line)))
		for i := endLine + 1; i < o.source.LastLineNumber() && end < 0; i++ {
			next := o.unitsOf(i, tick.Pos.File)
			if end = tickStringEnd(next, 0); end >= 0 {
				text = append(append(text, '\r'), next[:end]...)
				endLine, endText = i, next
			} else {
				text = append(append(text, '\r'), next...)
			}
		}
		if end < 0 {
			return false, errtext.OpenString
		}
	}
	endsWithTick := endText[end] == '`'
	if err := o.debugByte(int(spin2.DcStr)); err != nil {
		return false, err
	}
	for _, u := range text {
		if err := o.debugByte(int(u)); err != nil {
			return false, err
		}
	}
	if err := o.debugByte(0); err != nil {
		return false, err
	}
	o.debugFirst = true
	from := c.mark()
	for c.peek() != spin2.TypeEndFile && c.peekToken().Pos.Line-1 < endLine {
		c.getRaw()
	}
	o.noteUse(from, c.mark(), useNone)
	form := symbols.DebugTick
	if endLine > tick.Pos.Line-1 {
		form = symbols.DebugTickLines
		o.debugEnd = c.mark()
	}
	o.noteDebug(form)
	return endsWithTick, nil
}

// tickStringEnd is the index in line, from start on, of the ` or the ) that
// ends a string, or -1 when the line has neither. A ) ends the string only
// when nothing but { } comments, or a ' comment, follows it, so parentheses
// in the text need not balance.
func tickStringEnd(line []uint16, start int) int {
	for i := start; i < len(line); i++ {
		switch line[i] {
		case '`':
			return i
		case ')':
			rest := jsstr.Trim(braceComment.ReplaceAllString(string(utf16.Decode(line[i+1:])), ""))
			if rest == "" || strings.HasPrefix(rest, "'") {
				return i
			}
		}
	}
	return -1
}

// lineUnits is the text of the line a token is in, as UTF-16 units, which the
// token's offsets count in. It is empty for a line the object's source does
// not have.
func (o *object) lineUnits(t token.Token) []uint16 { return o.unitsOf(t.Pos.Line-1, t.Pos.File) }

// unitsOf is the text of line i of the file with the given ID.
func (o *object) unitsOf(i, file int) []uint16 {
	if o.source == nil {
		return nil
	}
	return utf16.Encode([]rune(o.source.SourceLineAt(i, file).Text))
}

// jsSubstring is s.substring(from, to) of a JavaScript string: both ends are
// held to the string, and the lesser is the start.
func jsSubstring(s []uint16, from, to int) []uint16 {
	from, to = min(max(from, 0), len(s)), min(max(to, 0), len(s))
	if from > to {
		from, to = to, from
	}
	return s[from:to]
}
