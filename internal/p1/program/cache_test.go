package program

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/cache"
	"github.com/ironsheep/PNut-Fusion/internal/p1/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/objfile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// The object cache, over programs of the P1 corpus: a compile whose objects
// the cache serves (warm) leaves what the compile that stored them (cold) left,
// in every part the stages after the compile read.

// openStore opens a new cache folder.
func openStore(t *testing.T) *cache.Store {
	t.Helper()
	return reopen(t, filepath.Join(t.TempDir(), "cache"))
}

// reopen opens the cache folder dir, as a new run does, with no hits or
// misses counted.
func reopen(t *testing.T, dir string) *cache.Store {
	t.Helper()
	s, err := cache.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// outcome is what a compile left, as the stages after it read it.
type outcome struct {
	res     *Result
	err     error
	reached []reach
}

// compileCached compiles as compileWatched does, with the cache store.
func compileCached(dir, top string, cfg Config, store *cache.Store) outcome {
	if store != nil {
		cfg.Cache = &CacheOptions{Store: store, Version: "test"}
	}
	res, reached, err := compileWatched(dir, top, cfg)
	return outcome{res: res, err: err, reached: reached}
}

// methodView is a method as the stages after the compile read it.
type methodView struct {
	Name              string
	Pub               bool
	Params            int
	Locals            int32
	Index, Start, End int
}

// objectView is the text of an object and the objects below it, as the stages
// after the compile read them: all of an Object but its line table, its
// report and what the preprocessor decided of its lines, which an entry does
// not keep.
func objectView(o *Object) string {
	var b strings.Builder
	var walk func(o *Object, depth int)
	walk = func(o *Object, depth int) {
		methods := make([]methodView, len(o.Methods))
		for i, m := range o.Methods {
			methods[i] = methodView{m.Name, m.Pub, m.Params, m.Locals, m.Index, m.Start, m.End}
		}
		fmt.Fprintf(&b, "%*s%s %s %s % x\n", 2*depth, "", o.Name, o.Path, o.Key, o.Bytes)
		fmt.Fprintf(&b, "%*s  file %d %x %+v\n", 2*depth, "", o.File.VarSize, o.File.Program, o.File.Interface)
		fmt.Fprintf(&b, "%*s  %q %+v %d %+v %+v %q %+v %d\n", 2*depth, "",
			o.ChildFiles, methods, o.FirstPubParams, o.Edges, o.Names, o.Dropped, o.Clock, o.Distilled)
		for _, c := range o.Children {
			walk(c, depth+1)
		}
	}
	walk(o, 0)
	return b.String()
}

// sameOutcome fails the test unless warm left what cold did.
func sameOutcome(t *testing.T, warm, cold outcome) {
	t.Helper()
	if (warm.err == nil) != (cold.err == nil) || warm.err != nil && openSpinText(warm.err) != openSpinText(cold.err) {
		t.Fatalf("warm error %v, cold %v", warm.err, cold.err)
	}
	if !slices.Equal(warm.reached, cold.reached) {
		t.Errorf("warm reached %v, cold %v", warm.reached, cold.reached)
	}
	w, c := warm.res, cold.res
	if !slices.Equal(w.Opened, c.Opened) {
		t.Errorf("warm opened %d files, cold %d", len(w.Opened), len(c.Opened))
	}
	if !slices.Equal(w.Messages, c.Messages) {
		t.Errorf("warm messages %v, cold %v", w.Messages, c.Messages)
	}
	if !reflect.DeepEqual(w.State.Defs.All(), c.State.Defs.All()) {
		t.Errorf("warm state %+v, cold %+v", w.State, c.State)
	}
	if warm.err != nil {
		return
	}
	if !slices.Equal(w.Image, c.Image) {
		t.Errorf("warm image of %d bytes, cold %d", len(w.Image), len(c.Image))
	}
	if w.Distilled != c.Distilled {
		t.Errorf("warm distilled %d, cold %d", w.Distilled, c.Distilled)
	}
	if wv, cv := objectView(w.Top), objectView(c.Top); wv != cv {
		t.Errorf("warm objects\n%s\ncold\n%s", wv, cv)
	}
	wl, werr := w.Layout()
	cl, cerr := c.Layout()
	if !reflect.DeepEqual(wl, cl) || (werr == nil) != (cerr == nil) {
		t.Errorf("warm layout %+v (%v), cold %+v (%v)", wl, werr, cl, cerr)
	}
	if !reflect.DeepEqual(w.Listing(), c.Listing()) {
		t.Error("the warm listing is not the cold one")
	}
}

// coldAndWarm compiles the program twice with one cache: the first compile
// fills the cache, the second is served from it. It fails the test unless
// both leave what a compile without the cache does, and returns the second's
// hits.
func coldAndWarm(t *testing.T, dir, top string, cfg Config) (hits int) {
	t.Helper()
	plain := compileCached(dir, top, cfg, nil)
	store := openStore(t)
	cold := compileCached(dir, top, cfg, store)
	sameOutcome(t, cold, plain)
	again := reopen(t, store.Dir())
	warm := compileCached(dir, top, cfg, again)
	sameOutcome(t, warm, plain)
	hits, _ = again.Stats()
	return hits
}

// cachedPrograms are programs of the corpus whose top object has children:
// programs of PROGRAMS, the focused cases of the object tree, a child that
// reads FILE data (ExampleSidDumpPlay), objects that share a child, a define
// handed from one object to the next, a brace comment that is not, and objects nested
// as deep as a program may.
var cachedPrograms = []struct {
	dir, top string
	includes []string
	golden   string
}{
	{dir: "PROGRAMS/FemtoBasic", top: "FemtoBasic.spin", golden: "FemtoBasic.binary.GOLD"},
	{dir: "PROGRAMS/Eight_Talking_Cogs", top: "Eight Talking Cogs.spin", golden: "Eight Talking Cogs.binary.GOLD"},
	{dir: "PROGRAMS/Txx_-_Fast_Serial_Transmitter_for_PASM_and_Spin", top: "txxdemo.spin", golden: "txxdemo.binary.GOLD"},
	{dir: "PROGRAMS/SIDcog_v1.3__ExampleSidDumpPlay", top: "ExampleSidDumpPlay.spin",
		golden: "ExampleSidDumpPlay.binary.GOLD"},
	{dir: "PROGRAMS/GPS_SD_Card_TV_Demo.spin", top: "GPS_SD_Card_TV_Demo.spin", includes: []string{"../lib"},
		golden: "GPS_SD_Card_TV_Demo.I=..%2Flib.binary.GOLD"},
	{dir: "OBJ-tests/define_scope"},
	{dir: "OBJ-tests/incomment_leak"},
	{dir: "OBJ-tests/incomment_leak_control"},
	{dir: "OBJ-tests/dis_u16_wrap"},
	{dir: "OBJ-tests/ext_dedupe"},
	{dir: "OBJ-tests/image_layout_two_files"},
	{dir: "OBJ-tests/dis_lim_4096"},
	{dir: "OBJ-tests/nest_ok"},
}

// Each program compiles warm to what it compiles cold, which is its golden
// where it has one, and the warm compile is served from the cache.
func TestCachedProgramsCompileAsCold(t *testing.T) {
	for _, tc := range cachedPrograms {
		t.Run(tc.dir, func(t *testing.T) {
			dir := filepath.Join(corpus, filepath.FromSlash(tc.dir))
			top := cmp.Or(tc.top, "top.spin")
			if hits := coldAndWarm(t, dir, top, Config{Includes: tc.includes}); hits == 0 {
				t.Error("the warm compile is served nothing, so the test proves nothing")
			}
			if tc.golden == "" {
				return
			}
			warm := compileCached(dir, top, Config{Includes: tc.includes}, openStore(t))
			if want := readGolden(t, filepath.FromSlash(tc.dir), tc.golden); warm.err != nil || !slices.Equal(warm.res.Image, want) {
				t.Errorf("image is not the golden (%v)", warm.err)
			}
		})
	}
}

// Each error golden of walkErrors is the error a warm compile ends with too:
// an entry that cannot stand for its object here, as one whose files would
// pass the most a compile may open (too_many_files) or fill the heap
// (heap_overflow), is not served, and the object compiles to the error.
func TestCachedWalkErrorsAsCold(t *testing.T) {
	for _, tc := range walkErrors {
		if tc.zeros != nil || tc.datOnly {
			continue
		}
		t.Run(tc.dir, func(t *testing.T) {
			dir := filepath.Join(corpus, filepath.FromSlash(tc.dir))
			top := cmp.Or(tc.top, "top.spin")
			coldAndWarm(t, dir, top, Config{EepromSize: tc.eeprom, Includes: tc.includes})
		})
	}
}

// A hit hands on the preprocessor's state its object's compile ended in: here
// an object with a child defines a name, which the object read after it uses.
// Served from the cache, the object hands on the define its compile left, and
// the next object compiles as it does cold.
func TestCachedStateHandedOn(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"top.spin":   "' top\nOBJ\n  m : \"mid\"\n  o : \"other\"\n\nPUB main\n  return m.go + o.go\n",
		"mid.spin":   "' mid\n#define FROM_MID 2\nOBJ\n  l : \"leaf\"\n\nPUB go\n  return l.v\n",
		"leaf.spin":  "' leaf\nPUB v\n  return 1\n",
		"other.spin": "' other\nPUB go\n  return FROM_MID\n",
	})
	cold := compileCached(dir, "top.spin", Config{}, nil)
	if cold.err != nil {
		t.Fatalf("the compile does not hand mid's define on (%v), so the test proves nothing", cold.err)
	}
	if hits := coldAndWarm(t, dir, "top.spin", Config{}); hits == 0 {
		t.Error("no hits: mid.spin was not served")
	}
}

// A hit returns the calls the object makes, and those of the objects below it,
// as the compile that stored it found them: the edges a removal of unused code
// and the memory map read.
func TestCachedEdgesAreTheColdEdges(t *testing.T) {
	dir := filepath.Join(corpus, "PROGRAMS", "FemtoBasic")
	store := openStore(t)
	cold := compileCached(dir, "FemtoBasic.spin", Config{}, store)
	warm := compileCached(dir, "FemtoBasic.spin", Config{}, reopen(t, store.Dir()))
	if cold.err != nil || warm.err != nil {
		t.Fatal(cold.err, warm.err)
	}
	var edges func(o *Object) [][]compile.Edge
	edges = func(o *Object) [][]compile.Edge {
		out := [][]compile.Edge{o.Edges}
		for _, c := range o.Children {
			out = append(out, edges(c)...)
		}
		return out
	}
	got, want := edges(warm.res.Top), edges(cold.res.Top)
	if len(want) < 3 || !reflect.DeepEqual(got, want) {
		t.Errorf("warm edges %v\ncold %v", got, want)
	}
	if len(want[1]) == 0 {
		t.Error("the first child calls nothing, so the test proves little")
	}
}

// A shared child, compiled once for each parent that names it, is stored once
// in the heap and linked by both; served from the cache under one parent, it
// is still the one object both parents link.
func TestCachedSharedChild(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"diamond.spin": "OBJ\n  a : \"da\"\n  b : \"db\"\nPUB main\n  a.go\n  b.go\n",
		"da.spin":      "OBJ\n  c : \"dc\"\nPUB go\n  return c.v + 1\n",
		"db.spin":      "OBJ\n  c : \"dc\"\nPUB go\n  return c.v + 2\n",
		"dc.spin":      "VAR\n  long n\nPUB v\n  return n\n",
	})
	if hits := coldAndWarm(t, dir, "diamond.spin", Config{}); hits != 2 {
		t.Errorf("%d hits, want 2: da.spin, and db.spin, whose child da.spin's entry stored", hits)
	}
	store := openStore(t)
	compileCached(dir, "diamond.spin", Config{}, store)
	warm := compileCached(dir, "diamond.spin", Config{}, reopen(t, store.Dir()))
	if a, b := warm.res.Top.Children[0], warm.res.Top.Children[1]; a.Children[0] != b.Children[0] {
		t.Error("the parents link two objects of dc.spin")
	}
}

// A child that includes a file, found in an include folder, and reads FILE
// data is served whole: the include and the data file are among the files its
// entry vouches for, and a change to either is a miss.
func TestCachedChildIncludeAndData(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"top.spin":  "OBJ\n  k : \"kid\"\nPUB main\n  k.go\n",
		"kid.spin":  "' first line\n#include \"kdefs.spin\"\nPUB go\n  result := byte[@blob][0] + KW\nDAT\nblob  file \"blob.dat\"\n",
		"blob.dat":  "blobbytes\n",
		"defs.spin": "unused\n",
	})
	if err := os.Mkdir(filepath.Join(dir, "inc"), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("inc/kdefs.spin", "CON\n  KW = 3\n")
	cfg := Config{Includes: []string{"inc"}}
	if hits := coldAndWarm(t, dir, "top.spin", cfg); hits != 1 {
		t.Fatalf("%d hits, want 1", hits)
	}
	store := openStore(t)
	compileCached(dir, "top.spin", cfg, store)
	for _, change := range []struct{ name, text string }{
		{"inc/kdefs.spin", "CON\n  KW = 4\n"},
		{"blob.dat", "Blobbytes\n"},
	} {
		write(change.name, change.text)
		s := reopen(t, store.Dir())
		plain := compileCached(dir, "top.spin", cfg, nil)
		got := compileCached(dir, "top.spin", cfg, s)
		sameOutcome(t, got, plain)
		if hits, misses := s.Stats(); hits != 0 || misses != 1 {
			t.Errorf("after a change to %s: %d hits, %d misses; want a miss", change.name, hits, misses)
		}
	}
}

// What decides the bytes of an object is in its key: a define in force, the
// include folders, the alternate preprocessor's rules, the memory size and
// compiling with no preprocessor each make another key, so a compile that
// differs in one is not served the other's objects.
func TestCacheKeyOfEachInput(t *testing.T) {
	dir := filepath.Join(corpus, "OBJ-tests", "define_scope")
	store := openStore(t)
	if o := compileCached(dir, "top.spin", Config{}, store); o.err != nil {
		t.Fatal(o.err)
	}
	for _, c := range []struct {
		name string
		cfg  Config
	}{
		{"a define", Config{Defines: preproc.Defs{}.Define("FAST", "1")}},
		{"another include folder", Config{Includes: []string{"lib"}}},
		{"the alternate rules", Config{Preprocess: preproc.Options{Alternate: true}}},
		{"another memory size", Config{EepromSize: 65536}},
		{"no preprocessor", Config{NoPreprocess: true}},
		{"a parent loaded again after its children", Config{ReloadParents: true}},
	} {
		s := reopen(t, store.Dir())
		compileCached(dir, "top.spin", c.cfg, s)
		if hits, _ := s.Stats(); hits != 0 {
			t.Errorf("%s: %d hits; want none", c.name, hits)
		}
	}
	s := reopen(t, store.Dir())
	compileCached(dir, "top.spin", Config{}, s)
	if hits, misses := s.Stats(); hits == 0 || misses != 0 {
		t.Errorf("the first compile again: %d hits, %d misses; want hits only", hits, misses)
	}
}

// Two programs that share a child but search other include folders store two
// entries of it: the folders are part of the key.
func TestCacheSharedChildOfTwoIncludeFolders(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"one.spin":   "OBJ\n  k : \"kid\"\nPUB main\n  k.go\n",
		"two.spin":   "OBJ\n  k : \"kid\"\nPUB main\n  k.go\n",
		"kid.spin":   "PUB go\n  return 1\n",
		"marker.txt": "",
	})
	for _, sub := range []string{"a", "b"} {
		if err := os.Mkdir(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	store := openStore(t)
	compileCached(dir, "one.spin", Config{Includes: []string{"a"}}, store)
	compileCached(dir, "two.spin", Config{Includes: []string{"b"}}, store)
	bins, err := filepath.Glob(filepath.Join(store.Dir(), "*.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if len(bins) != 2 {
		t.Errorf("%d entries, want 2: one for each include folder", len(bins))
	}
}

// A compile that opens exactly the most files a compile may is served from
// the cache and compiles; one that opens one more fails warm as it does cold,
// with "Too many files!", after the same opens.
func TestCachedFileLimit(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"ok.spin":   "OBJ\n  k : \"kok\"\nPUB main\n",
		"over.spin": "OBJ\n  k : \"kover\"\nPUB main\n",
		// The top is opened twice, before and after its child, and the child
		// once, with each include: 2 + 1 + 2045 opens, and one more.
		"kok.spin":   includes(source.MaxOpens - 3),
		"kover.spin": includes(source.MaxOpens - 2),
		"inc.spin":   "' included\n",
	})
	cfg := Config{ReloadParents: true}
	if hits := coldAndWarm(t, dir, "ok.spin", cfg); hits != 1 {
		t.Errorf("2048 files: %d hits, want 1", hits)
	}
	store := openStore(t)
	ok := compileCached(dir, "ok.spin", cfg, store)
	if ok.err != nil || len(ok.res.Opened) != source.MaxOpens {
		t.Fatalf("2048 files: %v after %d opens", ok.err, len(ok.res.Opened))
	}
	coldAndWarm(t, dir, "over.spin", cfg)
	over := compileCached(dir, "over.spin", cfg, reopen(t, store.Dir()))
	if !errors.Is(over.err, source.ErrTooManyFiles) || len(over.res.Opened) != source.MaxOpens {
		t.Errorf("2049 files: %v after %d opens", over.err, len(over.res.Opened))
	}
}

// A hit stands for the opens of its object's subtree, which count toward the
// most a compile may open: where they would pass it, the entry is not served,
// and the compile fails where the cold one does. kok.spin's entry, stored by a
// program that opens 2048 files, is not served to one that opens two more
// before it, which passes the limit within kok.spin's subtree.
func TestCachedOpensCountTowardTheLimit(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		// ok.spin, kok.spin and kk.spin, then kok.spin and ok.spin again: 5
		// opens, and the includes.
		"ok.spin":   "OBJ\n  k : \"kok\"\nPUB main\n",
		"more.spin": "' two more opens\n#include \"inc.spin\"\n#include \"inc.spin\"\nOBJ\n  k : \"kok\"\nPUB main\n",
		"kok.spin":  "OBJ\n  k : \"kk\"\nPUB go\n",
		"kk.spin":   includes(source.MaxOpens - 5),
		"inc.spin":  "' included\n",
	})
	cfg := Config{ReloadParents: true}
	store := openStore(t)
	if o := compileCached(dir, "ok.spin", cfg, store); o.err != nil {
		t.Fatal(o.err)
	}
	s := reopen(t, store.Dir())
	cold := compileCached(dir, "more.spin", cfg, nil)
	warm := compileCached(dir, "more.spin", cfg, s)
	sameOutcome(t, warm, cold)
	if !errors.Is(warm.err, source.ErrTooManyFiles) {
		t.Errorf("error %v, want too many files", warm.err)
	}
	// kk.spin's own opens are its load's, made before its lookup: its entry
	// stands for none, and is served.
	if hits, misses := s.Stats(); hits != 1 || misses != 1 {
		t.Errorf("%d hits, %d misses; want kok.spin compiled, and kk.spin served", hits, misses)
	}
}

// An entry is served only where the objects of its subtree are new to the
// heap: a child whose entry holds an object a sibling stored first compiles
// instead, and links the sibling's object, as a cold compile does.
func TestCachedEntryNotServedOverTheHeap(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"first.spin": "OBJ\n  b : \"mid\"\nPUB main\n  b.go\n",
		"both.spin":  "OBJ\n  a : \"leaf\"\n  b : \"mid\"\nPUB main\n  a.v\n  b.go\n",
		"mid.spin":   "OBJ\n  c : \"leaf\"\nPUB go\n  return c.v\n",
		"leaf.spin":  "VAR\n  long n\nPUB v\n  return n\n",
	})
	store := openStore(t)
	if o := compileCached(dir, "first.spin", Config{}, store); o.err != nil {
		t.Fatal(o.err)
	}
	s := reopen(t, store.Dir())
	cold := compileCached(dir, "both.spin", Config{}, nil)
	warm := compileCached(dir, "both.spin", Config{}, s)
	sameOutcome(t, warm, cold)
	if hits, misses := s.Stats(); hits != 2 || misses != 1 {
		t.Errorf("%d hits, %d misses; want leaf.spin served twice, and mid.spin, whose entry holds leaf.spin again, compiled", hits, misses)
	}
}

// A compile that serves nothing (NoServe) compiles every object and stores
// each; a compile after it is served every object below the top.
func TestNoServeWritesThrough(t *testing.T) {
	dir := filepath.Join(corpus, "PROGRAMS", "FemtoBasic")
	store := openStore(t)
	compileCached(dir, "FemtoBasic.spin", Config{}, store)
	s := reopen(t, store.Dir())
	cfg := Config{Cache: &CacheOptions{Store: s, Version: "test", NoServe: true}}
	if _, err := compileIn(dir, "FemtoBasic.spin", cfg); err != nil {
		t.Fatal(err)
	}
	if hits, misses := s.Stats(); hits+misses != 0 || s.Written() != 4 {
		t.Errorf("%d hits, %d misses, %d written; want no lookups, and the 4 objects below the top written", hits, misses, s.Written())
	}
	s = reopen(t, store.Dir())
	compileCached(dir, "FemtoBasic.spin", Config{}, s)
	if hits, misses := s.Stats(); hits != 3 || misses != 0 {
		t.Errorf("then %d hits, %d misses; want the 3 children served", hits, misses)
	}
}

// A compile of DAT blocks alone, and the compiles of a removal of unused code,
// neither read the cache nor write it.
func TestCacheUnusedByDatOnlyAndRemoval(t *testing.T) {
	dir := filepath.Join(corpus, "PROGRAMS", "FemtoBasic")
	s := openStore(t)
	for _, cfg := range []Config{{DatOnly: true}, {SkipSizeCheck: true}, {OpensBefore: 1}} {
		cfg.Cache = &CacheOptions{Store: s, Version: "test"}
		_, _ = compileIn(dir, "FemtoBasic.spin", cfg)
	}
	if hits, misses := s.Stats(); hits+misses != 0 || s.Written() != 0 {
		t.Errorf("%d hits, %d misses, %d written; want none", hits, misses, s.Written())
	}
}

// An entry whose payload is a file its manifest vouches for and is not a payload
// of this format stops the compile too, and names the payload.
func TestPayloadOfAnotherFormatStopsTheCompile(t *testing.T) {
	dir := filepath.Join(corpus, "PROGRAMS", "Txx_-_Fast_Serial_Transmitter_for_PASM_and_Spin")
	for _, tc := range []struct {
		name string
		edit func(*cache.Entry)
		want string
	}{
		{"the .dbg payload", func(e *cache.Entry) { e.Dbg = []byte("{}") }, "the .dbg file is missing or is not a payload"},
		{"the .sym payload", func(e *cache.Entry) { e.Sym = []byte("{}") }, "the .sym file is missing or is not a payload"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := openStore(t)
			compileCached(dir, "txxdemo.spin", Config{}, store)
			deps, err := filepath.Glob(filepath.Join(store.Dir(), "*.dep"))
			if err != nil || len(deps) != 1 {
				t.Fatalf("%d entries: %v", len(deps), err)
			}
			key := strings.TrimSuffix(filepath.Base(deps[0]), ".dep")
			hit, err := reopen(t, store.Dir()).Find(key)
			if err != nil || hit == nil {
				t.Fatalf("the entry: %v, %v", hit, err)
			}
			entry := cache.Entry{Bin: hit.Bin, Sym: hit.Sym, Dbg: hit.Dbg, Manifest: hit.Manifest}
			tc.edit(&entry)
			if err := store.Put(key, entry); err != nil {
				t.Fatal(err)
			}
			got := compileCached(dir, "txxdemo.spin", Config{}, reopen(t, store.Dir()))
			if got.err == nil || !strings.Contains(got.err.Error(), tc.want) || !strings.Contains(got.err.Error(), "--cache-clear") {
				t.Errorf("error %v, want one that says %q and to clear the cache", got.err, tc.want)
			}
		})
	}
}

// An entry that cannot be written ends the compile with the error of the write:
// the cache folder here is a file.
func TestCacheThatCannotBeWrittenStopsTheCompile(t *testing.T) {
	dir := filepath.Join(corpus, "PROGRAMS", "Txx_-_Fast_Serial_Transmitter_for_PASM_and_Spin")
	store := openStore(t)
	if err := os.RemoveAll(store.Dir()); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(store.Dir(), []byte("not a folder"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := compileCached(dir, "txxdemo.spin", Config{}, store)
	if _, ok := errors.AsType[*fs.PathError](got.err); !ok {
		t.Errorf("error %v, want the write's *fs.PathError", got.err)
	}
}

// An object whose subtree preprocessed with a message is served with the message.
func TestCachedMessagesAreServed(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"top.spin":   "OBJ\n  k : \"kid\"\nPUB main\n  k.go\n",
		"kid.spin":   "OBJ\n  g : \"grand\"\nPUB go\n  return g.go\n",
		"grand.spin": "#warn from the grandchild\nPUB go\n  return 1\n",
	})
	cfg := Config{Preprocess: preproc.OpenSpin(false)}
	plain := compileCached(dir, "top.spin", cfg, nil)
	if plain.err != nil || len(plain.res.Messages) == 0 {
		t.Fatalf("the compile has no message to serve: %v, %v", plain.err, plain.res)
	}
	if hits := coldAndWarm(t, dir, "top.spin", cfg); hits != 1 {
		t.Errorf("%d hits, want the child served", hits)
	}
}

// An entry stored by a compile whose subtree reached deeper than a program may
// below the object's place is not served where that place is deeper: the
// object compiles there, and fails as it does with no cache.
func TestCachedEntryNotServedBelowTheNestLimit(t *testing.T) {
	const chain = 14
	files := map[string]string{
		"top1.spin": "OBJ\n  c : \"c1\"\nPUB main\n",
		"top2.spin": "OBJ\n  w : \"w1\"\nPUB main\n",
		"w1.spin":   "OBJ\n  w : \"w2\"\nPUB go\n",
		"w2.spin":   "OBJ\n  w : \"w3\"\nPUB go\n",
		"w3.spin":   "OBJ\n  c : \"c1\"\nPUB go\n",
	}
	for i := 1; i <= chain; i++ {
		files[fmt.Sprintf("c%d.spin", i)] = fmt.Sprintf("OBJ\n  c : \"c%d\"\nPUB go\n", i+1)
	}
	files[fmt.Sprintf("c%d.spin", chain)] = "PUB go\n"
	dir := writeFiles(t, files)
	store := openStore(t)
	if o := compileCached(dir, "top1.spin", Config{}, store); o.err != nil {
		t.Fatalf("the chain at the first level does not compile: %v", o.err)
	}
	s := reopen(t, store.Dir())
	warm := compileCached(dir, "top2.spin", Config{}, s)
	sameOutcome(t, warm, compileCached(dir, "top2.spin", Config{}, nil))
	if warm.err == nil {
		t.Error("the chain below three more levels compiles")
	}
	if hits, _ := s.Stats(); hits != 0 {
		t.Errorf("%d hits, want none: no entry fits below the limit", hits)
	}
}

// An entry whose subtree holds a file that is an ancestor of the place it would
// be served at is not served: the object compiles there, and is refused as it
// is with no cache. E defines GUARD and names A, which names E unless GUARD is
// defined, so A below E is a leaf and E below A is circular.
func TestCachedEntryNotServedBelowItsOwnSubtree(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"top1.spin": "OBJ\n  e : \"E\"\nPUB main\n  e.go\n",
		"top2.spin": "OBJ\n  a : \"A\"\nPUB main\n  a.go\n",
		"E.spin":    "#define GUARD 1\nOBJ\n  a : \"A\"\nPUB go\n  a.go\n",
		"A.spin":    "#ifndef GUARD\nOBJ\n  e : \"E\"\n#endif\nPUB go\n  return 1\n",
	})
	store := openStore(t)
	if o := compileCached(dir, "top1.spin", Config{}, store); o.err != nil {
		t.Fatalf("A below E does not compile: %v", o.err)
	}
	s := reopen(t, store.Dir())
	warm := compileCached(dir, "top2.spin", Config{}, s)
	plain := compileCached(dir, "top2.spin", Config{}, nil)
	if plain.err == nil {
		t.Fatal("E below A compiles, so the test proves nothing")
	}
	sameOutcome(t, warm, plain)
	if hits, _ := s.Stats(); hits != 0 {
		t.Errorf("%d hits, want none: E's entry holds A, which is above it", hits)
	}
}

// An entry's note is stamped with the time the compile was given.
func TestCachedEntryNoteHoldsTheTime(t *testing.T) {
	dir := filepath.Join(corpus, "PROGRAMS", "Txx_-_Fast_Serial_Transmitter_for_PASM_and_Spin")
	store := openStore(t)
	cfg := Config{Cache: &CacheOptions{Store: store, Version: "test", Now: time.UnixMilli(1234567)}}
	if _, err := compileIn(dir, "txxdemo.spin", cfg); err != nil {
		t.Fatal(err)
	}
	notes, err := filepath.Glob(filepath.Join(store.Dir(), "*.meta"))
	if err != nil || len(notes) != 1 {
		t.Fatalf("%d notes: %v", len(notes), err)
	}
	data, err := os.ReadFile(notes[0])
	if err != nil || !strings.Contains(string(data), `"timestamp": 1234567`) {
		t.Errorf("note %s, %v; want the timestamp 1234567", data, err)
	}
}

// The payload of an entry is refused when it is not one of this format: it is
// not JSON, a text is not base 64, a version or a list is missing, an object's
// key or its program size is wrong, or a record names a child that is not
// there.
func TestPayloadsOfAnotherFormatAreRefused(t *testing.T) {
	store := openStore(t)
	for _, data := range []string{"not json", `{"paths":[1]}`, "{}", `{"cacheFormatVersion":0}`} {
		if _, err := decodeReplay([]byte(data)); err == nil {
			t.Errorf("decodeReplay(%s) took it", data)
		}
	}
	good, err := encodeReplay(replayPayload{State: stateRecord{Defs: []defRecord{}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeReplay(good); err != nil {
		t.Errorf("decodeReplay of a payload encodeReplay made: %v", err)
	}

	bin := make([]byte, objfile.HeaderSize)
	record := func(edit func(*objectRecord)) objectRecord {
		r := objectRecord{Key: strings.Repeat("00", len(Key{})), Bytes: bin, Interface: []objfile.Entry{}}
		if edit != nil {
			edit(&r)
		}
		return r
	}
	payload := func(version int, own objectRecord, stored ...objectRecord) string {
		data, err := json.Marshal(objectsPayload{Version: version, Own: own, Stored: stored})
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	badKey := func(r *objectRecord) { r.Key = "zz" }
	noChild := func(r *objectRecord) { r.Children = []int{3} }
	badSize := func(r *objectRecord) { r.Program = -1 }
	for _, tc := range []struct{ name, data string }{
		{"not JSON", "not json"},
		{"another version", payload(0, record(nil), record(nil))},
		{"no list of stored objects", payload(cache.FormatVersion, record(nil))},
		{"a stored object with a key of another size", payload(cache.FormatVersion, record(nil), record(func(r *objectRecord) { r.Key = "00" }))},
		{"a stored object with a key that is not hex", payload(cache.FormatVersion, record(nil), record(badKey))},
		{"a stored object that names a child that is not there", payload(cache.FormatVersion, record(nil), record(noChild))},
		{"an own object with a program size below 0", payload(cache.FormatVersion, record(badSize), record(nil))},
		{"an own object with a key that is not hex", payload(cache.FormatVersion, record(badKey), record(nil))},
		{"an own object that names a child that is not there", payload(cache.FormatVersion, record(noChild), record(nil))},
	} {
		if _, _, err := decodeObjects([]byte(tc.data), bin, store); err == nil {
			t.Errorf("%s: decodeObjects took it", tc.name)
		}
	}
	if own, stored, err := decodeObjects([]byte(payload(cache.FormatVersion, record(nil), record(nil))), bin, store); err != nil || own == nil || len(stored) != 1 {
		t.Errorf("a payload of the format: %v, %d stored, %v", own, len(stored), err)
	}
}

// An object is made into a record only when the objects it links are among those
// stored with it.
func TestEncodeObjectsNeedsTheChildrenStored(t *testing.T) {
	store := openStore(t)
	child := &Object{Name: "child"}
	parent := &Object{Name: "parent", Children: []*Object{child}}
	if _, ok := encodeObjects(parent, []*Object{child}, store); !ok {
		t.Error("an object whose child is stored is not encoded")
	}
	if _, ok := encodeObjects(parent, nil, store); ok {
		t.Error("an object whose child is not stored is encoded")
	}
	if _, ok := encodeObjects(child, []*Object{parent}, store); ok {
		t.Error("a stored object whose child is not stored is encoded")
	}
}

// A damaged entry stops the compile, and says to clear the cache.
func TestDamagedEntryStopsTheCompile(t *testing.T) {
	dir := filepath.Join(corpus, "PROGRAMS", "Txx_-_Fast_Serial_Transmitter_for_PASM_and_Spin")
	store := openStore(t)
	compileCached(dir, "txxdemo.spin", Config{}, store)
	dbgs, err := filepath.Glob(filepath.Join(store.Dir(), "*.dbg"))
	if err != nil || len(dbgs) != 1 {
		t.Fatalf("%d entries: %v", len(dbgs), err)
	}
	if err := os.WriteFile(dbgs[0], []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := compileCached(dir, "txxdemo.spin", Config{}, reopen(t, store.Dir()))
	if got.err == nil || !strings.Contains(got.err.Error(), "--cache-clear") {
		t.Errorf("error %v, want one that says to clear the cache", got.err)
	}
}
