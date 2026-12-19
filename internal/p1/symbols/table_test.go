package symbols

import (
	"slices"
	"testing"
)

func TestHashKey(t *testing.T) {
	for _, tc := range []struct {
		name string
		want uint32
	}{
		{"Q25AEA", 0x8017B05A},
		{"q25aea", 0x8017B05A},
		{"Q2G2DA", 0x802D6089},
		{"KV61G1IA", 0x1421D6B4},
		{"ADD", 0x1421D6B4},
	} {
		if got := uint32(hashKey(tc.name)); got != tc.want {
			t.Errorf("hashKey(%q) = %08X, want %08X", tc.name, got, tc.want)
		}
	}
}

func TestScopes(t *testing.T) {
	tab := NewTable()
	// A built-in cannot be taken.
	tab.Add("ADD", Con, 5, 0)
	if e, ok := tab.Find("add"); !ok || e.Type != AsmInst {
		t.Errorf("Find(add) = %+v, %v; want the built-in", e, ok)
	}
	// The object scope comes before the locals.
	tab.Add("X", Con, 1, 0)
	tab.AddLocal("X", LocLong, 4, 0)
	tab.AddLocal("Y", LocLong, 8, 0)
	if e, ok := tab.Find("x"); !ok || e.Type != Con || e.Value != 1 {
		t.Errorf("Find(x) = %+v, %v; want the object's constant", e, ok)
	}
	if e, ok := tab.Find("Y"); !ok || e.Type != LocLong || e.Value != 8 {
		t.Errorf("Find(Y) = %+v, %v; want the local", e, ok)
	}
	tab.ResetLocals()
	if e, ok := tab.Find("Y"); ok {
		t.Errorf("Find(Y) after ResetLocals = %+v", e)
	}
	if _, ok := tab.Find("X"); !ok {
		t.Error("Find(X) after ResetLocals missed the object's constant")
	}
	// A name added twice is found as its newest symbol.
	tab.Add("X", Con, 2, 0)
	if e, _ := tab.Find("X"); e.Value != 2 {
		t.Errorf("Find(X) = %+v, want the newest", e)
	}
	if _, ok := tab.Find("Z"); ok {
		t.Error("Find(Z) found a symbol never added")
	}
}

func TestAdded(t *testing.T) {
	tab := NewTable()
	tab.Add("A", Con, 1, 0)
	tab.AddLocal("B", LocLong, 4, 0)
	tab.ResetLocals()
	tab.AddLocal("B", LocLong, 8, 0)
	got := tab.Added()
	want := []Entry{
		{Name: "A", Type: Con, Value: 1},
		{Name: "B", Type: LocLong, Value: 4},
		{Name: "B", Type: LocLong, Value: 8},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Added() = %+v, want %+v", got, want)
	}
	got[0].Value = 99
	if tab.Added()[0].Value != 1 {
		t.Error("changing the slice Added returned changed the table")
	}
}

// CON/hash_collision: three pairs of names with one hash key each, added in
// the case's order. Every name is found as itself, and the symbols are added
// in the order, and with the values, that OpenSpin's listing of the case
// prints.
func TestHashCollisionCaseOrder(t *testing.T) {
	tab := NewTable()
	tab.Add("Q25AEA", Con, 1, 0)
	tab.Add("Q6HAAA", Con, 2, 0)
	tab.Add("KV61G1IA", Con, 3, 0)
	tab.Add("MAIN", Sub, 1, 4)
	tab.AddLocal("Q2G2DA", LocLong, 4, 0)
	tab.AddLocal("Q6ZVHA", LocLong, 8, 0)
	for _, tc := range []struct {
		name string
		typ  Type
		val  int32
	}{
		{"Q25AEA", Con, 1}, {"Q6HAAA", Con, 2}, {"KV61G1IA", Con, 3},
		{"Q2G2DA", LocLong, 4}, {"Q6ZVHA", LocLong, 8}, {"ADD", AsmInst, 0x60},
	} {
		if e, ok := tab.Find(tc.name); !ok || e.Type != tc.typ || e.Value != tc.val {
			t.Errorf("Find(%s) = %+v, %v; want type %d value %d", tc.name, e, ok, tc.typ, tc.val)
		}
	}
	want := []Entry{
		{Name: "Q25AEA", Type: Con, Value: 1},
		{Name: "Q6HAAA", Type: Con, Value: 2},
		{Name: "KV61G1IA", Type: Con, Value: 3},
		{Name: "MAIN", Type: Sub, Value: 1, Value2: 4},
		{Name: "Q2G2DA", Type: LocLong, Value: 4},
		{Name: "Q6ZVHA", Type: LocLong, Value: 8},
	}
	if got := tab.Added(); !slices.Equal(got, want) {
		t.Errorf("Added() = %+v, want %+v", got, want)
	}
}

// Two object symbols of one key with a symbol of another key in the same
// bucket between them: the older one is still found, and each name is found
// as itself. OpenSpin, given CON Q25AEA, Z1006, Q6HAAA (CON/hash_bucket_hidden),
// no longer finds Q25AEA once Q6HAAA is added, and defines it a second time in
// its second CON pass (entry 47 of the defect ledger).
func TestBucketKeepsTheOlderName(t *testing.T) {
	if hashKey("Q25AEA") != hashKey("Q6HAAA") {
		t.Fatal("Q25AEA and Q6HAAA do not share a key")
	}
	if b := uint32(hashKey("Z1006")) % objectBuckets; b != uint32(hashKey("Q25AEA"))%objectBuckets {
		t.Fatal("Z1006 is not in Q25AEA's bucket")
	}
	if hashKey("Z1006") == hashKey("Q25AEA") {
		t.Fatal("Z1006 shares Q25AEA's key")
	}
	tab := NewTable()
	tab.Add("Q25AEA", Con, 1, 0)
	tab.Add("Z1006", Con, 5, 0)
	tab.Add("Q6HAAA", Con, 2, 0)
	for _, tc := range []struct {
		name string
		val  int32
	}{{"Q25AEA", 1}, {"q25aea", 1}, {"Z1006", 5}, {"Q6HAAA", 2}} {
		if e, ok := tab.Find(tc.name); !ok || e.Value != tc.val || e.Type != Con {
			t.Errorf("Find(%s) = %+v, %v; want the constant %d", tc.name, e, ok, tc.val)
		}
	}
	if _, ok := tab.Find("Q2G2DA"); ok {
		t.Error("Find(Q2G2DA) found a name of the bucket's key that was never added")
	}

	// A name added again is found as its newest symbol, wherever the older
	// one lies in the bucket.
	tab.Add("Q25AEA", Con, 9, 0)
	if e, _ := tab.Find("Q25AEA"); e.Value != 9 {
		t.Errorf("Find(Q25AEA) after adding it again = %+v, want the newest", e)
	}
	if e, _ := tab.Find("Q6HAAA"); e.Value != 2 {
		t.Errorf("Find(Q6HAAA) = %+v", e)
	}

	// The control: without the middle name both are found too.
	tab = NewTable()
	tab.Add("Q25AEA", Con, 1, 0)
	tab.Add("Q6HAAA", Con, 2, 0)
	if e, ok := tab.Find("Q25AEA"); !ok || e.Value != 1 {
		t.Errorf("control: Find(Q25AEA) = %+v, %v", e, ok)
	}
}

// The same among locals, whose buckets are fewer: with Z486 in Q2G2DA's local
// bucket between Q2G2DA and Q6ZVHA, which share a key, Q2G2DA is still found.
// OpenSpin, given PUB main | Q2G2DA, Z486, Q6ZVHA and the statement
// Q2G2DA := 1, reports "Expected an instruction or variable" at Q2G2DA.
func TestLocalBucketKeepsTheOlderName(t *testing.T) {
	if hashKey("Q2G2DA") != hashKey("Q6ZVHA") {
		t.Fatal("Q2G2DA and Q6ZVHA do not share a key")
	}
	if uint32(hashKey("Z486"))%localBuckets != uint32(hashKey("Q2G2DA"))%localBuckets {
		t.Fatal("Z486 is not in Q2G2DA's local bucket")
	}
	tab := NewTable()
	for i, name := range []string{"Q2G2DA", "Z486", "Q6ZVHA"} {
		tab.AddLocal(name, LocLong, int32(4*(i+1)), 0)
	}
	for _, tc := range []struct {
		name string
		val  int32
	}{{"Q2G2DA", 4}, {"Z486", 8}, {"Q6ZVHA", 12}} {
		if e, ok := tab.Find(tc.name); !ok || e.Value != tc.val {
			t.Errorf("Find(%s) among locals = %+v, %v; want the local at %d", tc.name, e, ok, tc.val)
		}
	}
}

// A kept name splits into what it was made of, at each place where a byte of it
// is also a control character or a space, or a digit carries.
func TestSplitNames(t *testing.T) {
	for _, file := range []int{0, 8, 9, 12, 31, 32} {
		if name, got := SplitObjectName(ObjectName("FOO", file)); name != "FOO" || got != file {
			t.Errorf("SplitObjectName of file %d = %q, %d", file, name, got)
		}
	}
	for _, c := range []struct {
		counter uint32
		scope   int
	}{{0, 0}, {9, 9}, {12, 12}, {31, 31}, {0x0100, 32}, {0x1F1F, 1023}} {
		if name, got, ok := SplitLocalLabel(LocalLabel("LOOP", c.counter)); name != "LOOP" || got != c.scope || !ok {
			t.Errorf("SplitLocalLabel of counter %#x = %q, %d, %v; want scope %d", c.counter, name, got, ok, c.scope)
		}
	}
	for _, plain := range []string{"A", "LOOP", "LOOP_RET", "_0000", "\x01\x01\x01\x01"} {
		if name, scope, ok := SplitLocalLabel(plain); ok || name != plain || scope != 0 {
			t.Errorf("SplitLocalLabel(%q) = %q, %d, %v; want it whole", plain, name, scope, ok)
		}
	}
}

func TestNameHelpers(t *testing.T) {
	if got := ObjectName("FOO", 0); got != "FOO\x01" {
		t.Errorf("ObjectName(FOO, 0) = %q", got)
	}
	if got := ObjectName("FOO", 31); got != "FOO\x20" {
		t.Errorf("ObjectName(FOO, 31) = %q", got)
	}
	if got := LocalLabel("LOOP", 0); got != "LOOP\x01\x01\x01\x01" {
		t.Errorf("LocalLabel(LOOP, 0) = %q", got)
	}
	if got := LocalLabel("LOOP", 0x1F030201); got != "LOOP\x02\x03\x04\x20" {
		t.Errorf("LocalLabel(LOOP, 0x1F030201) = %q", got)
	}
	if got := RetName("SUB1"); got != "SUB1_RET" {
		t.Errorf("RetName(SUB1) = %q", got)
	}
	tab := NewTable()
	tab.Add(ObjectName("FOO", 2), ObjCon, 7, 0)
	if e, ok := tab.Find(ObjectName("foo", 2)); !ok || e.Value != 7 {
		t.Errorf("Find of a child's constant = %+v, %v", e, ok)
	}
	if _, ok := tab.Find("FOO"); ok {
		t.Error("a child's constant was found by its bare name")
	}
}
