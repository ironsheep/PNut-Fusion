package symbols

import (
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/p1/listing"
)

// Bucket counts of the two scopes a Table holds (OpenSpin d1991aa
// SymbolEngine.cpp:317-318).
const (
	objectBuckets = 8192
	localBuckets  = 1024
)

// Table is the symbols one object is compiled with, in three scopes: the
// built-ins, the object's own symbols, and the locals of the method being
// compiled. A name is looked for in that order, so no object symbol or local
// can take a built-in's name, and no local an object symbol's.
//
// Within the object scope and the locals, each symbol has OpenSpin's 32-bit
// hash key of its folded name, and is kept in the bucket the key picks
// (OpenSpin d1991aa SymbolEngine.cpp:342-386, Utilities.h:130-219), so the
// bucket counts below are OpenSpin's. A look-up finds the newest symbol of the
// bucket whose folded name is the name, whatever else the bucket holds.
// OpenSpin's own look-up stops at the first symbol of another key after the
// newest one with the name's key, so there two names of one key, with a name
// of another key added to the bucket between them, hide the older of the
// two. That is entry 47 of the defect ledger (testdata/p1/OPENSPIN-DEFECTS.md);
// here the older name is found.
type Table struct {
	object, locals scope
	added          []Entry
	list           *listing.Buffer
}

// NewTable returns a table with only the built-ins.
func NewTable() *Table { return NewTableSharing(nil) }

// NewTableSharing returns a table with only the built-ins whose listing raises
// flag when it refuses a line, and finds the listing refused when the flag is
// raised, whoever raised it: the tables of one compile share a flag, as the
// objects of a compile share OpenSpin's. A nil flag gives the table one of its
// own.
func NewTableSharing(flag *listing.Flag) *Table {
	return &Table{
		object: scope{size: objectBuckets},
		locals: scope{size: localBuckets},
		list:   listing.NewSharedBuffer(listing.Limit, flag),
	}
}

// List returns the object's listing, which has a line for every symbol added
// to the table, in the order they were added, and the lines the stages after
// the symbols add to it (OpenSpin d1991aa SymbolEngine.cpp:390). A symbol added
// once the listing is full is added all the same: the listing refuses its
// line, and says so (listing.Buffer.Refused).
func (t *Table) List() *listing.Buffer { return t.list }

// Find returns the symbol named name, in any letter case, and false when no
// scope has it.
func (t *Table) Find(name string) (Entry, bool) {
	if e, ok := Builtin(name); ok {
		return e, true
	}
	folded := Fold(name)
	key := hashKey(folded)
	if e, ok := t.object.find(folded, key); ok {
		return e, true
	}
	return t.locals.find(folded, key)
}

// Add adds a symbol to the object scope. A user symbol has no operator and no
// PASM form. The caller decides whether the name may be added: a name added
// twice is found as its newest symbol.
func (t *Table) Add(name string, typ Type, value, value2 int32) {
	t.add(&t.object, name, typ, value, value2)
}

// AddLocal adds a symbol to the locals of the method being compiled.
func (t *Table) AddLocal(name string, typ Type, value, value2 int32) {
	t.add(&t.locals, name, typ, value, value2)
}

func (t *Table) add(s *scope, name string, typ Type, value, value2 int32) {
	e := Entry{Name: name, Type: typ, Value: value, Value2: value2}
	t.list.Symbol(name, uint8(typ), value, value2)
	s.add(e)
	t.added = append(t.added, e)
}

// ResetLocals empties the locals, for the next method.
func (t *Table) ResetLocals() { t.locals = scope{size: localBuckets} }

// Added returns every symbol added to the table, to either scope, in the
// order it was added; the compiler's listing prints one line for each.
func (t *Table) Added() []Entry { return slices.Clone(t.added) }

// scope is the object scope or the locals.
type scope struct {
	size uint32
	// buckets holds each bucket's symbols, oldest first.
	buckets map[uint32][]keyed
}

// keyed is a symbol, its folded name and the hash key of the name.
type keyed struct {
	key    int32
	folded string
	e      Entry
}

func (s *scope) add(e Entry) {
	if s.buckets == nil {
		s.buckets = make(map[uint32][]keyed)
	}
	folded := Fold(e.Name)
	key := hashKey(folded)
	b := uint32(key) % s.size
	s.buckets[b] = append(s.buckets[b], keyed{key, folded, e})
}

// find looks for the folded name, whose hash key is key: the newest symbol of
// that name in its bucket.
func (s *scope) find(folded string, key int32) (Entry, bool) {
	chain := s.buckets[uint32(key)%s.size]
	for i := len(chain) - 1; i >= 0; i-- {
		if chain[i].key == key && chain[i].folded == folded {
			return chain[i].e, true
		}
	}
	return Entry{}, false
}

// hashKey is OpenSpin's hash of a name (OpenSpin d1991aa Utilities.h:203-219):
// Jenkins' one-at-a-time hash of its bytes, with a to z upper-cased, on a
// 32-bit signed integer.
func hashKey(name string) int32 {
	var h int32
	for i := 0; i < len(name); i++ {
		h += int32(upper(name[i]))
		h += h << 10
		h ^= h >> 6
	}
	h += h << 3
	h ^= h >> 11
	h += h << 15
	return h
}

func upper(c byte) byte {
	if isLower(c) {
		return c - ('a' - 'A')
	}
	return c
}

// ObjectName returns the name under which a symbol of a child object is
// kept in its parent: the symbol's name followed by the byte file+1, where
// file is the child's index in the parent's object files, from 0 (OpenSpin
// d1991aa PropellerCompiler.cpp:970, Utilities.cpp:377).
func ObjectName(name string, file int) string {
	return name + string([]byte{byte(file + 1)})
}

// SplitObjectName returns the name and the file that ObjectName made kept of.
func SplitObjectName(kept string) (name string, file int) {
	last := len(kept) - 1
	return kept[:last], int(kept[last]) - 1
}

// MaxName is the most characters a name may have. A DAT local label's name
// may have one fewer, MaxLocalName, because the label is kept with the scope's
// digits after it.
const (
	MaxName      = 30
	MaxLocalName = MaxName - 1
)

// LocalLabel returns the name under which a DAT local label is kept: the
// label followed by the four bytes of counter+0x01010101, low byte first,
// where counter is the DAT pass's local-label counter (OpenSpin d1991aa
// Utilities.cpp:252-264).
func LocalLabel(name string, counter uint32) string {
	v := counter + 0x01010101
	return name + string([]byte{byte(v), byte(v >> 8), byte(v >> 16), byte(v >> 24)})
}

// SplitLocalLabel returns the label that LocalLabel made kept of, and the number
// of its scope, counted from 0: each byte of the counter is a digit from 0 to
// 31, the lowest first. ok is false for any other name, since no character of a
// name is as low as a digit's byte.
func SplitLocalLabel(kept string) (name string, scope int, ok bool) {
	const digits = 4
	at := len(kept) - digits
	if at < 1 {
		return kept, 0, false
	}
	for i := len(kept) - 1; i >= at; i-- {
		digit := int(kept[i]) - 1
		if digit < 0 || digit > 31 {
			return kept, 0, false
		}
		scope = scope*32 + digit
	}
	return kept[:at], scope, true
}

// RetName returns the name of the return label a CALL of name jumps through
// (OpenSpin d1991aa CompileDatBlocks.cpp:506-510).
func RetName(name string) string { return name + "_RET" }
