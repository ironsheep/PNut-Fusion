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
// bucket between them: the older one is no longer found. OpenSpin, given
// CON Q25AEA, Z1006, Q6HAAA, defines Q25AEA a second time in its second CON
// pass, because it no longer finds it there.
func TestHiddenObjectSymbol(t *testing.T) {
	if hashKey("Q25AEA") != hashKey("Q6HAAA") {
		t.Fatal("Q25AEA and Q6HAAA do not share a key")
	}
	if b := uint32(hashKey("Z1006")) % objectBuckets; b != uint32(hashKey("Q25AEA"))%objectBuckets {
		t.Fatal("Z1006 is not in Q25AEA's bucket")
	}
	tab := NewTable()
	tab.Add("Q25AEA", Con, 1, 0)
	tab.Add("Z1006", Con, 5, 0)
	if _, ok := tab.Find("Q25AEA"); !ok {
		t.Fatal("first look-up of Q25AEA missed")
	}
	tab.Add("Q6HAAA", Con, 2, 0)
	if e, ok := tab.Find("Q25AEA"); ok {
		t.Errorf("second look-up of Q25AEA found %+v, want a miss", e)
	}
	for _, name := range []string{"Q6HAAA", "Z1006"} {
		if _, ok := tab.Find(name); !ok {
			t.Errorf("Find(%s) missed", name)
		}
	}

	// The control: with Z1005, which is in another bucket, in the middle,
	// Q25AEA is still found.
	if uint32(hashKey("Z1005"))%objectBuckets == uint32(hashKey("Q25AEA"))%objectBuckets {
		t.Fatal("Z1005 is in Q25AEA's bucket")
	}
	tab = NewTable()
	tab.Add("Q25AEA", Con, 1, 0)
	tab.Add("Z1005", Con, 5, 0)
	tab.Add("Q6HAAA", Con, 2, 0)
	if e, ok := tab.Find("Q25AEA"); !ok || e.Value != 1 {
		t.Errorf("control: Find(Q25AEA) = %+v, %v", e, ok)
	}
}

// The same among locals, whose buckets are fewer. OpenSpin, given
// PUB main | Q2G2DA, Z486, Q6ZVHA and the statement Q2G2DA := 1, reports
// "Expected an instruction or variable" at Q2G2DA. As object symbols the
// three names are all found, because Z486 is not in Q2G2DA's object bucket.
func TestHiddenLocal(t *testing.T) {
	if uint32(hashKey("Z486"))%localBuckets != uint32(hashKey("Q2G2DA"))%localBuckets {
		t.Fatal("Z486 is not in Q2G2DA's local bucket")
	}
	tab := NewTable()
	for i, name := range []string{"Q2G2DA", "Z486", "Q6ZVHA"} {
		tab.AddLocal(name, LocLong, int32(4*(i+1)), 0)
	}
	if e, ok := tab.Find("Q2G2DA"); ok {
		t.Errorf("Find(Q2G2DA) among locals = %+v, want a miss", e)
	}

	if uint32(hashKey("Z486"))%objectBuckets == uint32(hashKey("Q2G2DA"))%objectBuckets {
		t.Fatal("Z486 is in Q2G2DA's object bucket")
	}
	tab = NewTable()
	for i, name := range []string{"Q2G2DA", "Z486", "Q6ZVHA"} {
		tab.Add(name, Con, int32(i), 0)
	}
	if _, ok := tab.Find("Q2G2DA"); !ok {
		t.Error("Find(Q2G2DA) among object symbols missed")
	}

	// The control: without the middle name the local is found.
	tab = NewTable()
	tab.AddLocal("Q2G2DA", LocLong, 4, 0)
	tab.AddLocal("Q6ZVHA", LocLong, 8, 0)
	if e, ok := tab.Find("Q2G2DA"); !ok || e.Value != 4 {
		t.Errorf("control: Find(Q2G2DA) = %+v, %v", e, ok)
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
