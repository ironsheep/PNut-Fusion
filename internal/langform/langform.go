// Package langform records which forms of the language a compile emitted: the
// instructions it assembled with the operands and effects they had, the
// operators it folded, and so on. A coverage report reads it to say which
// parts of the language a set of programs exercises. The record is the same for
// both chips.
//
// A form is recorded where the compiler emits it, not where the source names
// it, and a compiler writes much of an image more than once: the assembler
// makes two passes, a flow-control block is compiled until its size settles,
// and an expression is tried as a constant before it is compiled as code. So a
// Record holds each form at a place in the image, and when the compiler sets
// its write offset back, Truncate drops the forms there, which the compiler
// records again if it emits them again. What is left when the compile ends is
// what the image holds.
//
// The record errs one way only. A form it holds was emitted; a form that was
// emitted may be missing from it, where a compiler could not be sure.
//
// A nil *Record records nothing, so a compiler that is not asked for the forms
// pays only for the test of the pointer.
package langform

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Chip is the Propeller a form is of.
type Chip uint8

// Chips.
const (
	P1 Chip = 1
	P2 Chip = 2
)

func (c Chip) String() string { return fmt.Sprintf("p%d", uint8(c)) }

// Kind is the kind of language element a form is of.
type Kind uint8

// Kinds.
const (
	// Instruction is an assembly instruction.
	Instruction Kind = iota
	// Condition is the condition an assembly instruction has.
	Condition
	// Operator is an operator of an expression.
	Operator
	// Constant is a constant the language defines, or one the program defines
	// that the compiler reads.
	Constant
	// Variable is a variable of a method, by the way the code reaches it, or
	// one the language defines.
	Variable
	// Effect is a flag effect of an assembly instruction.
	Effect
	// Directive is a line of an assembly block that is no instruction and no
	// datum, as ORG is.
	Directive
	// Register is a register with a name.
	Register
	// Method is a method the language defines, or a method of the program's, by
	// the way the code that calls it reaches it.
	Method
	// Keyword is a word of a statement or a declaration.
	Keyword
	// DebugCommand is a command of a DEBUG statement.
	DebugCommand
	// Separator is a symbol that only separates others, as a comma does.
	Separator
	// Operand is an operand of assembly instructions that is encoded the same
	// way for all that take it. It has forms, and is no name of the language.
	Operand
	// Literal is a number or a string as the source writes it, or as the code
	// of a method holds it. It has forms, and is no name of the language.
	Literal
	// Declaration is what a program declares: a constant, a variable, an object.
	// It has forms, and is no name of the language.
	Declaration
	// Version is a version of the language that adds names to it. Its forms are
	// the two sides of it: a name it adds, used, and refused below it.
	Version
	// Diagnostic is an error of the compiler's. It has the texts of the errors
	// as its forms, and is no name of the language.
	Diagnostic
)

var kindNames = [...]string{
	Instruction:  "instruction",
	Condition:    "condition",
	Operator:     "operator",
	Constant:     "constant",
	Variable:     "variable",
	Effect:       "effect",
	Directive:    "directive",
	Register:     "register",
	Method:       "method",
	Keyword:      "keyword",
	DebugCommand: "debug-command",
	Separator:    "separator",
	Operand:      "operand",
	Literal:      "literal",
	Declaration:  "declaration",
	Version:      "version",
	Diagnostic:   "diagnostic",
}

func (k Kind) String() string {
	if int(k) < len(kindNames) {
		return kindNames[k]
	}
	return fmt.Sprintf("kind(%d)", uint8(k))
}

// Key names one form of one language element.
type Key struct {
	Chip Chip
	Kind Kind
	// Name is the element's name, which holds no space.
	Name string
	// Form is the form of it, or "" for the use of the name alone.
	Form string
}

// String is the key as one line of text: its fields, with a space between.
func (k Key) String() string {
	s := fmt.Sprintf("%s %s %s", k.Chip, k.Kind, k.Name)
	if k.Form != "" {
		s += " " + k.Form
	}
	return s
}

// Parse is the key that String writes as s.
func Parse(s string) (Key, error) {
	fields := strings.SplitN(s, " ", 4)
	if len(fields) < 3 {
		return Key{}, fmt.Errorf("%q is no key: it has no chip, kind and name", s)
	}
	k := Key{Name: fields[2]}
	for _, c := range []Chip{P1, P2} {
		if fields[0] == c.String() {
			k.Chip = c
		}
	}
	kind := slices.Index(kindNames[:], fields[1])
	if k.Chip == 0 || kind < 0 || k.Name == "" {
		return Key{}, fmt.Errorf("%q is no key: its chip, kind or name is unknown", s)
	}
	k.Kind = Kind(kind)
	if len(fields) == 4 {
		k.Form = fields[3]
	}
	return k, nil
}

// Compare orders keys by chip, kind, name and form.
func Compare(a, b Key) int {
	return cmp.Or(cmp.Compare(a.Chip, b.Chip), cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Name, b.Name), cmp.Compare(a.Form, b.Form))
}

// Union is the keys of all the sets, each once, in order.
func Union(sets ...[]Key) []Key {
	all := slices.Concat(sets...)
	slices.SortFunc(all, Compare)
	return slices.Compact(all)
}

// Except is the keys that are not among others, each once, in order.
func Except(keys, others []Key) []Key {
	known := make(map[Key]struct{}, len(others))
	for _, k := range others {
		known[k] = struct{}{}
	}
	return slices.DeleteFunc(Union(keys), func(k Key) bool {
		_, ok := known[k]
		return ok
	})
}

// Placed is a form at its place in an image.
type Placed struct {
	Key Key
	// At is the offset of the last byte the element wrote, or, for one that
	// wrote none, the offset the next byte goes to.
	At int
}

// Record is the forms one object's compile emitted. Its zero value is empty and
// ready to use.
type Record struct {
	// placed are the forms in the image, in the order of their places.
	placed []Placed
	// declared are the forms outside the image.
	declared []Key
}

// Place records k at offset at. A place before that of the form recorded last
// is taken as that form's place, so the form is dropped whenever that one is.
func (r *Record) Place(k Key, at int) {
	if r == nil {
		return
	}
	if n := len(r.placed); n > 0 {
		at = max(at, r.placed[n-1].At)
	}
	r.placed = append(r.placed, Placed{Key: k, At: at})
}

// Declare records k outside the image: a form of a declaration, which writes
// no byte and which no change of the write offset takes back.
func (r *Record) Declare(k Key) {
	if r != nil {
		r.declared = append(r.declared, k)
	}
}

// Truncate drops the forms at and past offset at, which the compiler is about
// to write from. A form that wrote no byte is at the offset it was recorded at,
// so one recorded at at is dropped even when no byte is taken back.
func (r *Record) Truncate(at int) {
	if r == nil {
		return
	}
	r.placed = r.placed[:r.from(at)]
}

// Settle puts the forms at and past offset at at the byte before it: what the
// compiler writes from at on no longer takes them back.
func (r *Record) Settle(at int) {
	if r == nil {
		return
	}
	for i := r.from(at); i < len(r.placed); i++ {
		r.placed[i].At = at - 1
	}
}

// Since returns the forms at and past offset at, for Replay.
func (r *Record) Since(at int) []Placed {
	if r == nil {
		return nil
	}
	return slices.Clone(r.placed[r.from(at):])
}

// Replay records forms Since returned again, at the places they had.
func (r *Record) Replay(forms []Placed) {
	for _, f := range forms {
		r.Place(f.Key, f.At)
	}
}

// from is the index of the first form at or past offset at.
func (r *Record) from(at int) int {
	n := len(r.placed)
	for n > 0 && r.placed[n-1].At >= at {
		n--
	}
	return n
}

// Keys returns the forms recorded, in the image and outside it, each once, in
// order; nil for a nil Record.
func (r *Record) Keys() []Key {
	if r == nil {
		return nil
	}
	keys := slices.Clone(r.declared)
	for _, f := range r.placed {
		keys = append(keys, f.Key)
	}
	return Union(keys)
}

// Within returns the forms in the image from offset start up to end, each once,
// in order: those of a program that is only that part of the image.
func (r *Record) Within(start, end int) []Key {
	if r == nil {
		return nil
	}
	var keys []Key
	for _, f := range r.placed {
		if start <= f.At && f.At < end {
			keys = append(keys, f.Key)
		}
	}
	return Union(keys)
}
