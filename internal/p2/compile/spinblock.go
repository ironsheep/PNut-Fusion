package compile

import (
	"bytes"
	"slices"
	"strconv"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// unsetLabel is the address a block's labels hold before the block's first
// pass sets them: far enough that a branch to it takes the longest form.
const unsetLabel = 0x7FFFF

// Limits of the flow-control blocks.
const (
	ifLimit       = 256 // ELSEIF/ELSEIFNOTs of an IF
	caseLimit     = 256 // cases of a CASE
	caseFastLimit = 256 // cases of a CASE_FAST
)

// Slots of a REPEAT block's frame.
const (
	repeatNext = 0 // where NEXT goes
	repeatQuit = 1 // where QUIT goes
	repeatLoop = 2 // the top of the loop
)

// Slots of a CASE_FAST block's frame.
const (
	caseFastFinal  = 0 // the address after the block
	caseFastTable  = 1 // the image offset of the jump table
	caseFastSource = 2 // the cursor mark of the first case
	caseFastMin    = 3 // the lowest case value
	caseFastMax    = 4 // the highest case value
	caseFastAddrs  = 5 // the first of the cases' addresses
)

// labelFrame is one open flow-control block: its kind and its labels, the
// addresses its branches go to, which its passes settle.
type labelFrame struct {
	kind  spin2.ElementType
	slots []int
}

// blockStack is the flow-control blocks open around the statement being
// compiled, innermost last.
type blockStack struct{ frames []labelFrame }

func (b *blockStack) reset() { b.frames = b.frames[:0] }

// push opens a block of the given kind with n labels, all unset.
func (b *blockStack) push(kind spin2.ElementType, n int) {
	slots := make([]int, n)
	for i := range slots {
		slots[i] = unsetLabel
	}
	b.frames = append(b.frames, labelFrame{kind: kind, slots: slots})
}

func (b *blockStack) pop() {
	if len(b.frames) > 0 {
		b.frames = b.frames[:len(b.frames)-1]
	}
}

// top is the index of the innermost block, -1 with none open.
func (b *blockStack) top() int { return len(b.frames) - 1 }

func (b *blockStack) setKind(kind spin2.ElementType) {
	if len(b.frames) > 0 {
		b.frames[len(b.frames)-1].kind = kind
	}
}

// writeHere sets label i of the innermost block.
func (b *blockStack) writeHere(i, v int) {
	if len(b.frames) > 0 {
		b.frames[len(b.frames)-1].slots[i] = v
	}
}

// read is label i of the innermost block.
func (b *blockStack) read(i int) int { return b.readAt(b.top(), i) }

// readAt is label i of the block at level.
func (b *blockStack) readAt(level, i int) int {
	if level < 0 || level >= len(b.frames) || i >= len(b.frames[level].slots) {
		return 0
	}
	return b.frames[level].slots[i]
}

func (b *blockStack) kindAt(level int) spin2.ElementType {
	if level < 0 || level >= len(b.frames) {
		return spin2.TypeUndefined
	}
	return b.frames[level].kind
}

// kinds is the kinds of the open blocks, outermost first, as one string.
func (b *blockStack) kinds() string {
	var sb strings.Builder
	for i, f := range b.frames {
		if i > 0 {
			sb.WriteByte('.')
		}
		sb.WriteString(strconv.Itoa(int(f.kind)))
	}
	return sb.String()
}

// blockKind names the body a block compiles on each of its passes.
type blockBody uint8

const (
	blockLookBody blockBody = iota
	blockIf
	blockIfNot
	blockCase
	blockCaseFast
	blockRepeat
	blockRepeatCount
	blockRepeatCountVar
	blockRepeatPreWhileUntil
	blockRepeatVar
)

// blockLook names the LOOKUP/LOOKDOWN body, which is never memoised.
const blockLook = blockLookBody

// memoKey is what a block's compile depends on, besides the labels of the
// blocks around it that it reads: the same key and labels give the same
// bytes and leave the compile in the same state.
type memoKey struct {
	body       blockBody
	sub        int
	next       int
	offset     int
	scope      int
	line       int
	math       mathMode
	debugFirst bool
	debugDepth int
	hubMode    bool
	kinds      string
}

// memoLabel is a label of an enclosing block a memoised block read.
type memoLabel struct{ level, index, value int }

// memoEntry is a block's compile, kept to be replayed.
type memoEntry struct {
	labels     []memoLabel
	bytes      []byte
	brk        []BrkSite
	lines      linetable.Span
	forms      []langform.Placed
	next       int
	cur        token.Token
	scope      int
	line       int
	math       mathMode
	debugFirst bool
	debugDepth int
	hubMode    bool
	verified   bool
}

// memoFrame gathers the enclosing labels a block being compiled reads.
type memoFrame struct {
	level  int
	labels []memoLabel
}

func (f *memoFrame) note(level, index, value int) {
	for i := range f.labels {
		if f.labels[i].level == level && f.labels[i].index == index {
			f.labels[i].value = value
			return
		}
	}
	f.labels = append(f.labels, memoLabel{level, index, value})
}

// blockMemo holds the compiles of a method's blocks.
type blockMemo struct {
	entries map[memoKey][]*memoEntry
	frames  []*memoFrame
	// taint counts the inline PASM blocks compiled. Their labels change the
	// symbol tables, so a block that compiled one is not kept.
	taint int
	// passed counts the statements passed over after an error (restore). A
	// block that passed one over is not kept: only a compile that met no
	// error is replayed.
	passed int
	// verifying counts the blocks being compiled again to check a kept
	// compile. Within one, a block whose kept compile is already checked is
	// replayed, which keeps checking every replay from costing what the
	// memo saves.
	verifying int
}

func (m *blockMemo) clear() {
	m.entries = make(map[memoKey][]*memoEntry)
	m.frames = m.frames[:0]
}

// noteLabel records that the block at level's label index, of value v, was
// read: it is an input of every open block nested in that one.
func (o *object) noteLabel(level, index, v int) {
	for _, f := range o.memo.frames {
		if level < f.level {
			f.note(level, index, v)
		}
	}
}

// optimizeBlock compiles a flow-control block until its size settles,
// replaying a compile of the same block in the same state when it has one.
// A LOOKUP/LOOKDOWN, part of an expression, is never kept.
func (o *object) optimizeBlock(body blockBody, sub int) error {
	if body == blockLook {
		return o.compileUntilStable(body, sub)
	}
	c := o.cur
	key := memoKey{
		body: body, sub: sub, next: c.mark(), offset: o.image.offset(),
		scope: o.scopeColumn, line: c.lineColumn, math: o.math,
		debugFirst: o.debugFirst, debugDepth: o.debugDepth, hubMode: o.s.loc.hubMode,
		kinds: o.blocks.kinds(),
	}
	var known *memoEntry
	for _, e := range o.memo.entries[key] {
		if o.memoLabelsMatch(e) {
			known = e
			break
		}
	}
	if known != nil && (!o.s.verifyMemo || known.verified && o.memo.verifying > 0) {
		o.replayMemo(known)
		return nil
	}

	start := o.image.offset()
	taint, passed := o.memo.taint, o.memo.passed
	frame := &memoFrame{level: o.blocks.top()}
	o.memo.frames = append(o.memo.frames, frame)
	if known != nil {
		o.memo.verifying++
	}
	err := o.compileUntilStable(body, sub)
	if known != nil {
		o.memo.verifying--
	}
	o.memo.frames = o.memo.frames[:len(o.memo.frames)-1]
	if err != nil || o.memo.taint != taint || o.memo.passed != passed {
		return err
	}

	e := &memoEntry{
		labels:     frame.labels,
		bytes:      bytes.Clone(o.image.bytes()[start:]),
		brk:        o.image.brkFrom(start),
		lines:      o.image.linesSince(start),
		forms:      o.image.forms.Since(start),
		next:       c.mark(),
		cur:        c.cur,
		scope:      o.scopeColumn,
		line:       c.lineColumn,
		math:       o.math,
		debugFirst: o.debugFirst,
		debugDepth: o.debugDepth,
		hubMode:    o.s.loc.hubMode,
		verified:   !o.s.verifyMemo,
	}
	if known != nil {
		if !sameCompile(known, e) {
			return errtext.InternalOptimizeBlockReplay
		}
		known.verified = true
		if r := o.s.opts.VerifyReplays; r != nil {
			r.checked.Add(1)
		}
		return nil
	}
	o.memo.entries[key] = append(o.memo.entries[key], e)
	if o.s.kept != nil {
		o.s.kept(e)
	}
	return nil
}

func (o *object) memoLabelsMatch(e *memoEntry) bool {
	for _, l := range e.labels {
		if o.blocks.readAt(l.level, l.index) != l.value {
			return false
		}
	}
	return true
}

// replayMemo puts a kept compile in place of compiling the block again. Its
// line records are kept relative to the block's start, and are recorded
// again at the offset it is replayed at. Its forms keep their places, since a
// block is replayed only at the offset it was compiled at.
func (o *object) replayMemo(e *memoEntry) {
	for _, l := range e.labels {
		o.noteLabel(l.level, l.index, l.value)
	}
	o.image.replayLines(e.lines, o.image.offset())
	o.image.forms.Replay(e.forms)
	o.image.putAll(e.bytes)
	for _, s := range e.brk {
		o.image.addBrk(s)
	}
	c := o.cur
	c.reset(e.next)
	c.cur = e.cur
	c.lineColumn = e.line
	o.scopeColumn = e.scope
	o.math = e.math
	o.debugFirst = e.debugFirst
	o.debugDepth = e.debugDepth
	o.s.loc.hubMode = e.hubMode
}

// sameCompile reports whether a kept compile is what compiling the block
// again gave.
func sameCompile(a, b *memoEntry) bool {
	if len(a.labels) != len(b.labels) {
		return false
	}
	for i := range a.labels {
		if a.labels[i] != b.labels[i] {
			return false
		}
	}
	return bytes.Equal(a.bytes, b.bytes) && slices.Equal(a.brk, b.brk) && a.lines.Equal(b.lines) &&
		slices.Equal(a.forms, b.forms) && a.next == b.next && a.cur == b.cur &&
		a.scope == b.scope && a.line == b.line && a.math == b.math &&
		a.debugFirst == b.debugFirst && a.debugDepth == b.debugDepth && a.hubMode == b.hubMode
}

// compileUntilStable compiles a block's body pass after pass, from the same
// place, until a pass ends at the offset the one before it ended at: the
// labels the passes set have then settled.
func (o *object) compileUntilStable(body blockBody, sub int) error {
	c := o.cur
	o.s.blockCompiles++
	mark, at := c.mark(), o.image.offset()
	last := 0
	postWhileUntil := false
	for {
		c.reset(mark)
		o.image.setOffset(at)
		var err error
		switch body {
		case blockLook:
			err = o.blockLook(sub)
		case blockIf:
			err = o.blockIfNot(spin2.BcJz)
		case blockIfNot:
			err = o.blockIfNot(spin2.BcJnz)
		case blockCase:
			err = o.blockCase()
		case blockCaseFast:
			err = o.blockCaseFast()
		case blockRepeat:
			postWhileUntil, err = o.blockRepeat(postWhileUntil)
		case blockRepeatCount:
			err = o.blockRepeatCount()
		case blockRepeatCountVar:
			err = o.blockRepeatCountVar()
		case blockRepeatPreWhileUntil:
			err = o.blockRepeatPreWhileUntil(spin2.ByteCode(sub))
		case blockRepeatVar:
			err = o.blockRepeatVar()
		}
		if err != nil {
			return err
		}
		done := last == o.image.offset()
		last = o.image.offset()
		if done {
			return nil
		}
	}
}

// compileBlockAddress writes label i of the innermost block as a constant,
// in the shortest form for its value.
func (o *object) compileBlockAddress(i int) {
	a := uint32(o.blocks.read(i))
	start := o.image.offset() + 1 // past the bytecode
	switch {
	case a > 0xFFFF:
		o.emit(spin2.BcConRflong)
		o.image.putAll([]byte{byte(a), byte(a >> 8), byte(a >> 16), byte(a >> 24)})
	case a > 0xFF:
		o.emit(spin2.BcConRfword)
		o.image.putAll([]byte{byte(a), byte(a >> 8)})
	default:
		o.emit(spin2.BcConRfbyte)
		o.image.put(byte(a))
	}
	o.image.emitted(formKey(langform.Literal, symbols.BlockAddress, langform.ByteCounts[o.image.offset()-start]))
}

// compileBlockBranch writes a branch to label i of the innermost block.
func (o *object) compileBlockBranch(i int, bc spin2.ByteCode) {
	o.compileBranch(bc, o.blocks.read(i))
}

// compileBranch writes a branch to the image offset addr, relative to the
// end of the branch's bytecode.
func (o *object) compileBranch(bc spin2.ByteCode, addr int) {
	o.emit(bc)
	start := o.image.offset()
	o.emitRfvars(uint32(addr - start))
	o.image.emitted(formKey(langform.Literal, symbols.BranchDistance, langform.ByteCounts[o.image.offset()-start]))
}

// emittedStatement records a form of the statement whose keyword is name, at the
// last byte written.
func (o *object) emittedStatement(name, form string) {
	o.image.emitted(formKey(langform.Keyword, name, form))
}

// here sets label i of the innermost block to the current offset.
func (o *object) here(i int) { o.blocks.writeHere(i, o.image.offset()) }

// compileBlock compiles the statements of a block: the lines indented past
// column col. Each statement is a line of the line table, which the lines of
// the block it opens nest in.
func (o *object) compileBlock(col int) error {
	c := o.cur
	o.scopeColumn = col
	defer func() { o.scopeColumn = col }()
	for {
		first := c.mark()
		o.addrUsed = false
		t, err := o.getObj()
		if err == nil && o.unknownMember {
			// The member is reported already, where it was first met.
			err = unknownValue
		}
		if err != nil {
			// The line starts with a child object's member that the child
			// does not have, and is passed over as a statement that failed,
			// whatever block its indent puts it in: without the line, the
			// line after it is read by this block first.
			at := o.markStatement()
			at.next = first
			if err := o.passStatement(at, c.toks[first], err); err != nil {
				return err
			}
			continue
		}
		switch t.Type {
		case spin2.TypeEndFile:
			o.scopeColumn = col
			return nil
		case spin2.TypeEnd:
			continue
		case spin2.TypeBlock:
			c.back()
			o.scopeColumn = col
			return nil
		}
		c.column()
		if c.lineColumn <= col {
			c.back()
			o.scopeColumn = col
			return nil
		}
		o.image.beginLine(t.Pos)
		at := o.markStatement()
		switch t.Type {
		case spin2.TypeIf, spin2.TypeIfnot:
			err = o.cbIf()
		case spin2.TypeCase:
			err = o.cbCase()
		case spin2.TypeCaseFast:
			err = o.cbCaseFast()
		case spin2.TypeRepeat:
			err = o.cbRepeat()
		default:
			if err = o.compileInstruction(); err == nil {
				err = o.cur.expect(spin2.TypeEnd, errtext.ExpectedEndOfLine)
			}
			if err == nil {
				o.recordStatement(first, at.offset)
			}
		}
		if err != nil {
			err = o.passStatement(at, t, err)
		}
		o.image.endLine()
		if err != nil {
			return err
		}
	}
}

// statementStart is the state of the compile where a statement of a method
// begins, which a statement that fails is passed over from: the cursor's mark
// after its first token, and what the statement can change that a blank line
// in its place would not.
type statementStart struct {
	next, offset int
	// lines is the number of lines open in the image's line table.
	lines int
	// records is the DEBUG table's length, and injects the number of its
	// records the compile has noted for the cache.
	records, injects int
	debugFirst       bool
	debugDepth       int
	scope            int
	// asmLocal, loc and listed are what an inline block moves: the count
	// of local-label scopes, the location counter, and the names the
	// listing shows.
	asmLocal int
	loc      location
	listed   int
}

// markStatement is where the statement whose first token the cursor has just
// read begins.
func (o *object) markStatement() statementStart {
	return statementStart{
		next: o.cur.mark(), offset: o.image.offset(), lines: o.image.openLines(),
		records: o.s.debug.Len(), injects: len(o.s.injects),
		debugFirst: o.debugFirst, debugDepth: o.debugDepth, scope: o.scopeColumn,
		asmLocal: o.asmLocal, loc: o.s.loc, listed: len(o.listingLocal),
	}
}

// passStatement reports err, the error of the statement that began at at
// with the token t, to the compile's errors, and returns the error the
// compile ends with, if it ends there. When it goes on, the statement is
// passed over as if its lines were blank: what it compiled is taken back, and
// the cursor is left at the end of its last line, from which its block goes
// on with the next line, or ends there as the next line's indent says.
//
// A statement's lines are its own line; for IF, IFNOT, CASE, CASE_FAST and
// REPEAT, every line of the block it opens (constructEnd); for an inline ORG
// or ORGH block, its lines to its END (inlineSpanEnd); and for a DEBUG
// statement, the lines its backtick string runs on to.
func (o *object) passStatement(at statementStart, t token.Token, err error) error {
	toks := o.cur.toks
	// An error that depends on an address a failed DAT line left unknown is not
	// the source's, nor is one of a statement that uses a name whose
	// definition failed.
	err = o.cur.at(err)
	failedUse := o.failedUse(at.next-1, lineEnd(toks, max(at.next, o.cur.mark()-1)), -1)
	if !dependsOnAddress(err, false, o.addrUsed) && !failedUse {
		if end := o.s.errs.Add(err); end != nil {
			return end
		}
	}
	var resume int
	switch t.Type {
	case spin2.TypeIf, spin2.TypeIfnot, spin2.TypeCase, spin2.TypeCaseFast, spin2.TypeRepeat:
		resume = constructEnd(toks, at.next, t.Pos.Col, t.Type)
	case spin2.TypeDebug:
		resume = lineEnd(toks, max(at.next, o.debugEnd))
	default:
		if d := spin2.Directive(t.Value); t.Type == spin2.TypeAsmDir && (d == spin2.DirOrg || d == spin2.DirOrgh) {
			resume = inlineSpanEnd(toks, at.next)
		} else {
			resume = lineEnd(toks, at.next)
		}
	}
	o.rec.passedOver(toks[max(at.next-1, 0):resume])
	o.restore(at)
	o.cur.reset(resume)
	return nil
}

// restore puts back the state of the compile that a statement which began at
// at changed, as if it had not been compiled, and notes that a statement was
// passed over: no block around it is kept.
func (o *object) restore(at statementStart) {
	o.image.setOffset(at.offset)
	o.image.unwindLines(at.lines)
	o.s.debug.Truncate(at.records)
	o.s.injects = o.s.injects[:at.injects]
	o.record.Clear()
	o.debugFirst, o.debugDepth = at.debugFirst, at.debugDepth
	o.scopeColumn = at.scope
	o.asmLocal, o.s.loc = at.asmLocal, at.loc
	o.listingLocal = o.listingLocal[:at.listed]
	if o.dat != nil {
		// An inline block failed: its labels go, as they go after it.
		o.dat = nil
		o.inline = symbols.NewTable[symbol](&o.s.seq)
	}
	o.memo.passed++
}

// lineEnd is the index of the end of the line toks[i] is on: its TypeEnd, or
// the TypeEndFile.
func lineEnd(toks []token.Token, i int) int {
	for t := toks[i].Type; t != spin2.TypeEnd && t != spin2.TypeEndFile; t = toks[i].Type {
		i++
	}
	return i
}

// constructEnd is the end of the last line of the flow-control construct of
// kind typ whose first token, in column col, is just before toks[next], as
// its block reads it: lines indented past col, and, at col, the ELSEIF,
// ELSEIFNOT and ELSE lines of an IF or IFNOT and their blocks, up to and with
// an ELSE's, and the WHILE or UNTIL line after a REPEAT that has nothing after
// its keyword. A block designator, or the end of the file, ends it.
func constructEnd(toks []token.Token, next, col int, typ spin2.ElementType) int {
	isIf := typ == spin2.TypeIf || typ == spin2.TypeIfnot
	plainRepeat := typ == spin2.TypeRepeat && toks[next].Type == spin2.TypeEnd
	end := lineEnd(toks, next)
	for toks[end].Type == spin2.TypeEnd {
		t := toks[end+1]
		switch {
		case t.Type == spin2.TypeEndFile || t.Type == spin2.TypeBlock:
			return end
		case t.Pos.Col > col:
			// a line of a block
		case t.Pos.Col < col:
			return end
		case isIf && (t.Type == spin2.TypeElseif || t.Type == spin2.TypeElseifnot):
		case isIf && t.Type == spin2.TypeElse:
			isIf = false // the last arm
		case plainRepeat && (t.Type == spin2.TypeWhile || t.Type == spin2.TypeUntil):
			return lineEnd(toks, end+1)
		default:
			return end
		}
		end = lineEnd(toks, end+1)
	}
	return end
}

// inlineSpanEnd is the end of the END line of the inline ORG or ORGH block
// whose first line ends at or after toks[next]: the first line after it that
// starts with END. A block with no END before the next block designator or
// the end of the file runs to the end of its method, and the end returned is
// that of the method's last line.
func inlineSpanEnd(toks []token.Token, next int) int {
	end := lineEnd(toks, next)
	for toks[end].Type == spin2.TypeEnd {
		switch toks[end+1].Type {
		case spin2.TypeAsmEnd:
			return lineEnd(toks, end+1)
		case spin2.TypeBlock, spin2.TypeEndFile:
			return end
		}
		end = lineEnd(toks, end+1)
	}
	return end
}

// skipBlock reads a block and writes nothing for it.
func (o *object) skipBlock() error {
	at := o.image.offset()
	err := o.compileBlock(o.scopeColumn)
	o.image.setOffset(at)
	return err
}

// skipRange reads a value or range and writes nothing for it.
func (o *object) skipRange() error {
	at := o.image.offset()
	_, err := o.compileRange()
	o.image.setOffset(at)
	return err
}

func (o *object) cbIf() error {
	body := blockIf
	if o.cur.cur.Type == spin2.TypeIfnot {
		body = blockIfNot
	}
	o.scopeColumn = o.cur.lineColumn
	o.blocks.push(spin2.TypeIf, ifLimit+16)
	err := o.optimizeBlock(body, 0)
	o.blocks.pop()
	return err
}

// blockIfNot is the body of an IF or IFNOT and its ELSEIFs and ELSE: each
// condition branches past its block with bc, and each block but the last
// jumps to the end. The jump and the condition after it are the ELSEIF's or
// ELSE's line.
func (o *object) blockIfNot(bc spin2.ByteCode) error {
	c := o.cur
	name := "IF"
	if bc == spin2.BcJnz {
		name = "IFNOT"
	}
	slot := 1
	elseIfOpen, hasElse := false, false
	for {
		line := c.mark() - 1
		if err := o.compileExpression(); err != nil {
			return err
		}
		if err := c.expect(spin2.TypeEnd, errtext.ExpectedEndOfLine); err != nil {
			return err
		}
		o.compileBlockBranch(slot, bc)
		o.recordNames(line, c.mark())
		if elseIfOpen {
			o.image.endLine()
		}
		if err := o.compileBlock(o.scopeColumn); err != nil {
			return err
		}
		t := c.get()
		if t.Type == spin2.TypeEndFile {
			break
		}
		c.column()
		if c.lineColumn < o.scopeColumn {
			c.back()
			break
		}
		elseIf := t.Type == spin2.TypeElseif || t.Type == spin2.TypeElseifnot
		if !elseIf && t.Type != spin2.TypeElse {
			c.back()
			break
		}
		if elseIf {
			bc = spin2.BcJz
			if t.Type == spin2.TypeElseifnot {
				bc = spin2.BcJnz
			}
		}
		o.image.beginLine(t.Pos)
		o.compileBlockBranch(0, spin2.BcJmp)
		o.here(slot)
		slot++
		if !elseIf {
			if err := c.expect(spin2.TypeEnd, errtext.ExpectedEndOfLine); err != nil {
				return err
			}
			o.recordNames(c.mark()-2, c.mark())
			o.image.endLine()
			if err := o.compileBlock(o.scopeColumn); err != nil {
				return err
			}
			hasElse = true
			break
		}
		elseIfOpen = true
		if slot == ifLimit+2 {
			return errtext.ElseIfLimit
		}
	}
	o.emittedStatement(name, symbols.IfForm(elseIfOpen, hasElse))
	o.here(slot)
	o.here(0)
	return nil
}

func (o *object) cbCase() error {
	o.scopeColumn = o.cur.lineColumn
	o.blocks.push(spin2.TypeCase, caseLimit+1)
	err := o.optimizeBlock(blockCase, 0)
	o.blocks.pop()
	return err
}

// blockCase is the body of a CASE: the address after it and the target,
// then the cases' values, each branching to its block, OTHER's block, and
// the blocks. A case's values and the CASE_DONE after its block are its
// line's; the CASE_DONE after OTHER's block is OTHER's line's.
func (o *object) blockCase() error {
	c := o.cur
	line := c.mark() - 1
	o.compileBlockAddress(0)
	if err := o.compileExpression(); err != nil {
		return err
	}
	if err := c.expect(spin2.TypeEnd, errtext.ExpectedEndOfLine); err != nil {
		return err
	}
	o.recordNames(line, c.mark())
	first := c.mark()
	count := 0
	other := false
	otherMark := 0
	for {
		t := c.get()
		if t.Type == spin2.TypeEndFile {
			break
		}
		isOther := t.Type == spin2.TypeOther
		c.column()
		c.back()
		if c.lineColumn <= o.scopeColumn {
			break
		}
		saved := o.scopeColumn
		o.scopeColumn = c.lineColumn
		if other {
			c.get()
			return errtext.OtherLast470
		}
		if isOther {
			other = true
			c.get()
			otherMark = c.mark() - 1
		} else {
			if count++; count > caseLimit {
				c.get()
				return errtext.CaseLimit
			}
			o.image.beginLine(t.Pos)
			line = c.mark()
			for {
				isRange, err := o.compileRange()
				if err != nil {
					return err
				}
				bc, form := spin2.BcCaseValue, symbols.CaseValue
				if isRange {
					bc, form = spin2.BcCaseRange, symbols.CaseRange
				}
				o.compileBlockBranch(count, bc)
				o.emittedStatement("CASE", form)
				if !c.accept(spin2.TypeComma) {
					break
				}
				o.emittedStatement("CASE", symbols.CaseSeveral)
			}
		}
		if err := c.expect(spin2.TypeColon, errtext.ExpectedColon); err != nil {
			return err
		}
		if !isOther {
			o.recordNames(line, c.mark())
			o.image.endLine()
		}
		if err := o.skipBlock(); err != nil {
			return err
		}
		o.scopeColumn = saved
	}
	if count < 1 {
		return errtext.NoCases460
	}
	if other {
		c.reset(otherMark)
		c.get()
		o.image.beginLine(c.cur.Pos)
		c.column()
		if err := c.expect(spin2.TypeColon, errtext.ExpectedColon); err != nil {
			return err
		}
		saved := o.scopeColumn
		o.scopeColumn = c.lineColumn
		if err := o.compileBlock(o.scopeColumn); err != nil {
			return err
		}
		o.scopeColumn = saved
	}
	o.emit(spin2.BcCaseDone)
	if other {
		o.emittedStatement("CASE", symbols.CaseOther)
		o.recordNames(otherMark, otherMark+1)
		o.image.endLine()
	}
	c.reset(first)
	count = 0
	for {
		t := c.get()
		if t.Type == spin2.TypeEndFile {
			break
		}
		isOther := t.Type == spin2.TypeOther
		c.column()
		c.back()
		if c.lineColumn <= o.scopeColumn {
			break
		}
		saved := o.scopeColumn
		o.scopeColumn = c.lineColumn
		if isOther {
			c.get()
			if err := c.expect(spin2.TypeColon, errtext.ExpectedColon); err != nil {
				return err
			}
			if err := o.skipBlock(); err != nil {
				return err
			}
		} else {
			o.image.beginLine(t.Pos)
			for {
				if err := o.skipRange(); err != nil {
					return err
				}
				if !c.accept(spin2.TypeComma) {
					break
				}
			}
			if err := c.expect(spin2.TypeColon, errtext.ExpectedColon); err != nil {
				return err
			}
			count++
			o.here(count)
			if err := o.compileBlock(o.scopeColumn); err != nil {
				return err
			}
			o.emit(spin2.BcCaseDone)
			o.image.endLine()
		}
		o.scopeColumn = saved
	}
	o.here(0)
	return nil
}

func (o *object) cbCaseFast() error {
	o.scopeColumn = o.cur.lineColumn
	o.blocks.push(spin2.TypeCaseFast, caseFastLimit+6+1)
	err := o.optimizeBlock(blockCaseFast, 0)
	o.blocks.pop()
	return err
}

// blockCaseFast is the body of a CASE_FAST: the address after it and the
// target, a jump table indexed by the target less the lowest case value,
// and the cases' blocks. The CASE_FAST_DONE after a case's block, OTHER's
// included, is the case's line's.
func (o *object) blockCaseFast() error {
	c := o.cur
	b := &o.blocks
	line := c.mark() - 1
	o.compileBlockAddress(caseFastFinal)
	if err := o.compileExpression(); err != nil {
		return err
	}
	if err := c.expect(spin2.TypeEnd, errtext.ExpectedEndOfLine); err != nil {
		return err
	}
	o.emit(spin2.BcCaseFastInit)
	o.image.putAll(make([]byte, 6)) // the lowest value, a long, and the span, a word
	o.recordNames(line, c.mark())
	o.here(caseFastTable)
	b.writeHere(caseFastSource, c.mark())
	b.writeHere(caseFastMin, 0x7FFFFFFF)
	b.writeHere(caseFastMax, -0x80000000)

	count := 0
	other := false
	for {
		t := c.get()
		if t.Type == spin2.TypeEndFile {
			break
		}
		isOther := t.Type == spin2.TypeOther
		c.column()
		c.back()
		if c.lineColumn <= o.scopeColumn {
			break
		}
		if other {
			c.get()
			return errtext.OtherLast471
		}
		saved := o.scopeColumn
		o.scopeColumn = c.lineColumn
		if isOther {
			other = true
			c.get()
		} else {
			if count++; count > caseFastLimit {
				c.get()
				return errtext.CaseFastLimit
			}
			for {
				lo, hi, err := o.getRange()
				if err != nil {
					return err
				}
				if err := o.updateMinMax(lo); err != nil {
					return err
				}
				if err := o.updateMinMax(hi); err != nil {
					return err
				}
				if !c.accept(spin2.TypeComma) {
					break
				}
			}
		}
		if err := c.expect(spin2.TypeColon, errtext.ExpectedColon); err != nil {
			return err
		}
		if err := o.skipBlock(); err != nil {
			return err
		}
		o.scopeColumn = saved
	}
	if count < 1 {
		return errtext.NoCases461
	}
	table := b.read(caseFastTable)
	low, high := b.read(caseFastMin), b.read(caseFastMax)
	o.image.replaceLong(table-6, uint32(low))
	span := high - low + 1
	o.image.replaceWord(table-2, uint16(span))
	otherIndex := count
	for i := 0; i <= span; i++ {
		o.image.putAll([]byte{byte(otherIndex), byte(otherIndex >> 8)})
	}
	c.reset(b.read(caseFastSource))
	count = 0
	for {
		t := c.get()
		if t.Type == spin2.TypeEndFile {
			break
		}
		isOther := t.Type == spin2.TypeOther
		c.column()
		c.back()
		if c.lineColumn <= o.scopeColumn {
			break
		}
		saved := o.scopeColumn
		o.scopeColumn = c.lineColumn
		o.image.beginLine(t.Pos)
		line = c.mark()
		if isOther {
			c.get()
			o.emittedStatement("CASE_FAST", symbols.CaseOther)
		} else {
			for {
				lo, hi, err := o.getRange()
				if err != nil {
					return err
				}
				at := b.read(caseFastTable) + (lo-b.read(caseFastMin))<<1
				for n := hi - lo + 1; n > 0; n-- {
					if int(o.image.readWord(at)) != otherIndex&0xFFFF {
						return errtext.CaseFastNotUnique
					}
					o.image.replaceWord(at, uint16(count))
					at += 2
				}
				if !c.accept(spin2.TypeComma) {
					break
				}
				o.emittedStatement("CASE_FAST", symbols.CaseSeveral)
			}
		}
		if err := c.expect(spin2.TypeColon, errtext.ExpectedColon); err != nil {
			return err
		}
		colon := c.mark()
		o.here(caseFastAddrs + count)
		if err := o.compileBlock(o.scopeColumn); err != nil {
			return err
		}
		count++
		o.here(caseFastAddrs + count)
		if o.image.offset()-b.read(caseFastTable) > 0xFFFF {
			c.get()
			return errtext.CaseFastTooBig
		}
		o.emit(spin2.BcCaseFastDone)
		o.recordNames(line, colon)
		o.image.endLine()
		o.scopeColumn = saved
	}
	o.here(caseFastFinal)
	base := b.read(caseFastTable)
	at := base
	for n := int(o.image.readWord(base-2)) + 1; n > 0; n-- {
		index := int(o.image.readWord(at))
		o.image.replaceWord(at, uint16(b.read(caseFastAddrs+index)-base))
		at += 2
	}
	return nil
}

// getRange reads a case value or range of a CASE_FAST, low first.
func (o *object) getRange() (int, int, error) {
	v, err := o.getValue(exprInt, resolveMust)
	if err != nil {
		return 0, 0, err
	}
	if !v.resolved {
		// The table of cases is laid out by their values.
		return 0, 0, unknownValue
	}
	lo := int(int32(v.v))
	hi := lo
	form := symbols.CaseValue
	if o.cur.accept(spin2.TypeDotdot) {
		form = symbols.CaseRange
		v, err := o.getValue(exprInt, resolveMust)
		if err != nil {
			return 0, 0, err
		}
		if !v.resolved {
			return 0, 0, unknownValue
		}
		hi = int(int32(v.v))
		if lo > hi {
			lo, hi = hi, lo
			form = symbols.CaseReversed
		}
	}
	o.emittedStatement("CASE_FAST", form)
	return lo, hi, nil
}

// updateMinMax widens the CASE_FAST's value range to v; it may span 256.
func (o *object) updateMinMax(v int) error {
	b := &o.blocks
	if v < b.read(caseFastMin) {
		b.writeHere(caseFastMin, v)
	}
	if v > b.read(caseFastMax) {
		b.writeHere(caseFastMax, v)
	}
	if b.read(caseFastMax)-b.read(caseFastMin) > 255 {
		return errtext.CaseFastSpan
	}
	return nil
}

func (o *object) cbRepeat() error {
	c := o.cur
	o.scopeColumn = c.lineColumn
	o.blocks.push(spin2.TypeRepeat, 3)
	defer o.blocks.pop()
	switch c.get().Type {
	case spin2.TypeEnd:
		return o.optimizeBlock(blockRepeat, 0)
	case spin2.TypeWhile:
		return o.optimizeBlock(blockRepeatPreWhileUntil, int(spin2.BcJz))
	case spin2.TypeUntil:
		return o.optimizeBlock(blockRepeatPreWhileUntil, int(spin2.BcJnz))
	}
	c.back()
	mark := c.mark()
	if err := o.skipExpression(); err != nil {
		return err
	}
	t := c.get()
	c.reset(mark)
	switch t.Type {
	case spin2.TypeEnd:
		o.blocks.setKind(spin2.TypeRepeatCount)
		start := o.image.offset()
		err := o.optimizeBlock(blockRepeatCount, 0)
		if err == nil && o.image.offset() == start {
			// The block wrote nothing, so a kept compile of it has no forms.
			o.emittedStatement("REPEAT", symbols.RepeatZero)
		}
		return err
	case spin2.TypeWith:
		o.blocks.setKind(spin2.TypeRepeatCountVar)
		return o.optimizeBlock(blockRepeatCountVar, 0)
	}
	o.blocks.setKind(spin2.TypeRepeatVar)
	return o.optimizeBlock(blockRepeatVar, 0)
}

// blockRepeat is the body of a plain REPEAT, which may end with a WHILE or
// UNTIL line. A pass after one that found it keeps NEXT at the condition,
// which, with its branch back, is that line's.
func (o *object) blockRepeat(postWhileUntil bool) (bool, error) {
	c := o.cur
	first := c.mark()
	o.here(repeatLoop)
	if !postWhileUntil {
		o.here(repeatNext)
	}
	if err := o.compileBlock(o.scopeColumn); err != nil {
		return postWhileUntil, err
	}
	t := c.get()
	c.column()
	switch {
	case t.Type == spin2.TypeEndFile:
	case c.lineColumn < o.scopeColumn:
		c.back()
	case t.Type == spin2.TypeWhile || t.Type == spin2.TypeUntil:
		postWhileUntil = true
		last := c.mark() - 1
		o.here(repeatNext)
		o.image.beginLine(t.Pos)
		if err := o.compileExpression(); err != nil {
			return postWhileUntil, err
		}
		if err := c.expect(spin2.TypeEnd, errtext.ExpectedEndOfLine); err != nil {
			return postWhileUntil, err
		}
		bc, form := spin2.BcJnz, symbols.RepeatThenWhile
		if t.Type == spin2.TypeUntil {
			bc, form = spin2.BcJz, symbols.RepeatThenUntil
		}
		o.compileBlockBranch(repeatLoop, bc)
		o.emittedStatement("REPEAT", form)
		o.recordNames(first-2, first)
		o.recordNames(last, c.mark())
		o.image.endLine()
		o.here(repeatQuit)
		return postWhileUntil, nil
	default:
		c.back()
	}
	o.compileBlockBranch(repeatLoop, spin2.BcJmp)
	o.emittedStatement("REPEAT", symbols.RepeatForever)
	o.recordNames(first-2, first)
	o.here(repeatQuit)
	return postWhileUntil, nil
}

// blockRepeatCount is the body of REPEAT count.
func (o *object) blockRepeatCount() error {
	c := o.cur
	line := c.mark() - 1
	v, ok, err := o.compileExpressionCheckCon()
	if err != nil {
		return err
	}
	if err := c.expect(spin2.TypeEnd, errtext.ExpectedEndOfLine); err != nil {
		return err
	}
	if ok && v == 0 {
		return o.skipBlock()
	}
	form := symbols.RepeatRunTime
	if ok {
		o.compileConstant(v)
		form = symbols.RepeatConstant
	} else {
		o.compileBlockBranch(repeatQuit, spin2.BcTjz)
	}
	o.emittedStatement("REPEAT", form)
	o.recordNames(line, c.mark())
	o.here(repeatLoop)
	if err := o.compileBlock(o.scopeColumn); err != nil {
		return err
	}
	o.here(repeatNext)
	o.compileBlockBranch(repeatLoop, spin2.BcDjnz)
	o.here(repeatQuit)
	return nil
}

// blockRepeatCountVar is the body of REPEAT count WITH variable.
func (o *object) blockRepeatCountVar() error {
	c := o.cur
	line := c.mark() - 1
	o.compileBlockAddress(repeatLoop)
	if err := o.compileExpression(); err != nil {
		return err
	}
	if err := c.expect(spin2.TypeWith, errtext.ExpectedWith); err != nil {
		return err
	}
	v, err := o.getVariable()
	if err != nil {
		return err
	}
	if err := c.expect(spin2.TypeEnd, errtext.ExpectedEndOfLine); err != nil {
		return err
	}
	if err := o.compileVarAssign(v, spin2.BcRepeatVarInitN); err != nil {
		return err
	}
	o.emittedStatement("REPEAT", symbols.RepeatWith)
	o.recordNames(line, c.mark())
	o.here(repeatLoop)
	if err := o.compileBlock(o.scopeColumn); err != nil {
		return err
	}
	o.here(repeatNext)
	if err := o.compileVarAssign(v, spin2.BcRepeatVarLoop); err != nil {
		return err
	}
	o.here(repeatQuit)
	return nil
}

// blockRepeatPreWhileUntil is the body of REPEAT WHILE or REPEAT UNTIL.
func (o *object) blockRepeatPreWhileUntil(bc spin2.ByteCode) error {
	c := o.cur
	line := c.mark() - 2
	o.here(repeatNext)
	if err := o.compileExpression(); err != nil {
		return err
	}
	if err := c.expect(spin2.TypeEnd, errtext.ExpectedEndOfLine); err != nil {
		return err
	}
	o.compileBlockBranch(repeatQuit, bc)
	form := symbols.RepeatWhile
	if bc == spin2.BcJnz {
		form = symbols.RepeatUntil
	}
	o.emittedStatement("REPEAT", form)
	o.recordNames(line, c.mark())
	if err := o.compileBlock(o.scopeColumn); err != nil {
		return err
	}
	o.compileBlockBranch(repeatNext, spin2.BcJmp)
	o.here(repeatQuit)
	return nil
}

// blockRepeatVar is the body of REPEAT variable FROM a TO b {STEP c}: the
// TO, the STEP and then the FROM expressions are compiled, in that order.
func (o *object) blockRepeatVar() error {
	c := o.cur
	line := c.mark() - 1
	o.compileBlockAddress(repeatLoop)
	v, err := o.getVariable()
	if err != nil {
		return err
	}
	if err := c.expect(spin2.TypeFrom, errtext.ExpectedFrom); err != nil {
		return err
	}
	from := c.mark()
	if err := o.skipExpression(); err != nil {
		return err
	}
	if err := c.expect(spin2.TypeTo, errtext.ExpectedTo); err != nil {
		return err
	}
	if err := o.compileExpression(); err != nil {
		return err
	}
	bc, form := spin2.BcRepeatVarInit1, symbols.RepeatFrom
	switch c.get().Type {
	case spin2.TypeStep:
		bc, form = spin2.BcRepeatVarInit, symbols.RepeatStep
		if err := o.compileExpression(); err != nil {
			return err
		}
		if err := c.expect(spin2.TypeEnd, errtext.ExpectedEndOfLine); err != nil {
			return err
		}
	case spin2.TypeEnd:
	default:
		return errtext.ExpectedStepOrEnd
	}
	if err := o.compileOutOfSequenceExpression(from); err != nil {
		return err
	}
	if err := o.compileVarAssign(v, bc); err != nil {
		return err
	}
	o.emittedStatement("REPEAT", form)
	o.recordNames(line, c.mark())
	o.here(repeatLoop)
	if err := o.compileBlock(o.scopeColumn); err != nil {
		return err
	}
	o.here(repeatNext)
	if err := o.compileVarAssign(v, spin2.BcRepeatVarLoop); err != nil {
		return err
	}
	o.here(repeatQuit)
	return nil
}
