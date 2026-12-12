package cache_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/cache"
)

func p1Inputs() cache.KeyInputs {
	return cache.KeyInputs{
		Target:     cache.P1,
		Name:       "obj.spin",
		Lines:      []string{"PUB main\r  return 1\r"},
		Version:    "1.53.2",
		Root:       "/project/app",
		Defs:       []cache.Define{{Name: "__SPIN__", Value: "1"}, {Name: "__TARGET__", Value: "P1"}},
		Rules:      "unified",
		MemorySize: 32768,
	}
}

// The chip is part of every key: the same inputs for the two chips are two
// entries, so neither is served to a compile for the other.
func TestKeyNamesTheTarget(t *testing.T) {
	s := open(t)
	p1, p2 := p1Inputs(), p1Inputs()
	p2.Target = cache.P2
	if s.Key(p1) == s.Key(p2) {
		t.Error("a P1 and a P2 object share a key")
	}
}

// Each input of a P1 object that can change what it compiles to changes the
// key.
func TestKeyChangesWithEveryP1Input(t *testing.T) {
	s := open(t)
	base := s.Key(p1Inputs())
	for _, c := range []struct {
		name string
		edit func(*cache.KeyInputs)
	}{
		{"a define", func(in *cache.KeyInputs) { in.Defs = append(in.Defs, cache.Define{Name: "FAST", Value: "1"}) }},
		{"a define's text", func(in *cache.KeyInputs) { in.Defs[1].Value = "P2" }},
		{"a define's case", func(in *cache.KeyInputs) { in.Defs[1].Name = "__target__" }},
		{"the brace comment the text begins inside", func(in *cache.KeyInputs) { in.InComment = 1 }},
		{"the preprocessor's rules", func(in *cache.KeyInputs) { in.Rules = "openspin alternate" }},
		{"compiling as written", func(in *cache.KeyInputs) { in.NoPreprocess = true }},
		{"the memory size", func(in *cache.KeyInputs) { in.MemorySize = 65536 }},
		{"the working folder", func(in *cache.KeyInputs) { in.Root = "/project/other" }},
		{"a search folder", func(in *cache.KeyInputs) { in.Includes = []string{"lib"} }},
	} {
		in := p1Inputs()
		in.Defs = append([]cache.Define(nil), in.Defs...)
		c.edit(&in)
		if got := s.Key(in); got == base {
			t.Errorf("%s does not change the key", c.name)
		}
	}
}

// A define's name and its text are framed apart: a name that runs into its
// text cannot make two inputs one key.
func TestKeyDefinesAreFramed(t *testing.T) {
	s := open(t)
	a, b := p1Inputs(), p1Inputs()
	a.Defs = []cache.Define{{Name: "AB", Value: "C"}}
	b.Defs = []cache.Define{{Name: "A", Value: "BC"}}
	if s.Key(a) == s.Key(b) {
		t.Error("two splits of one define share a key")
	}
}

// An entry a compiler of format 1, v0.1.0, stored is not read: its manifest
// names another format, so it is a miss, not a hit and not damage.
func TestAnEntryOfFormatOneIsAMiss(t *testing.T) {
	s := open(t)
	key := strings.Repeat("9", 64)
	if err := s.Put(key, entry(1, 2, 3)); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(s.Dir(), key+".dep")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	old := strings.Replace(string(data), `"cacheFormatVersion":2`, `"cacheFormatVersion":1`, 1)
	if old == string(data) {
		t.Fatalf("the manifest does not name format 2: %s", data)
	}
	if err := os.WriteFile(path, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	if hit, err := s.Lookup(key); hit != nil || err != nil {
		t.Errorf("an entry of format 1: %v, %v", hit, err)
	}
	if hits, misses := s.Stats(); hits != 0 || misses != 1 {
		t.Errorf("%d hits, %d misses", hits, misses)
	}
}

// A path a payload keeps gives back, from Unscope, the path that was kept,
// whatever it is: an absolute one is kept relative to the folder that holds the
// cache folder, and any other is kept as it is, even one that begins as a kept
// path does.
func TestScopeAndUnscopeAreInverse(t *testing.T) {
	s := open(t)
	parent := filepath.Dir(s.Dir())
	for _, p := range []string{
		filepath.Join(parent, "app", "top.spin"),
		filepath.Join(filepath.Dir(parent), "elsewhere", "x.spin"),
		"inc/x.spin",
		"",
		"\x00s" + "app/top.spin",
		"\x00u" + "plain",
		"\x00",
	} {
		if got := s.Unscope(s.Scope(p)); got != p {
			t.Errorf("Unscope(Scope(%q)) = %q", p, got)
		}
	}
}

// A scoped path that is already absolute, as one is kept when it has no form
// relative to the scope, is given back as it is and not joined to the scope.
func TestUnscopeGivesBackAScopedAbsolutePath(t *testing.T) {
	s := open(t)
	abs := filepath.Join(t.TempDir(), "elsewhere", "x.spin")
	if got := s.Unscope("\x00s" + filepath.ToSlash(abs)); got != abs {
		t.Errorf("Unscope of a scoped absolute path = %q, want %q", got, abs)
	}
}

// A path inside the scope is kept relative to it, so that the copy of a project
// that holds a copy of the cache folder keeps the same paths; one outside it,
// and a path that is not absolute, are kept as they are.
func TestScopeIsToldByItsMarker(t *testing.T) {
	at := func(parent string) *cache.Store {
		s, err := cache.Open(filepath.Join(parent, ".cache"))
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	a, b := at(t.TempDir()), at(t.TempDir())
	inA, inB := filepath.Join(filepath.Dir(a.Dir()), "app", "top.spin"), filepath.Join(filepath.Dir(b.Dir()), "app", "top.spin")
	if a.Scope(inA) != b.Scope(inB) {
		t.Errorf("one project at two places is kept as %q and %q", a.Scope(inA), b.Scope(inB))
	}
	if got := b.Unscope(a.Scope(inA)); got != inB {
		t.Errorf("the path in the other copy is %q, want %q", got, inB)
	}
	if got := a.Scope("inc/x.spin"); got != "inc/x.spin" {
		t.Errorf("a relative path is kept as %q", got)
	}
	if got := a.Scope(inA); got == filepath.ToSlash(inA) || got == "app/top.spin" {
		t.Errorf("a path inside the scope carries no marker: %q", got)
	}
}

// Find counts nothing; Served and Missed count the outcome the compile reports,
// and Lookup is Find and the count of what it found.
func TestFindCountsNothingUntilTheOutcomeIsReported(t *testing.T) {
	s := open(t)
	key := strings.Repeat("c", 64)
	if err := s.Put(key, entry(1)); err != nil {
		t.Fatal(err)
	}
	if hit, err := s.Find(key); hit == nil || err != nil {
		t.Fatalf("Find: %v, %v", hit, err)
	}
	if hit, err := s.Find(strings.Repeat("d", 64)); hit != nil || err != nil {
		t.Fatalf("Find of none: %v, %v", hit, err)
	}
	if hits, misses := s.Stats(); hits != 0 || misses != 0 {
		t.Fatalf("Find counted %d hits, %d misses", hits, misses)
	}
	s.Served()
	s.Missed()
	s.Missed()
	if hits, misses := s.Stats(); hits != 1 || misses != 2 {
		t.Errorf("%d hits, %d misses; want 1 and 2", hits, misses)
	}
	if _, err := s.Lookup(key); err != nil {
		t.Fatal(err)
	}
	if hits, misses := s.Stats(); hits != 2 || misses != 2 {
		t.Errorf("after Lookup: %d hits, %d misses; want 2 and 2", hits, misses)
	}
}

// Written counts the entries stored.
func TestWrittenCountsTheEntriesStored(t *testing.T) {
	s := open(t)
	for _, k := range []string{strings.Repeat("a", 64), strings.Repeat("b", 64)} {
		if err := s.Put(k, entry(1)); err != nil {
			t.Fatal(err)
		}
	}
	if n := s.Written(); n != 2 {
		t.Errorf("written %d, want 2", n)
	}
}
