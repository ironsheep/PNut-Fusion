package preproc

import (
	"slices"
	"strings"
)

// Defs is the set of names a preprocess has defined. It is an immutable list,
// newest first: Define and Undef return a new Defs and leave the receiver
// alone, so keeping a Defs is a save point and going back to it is a restore.
// The zero Defs defines nothing.
type Defs struct {
	head *entry
}

// entry is one definition or one #undef. An #undef is an entry too: it shadows
// the older entries of its name rather than removing them.
type entry struct {
	next      *entry
	name      string
	value     string
	undefined bool
}

// Define returns d with name defined as value, which is the text that
// replaces the name wherever it is substituted. A name already defined is
// redefined.
func (d Defs) Define(name, value string) Defs {
	return Defs{&entry{next: d.head, name: name, value: value}}
}

// Undef returns d with name undefined, whether or not it was defined.
func (d Defs) Undef(name string) Defs {
	return Defs{&entry{next: d.head, name: name, undefined: true}}
}

// builtins are OpenSpin's own defines, which every compile has, in the order
// OpenSpin defines them, after the command line's (OpenSpin d1991aa
// openspin.cpp:387-424).
var builtins = []Define{
	{Name: "__SPIN__", Value: "1"},
	{Name: "__TARGET__", Value: "P1"},
}

// WithBuiltins returns d with OpenSpin's own defines added after its own.
func (d Defs) WithBuiltins() Defs {
	for _, b := range builtins {
		d = d.Define(b.Name, b.Value)
	}
	return d
}

// Lookup returns the value of name, and false when name is not defined. The
// newest entry of the name decides.
func (d Defs) Lookup(name string) (value string, ok bool) {
	for e := d.head; e != nil; e = e.next {
		if e.name == name {
			return e.value, !e.undefined
		}
	}
	return "", false
}

// Define is a name a preprocess has defined, and its value.
type Define struct {
	Name, Value string
}

// All returns every name d defines, with the value its newest entry gives,
// sorted by name. A name whose newest entry is an #undef is not among them.
// Two Defs that define the same names to the same values return the same
// list, however their entries came to be.
func (d Defs) All() []Define {
	seen := make(map[string]bool)
	var out []Define
	for e := d.head; e != nil; e = e.next {
		if seen[e.name] {
			continue
		}
		seen[e.name] = true
		if !e.undefined {
			out = append(out, Define{Name: e.name, Value: e.value})
		}
	}
	slices.SortFunc(out, func(a, b Define) int { return strings.Compare(a.Name, b.Name) })
	return out
}

// Defined reports whether name is defined, to any value, the empty one
// included.
func (d Defs) Defined(name string) bool {
	_, ok := d.Lookup(name)
	return ok
}

// State is what one preprocess hands to the next: the defines in force and the
// depth of the brace comment the text ended inside. The object loader owns it.
type State struct {
	Defs Defs
	// InComment is how many brace comments are open where the last text ended.
	InComment int
}

// Define returns s with name defined as value.
func (s State) Define(name, value string) State {
	s.Defs = s.Defs.Define(name, value)
	return s
}

// carriedComment is the brace depth a preprocess starts with.
func (s State) carriedComment() int { return s.InComment }
