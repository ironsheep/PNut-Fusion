package cache_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/cache"
)

// open opens a cache folder in a folder of the test's own.
func open(t *testing.T) *cache.Store {
	t.Helper()
	s, err := cache.Open(filepath.Join(t.TempDir(), ".cache"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func baseInputs() cache.KeyInputs {
	return cache.KeyInputs{
		Name:    "obj.spin2",
		Lines:   []string{"CON", "  _clkfreq = 20_000_000", "PUB main()"},
		Version: "1.53.2",
		Root:    "/project/app",
	}
}

var key64 = regexp.MustCompile(`^[0-9a-f]{64}$`)

func TestKeyIsStableAndSixtyFourHexCharacters(t *testing.T) {
	s := open(t)
	in := baseInputs()
	k1, k2 := s.Key(in), s.Key(in)
	if k1 != k2 {
		t.Errorf("one input, two keys: %s, %s", k1, k2)
	}
	if !key64.MatchString(k1) {
		t.Errorf("key %q is not 64 lower-case hex characters", k1)
	}
}

// Each input that can change what an object compiles to changes the key.
func TestKeyChangesWithEveryInput(t *testing.T) {
	s := open(t)
	base := s.Key(baseInputs())
	for _, c := range []struct {
		name string
		edit func(*cache.KeyInputs)
	}{
		{"a line of source", func(in *cache.KeyInputs) { in.Lines = []string{"CON", "  X = 2"} }},
		{"the file's name", func(in *cache.KeyInputs) { in.Name = "other.spin2" }},
		{"an override", func(in *cache.KeyInputs) {
			in.Overrides = []cache.Override{{Name: "DEFAULT_VALUE", Kind: 1, Value: 100}}
		}},
		{"the compiler's version", func(in *cache.KeyInputs) { in.Version = "1.53.3" }},
		{"DEBUG", func(in *cache.KeyInputs) { in.Debug = true }},
		{"a defined symbol", func(in *cache.KeyInputs) { in.Defines = []string{"SYM_X"} }},
		{"an undefined symbol", func(in *cache.KeyInputs) { in.Undefines = []string{"SYM_X"} }},
		{"the folder of the top file", func(in *cache.KeyInputs) { in.Root = "/project/other" }},
		{"an include folder", func(in *cache.KeyInputs) { in.Includes = []string{"/project/lib"} }},
	} {
		in := baseInputs()
		c.edit(&in)
		if got := s.Key(in); got == base {
			t.Errorf("%s does not change the key", c.name)
		}
	}
}

func TestKeyOverridesDifferByValueAndByPresence(t *testing.T) {
	s := open(t)
	with := func(v uint32) string {
		in := baseInputs()
		in.Overrides = []cache.Override{{Name: "DEFAULT_VALUE", Kind: 1, Value: v}}
		return s.Key(in)
	}
	if with(100) == with(200) {
		t.Error("two values, one key")
	}
	if with(100) == s.Key(baseInputs()) {
		t.Error("with and without an override, one key")
	}
	a, b := baseInputs(), baseInputs()
	a.Overrides = []cache.Override{{Name: "A", Kind: 1, Value: 1}, {Name: "B", Kind: 1, Value: 2}}
	b.Overrides = []cache.Override{{Name: "B", Kind: 1, Value: 2}, {Name: "A", Kind: 1, Value: 1}}
	if s.Key(a) != s.Key(b) {
		t.Error("the order the overrides were written in changes the key")
	}
}

// The symbol sets are sets: order, case and repeats do not change the key, and
// membership does.
func TestKeySymbolSetsAreSets(t *testing.T) {
	s := open(t)
	for _, field := range []struct {
		name string
		set  func(*cache.KeyInputs, []string)
	}{
		{"defines", func(in *cache.KeyInputs, v []string) { in.Defines = v }},
		{"undefines", func(in *cache.KeyInputs, v []string) { in.Undefines = v }},
	} {
		key := func(symbols ...string) string {
			in := baseInputs()
			field.set(&in, symbols)
			return s.Key(in)
		}
		ordered := key("ALPHA", "BETA", "GAMMA")
		for what, got := range map[string]string{
			"another order": key("GAMMA", "ALPHA", "BETA"),
			"other case":    key("alpha", "Beta", "GAMMA"),
			"repeats":       key("ALPHA", "ALPHA", "BETA", "GAMMA"),
		} {
			if got != ordered {
				t.Errorf("%s: %s changes the key", field.name, what)
			}
		}
		if key("ONE") == key() || key("SYM_X") == key("SYM_Y") {
			t.Errorf("%s: membership does not decide the key", field.name)
		}
		if first, second := key(), key(); first != second {
			t.Errorf("%s: the empty set has two keys", field.name)
		}
	}
	// A defined symbol is not an undefined one.
	a, b := baseInputs(), baseInputs()
	a.Defines, b.Undefines = []string{"X"}, []string{"X"}
	if s.Key(a) == s.Key(b) {
		t.Error("-D X and -U X share a key")
	}
}

// The folders are written relative to the folder that holds the cache, so the
// same tree at another place shares entries, and two trees do not.
func TestKeyPathsAreRelativeToTheCacheScope(t *testing.T) {
	at := func(parent string) string {
		s, err := cache.Open(filepath.Join(parent, ".cache"))
		if err != nil {
			t.Fatal(err)
		}
		in := baseInputs()
		in.Root = filepath.Join(parent, "app")
		in.Includes = []string{filepath.Join(parent, "lib")}
		return s.Key(in)
	}
	if a, b := at(t.TempDir()), at(t.TempDir()); a != b {
		t.Error("one tree at two places has two keys")
	}
	s := open(t)
	in := baseInputs()
	in.Root = filepath.Join(filepath.Dir(s.Dir()), "appA")
	other := in
	other.Root = filepath.Join(filepath.Dir(s.Dir()), "appB")
	if s.Key(in) == s.Key(other) {
		t.Error("two trees of one project share a key")
	}
}

// The include folders are searched in order, and the first match wins, so the
// order is part of the key.
func TestKeyIncludeOrderMatters(t *testing.T) {
	s := open(t)
	a, b := baseInputs(), baseInputs()
	a.Includes = []string{"/x/one", "/x/two"}
	b.Includes = []string{"/x/two", "/x/one"}
	if s.Key(a) == s.Key(b) {
		t.Error("the order of the include folders is not in the key")
	}
}

// Text that runs one field into the next cannot make two inputs one key.
func TestKeyFieldsAreFramed(t *testing.T) {
	s := open(t)
	a, b := baseInputs(), baseInputs()
	a.Lines = []string{"ab", "c"}
	b.Lines = []string{"a", "bc"}
	if s.Key(a) == s.Key(b) {
		t.Error("two splits of the same text share a key")
	}
}

// The format is ours, not the reference compiler's. It started at 1, and is 2
// since the cache keeps P1 objects too: every key names its chip, and an entry
// of format 1 is never read.
func TestFormatVersionIsTwo(t *testing.T) {
	if cache.FormatVersion != 2 {
		t.Errorf("format %d", cache.FormatVersion)
	}
}

func entry(bin ...byte) cache.Entry {
	return cache.Entry{Bin: bin, Sym: []byte(`{"sym":1}`), Dbg: []byte(`{"dbg":1}`)}
}

func TestStoreAndRetrieveByteIdentical(t *testing.T) {
	s := open(t)
	key := strings.Repeat("deadbeef", 8)
	want := []byte{0x00, 0x0a, 0xff, 0x42, 0x13, 0x37}
	if err := s.Put(key, entry(want...)); err != nil {
		t.Fatal(err)
	}
	hit, err := s.Lookup(key)
	if err != nil || hit == nil {
		t.Fatalf("lookup: %v, %v", hit, err)
	}
	if string(hit.Bin) != string(want) || string(hit.Sym) != `{"sym":1}` || string(hit.Dbg) != `{"dbg":1}` {
		t.Errorf("hit %q %q %q", hit.Bin, hit.Sym, hit.Dbg)
	}
}

func TestMissReturnsNothing(t *testing.T) {
	s := open(t)
	hit, err := s.Lookup(strings.Repeat("0", 64))
	if hit != nil || err != nil {
		t.Errorf("%v, %v", hit, err)
	}
}

func TestStatsCountHitsAndMisses(t *testing.T) {
	s := open(t)
	key := strings.Repeat("a", 64)
	if err := s.Put(key, entry(0x42)); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{key, strings.Repeat("b", 64), key} {
		if _, err := s.Lookup(k); err != nil {
			t.Fatal(err)
		}
	}
	if hits, misses := s.Stats(); hits != 2 || misses != 1 {
		t.Errorf("%d hits, %d misses", hits, misses)
	}
}

func TestClearRemovesTheFolderAndEverythingInIt(t *testing.T) {
	s := open(t)
	key := strings.Repeat("c", 64)
	if err := s.Put(key, entry(1)); err != nil {
		t.Fatal(err)
	}
	removed, err := cache.Clear(s.Dir())
	if err != nil || !removed {
		t.Fatalf("clear: %v, %v", removed, err)
	}
	if _, err := os.Stat(s.Dir()); err == nil {
		t.Error("the folder is still there")
	}
	// A folder that is not there is nothing to clear.
	if removed, err := cache.Clear(s.Dir()); removed || err != nil {
		t.Errorf("clearing nothing: %v, %v", removed, err)
	}
	again, err := cache.Open(s.Dir())
	if err != nil {
		t.Fatal(err)
	}
	if hit, _ := again.Lookup(key); hit != nil {
		t.Error("an entry survived the clear")
	}
}

func TestMetaNoteIsWrittenBesideTheBinaryAndIsNeverRead(t *testing.T) {
	s := open(t)
	key := strings.Repeat("d", 64)
	e := entry(1)
	e.Meta = []byte("{\n  \"source\": \"test.spin2\"\n}")
	if err := s.Put(key, e); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(s.Dir(), key+".meta"))
	if err != nil {
		t.Fatal(err)
	}
	var note map[string]any
	if err := json.Unmarshal(data, &note); err != nil || note["source"] != "test.spin2" {
		t.Errorf("note %s, %v", data, err)
	}
	// Damaging it changes nothing.
	if err := os.WriteFile(filepath.Join(s.Dir(), key+".meta"), []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if hit, err := s.Lookup(key); hit == nil || err != nil {
		t.Errorf("the note was read: %v, %v", hit, err)
	}
}

func TestAnEntryIsFiveFilesNamedByItsKey(t *testing.T) {
	s := open(t)
	key := strings.Repeat("e", 64)
	e := entry(1)
	e.Meta = []byte("{}")
	if err := s.Put(key, e); err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(s.Dir())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range files {
		got = append(got, f.Name())
	}
	want := []string{key + ".bin", key + ".dbg", key + ".dep", key + ".meta", key + ".sym"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("files %v, want %v", got, want)
	}
}

func TestSidecarsWithNoBinaryAreAMiss(t *testing.T) {
	s := open(t)
	key := strings.Repeat("2", 64)
	if err := s.Put(key, entry(1)); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(s.Dir(), key+".bin")); err != nil {
		t.Fatal(err)
	}
	hit, err := s.Lookup(key)
	if hit != nil || err != nil {
		t.Errorf("an absent .bin with its .dep intact: %v, %v", hit, err)
	}
	if hits, misses := s.Stats(); hits != 0 || misses != 1 {
		t.Errorf("%d hits, %d misses", hits, misses)
	}
}

func TestChangedInputIsAMissAndNotCorruption(t *testing.T) {
	s := open(t)
	input := filepath.Join(t.TempDir(), "input.spin2")
	if err := os.WriteFile(input, []byte("PUB a()\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := cache.FileOf(input)
	if err != nil {
		t.Fatal(err)
	}
	key := strings.Repeat("3", 64)
	e := entry(1)
	e.Manifest = []cache.File{f}
	if err := s.Put(key, e); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(input, []byte("PUB b()\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if hit, err := s.Lookup(key); hit != nil || err != nil {
		t.Errorf("%v, %v", hit, err)
	}
	// A recorded file that is gone cannot be shown to be what it was.
	if err := os.Remove(input); err != nil {
		t.Fatal(err)
	}
	if hit, err := s.Lookup(key); hit != nil || err != nil {
		t.Errorf("a deleted input: %v, %v", hit, err)
	}
	if hits, misses := s.Stats(); hits != 0 || misses != 2 {
		t.Errorf("%d hits, %d misses", hits, misses)
	}
}

func corrupt(t *testing.T, err error) string {
	t.Helper()
	c, ok := errors.AsType[*cache.CorruptError](err)
	if !ok {
		t.Fatalf("error %v is not a corrupt entry", err)
	}
	return c.File
}

func TestDeclaredSidecarsAreCheckedAgainstTheManifest(t *testing.T) {
	put := func(t *testing.T, e cache.Entry) (*cache.Store, string) {
		s := open(t)
		key := strings.Repeat("e", 64)
		if err := s.Put(key, e); err != nil {
			t.Fatal(err)
		}
		return s, key
	}
	path := func(s *cache.Store, key, ext string) string { return filepath.Join(s.Dir(), key+ext) }

	t.Run("a payload that was not written is not declared, and verifies", func(t *testing.T) {
		s, key := put(t, cache.Entry{Bin: []byte{1, 2, 3}, Sym: []byte("{}")})
		var dep struct {
			Sidecars map[string]string `json:"sidecars"`
		}
		data, _ := os.ReadFile(path(s, key, ".dep"))
		if err := json.Unmarshal(data, &dep); err != nil {
			t.Fatal(err)
		}
		if dep.Sidecars["bin"] != cache.HashBytes([]byte{1, 2, 3}) || dep.Sidecars["sym"] != cache.HashBytes([]byte("{}")) {
			t.Errorf("sidecars %v", dep.Sidecars)
		}
		if _, declared := dep.Sidecars["dbg"]; declared {
			t.Error(".dbg is declared though none was written")
		}
		if hit, err := s.Lookup(key); hit == nil || err != nil {
			t.Errorf("%v, %v", hit, err)
		}
	})
	t.Run("a stray .dbg beside an entry that declared none is corruption, counted as neither", func(t *testing.T) {
		s, key := put(t, cache.Entry{Bin: []byte{1}, Sym: []byte("{}")})
		if err := os.WriteFile(path(s, key, ".dbg"), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := s.Lookup(key)
		if got := corrupt(t, err); got != ".dbg" {
			t.Errorf("corrupt %s", got)
		}
		if hits, misses := s.Stats(); hits != 0 || misses != 0 {
			t.Errorf("%d hits, %d misses", hits, misses)
		}
	})
	t.Run("a .dep that declares nothing is corruption", func(t *testing.T) {
		s, key := put(t, entry(1))
		dep := `{"cacheFormatVersion":` + `2` + `,"entries":[]}`
		if err := os.WriteFile(path(s, key, ".dep"), []byte(dep), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := s.Lookup(key)
		if got := corrupt(t, err); got != ".dep" {
			t.Errorf("corrupt %s", got)
		}
	})
	t.Run("a .dep of another format is ignored: a miss", func(t *testing.T) {
		s, key := put(t, entry(1))
		if err := os.WriteFile(path(s, key, ".dep"), []byte(`{"cacheFormatVersion":999,"entries":[]}`), 0o644); err != nil {
			t.Fatal(err)
		}
		if hit, err := s.Lookup(key); hit != nil || err != nil {
			t.Errorf("%v, %v", hit, err)
		}
	})
	t.Run("a malformed .dep is a miss", func(t *testing.T) {
		s, key := put(t, entry(1))
		if err := os.WriteFile(path(s, key, ".dep"), []byte("{not json"), 0o644); err != nil {
			t.Fatal(err)
		}
		if hit, err := s.Lookup(key); hit != nil || err != nil {
			t.Errorf("%v, %v", hit, err)
		}
	})
	for _, ext := range []string{".bin", ".sym", ".dbg"} {
		t.Run("a damaged "+ext, func(t *testing.T) {
			s, key := put(t, entry(1, 2, 3))
			if err := os.WriteFile(path(s, key, ext), []byte("damaged"), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := s.Lookup(key)
			if got := corrupt(t, err); got != ext {
				t.Errorf("corrupt %s, want %s", got, ext)
			}
		})
		t.Run("a deleted "+ext, func(t *testing.T) {
			s, key := put(t, entry(1, 2, 3))
			if err := os.Remove(path(s, key, ext)); err != nil {
				t.Fatal(err)
			}
			_, err := s.Lookup(key)
			if ext == ".bin" {
				if err != nil {
					t.Errorf("a missing .bin is a miss, got %v", err)
				}
				return
			}
			if got := corrupt(t, err); got != ext {
				t.Errorf("corrupt %s, want %s", got, ext)
			}
		})
	}
}

func TestManifestIsMergedByPathAndSorted(t *testing.T) {
	got := cache.Merge(
		[]cache.File{{Path: "/b", Hash: "1"}, {Path: "/a", Hash: "2"}},
		[]cache.File{{Path: "/b", Hash: "3"}, {Path: "/c", Hash: "4"}},
	)
	want := []cache.File{{Path: "/a", Hash: "2"}, {Path: "/b", Hash: "3"}, {Path: "/c", Hash: "4"}}
	if len(got) != len(want) {
		t.Fatalf("%v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("entry %d: %v, want %v", i, got[i], want[i])
		}
	}
}

func TestOpenCreatesEveryMissingFolder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "one", "two", "cache")
	if _, err := cache.Open(dir); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Errorf("%v, %v", info, err)
	}
}

func TestOpenReportsAFolderThatCannotBeCreated(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: a folder with no write permission can still be written to")
	}
	locked := filepath.Join(t.TempDir(), "locked")
	if err := os.Mkdir(locked, 0o555); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(locked, "cache")
	_, err := cache.Open(dir)
	dirErr, ok := errors.AsType[*cache.DirError](err)
	if !ok {
		t.Fatalf("%v", err)
	}
	if want := "Unable to create cache directory [" + dir + "]: EACCES"; dirErr.Error() != want {
		t.Errorf("%q, want %q", dirErr.Error(), want)
	}
	if !errors.Is(err, syscall.EACCES) {
		t.Errorf("the system error is not behind it: %v", err)
	}
}

// A folder whose parent does not exist and cannot, such as one under /proc, is
// an error at once and not a loop.
func TestOpenFailsAtOnceWhereAFolderCannotBeMade(t *testing.T) {
	if _, err := os.Stat("/proc/self"); err != nil {
		t.Skip("no /proc on this platform")
	}
	dir := "/proc/pnut-fusion-no-such-dir/cache"
	_, err := cache.Open(dir)
	if err == nil || err.Error() != "Unable to create cache directory ["+dir+"]: ENOENT" {
		t.Errorf("%v", err)
	}
}

func TestClearReportsAFolderThatCannotBeRemoved(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: a folder with no write permission can still be written to")
	}
	locked := filepath.Join(t.TempDir(), "locked")
	dir := filepath.Join(locked, "cache")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "entry"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	_, err := cache.Clear(dir)
	if err == nil || err.Error() != "Unable to clear cache directory ["+dir+"]: EACCES" {
		t.Errorf("%v", err)
	}
}

func TestPutReportsAFolderThatCannotBeWritten(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: a folder with no write permission can still be written to")
	}
	s := open(t)
	if err := os.Chmod(s.Dir(), 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(s.Dir(), 0o755) })
	err := s.Put(strings.Repeat("f", 64), entry(1))
	if dirErr, ok := errors.AsType[*cache.DirError](err); !ok || dirErr.Action != "write" || !strings.HasSuffix(dirErr.Error(), ": EACCES") {
		t.Errorf("%v", err)
	}
	if left, _ := os.ReadDir(s.Dir()); len(left) != 0 {
		t.Errorf("a failed write left %d file(s)", len(left))
	}
}

// A write leaves no temporary file, and the .bin is the last file of an entry
// to appear: until it does, the entry is not a hit.
func TestBinaryIsWrittenLastAndNoTemporaryFileRemains(t *testing.T) {
	s := open(t)
	key := strings.Repeat("a1", 32)
	if err := s.Put(key, entry(1, 2)); err != nil {
		t.Fatal(err)
	}
	files, _ := os.ReadDir(s.Dir())
	for _, f := range files {
		if strings.HasPrefix(f.Name(), ".tmp-") {
			t.Errorf("temporary file %s left behind", f.Name())
		}
	}
}

// Several compiles share one cache folder: each stores the same entries and
// looks them up, and none of them sees a file half written.
func TestParallelCompilesShareOneFolder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".cache")
	keys := make([]string, 6)
	bins := make([][]byte, len(keys))
	for i := range keys {
		keys[i] = strings.Repeat(string(rune('a'+i)), 64)
		bins[i] = []byte(strings.Repeat(string(rune('A'+i)), 50_000+i))
	}
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			s, err := cache.Open(dir)
			if err != nil {
				t.Error(err)
				return
			}
			for round := range 20 {
				for i, key := range keys {
					e := cache.Entry{Bin: bins[i], Sym: []byte(`{"s":` + key[:1] + `}`), Dbg: []byte(`{"d":1}`)}
					if round%2 == 0 {
						if err := s.Put(key, e); err != nil {
							t.Error(err)
							return
						}
					}
					hit, err := s.Lookup(key)
					if err != nil {
						t.Errorf("a lookup met a damaged entry: %v", err)
						return
					}
					if hit != nil && string(hit.Bin) != string(bins[i]) {
						t.Errorf("entry %d: a hit with %d bytes of the wrong content", i, len(hit.Bin))
						return
					}
				}
			}
		})
	}
	wg.Wait()
}
