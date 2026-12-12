package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// The object cache on P1, through both command lines, and the line a build
// prints when its options keep it from reading the cache.

// femtoFiles are the files of PROGRAMS/FemtoBasic, a program whose top has
// three children and a grandchild.
var femtoFiles = []string{
	"FemtoBasic.spin", "fsrwFemto.spin", "sdspiFemto.spin", "vga_Drive.spin", "comboKeyboard.spin",
}

// stageFemto stages FemtoBasic, and returns its folder and a cache folder
// beside it.
func stageFemto(t *testing.T) (dir, cacheDir string) {
	t.Helper()
	dir = testkit.StageFiles(t, "p1/PROGRAMS/FemtoBasic", femtoFiles...)
	return dir, filepath.Join(t.TempDir(), "cache")
}

// ageEntries sets the times of every file of the cache folder an hour back,
// so that a file a build writes shows by its time.
func ageEntries(t *testing.T, cacheDir string) time.Time {
	t.Helper()
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("the cache folder is empty")
	}
	for _, e := range entries {
		if err := os.Chtimes(filepath.Join(cacheDir, e.Name()), old, old); err != nil {
			t.Fatal(err)
		}
	}
	return old
}

// written lists the files of the cache folder written after then, and how
// many files it holds.
func written(t *testing.T, cacheDir string, then time.Time) (names []string, total int) {
	t.Helper()
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			t.Fatal(err)
		}
		if info.ModTime().After(then) {
			names = append(names, e.Name())
		}
	}
	return names, len(entries)
}

// The listing, the memory map and the object tree of a warm P1 build are the
// cold build's: the entries hold what each reads.
func TestP1ReportsFromAWarmCacheAreTheColdOnes(t *testing.T) {
	dir, cacheDir := stageFemto(t)
	args := []string{"-q", "-l", "-m", "-t", "--cache", "--cache-dir", cacheDir, "--", "FemtoBasic.spin"}
	run := func(want string) (stdout string, lst, mapped []byte) {
		t.Helper()
		r := testkit.Run(dir, args...)
		if r.Code != 0 {
			t.Fatalf("exit %d\n%s", r.Code, output(r))
		}
		if !strings.Contains(r.Stdout, want) {
			t.Fatalf("the build does not say %q:\n%s", want, r.Stdout)
		}
		return strings.Replace(r.Stdout, want, "", 1), readFile(t, dir, "FemtoBasic.lst"), readFile(t, dir, "FemtoBasic.map")
	}
	coldOut, coldLst, coldMap := run("Object cache: 0 hit(s), 4 miss(es)")
	coldBin := readFile(t, dir, "FemtoBasic.binary")
	warmOut, warmLst, warmMap := run("Object cache: 3 hit(s), 0 miss(es)")
	if warmOut != coldOut {
		t.Errorf("warm output\n%s\ncold\n%s", warmOut, coldOut)
	}
	if !bytes.Equal(warmLst, coldLst) {
		t.Error("the warm listing is not the cold one")
	}
	if !bytes.Equal(warmMap, coldMap) {
		t.Error("the warm memory map is not the cold one")
	}
	if !bytes.Equal(readFile(t, dir, "FemtoBasic.binary"), coldBin) {
		t.Error("the warm image is not the cold one")
	}
	if !bytes.Equal(coldBin, readFile(t, testkit.Corpus(t, "p1/PROGRAMS/FemtoBasic"), "FemtoBasic.binary.GOLD")) {
		t.Error("the image is not the golden")
	}
}

// Under --openspin, -t and -f are served from the cache: a warm build prints
// the tree's golden, or the file list a build without the cache prints, exits
// 0, and writes no entry, as every object below the top is served.
func TestOpenSpinTreeAndFilesFromAWarmCache(t *testing.T) {
	dir, cacheDir := stageFemto(t)
	if r := testkit.Run(dir, "--openspin", "-C", "--cache-dir", cacheDir, "FemtoBasic.spin"); r.Code != 0 {
		t.Fatalf("filling the cache: exit %d\n%s", r.Code, output(r))
	}
	tree := string(readFile(t, testkit.Corpus(t, "p1/PROGRAMS/FemtoBasic"), "FemtoBasic.loud.t.stdout.GOLD"))
	files := testkit.Run(dir, "--openspin", "-f", "FemtoBasic.spin")
	if files.Code != 0 || !strings.HasPrefix(files.Stdout, "FemtoBasic.spin\n") {
		t.Fatalf("-f without the cache: exit %d\n%s", files.Code, output(files))
	}
	for _, c := range []struct{ option, want string }{{"-t", tree}, {"-f", files.Stdout}} {
		then := ageEntries(t, cacheDir)
		r := testkit.Run(dir, "--openspin", "-C", "--cache-dir", cacheDir, c.option, "FemtoBasic.spin")
		if r.Code != 0 || r.Stdout != c.want {
			t.Errorf("%s: exit %d, stdout\n%s\nwant exit 0 and\n%s", c.option, r.Code, r.Stdout, c.want)
		}
		if names, _ := written(t, cacheDir, then); len(names) != 0 {
			t.Errorf("%s: the warm build wrote %v; every object below the top should be served", c.option, names)
		}
	}
}

// Under --openspin, -v compiles every object, though the cache holds them, and
// keeps them; it says so in its line. Its output is that of a build with no
// cache, and a plain build after it is served every object, writing nothing.
func TestOpenSpinVerboseCompilesEveryObject(t *testing.T) {
	dir, cacheDir := stageFemto(t)
	cached := []string{"--openspin", "-C", "--cache-dir", cacheDir}
	if r := testkit.Run(dir, append(cached, "FemtoBasic.spin")...); r.Code != 0 {
		t.Fatalf("filling the cache: exit %d\n%s", r.Code, output(r))
	}
	plain := testkit.Run(dir, "--openspin", "-v", "FemtoBasic.spin")
	then := ageEntries(t, cacheDir)
	r := testkit.Run(dir, append(cached, "-v", "FemtoBasic.spin")...)
	line := "Object cache: not read under [-v], which asks for the objects compiled; 4 object(s) written (" + cacheDir + ")\n"
	if !strings.Contains(r.Stdout, line) {
		t.Fatalf("no line %q:\n%s", line, r.Stdout)
	}
	if got := strings.Replace(r.Stdout, line, "", 1); got != plain.Stdout || r.Code != plain.Code {
		t.Errorf("the output of -v with the cache is not that of -v without it")
	}
	if names, total := written(t, cacheDir, then); len(names) != total {
		t.Errorf("-v rewrote %d of the %d files of the cache; it compiles and keeps every object", len(names), total)
	}
	then = ageEntries(t, cacheDir)
	if r := testkit.Run(dir, append(cached, "FemtoBasic.spin")...); r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	if names, _ := written(t, cacheDir, then); len(names) != 0 {
		t.Errorf("the plain build after -v wrote %v; it should be served every object", names)
	}
}

// A build that removes unused code, or compiles the DAT blocks alone, neither
// reads the cache nor writes it, on either command line, and the unified one
// says so.
func TestP1CacheUnusedByRemovalAndDatOnly(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin": "OBJ\n  k : \"kid\"\nPUB main\n  k.go\nDAT\n  long 1\n",
		"kid.spin": "PUB go\n  return 2\nPUB unused\n  return 3\n",
	})
	cacheDir := filepath.Join(t.TempDir(), "cache")
	for _, c := range []struct {
		args []string
		line string
	}{
		{[]string{"-u"}, "Object cache: not used under [-u], which compiles the program twice\r\n"},
		{[]string{"--dat-only"}, "Object cache: not used under [--dat-only], whose objects no program links\r\n"},
		{[]string{"--openspin", "-u"}, ""},
		{[]string{"--openspin", "-c"}, ""},
	} {
		r := testkit.Run(dir, append(c.args, "-C", "--cache-dir", cacheDir, "top.spin")...)
		if !strings.Contains(r.Stdout, c.line) || r.Code != 0 {
			t.Errorf("%v: exit %d, no line %q:\n%s", c.args, r.Code, c.line, output(r))
		}
	}
	if _, err := os.Stat(cacheDir); !os.IsNotExist(err) {
		entries, _ := os.ReadDir(cacheDir)
		t.Errorf("the builds left %d files in the cache folder", len(entries))
	}
}

// Under --openspin, a cache folder that cannot be made ends the build with the
// driver's error line, whose exit code is 1, before anything compiles.
func TestOpenSpinCacheFolderThatCannotBeMade(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": "PUB main\n  return 1\n", "blocker": "a file, not a folder"})
	r := testkit.Run(dir, "--openspin", "-C", "--cache-dir", "blocker/cache", "top.spin")
	if r.Code != 1 || !strings.Contains(r.Stdout, "ERROR: ") {
		t.Errorf("exit %d, want 1 and an ERROR line:\n%s", r.Code, output(r))
	}
	if strings.Contains(r.Stdout, "Done.") {
		t.Errorf("the build went on:\n%s", r.Stdout)
	}
}

// Under --openspin, an error whose text does not end its line gets its line
// ended.
func TestOpenSpinErrorWithNoLineEnd(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": "PUB main\n  return 1\nDAT\nblob file \"missing.bin\"\n"})
	r := testkit.Run(dir, "--openspin", "-q", "top.spin")
	const want = "Cannot find/open dat file: missing.bin \n"
	if r.Code != 1 || !strings.HasSuffix(r.Stdout, want) {
		t.Errorf("exit %d, want 1 and a stdout ending %q:\n%s", r.Code, want, output(r))
	}
}

// A P1 build asked to verify the cache, whose uncached reference compile
// fails, says so and exits 1.
func TestP1CacheVerifyWithAReferenceThatFails(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": "PUB main\n  nothing here\n"})
	r := testkit.Run(dir, "--cache-verify", "--cache-dir", filepath.Join(t.TempDir(), "cache"), "top.spin")
	if r.Code != 1 || !strings.Contains(r.Stderr, "--cache-verify: the uncached reference compile failed, so nothing could be verified.") {
		t.Errorf("exit %d\n%s", r.Code, output(r))
	}
}

// Under the unified command line, a P1 cache folder that cannot be made ends
// the build, whose exit code is 1.
func TestP1CacheFolderThatCannotBeMade(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": "PUB main\n  return 1\n", "blocker": "a file, not a folder"})
	r := testkit.Run(dir, "-q", "-C", "--cache-dir", "blocker/cache", "top.spin")
	if r.Code != 1 || r.Stderr == "" {
		t.Errorf("exit %d, want 1 and an error:\n%s", r.Code, output(r))
	}
}

// A program too big for the EEPROM size given is refused by the runtime memory
// limit, which counts its variables and stack besides its code, at every size
// short of the image: the EEPROM image's own size check never speaks first.
func TestP1ProgramTooBigForTheEepromIsRefusedByTheRuntimeLimit(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": "PUB main\n  return 1\n"})
	for size := 20; size < 80; size += 4 {
		r := testkit.Run(dir, "--openspin", "-M", strconv.Itoa(size), "top.spin")
		if r.Code != 1 || !strings.Contains(r.Stdout, "top.spin : error : Object exceeds runtime memory limit by ") {
			t.Errorf("-M %d: exit %d\n%s", size, r.Code, output(r))
		}
	}
}

// A -u build leaves a cache the program filled as it was.
func TestP1RemovalLeavesTheCacheUnchanged(t *testing.T) {
	dir, cacheDir := stageFemto(t)
	if r := testkit.Run(dir, "-q", "-C", "--cache-dir", cacheDir, "FemtoBasic.spin"); r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	then := ageEntries(t, cacheDir)
	_, before := written(t, cacheDir, then)
	if r := testkit.Run(dir, "-q", "-u", "-C", "--cache-dir", cacheDir, "FemtoBasic.spin"); r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	if names, after := written(t, cacheDir, then); len(names) != 0 || after != before {
		t.Errorf("-u wrote %v, and the cache holds %d files, was %d", names, after, before)
	}
}

// The annotated listing is not served from the cache, on either chip, whose
// entries hold no line table; the build keeps what it compiles, and says it
// read nothing.
func TestListVerboseSaysTheCacheWasNotRead(t *testing.T) {
	notRead := regexp.MustCompile(`Object cache: not read under \[--list-verbose\], since an entry holds no line table; [1-9]\d* object\(s\) written \(`)
	p1, p1Cache := stageFemto(t)
	p2 := testkit.StageCache(t, allCacheFixtures(t)...)
	for _, c := range []struct {
		name, dir, cacheDir, source string
		hits                        string
	}{
		{"P1", p1, p1Cache, "FemtoBasic.spin", "Object cache: 3 hit(s), 0 miss(es)"},
		{"P2", p2.Dir, p2.CacheDir, "optblock_rewind_parent.spin2", "Object cache: 1 hit(s), 0 miss(es)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			cached := []string{"-q", "--cache", "--cache-dir", c.cacheDir, "--", c.source}
			if r := testkit.Run(c.dir, cached...); r.Code != 0 {
				t.Fatalf("exit %d\n%s", r.Code, output(r))
			}
			r := testkit.Run(c.dir, append([]string{"--list-verbose"}, cached...)...)
			if r.Code != 0 {
				t.Fatalf("exit %d\n%s", r.Code, output(r))
			}
			if !notRead.MatchString(r.Stdout) {
				t.Errorf("no line saying the cache was not read:\n%s", r.Stdout)
			}
			if r := testkit.Run(c.dir, cached...); !strings.Contains(r.Stdout, c.hits) {
				t.Errorf("the build after --list-verbose does not say %q:\n%s", c.hits, r.Stdout)
			}
		})
	}
}

// An entry a compiler of cache format 1 (v0.1.0) stored is not read: a cache
// whose every manifest names format 1 serves nothing, and the build compiles
// every object and refills it.
func TestP1CacheOfFormatOneIsIgnored(t *testing.T) {
	dir, cacheDir := stageFemto(t)
	args := []string{"-q", "--cache", "--cache-dir", cacheDir, "--", "FemtoBasic.spin"}
	if r := testkit.Run(dir, args...); r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	deps, err := filepath.Glob(filepath.Join(cacheDir, "*.dep"))
	if err != nil || len(deps) != 4 {
		t.Fatalf("%d manifests: %v", len(deps), err)
	}
	for _, dep := range deps {
		data, err := os.ReadFile(dep)
		if err != nil {
			t.Fatal(err)
		}
		old := bytes.Replace(data, []byte(`"cacheFormatVersion":2`), []byte(`"cacheFormatVersion":1`), 1)
		if bytes.Equal(old, data) {
			t.Fatalf("%s names no format 2", dep)
		}
		if err := os.WriteFile(dep, old, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := testkit.Run(dir, args...)
	if !strings.Contains(r.Stdout, "Object cache: 0 hit(s), 4 miss(es)") {
		t.Errorf("a cache of format 1 was read:\n%s", r.Stdout)
	}
	if r := testkit.Run(dir, args...); !strings.Contains(r.Stdout, "Object cache: 3 hit(s), 0 miss(es)") {
		t.Errorf("the cache was not refilled:\n%s", r.Stdout)
	}
}

// --cache-verify works on P1, on both command lines: the cached build is
// compared with one that uses no cache, and agrees.
func TestP1CacheVerify(t *testing.T) {
	dir, cacheDir := stageFemto(t)
	r := testkit.Run(dir, "--cache-verify", "--cache-dir", cacheDir, "-m", "FemtoBasic.spin")
	if r.Code != 0 || !strings.Contains(r.Stdout, "Object cache verified: output matches an uncached build") {
		t.Errorf("unified: exit %d\n%s", r.Code, output(r))
	}
	r = testkit.Run(dir, "--openspin", "--cache-verify", "--cache-dir", cacheDir, "-v", "FemtoBasic.spin")
	if r.Code != 0 || !strings.Contains(r.Stdout, "Object cache verified: output matches an uncached build\n") {
		t.Errorf("--openspin: exit %d\n%s", r.Code, output(r))
	}
	r = testkit.Run(dir, "--openspin", "--cache-verify", "--cache-dir", cacheDir, "-t", "FemtoBasic.spin")
	tree := string(readFile(t, testkit.Corpus(t, "p1/PROGRAMS/FemtoBasic"), "FemtoBasic.loud.t.stdout.GOLD"))
	if r.Code != 0 || r.Stdout != tree {
		t.Errorf("--openspin -t: exit %d\n%s", r.Code, output(r))
	}
}
