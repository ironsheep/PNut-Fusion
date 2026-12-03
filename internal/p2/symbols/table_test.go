package symbols

import (
	"slices"
	"testing"
)

func names[V any](tb *Table[V]) []string {
	var out []string
	for s := range tb.All() {
		out = append(out, s.Name)
	}
	return out
}

// TestTableInsertionOrder: All yields symbols in the order they were added,
// never sorted, and each takes the next Sequence number.
func TestTableInsertionOrder(t *testing.T) {
	var seq Sequence
	tb := NewTable[int](&seq)
	for i, n := range []string{"zeta", "Alpha", "mid", "_b"} {
		if !tb.Add(n, Own, i) {
			t.Fatalf("Add(%s) refused a new name", n)
		}
	}
	if got, want := names(tb), []string{"zeta", "Alpha", "mid", "_b"}; !slices.Equal(got, want) {
		t.Errorf("All() = %v, want %v", got, want)
	}
	var seqs []uint64
	for s := range tb.All() {
		seqs = append(seqs, s.Seq)
	}
	if want := []uint64{1, 2, 3, 4}; !slices.Equal(seqs, want) {
		t.Errorf("sequence numbers %v, want %v", seqs, want)
	}
	if tb.Len() != 4 {
		t.Errorf("Len() = %d, want 4", tb.Len())
	}
}

// TestTableFirstDefinitionWins: a second definition of a name, in any case,
// changes nothing and takes no Sequence number.
func TestTableFirstDefinitionWins(t *testing.T) {
	var seq Sequence
	tb := NewTable[int](&seq)
	tb.Add("count", Own, 1)
	if tb.Add("COUNT", Own, 2) {
		t.Error("Add accepted a second definition of COUNT")
	}
	s, ok := tb.Lookup("Count", Own)
	if !ok || s.Value != 1 || s.Name != "count" || s.Seq != 1 {
		t.Errorf("Lookup(Count) = %+v, %v; want the first definition, number 1", s, ok)
	}
	if got := seq.Next(); got != 2 {
		t.Errorf("the refused Add took a number: next is %d, want 2", got)
	}
}

// TestTableJavaScriptCase: names compare upper-cased by JavaScript's rules,
// which differ from Go's strings.ToUpper: ß becomes SS, the ﬁ ligature FI,
// and a dotted capital I stays distinct from i with a combining dot.
func TestTableJavaScriptCase(t *testing.T) {
	same := [][2]string{
		{"straße", "STRASSE"},
		{"ß", "ss"},
		{"ﬁle", "FILE"},
		{"ı", "i"},
		{"ŉ", "ʼN"},
		{"ſ", "s"},
		{"é", "É"},
		{"ÿ", "Ÿ"},
	}
	for _, p := range same {
		tb := NewTable[int](new(Sequence))
		tb.Add(p[0], Own, 1)
		if _, ok := tb.Lookup(p[1], Own); !ok {
			t.Errorf("%q and %q are different names; JavaScript upper-cases them alike", p[0], p[1])
		}
		if tb.Add(p[1], Own, 2) {
			t.Errorf("%q was added beside %q", p[1], p[0])
		}
	}
	distinct := [][2]string{
		{"İ", "i̇"},
		{"K", "k"},
		{"İ", "I"},
	}
	for _, p := range distinct {
		tb := NewTable[int](new(Sequence))
		tb.Add(p[0], Own, 1)
		if _, ok := tb.Lookup(p[1], Own); ok {
			t.Errorf("%q found as %q; JavaScript upper-cases them differently", p[1], p[0])
		}
	}
}

// TestTableSequencePerCompile: a new compile's Sequence starts again at 1,
// and the tables of one compile share one Sequence.
func TestTableSequencePerCompile(t *testing.T) {
	for range 2 {
		var seq Sequence
		a, b := NewTable[int](&seq), NewTable[string](&seq)
		a.Add("x", Own, 0)
		b.Add("y", Own, "")
		a.Add("z", Own, 0)
		x, _ := a.Lookup("x", Own)
		y, _ := b.Lookup("y", Own)
		z, _ := a.Lookup("z", Own)
		if x.Seq != 1 || y.Seq != 2 || z.Seq != 3 {
			t.Errorf("numbers x %d, y %d, z %d; want 1, 2, 3", x.Seq, y.Seq, z.Seq)
		}
	}
}

// TestTableRemove: removing a name keeps the others in order, and adding it
// again puts it last with a new number.
func TestTableRemove(t *testing.T) {
	var seq Sequence
	tb := NewTable[int](&seq)
	for _, n := range []string{"a", "b", "c"} {
		tb.Add(n, Own, 0)
	}
	if !tb.Remove("B", Own) {
		t.Fatal("Remove(B) found nothing")
	}
	if tb.Remove("b", Own) {
		t.Error("Remove(b) removed twice")
	}
	if got, want := names(tb), []string{"a", "c"}; !slices.Equal(got, want) {
		t.Errorf("after Remove: %v, want %v", got, want)
	}
	if c, ok := tb.Lookup("c", Own); !ok || c.Seq != 3 {
		t.Errorf("Lookup(c) after Remove = %+v, %v", c, ok)
	}
	tb.Add("b", Own, 0)
	if got, want := names(tb), []string{"a", "c", "b"}; !slices.Equal(got, want) {
		t.Errorf("after re-Add: %v, want %v", got, want)
	}
	if b, _ := tb.Lookup("b", Own); b.Seq != 4 {
		t.Errorf("re-added b has number %d, want 4", b.Seq)
	}
}

// TestTableObjectIDIsPartOfTheName: the same name reached through two child
// objects, or defined by the object itself, is three symbols. Child object
// ids are compared as they are, never folded into the name: K of object 64
// and K of object 96 stay apart.
func TestTableObjectIDIsPartOfTheName(t *testing.T) {
	tb := NewTable[int](new(Sequence))
	for i, obj := range []int{64, 96, Own} {
		if !tb.Add("K", obj, i) {
			t.Errorf("Add(K, %d) refused", obj)
		}
	}
	for i, obj := range []int{64, 96, Own} {
		s, ok := tb.Lookup("k", obj)
		if !ok || s.Value != i || s.Object != obj {
			t.Errorf("Lookup(k, %d) = %+v, %v; want value %d", obj, s, ok, i)
		}
	}
	if _, ok := tb.Lookup("K", 65); ok {
		t.Error("Lookup(K, 65) found a symbol")
	}
}
