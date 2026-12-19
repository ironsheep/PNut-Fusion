// Package expr resolves the constant expressions of a Spin1 object, and
// compiles its CON blocks.
//
// A constant is an integer, an int32, or a float, the bits of a float32, and an
// expression is one or the other: the first constant in it decides, and a
// constant of the other kind is an error (OpenSpin d1991aa
// ExpressionResolver.cpp:284-317). The resolver is the one place the compiler
// evaluates such an expression: CON values, the operands of DAT, the sizes of
// arrays, enumeration steps and the arguments of directives all come from it.
// Only a few results depend on more than the rules of the language, and each
// has one definition: see the functions of fold.go.
//
// The resolver reads its tokens from a token.Cursor, and finds the names among
// the symbols of a symbols.Table as it reads them, so a name defined while the
// resolver runs, as a constant is, is found by the next expression. A name no
// table has is undefined: an error when the expression must resolve, and
// otherwise a value of 0 that the caller does not keep, so that a constant may
// be used before its definition on the first of a CON block's two passes.
package expr

import (
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/pfloat"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// maxValues is the most values an expression holds at once, while the
// operands of its operators are read. A seventeenth is an error.
const maxValues = 16

// maxOperators is the most operators an expression holds at once, each waiting
// for its operand to be read: a unary operator, and a binary one once its left
// operand is read. Parentheses and the arguments of FLOAT, ROUND and TRUNC add
// to the operators of the expression around them. The thirty-third is refused
// as too complex, so a long run of unary operators that Parallax's compiler
// refuses is refused here too.
const maxOperators = 32

// mode is the kind of the expression being resolved.
type mode uint8

const (
	uncommitted mode = iota // no constant has been read
	integer
	float
)

// Options say how one expression is resolved.
type Options struct {
	// MustResolve makes an undefined name an error. Without it the name is
	// accepted, and Result.Undefined says one was seen.
	MustResolve bool
	// Integer starts the expression in integer mode. Otherwise its first
	// constant decides.
	Integer bool
	// Operand, when not nil, resolves the operand of a DAT instruction or
	// directive, where a register, "$", a DAT label and "@" are allowed.
	Operand *Operand
	// Pending is an error a step before the expression set without failing,
	// which the expression starts with, as OpenSpin's resolver reads its
	// error from a flag that nothing clears (OpenSpin d1991aa
	// ExpressionResolver.cpp:52-75). Each level of the expression tests the
	// flag only once its first term is read, and then stops reading, so the
	// expression fails with Pending, blaming the last element read: its first
	// constant, past any unary operators before it. A "(" before it is closed
	// by an element the resolver requires, which, when it is not a ")",
	// replaces Pending with its own error (ExpressionResolver.cpp:97-111,
	// 154-219).
	Pending errtext.Error
	// Label, when set, is told of each DAT label the expression reads as a
	// term, tok being the label's element with its symbol: hub is set when
	// the term is the label's offset in the object's image, which "@label"
	// is, and so is a label in an expression that is not a DAT operand; it
	// is clear when the term is the label's address in the cog. It changes
	// nothing the expression resolves to.
	Label func(tok token.Token, hub bool)
	// Absent, when set, is told of each name an expression that must resolve
	// uses and the object does not have, and of each constant it asks of a
	// child that does not have it. The expression then goes on with the term
	// unknown, as an undefined name of an expression that need not resolve is,
	// when Absent says to; Result.Undefined says one was seen.
	Absent Absences
	// Forms, when set, is told of the forms of the language the value is made
	// of, once the expression has resolved: not one that need not resolve, nor
	// one with a term unknown. The slice is valid during the call.
	Forms func(keys []langform.Key)
	// Unnamed, when set, is told of each element the expression reads without
	// using what its name names, by the element's index among the tokens: a "+"
	// before a term, which is read past, and the name of a local label or of
	// another object's constant, which may be a built-in's or a constant's here.
	Unnamed func(at int)
}

// Absences is what a compile that goes on past errors does with what an
// expression uses and the object does not have. Each method is given the error
// the use is, and returns true when the compile goes on, with the term unknown:
// the cause is reported, or was reported before. It returns false when the
// compile ends at the error.
type Absences interface {
	// Name is told of a use of name, which no table has.
	Name(name string, err *token.Error) bool
	// Member is told of a use of the constant name of the child whose file
	// number is file, which the child does not have.
	Member(file int, name string, err *token.Error) bool
	// NoValue is told of a constant a CON pass defines no value for, because
	// its expression has none; a use of it is unknown.
	NoValue(name string)
	// Failed is told of an item of a CON block that fails with err. The item's
	// first element is the token at index at, and it ends at the token at index
	// end; names are the names it defines or may have hidden. It returns true
	// when the compile goes on past the item, which every later pass passes over.
	Failed(err *token.Error, at, end int, names []string) bool
	// Failure reports whether the item whose first element is the token at index
	// at failed, and the index of the token that ends it.
	Failure(at int) (end int, failed bool)
	// Gone reports whether name is known to have no value in any pass: its
	// definition failed, or it depends on a name whose definition failed.
	Gone(name string) bool
}

// Operand is what a DAT operand knows that a constant expression does not.
type Operand struct {
	// Org is the address in the cog "$" stands for, in bytes.
	Org int32
	// LocalCounter is the number of the DAT symbol the local labels, those
	// that start with ":", belong to.
	LocalCounter uint32
}

// Result is a resolved expression.
type Result struct {
	// Value is the value: an integer, or the bits of a float32 when Float is set.
	Value int32
	// Float is set for a float expression.
	Float bool
	// Undefined is set when a name in the expression was undefined. The value
	// of such an expression is not meaningful.
	Undefined bool
	// Gone is set when a name in the expression was undefined, and Options.Absent
	// knows it has no value in any pass.
	Gone bool
	// Start and End are the bytes of the expression, from its first element to
	// the end of its last, which an error a stage finds in the value blames
	// (OpenSpin d1991aa ExpressionResolver.cpp:66-82).
	Start, End int
}

// span is a run of bytes of the text.
type span struct{ start, end int }

// Resolver resolves expressions read from one cursor. A Resolver is not safe
// for concurrent use. After it returns an error the cursor is where the error
// was found, and the Resolver is not used further.
type Resolver struct {
	f    *token.File
	cur  *token.Cursor
	syms *symbols.Table

	// tok is the element read last, with its name looked up. at is the bytes
	// an error blames: those of tok, until a stage that restores them. err is
	// the text of the error, when there is one.
	tok token.Token
	at  span
	err errtext.Error
	// cause is the bytes the mistake is in, where they are not at
	// (token.Error.Cause).
	cause *token.Span
	// noTerm is the first element of the item being read that stood where an
	// expression needs a term and is none, as the end of the line is after an
	// operator. An expression that need not resolve reads it as a term not known,
	// and goes on.
	noTerm *token.Span

	// The expression being resolved.
	mode        mode
	mustResolve bool
	operand     *Operand
	label       func(tok token.Token, hub bool)
	absent      Absences
	undefined   bool
	gone        bool
	// skippable is set when the element read last is one the lexer went on past
	// (token.LexAll), which a step that reads past what it does not look at
	// reads over.
	skippable bool
	stack     [maxValues]int32
	depth     int // values in use
	pending   []symbols.Operator
	term      int32 // the constant just read
	// tooComplex is set when an operator found maxOperators waiting. The
	// error then stands at that operator: no element read after it replaces
	// it or moves it.
	tooComplex bool
	// tellForms is Options.Forms, and forms what it is to be told.
	tellForms func(keys []langform.Key)
	forms     []langform.Key
	// tellUnnamed is Options.Unnamed.
	tellUnnamed func(at int)
}

// NewResolver returns a Resolver that reads f's tokens from cur and looks
// names up in syms.
func NewResolver(f *token.File, cur *token.Cursor, syms *symbols.Table) *Resolver {
	return &Resolver{f: f, cur: cur, syms: syms}
}

// Resolve reads one expression from the cursor, and leaves the cursor after
// it, at the element that ended it. On an error it returns the text, and the
// element it blames.
func (r *Resolver) Resolve(o Options) (Result, *token.Error) {
	res, ok := r.resolve(o)
	if !ok {
		return Result{}, r.fail()
	}
	return res, nil
}

// resolve is Resolve, with the error left in the Resolver.
func (r *Resolver) resolve(o Options) (Result, bool) {
	r.mode = uncommitted
	if o.Integer {
		r.mode = integer
	}
	r.mustResolve = o.MustResolve
	r.operand = o.Operand
	r.label = o.Label
	r.absent = o.Absent
	r.undefined, r.gone = false, false
	r.depth = 0
	r.pending = r.pending[:0]
	r.tooComplex = false
	r.tellForms, r.forms = o.Forms, r.forms[:0]
	r.tellUnnamed = o.Unnamed
	r.err = o.Pending
	if r.syms.List().Refused() {
		// The listing the symbols print into is full, which OpenSpin notes in
		// the same flag, and with the same message.
		r.err = errtext.ListTooLarge
	}

	if _, ok := r.next(); !ok {
		return Result{}, false
	}
	start := r.at.start
	r.cur.Backup()
	r.expression()
	if r.err != "" {
		return Result{}, false
	}
	r.cur.Backup()
	if _, ok := r.next(); !ok {
		return Result{}, false
	}
	r.at.start = start
	if r.tellForms != nil && r.mustResolve && !r.undefined {
		r.tellForms(r.forms)
	}
	return Result{Value: r.slot(r.depth - 1), Float: r.mode == float, Undefined: r.undefined, Gone: r.gone, Start: r.at.start, End: r.at.end}, true
}

// BeginItem tells the Resolver that the expressions it resolves next are those
// of another item, a constant of a CON block or a line of a DAT block, for
// Explain.
func (r *Resolver) BeginItem() { r.noTerm = nil }

// Explain gives err, an error found in the item being read, the cause that an
// expression before it is missing a term, when one is: err is then what the
// compiler made of the elements after the gap, which for an item that ends its
// line unfinished are the next line's. It returns err.
func (r *Resolver) Explain(err *token.Error) *token.Error {
	if r.noTerm != nil && err.Cause == nil && err.Start >= r.noTerm.End {
		err.Cause, err.CauseMsg = r.noTerm, errtext.ExpectedTerm
	}
	return err
}

// fail returns the error that has been set, blaming the bytes at.
func (r *Resolver) fail() *token.Error {
	return r.Explain(&token.Error{Msg: r.err, Start: r.at.start, End: r.at.end, Pos: r.f.Position(r.at.start), Cause: r.cause})
}

// next reads the next element, with a name looked up among the symbols. It
// reports whether it is the end of the file, and false when it is in lexical
// error, which is then the error.
func (r *Resolver) next() (eof, ok bool) {
	tok, lexErr := r.cur.Next()
	if lexErr == nil && tok.Type == symbols.Undefined && tok.Name != "" {
		if e, found := r.syms.Find(tok.Name); found {
			tok.Entry = e
		}
	}
	r.tok = tok
	r.at = span{tok.Start, tok.End}
	r.skippable = lexErr != nil && lexErr.Lexical
	if lexErr != nil {
		r.err = lexErr.Msg
		return tok.EOF, false
	}
	return tok.EOF, true
}

// expect reads the next element, and sets the error unless it is a typ: one of
// "(", ")", "]" and "#", the elements the resolver asks for. The error replaces
// any set before, lexical or not (OpenSpin d1991aa Elementizer.cpp:563-593),
// but for an expression refused for too many operators, which reads nothing
// more.
func (r *Resolver) expect(typ symbols.Type) bool {
	if r.tooComplex {
		return false
	}
	value := r.tok.Value
	if _, ok := r.next(); !ok || r.tok.Type != typ {
		switch typ {
		case symbols.Left:
			r.err = errtext.ExpectedLeftParen
		case symbols.Right:
			r.err = errtext.ExpectedRightParen
		case symbols.RightB:
			r.err = errtext.ExpectedRightBracket
		case symbols.Pound:
			r.err = errtext.ExpectedPound
		default:
			// OpenSpin's text for an element it has none for.
			r.err = errtext.AddressNotLong
		}
		return false
	}
	r.tok.Value = value
	return true
}

// peekPound reads the next element, and steps back over it unless it is a "#".
// The bytes an error blames are the element's either way.
func (r *Resolver) peekPound() bool {
	r.next()
	if r.tok.Type == symbols.Pound {
		return true
	}
	r.cur.Backup()
	return false
}

// slot returns value i of the stack, and 0 for a place outside it: the stack
// of OpenSpin is read below its start when no value has been read (ledger
// entry 41), and what it finds there is 0.
func (r *Resolver) slot(i int) int32 {
	if i < 0 || i >= len(r.stack) {
		return 0
	}
	return r.stack[i]
}

func (r *Resolver) setSlot(i int, v int32) {
	if i >= 0 && i < len(r.stack) {
		r.stack[i] = v
	}
}

// expression resolves an expression of any precedence: the loosest operators
// are those of precedence 10.
func (r *Resolver) expression() { r.level(10) }

// level resolves the operators of precedence prec and tighter, which are
// those of precedences prec down to 0, then the terms. A binary operator of
// another precedence than prec ends the level, with the operator not read.
func (r *Resolver) level(prec int) {
	if prec < 0 {
		r.readTerm()
	} else {
		r.level(prec - 1)
	}
	if r.err != "" {
		return
	}
	for {
		if _, ok := r.next(); !ok {
			return
		}
		if r.tok.Type != symbols.Binary {
			r.cur.Backup()
			return
		}
		if !r.previewOp() {
			return
		}
		if prec != int(r.tok.Value) {
			r.cur.Backup()
			return
		}
		if !r.pushOperator() {
			return
		}
		op := r.at
		r.level(prec - 1)
		if r.err != "" {
			return
		}
		r.at = op
		r.depth--
		if !r.perform() {
			return
		}
		r.pending = r.pending[:len(r.pending)-1]
	}
}

// readTerm reads a term: a constant, a unary operator and its operand, or an
// expression in parentheses. A name that is none of these is an error only
// when the expression must resolve.
func (r *Resolver) readTerm() {
	for {
		r.next()
		if r.tok.Type == symbols.Binary && r.tok.Op == symbols.OpAdd {
			r.unnamed()
			continue
		}
		break
	}

	constant, ok := r.constant()
	if !ok && r.err != "" {
		return
	}
	if constant {
		r.push()
		return
	}

	if r.tok.Type == symbols.Binary && r.tok.Op == symbols.OpSub {
		r.tok.Type, r.tok.Op, r.tok.Value = symbols.Unary, symbols.OpNeg, 0
	}

	switch {
	case r.tok.Type == symbols.Unary:
		if !r.previewOp() {
			return
		}
		prec := int(r.tok.Value)
		op := r.at
		if !r.pushOperator() {
			return
		}
		r.level(prec - 1)
		if r.err != "" {
			return
		}
		r.at = op
		if !r.perform() {
			return
		}
		r.pending = r.pending[:len(r.pending)-1]
	case r.tok.Type == symbols.Left:
		r.expression()
		r.expect(symbols.Right)
	case r.mustResolve:
		r.err = errtext.ExpectedTerm
	case r.noTerm == nil && r.err == "":
		r.noTerm = &token.Span{Start: r.at.start, End: r.at.end}
	}
}

// constant reads a constant into term, if the element is one: a number, a
// constant's name, FLOAT, ROUND or TRUNC with its argument, an object's
// constant, and, in a DAT operand, a register, "$" and the address of a DAT
// symbol. constant is false when it is not one; ok is false when it is one in
// error.
//
// A term of the other kind than the expression's is one error,
// errtext.FloatInInteger, whichever kind came first, as Parallax's compiler
// reports it; OpenSpin names the integer kind when a float term comes after
// an integer one (ledger entry 23).
func (r *Resolver) constant() (constant, ok bool) {
	switch r.tok.Type {
	case symbols.Con:
		if r.mode == float {
			r.err = errtext.FloatInInteger
			return true, false
		}
		r.mode = integer
		r.term = r.tok.Value
		return true, true

	case symbols.ConFloat:
		if r.mode == integer {
			r.err = errtext.FloatInInteger
			return true, false
		}
		r.mode = float
		r.term = r.tok.Value
		return true, true

	case symbols.Float:
		if r.mode == integer {
			r.err = errtext.FloatInInteger
			return true, false
		}
		r.mode = float
		if !r.expect(symbols.Left) {
			return true, false
		}
		r.mode = integer
		r.expression()
		r.mode = float
		if !r.expect(symbols.Right) {
			return true, false
		}
		v := r.slot(r.depth - 1)
		r.depth--
		r.term = int32(pfloat.FromInt(v))
		return true, true

	case symbols.Round, symbols.Trunc:
		convert := pfloat.Trunc
		if r.tok.Type == symbols.Round {
			convert = pfloat.Round
		}
		keyword := r.at
		if r.mode == float {
			r.err = errtext.FloatInInteger
			return true, false
		}
		r.mode = integer
		if !r.expect(symbols.Left) {
			return true, false
		}
		r.mode = float
		r.expression()
		r.mode = integer
		if !r.expect(symbols.Right) {
			return true, false
		}
		v := r.slot(r.depth - 1)
		r.depth--
		term, inRange := convert(uint32(v))
		if !inRange && !r.undefined {
			// The magnitude is 2**31 or more; the error blames the ROUND or
			// TRUNC that converts it. A value with an undefined name in it is
			// not yet known, and is not judged.
			r.err = errtext.FloatOverflow
			r.at = keyword
			return true, false
		}
		r.term = term
		return true, true
	}

	local := r.operand != nil && r.tok.Type == symbols.Colon
	if local && !r.local() {
		return true, false
	}

	undefined, ok := r.checkUndefined()
	if !ok {
		return true, false
	}
	if undefined {
		r.term = 0
		return true, true
	}

	switch r.tok.Type {
	case symbols.AsmOrg:
		if r.operand == nil {
			r.err = errtext.DollarNotAllowed
			return true, false
		}
		r.term = r.operand.Org >> 2
		r.note(langform.Operand, symbols.OperandTerm, symbols.TermHere)
		return true, true

	case symbols.Reg:
		if r.operand == nil {
			r.err = errtext.RegisterNotAllowed
			return true, false
		}
		if r.mode == float {
			r.err = errtext.FloatInInteger
			return true, false
		}
		r.mode = integer
		r.term = r.tok.Value | 0x1E0
		r.note(langform.Operand, symbols.OperandTerm, symbols.TermRegister)
		return true, true

	case symbols.Obj:
		file := int(r.tok.Value&0xFF00) >> 8
		if !r.expect(symbols.Pound) {
			return true, false
		}
		unknown, ok := r.objConstant(file)
		if !ok {
			return true, false
		}
		if unknown {
			r.undefined, r.term = true, 0
			return true, true
		}
		form := symbols.IntegerFolded
		if r.tok.Type == symbols.ConFloat {
			form = symbols.FloatFolded
		}
		r.note(langform.Constant, symbols.ObjectConstant, form)
		return r.constant()

	case symbols.At:
		if r.mode == float {
			r.err = errtext.FloatInInteger
			return true, false
		}
		r.mode = integer
		if _, ok := r.next(); !ok {
			return true, false
		}
		if r.datSymbol() {
			r.term = r.tok.Value
			r.labelRead(true)
			r.note(langform.Operator, "@", symbols.AtLabel)
			return true, true
		}
		undefined, ok := r.checkUndefined()
		if !ok {
			return true, false
		}
		if undefined {
			// An expression that need not resolve reads no term; one that goes
			// on past a name that is not there reads it as unknown.
			r.term = 0
			return r.mustResolve, true
		}
		r.err = errtext.ExpectedDatSymbol
		return true, false
	}

	if r.datSymbol() {
		if r.mode == float {
			r.err = errtext.FloatInInteger
			return true, false
		}
		r.mode = integer
		r.labelRead(r.operand == nil)
		if r.operand == nil {
			r.term = r.tok.Value
			r.note(langform.Operand, symbols.OperandTerm, symbols.TermMethod)
			return true, true
		}
		// The address in the cog, as a long's number.
		r.term = r.tok.Value2
		if r.term&3 != 0 {
			r.err = errtext.AddressNotLong
			return true, false
		}
		r.term >>= 2
		if r.term >= 0x1F0 {
			r.err = errtext.AddressOutOfRange
			return true, false
		}
		form := symbols.TermLabel
		if local {
			form = symbols.TermLocalLabel
		}
		r.note(langform.Operand, symbols.OperandTerm, form)
		return true, true
	}

	return false, true
}

// unnamed tells Options.Unnamed, if set, of the element read last.
func (r *Resolver) unnamed() {
	if r.tellUnnamed != nil {
		r.tellUnnamed(r.cur.Mark() - 1)
	}
}

// labelRead tells Options.Label, if set, that the element, a DAT label, is
// read as a term: its offset in the image with hub, else its cog address.
func (r *Resolver) labelRead(hub bool) {
	if r.label != nil {
		r.label(r.tok, hub)
	}
}

// datSymbol reports whether the element is a DAT symbol. In a DAT operand a
// symbol on a RES is one as a long.
func (r *Resolver) datSymbol() bool {
	if r.operand != nil && r.tok.Type == symbols.DatLongRes {
		r.tok.Type = symbols.DatLong
	}
	switch r.tok.Type {
	case symbols.DatByte, symbols.DatWord, symbols.DatLong:
		return true
	}
	return false
}

// local reads the name after the ":" read last, in a DAT operand, and makes the
// element the DAT symbol it is the local label of, if the table has one.
func (r *Resolver) local() bool {
	start := r.at.start
	length, ok := r.symbolName()
	if !ok {
		return false
	}
	r.at.start = start
	if length == 0 {
		r.err = errtext.ExpectedLocalSymbol
		return false
	}
	if length > symbols.MaxLocalName {
		r.err = errtext.SymbolTooLong
		return false
	}
	if e, found := r.syms.Find(symbols.LocalLabel(r.tok.Name, r.operand.LocalCounter)); found {
		r.tok.Entry = e
	}
	return true
}

// objConstant reads the name after the "#" of a constant of the object whose
// file number is file, and makes the element the constant. A constant of an
// object is stored under its name followed by the file number.
//
// A name the object does not have is an error, unless an expression that goes
// on past it (Options.Absent) says its value is unknown: unknown is then set.
func (r *Resolver) objConstant(file int) (unknown, ok bool) {
	length, ok := r.symbolName()
	if !ok {
		return false, false
	}
	if length > 0 {
		if e, found := r.syms.Find(symbols.ObjectName(r.tok.Name, file)); found {
			switch e.Type {
			case symbols.ObjCon:
				e.Type = symbols.Con
				r.tok.Entry = e
				return false, true
			case symbols.ObjConFloat:
				e.Type = symbols.ConFloat
				r.tok.Entry = e
				return false, true
			}
		}
	}
	pending := r.err
	r.err = errtext.ExpectedConstantName
	if length > 0 && r.mustResolve && r.absent != nil && r.absent.Member(file, r.tok.Name, r.fail()) {
		r.err = pending
		return true, true
	}
	return false, false
}

// symbolName reads the next element, the name of a symbol of another object or of
// a local label, and returns the length of its name: 0 when it is not a name.
func (r *Resolver) symbolName() (length int, ok bool) {
	if _, ok := r.next(); !ok {
		return 0, false
	}
	if n := r.tok.Name; n != "" && isWordChar(n[0]) {
		r.unnamed()
		return len(n), true
	}
	return 0, true
}

// isWordChar reports whether c, in upper case, can start a name.
func isWordChar(c byte) bool {
	return '0' <= c && c <= '9' || 'A' <= c && c <= 'Z' || c == '_'
}

// checkUndefined handles an element that is a name no table has: it notes the
// expression is undefined, steps over the name a "#" brings, which is a
// constant of an object not yet known, and is an error when the expression
// must resolve.
func (r *Resolver) checkUndefined() (undefined, ok bool) {
	if r.tok.Type != symbols.Undefined {
		return false, true
	}
	r.undefined = true
	name, at := r.tok.Name, r.at
	if r.peekPound() {
		length, ok := r.symbolName()
		if !ok {
			return true, false
		}
		if length == 0 {
			r.err = errtext.ExpectedConstantName
			return true, false
		}
	}
	r.at = at
	if r.mustResolve {
		pending := r.err
		r.err = errtext.UndefinedSymbol
		if r.absent != nil && r.absent.Name(name, r.fail()) {
			r.err = pending
			return true, true
		}
		return true, false
	}
	r.gone = r.gone || r.absent != nil && r.absent.Gone(name)
	return true, true
}

// previewOp is made of the operator just read, before its precedence is
// compared: an operator of integers makes the expression an integer one, or is
// an error in a float one.
func (r *Resolver) previewOp() bool {
	if !r.tok.Op.IntegerOnly() {
		return true
	}
	if r.mode == float {
		r.err = errtext.IntegerOperatorInFloat
		return false
	}
	r.mode = integer
	return true
}

// pushOperator puts the operator just read on the operators waiting for their
// operands. When maxOperators already wait, the expression is too complex, and
// the error blames the operator. An error the expression starts with
// (Options.Pending) is kept instead, and still blames the expression's first
// constant.
func (r *Resolver) pushOperator() bool {
	if len(r.pending) >= maxOperators && r.err == "" {
		r.err = errtext.ExpressionTooComplex
		r.tooComplex = true
		return false
	}
	r.pending = append(r.pending, r.tok.Op)
	return true
}

// push puts the constant just read on the stack.
func (r *Resolver) push() {
	if r.depth >= maxValues {
		r.err = errtext.ExpressionTooComplex
		return
	}
	r.setSlot(r.depth, r.term)
	r.depth++
}

// perform applies the operator last read to the top of the stack: to the value
// at depth-1 and, for a binary operator, the one above it. The result is put
// where the first value was.
func (r *Resolver) perform() bool {
	if r.undefined {
		r.setSlot(r.depth-1, 0)
		return true
	}
	op := r.pending[len(r.pending)-1]
	a, b := r.slot(r.depth-1), r.slot(r.depth)
	var (
		v   int32
		err errtext.Error
	)
	if r.mode == float {
		var bits uint32
		bits, err = foldFloat(op, uint32(a), uint32(b))
		v = int32(bits)
	} else {
		v, err = foldInt(op, a, b)
	}
	if err != "" {
		r.err = err
		return false
	}
	r.setSlot(r.depth-1, v)
	r.note(langform.Operator, symbols.Spelling(op), symbols.FoldForm(op, r.mode == float))
	return true
}

// note adds a form to those Options.Forms, if set, is told.
func (r *Resolver) note(kind langform.Kind, name, form string) {
	if r.tellForms != nil {
		r.forms = append(r.forms, langform.Key{Chip: langform.P1, Kind: kind, Name: name, Form: form})
	}
}
