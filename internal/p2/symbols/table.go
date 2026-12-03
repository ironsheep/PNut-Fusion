package symbols

import (
	"iter"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
)

// Own is the object id of the names an object defines itself, as opposed
// to the names it reaches through a child object.
const Own = -1

// Sequence numbers symbols in the order a compile defines them. One
// Sequence serves every table of a compile, so a number orders symbols
// across tables too; a new compile starts a new Sequence.
type Sequence struct {
	last uint64
}

// Next returns the next number, starting at 1.
func (s *Sequence) Next() uint64 {
	s.last++
	return s.last
}

// Symbol is one entry of a Table.
type Symbol[V any] struct {
	Name   string // the name as first defined, before upper-casing
	Object int    // the object id the name belongs to, Own for the object's own names
	Seq    uint64 // the Sequence number taken when the name was added
	Value  V
}

// key identifies a symbol: names compare upper-cased the way JavaScript
// upper-cases them, and a child object's name is distinct from the same
// name of the object itself or of another child.
type key struct {
	name   string
	object int
}

// Table holds user-defined symbols in the order they were added.
type Table[V any] struct {
	seq     *Sequence
	index   map[key]int
	entries []Symbol[V]
}

// NewTable returns an empty table that numbers its symbols from seq.
func NewTable[V any](seq *Sequence) *Table[V] {
	return &Table[V]{seq: seq, index: make(map[key]int)}
}

func keyOf(name string, object int) key {
	return key{name: jsstr.ToUpper(name), object: object}
}

// Add defines name for the object. The first definition wins: when the
// name is already defined Add leaves the table and the Sequence unchanged
// and reports false.
func (t *Table[V]) Add(name string, object int, value V) bool {
	k := keyOf(name, object)
	if _, ok := t.index[k]; ok {
		return false
	}
	t.index[k] = len(t.entries)
	t.entries = append(t.entries, Symbol[V]{Name: name, Object: object, Seq: t.seq.Next(), Value: value})
	return true
}

// Lookup returns the symbol name defines for the object.
func (t *Table[V]) Lookup(name string, object int) (Symbol[V], bool) {
	i, ok := t.index[keyOf(name, object)]
	if !ok {
		return Symbol[V]{}, false
	}
	return t.entries[i], true
}

// Remove deletes the symbol name defines for the object and reports whether
// there was one. The remaining symbols keep their order.
func (t *Table[V]) Remove(name string, object int) bool {
	k := keyOf(name, object)
	i, ok := t.index[k]
	if !ok {
		return false
	}
	delete(t.index, k)
	t.entries = append(t.entries[:i], t.entries[i+1:]...)
	for j := i; j < len(t.entries); j++ {
		t.index[keyOf(t.entries[j].Name, t.entries[j].Object)] = j
	}
	return true
}

// All yields the symbols in the order they were added.
func (t *Table[V]) All() iter.Seq[Symbol[V]] {
	return func(yield func(Symbol[V]) bool) {
		for _, s := range t.entries {
			if !yield(s) {
				return
			}
		}
	}
}

// Len returns the number of symbols.
func (t *Table[V]) Len() int { return len(t.entries) }
