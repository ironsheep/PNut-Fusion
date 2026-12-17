package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// removalPrograms are P2 programs that each drop one kind of thing: a method, a
// child object and a DAT region.
var removalPrograms = []struct {
	name  string
	files testkit.Files
	// counts is the line of the report that counts what was left out.
	counts string
}{
	{"method", testkit.Files{"top.spin2": "PUB main()\n  used()\n\nPRI used()\n  pinlow(1)\n\nPRI spare()\n  pinlow(2)\n"},
		"Removed unused code: 1 method"},
	{"child", testkit.Files{
		"top.spin2": "OBJ\n  kid : \"kid\"\n\nPUB main()\n  pinlow(1)\n",
		"kid.spin2": "PUB go()\n  pinlow(2)\n"},
		"Removed unused code: 1 object"},
	{"DAT region", testkit.Files{"top.spin2": "PUB main() | p\n  p := @tbl\n  pinlow(p)\n\nDAT\ntbl long 1\n\nDAT\nspare long 2\n"},
		"Removed unused code: 1 DAT region"},
}

// lines are the lines of an output, with their line ends taken off.
func lines(out string) []string {
	return strings.Split(strings.TrimSuffix(out, "\r\n"), "\r\n")
}

// oracleItems is the itemised list of what the dce mark of the program removes,
// by the analysis of a build without -u, in the form of the report's list.
func oracleItems(t *testing.T, dir string, top string) []string {
	t.Helper()
	g := &dce.Graph{}
	if r := (testkit.Invocation{Dir: dir, Analysis: &compile.Analysis{Graph: g}}).Run("-q", top); r.Code != 0 {
		t.Fatalf("the default build failed: %q", r.Stderr)
	}
	used, err := g.Mark()
	if err != nil {
		t.Fatalf("Mark: %v", err)
	}
	var items []string
	for _, it := range used.Report().Removed {
		switch it.Node.Kind {
		case dce.VarStatement:
		case dce.DatRegion:
			items = append(items, "Removed DAT region at "+it.At.Pos().String())
		default:
			items = append(items, "Removed "+it.Node.Kind.String()+" "+it.Node.Name+" at "+it.At.Pos().String())
		}
	}
	return items
}

// verboseItems are the itemised lines of the output of a build under -u -v.
func verboseItems(out string) []string {
	var items []string
	for _, l := range lines(out) {
		if item, ok := strings.CutPrefix(l, "pnuts: Verbose- Removed "); ok {
			items = append(items, "Removed "+item)
		}
	}
	return items
}

// TestUnusedItemisedListIsTheMark checks that -u -v lists what the dce mark of
// the program removes, each with its file and line, and that the report counts
// it, for a program that drops a method, a child and a DAT region.
func TestUnusedItemisedListIsTheMark(t *testing.T) {
	for _, tc := range removalPrograms {
		t.Run(tc.name, func(t *testing.T) {
			dir := testkit.Dir(t, tc.files)
			want := oracleItems(t, dir, "top.spin2")
			if len(want) == 0 {
				t.Fatal("the program removes nothing, so it checks nothing")
			}
			r := testkit.Run(dir, "-u", "-v", "top.spin2")
			if r.Code != 0 || r.Stderr != "" {
				t.Fatalf("exit %d, stderr %q", r.Code, r.Stderr)
			}
			if got := verboseItems(r.Stdout); strings.Join(got, "\n") != strings.Join(want, "\n") {
				t.Errorf("itemised list\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
			if !strings.Contains(r.Stdout, "pnuts: "+tc.counts) || !strings.Contains(r.Stdout, "pnuts: Hub bytes freed: ") {
				t.Errorf("the report has no %q line and bytes line:\n%s", tc.counts, r.Stdout)
			}
		})
	}
}

// TestUnusedIsTakenOnP2 checks that -u is no longer refused on P2, by name and
// with a target word, and that a program with nothing to remove builds as
// before.
func TestUnusedIsTakenOnP2(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin2": "PUB main()\n  pinlow(1)\n"})
	for _, args := range [][]string{{"-u", "top.spin2"}, {"-p2", "-u", "top.spin2"}, {"--unused", "top.spin2"}} {
		r := testkit.Run(dir, args...)
		if r.Code != 0 || r.Stderr != "" || !strings.Contains(r.Stdout, "pnuts: Nothing removed.\r\n") {
			t.Errorf("Run(%q): exit %d, stdout %q, stderr %q", args, r.Code, r.Stdout, r.Stderr)
		}
	}
}

// TestUnusedListNeedsVerbose checks that the itemised list is -v's: -u alone
// reports the counts and no item.
func TestUnusedListNeedsVerbose(t *testing.T) {
	dir := testkit.Dir(t, removalPrograms[0].files)
	r := testkit.Run(dir, "-u", "top.spin2")
	if r.Code != 0 || len(verboseItems(r.Stdout)) != 0 || strings.Contains(r.Stdout, "Removed method") {
		t.Errorf("exit %d, items %q in\n%s", r.Code, verboseItems(r.Stdout), r.Stdout)
	}
	if want := "pnuts: Removed unused code: 1 method\r\n"; !strings.Contains(r.Stdout, want) {
		t.Errorf("no %q in\n%s", want, r.Stdout)
	}
}

// TestUnusedQuietPrintsOnlyTheFilesWritten checks that -u -q leaves the report
// out, itemised list included.
func TestUnusedQuietPrintsOnlyTheFilesWritten(t *testing.T) {
	dir := testkit.Dir(t, removalPrograms[0].files)
	r := testkit.Run(dir, "-u", "-q", "top.spin2")
	if r.Code != 0 || !strings.HasPrefix(r.Stdout, "pnuts: Wrote top.bin (") || strings.Count(r.Stdout, "\n") != 1 {
		t.Errorf("-u -q printed %q, want the one written-file line", r.Stdout)
	}
	// -v asks for the itemised list, and -q leaves it out with the rest.
	v := testkit.Run(dir, "-u", "-q", "-v", "top.spin2")
	if items := verboseItems(v.Stdout); len(items) != 0 || strings.Contains(v.Stdout, "Removed unused code") {
		t.Errorf("-u -q -v printed the report: %q", v.Stdout)
	}
}

// TestUnusedPasmOnlyRemovesNothing checks that -u on a program with no PUB
// says so and builds what the default build does.
func TestUnusedPasmOnlyRemovesNothing(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin2": "DAT\n  org\nentry nop\n  jmp #entry\n"})
	r := testkit.Run(dir, "-u", "top.spin2")
	if r.Code != 0 || !strings.Contains(r.Stdout, "pnuts: Nothing removed.\r\n") {
		t.Fatalf("exit %d, stdout %q", r.Code, r.Stdout)
	}
	pruned := readFile(t, dir, "top.bin")
	if d := testkit.Run(dir, "-q", "top.spin2"); d.Code != 0 {
		t.Fatalf("default build: %q", d.Stderr)
	}
	if got := readFile(t, dir, "top.bin"); string(got) != string(pruned) {
		t.Error("-u wrote another binary than the default build for a PASM-only program")
	}
}

// TestUnusedGuardedKeepsTheDefaultBuild checks that a $ read outside DAT turns
// removal off: one line names where, and the binary is the default build's.
func TestUnusedGuardedKeepsTheDefaultBuild(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin2": "PUB main() | long buf[$ + 1]\n  used()\n\nPRI used()\n  pinlow(1)\n\nPRI spare()\n  pinlow(2)\n"})
	r := testkit.Run(dir, "-u", "top.spin2")
	want := "pnuts: Removal not applied: $ is read outside DAT at top.spin2:1; removal would move what it reads, so the output is the default build\r\n"
	if r.Code != 0 || !strings.Contains(r.Stdout, want) {
		t.Fatalf("exit %d, stdout %q, want it to hold %q", r.Code, r.Stdout, want)
	}
	pruned := readFile(t, dir, "top.bin")
	testkit.Run(dir, "-q", "top.spin2")
	if got := readFile(t, dir, "top.bin"); string(got) != string(pruned) {
		t.Error("-u wrote another binary than the default build for a guarded program")
	}
}

// TestUnusedCautionLine checks that something kept only because a pin keeps its
// whole unit is reported, with the reason and the place of the pin.
func TestUnusedCautionLine(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin2": "VAR\n  long a, b\n\nPUB main()\n  pinlow(@a)\n"})
	r := testkit.Run(dir, "-u", "top.spin2")
	want := "pnuts: Kept variable B at top.spin2:2 out of caution: address taken at top.spin2:5\r\n"
	if r.Code != 0 || !strings.Contains(r.Stdout, want) {
		t.Errorf("exit %d, stdout %q, want it to hold %q", r.Code, r.Stdout, want)
	}
}

// TestUnusedKeepsWhatWouldMisalignALong checks that a P2 variable whose removal
// would move a later long off a multiple of four is kept and reported, with the
// reason and the place of the long, that nothing is then removed, and that the
// build is the default one's. Variables removed together whose sizes sum to a
// multiple of four are removed.
func TestUnusedKeepsWhatWouldMisalignALong(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin2": "VAR\n  byte one\n  byte pad[7]\n  long b\n\nPUB main()\n  one := 1\n  b := one + 1\n"})
	r := testkit.Run(dir, "-u", "top.spin2")
	want := []string{
		"pnuts: Nothing removed.\r\n",
		"pnuts: Kept variable PAD at top.spin2:3 out of caution: removing it would misalign a later long at top.spin2:4\r\n",
	}
	for _, w := range want {
		if r.Code != 0 || !strings.Contains(r.Stdout, w) {
			t.Errorf("exit %d, stdout %q, want it to hold %q", r.Code, r.Stdout, w)
		}
	}
	pruned := readFile(t, dir, "top.bin")
	if d := testkit.Run(dir, "-q", "top.spin2"); d.Code != 0 {
		t.Fatalf("default build: %q", d.Stderr)
	}
	if got := readFile(t, dir, "top.bin"); string(got) != string(pruned) {
		t.Error("-u wrote another binary than the default build for a program that keeps its variable for alignment")
	}

	// Removed with a byte that takes the sizes to a multiple of four.
	dir = testkit.Dir(t, testkit.Files{"top.spin2": "VAR\n  long a\n  byte three[3]\n  byte one\n  long b\n\nPUB main()\n  a := 1\n  b := a + 1\n"})
	r = testkit.Run(dir, "-u", "top.spin2")
	if w := "pnuts: Removed unused code: 2 variables\r\n"; r.Code != 0 || !strings.Contains(r.Stdout, w) || strings.Contains(r.Stdout, "would misalign") {
		t.Errorf("exit %d, stdout %q, want it to hold %q and no misalignment", r.Code, r.Stdout, w)
	}
}

// TestP1UnusedNeverMisaligns checks that P1, which lays its variables out
// grouped by size, longs first, never has a long moved off its alignment by a
// removal: a byte variable before a long is removed, the long is no further
// along, and nothing is kept for alignment.
func TestP1UnusedNeverMisaligns(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": "VAR\n  byte pad\n  long used\n\nPUB main\n  used := 1\n"})
	r := testkit.Run(dir, "-u", "top.spin")
	if r.Code != 0 || !strings.Contains(r.Stdout, "Removed unused code: 1 variable") || strings.Contains(r.Stdout, "misalign") {
		t.Fatalf("exit %d, stdout %q: the byte is not removed, or is kept for alignment", r.Code, r.Stdout)
	}
	pruned := readFile(t, dir, "top.binary")
	if d := testkit.Run(dir, "-q", "top.spin"); d.Code != 0 {
		t.Fatalf("default build: %q", d.Stderr)
	}
	if def := readFile(t, dir, "top.binary"); len(pruned) > len(def) {
		t.Errorf("the -u image is %d bytes, larger than the default one of %d", len(pruned), len(def))
	}
}

// TestUnusedMapHasTheRemovedSection checks that the map of a -u build ends with
// the REMOVED section, and that the map of a build without -u has none.
func TestUnusedMapHasTheRemovedSection(t *testing.T) {
	dir := testkit.Dir(t, removalPrograms[0].files)
	if r := testkit.Run(dir, "-q", "-u", "-m", "top.spin2"); r.Code != 0 {
		t.Fatalf("exit %d: %q", r.Code, r.Stderr)
	}
	withU := string(readFile(t, dir, "top.map"))
	want := "=== REMOVED ===\n\n  Kind    Name   Source\n  ------  -----  -----------\n  METHOD  SPARE  top.spin2:7\n\n"
	if !strings.HasSuffix(withU, "\n"+want) {
		t.Errorf("the map of a -u build does not end with the REMOVED section:\n%s", withU)
	}
	if r := testkit.Run(dir, "-q", "-m", "top.spin2"); r.Code != 0 {
		t.Fatalf("exit %d: %q", r.Code, r.Stderr)
	}
	if plain := string(readFile(t, dir, "top.map")); strings.Contains(plain, "REMOVED") {
		t.Errorf("the map of a build without -u has a REMOVED section:\n%s", plain)
	}
}

// TestUnusedUsesNoCache checks that -u -C says the cache is not used and
// leaves the cache folder empty, and that a build after it reads the cache a
// build before it wrote, as it would have.
func TestUnusedUsesNoCache(t *testing.T) {
	dir := testkit.Dir(t, removalPrograms[1].files)
	cacheDir := filepath.Join(dir, "cache")
	cached := func(args ...string) testkit.Result {
		return testkit.Run(dir, append([]string{"-C", "--cache-dir", cacheDir}, args...)...)
	}
	r := cached("-u", "top.spin2")
	if want := "pnuts: Object cache: not used under [-u], which compiles the program twice\r\n"; r.Code != 0 || !strings.Contains(r.Stdout, want) {
		t.Fatalf("exit %d, stdout %q, want it to hold %q", r.Code, r.Stdout, want)
	}
	if entries, err := os.ReadDir(cacheDir); err == nil && len(entries) != 0 {
		t.Errorf("-u -C left %d entries in the cache folder", len(entries))
	}
	if r := cached("top.spin2"); !strings.Contains(r.Stdout, "Object cache: 0 hit(s), 1 miss(es)") {
		t.Fatalf("the build after -u did not miss a cache -u left empty:\n%s", r.Stdout)
	}
	cached("-u", "top.spin2")
	if r := cached("top.spin2"); !strings.Contains(r.Stdout, "Object cache: 1 hit(s), 0 miss(es)") {
		t.Errorf("the build after a -u build did not read the cache as before:\n%s", r.Stdout)
	}
}

// droppedDefine is a P1 program whose first child, which nothing calls, defines
// the symbol its second child tests, and the second child's two readings of it.
var droppedDefine = testkit.Files{
	"top.spin": "OBJ\n  a : \"a\"\n  b : \"b\"\nPUB main\n  b.get\n",
	"a.spin":   "#define FAST\nPUB go\n  return 1\n",
	"b.spin":   "PUB get\n#ifdef FAST\n  return $1234ABCD\n#else\n  return $5678ABCD\n#endif\n",
}

// constBytes is the bytes of the constant v as a method's code holds it: four
// bytes, the most significant first.
func constBytes(v uint32) []byte { return []byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)} }

// TestP1UnusedDroppedChildDefineReachesSibling checks that a child -u drops
// still gives the symbols it defines to the child after it: the sibling is
// compiled as in the build without -u.
func TestP1UnusedDroppedChildDefineReachesSibling(t *testing.T) {
	dir := testkit.Dir(t, droppedDefine)
	r := testkit.Run(dir, "-u", "-v", "top.spin")
	if r.Code != 0 || !strings.Contains(r.Stdout, "Removed object A at top.spin:2") {
		t.Fatalf("exit %d, the child is not dropped:\n%s", r.Code, output(r))
	}
	image := readFile(t, dir, "top.binary")
	if !bytes.Contains(image, constBytes(0x1234ABCD)) || bytes.Contains(image, constBytes(0x5678ABCD)) {
		t.Errorf("the sibling is not compiled with the dropped child's #define:\n% X", image)
	}
	if d := testkit.Run(dir, "-q", "top.spin"); d.Code != 0 || !bytes.Contains(readFile(t, dir, "top.binary"), constBytes(0x1234ABCD)) {
		t.Fatalf("the default build does not take the define: exit %d", d.Code)
	}
}

// TestP1UnusedSameFileLinksItsOwnCompile checks that a file a dropped object's
// subtree compiled is compiled again for a later object that is kept: the
// dropped subtree leaves nothing in the heap of objects, and the later object
// links what its own compile makes.
func TestP1UnusedSameFileLinksItsOwnCompile(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin": "OBJ\n  m : \"mid\"\n  c : \"z\"\nPUB main\n  c.get\n",
		"mid.spin": "#define FAST\nOBJ\n  z : \"z\"\nPUB go\n  z.get\n",
		"z.spin":   "PUB get\n#ifdef FAST\n  return $1234ABCD\n#else\n  return $5678ABCD\n#endif\n",
	})
	r := testkit.Run(dir, "-u", "-v", "top.spin")
	if r.Code != 0 || !strings.Contains(r.Stdout, "Removed object M at top.spin:2") {
		t.Fatalf("exit %d, the first object is not dropped:\n%s", r.Code, output(r))
	}
	got := readFile(t, dir, "top.binary")
	if d := testkit.Run(dir, "-q", "top.spin"); d.Code != 0 {
		t.Fatalf("the default build: %q", d.Stderr)
	}
	def := readFile(t, dir, "top.binary")
	for name, image := range map[string][]byte{"-u": got, "default": def} {
		if !bytes.Contains(image, constBytes(0x1234ABCD)) {
			t.Errorf("%s: the image does not hold the kept object's own compile:\n% X", name, image)
		}
	}
}

// TestP1UnusedPreprocessorMessagesAsByDefault checks that every run of the
// preprocessor suite prints under -u what the build without it prints on
// stderr, once, and exits as it does, and logs how many of those runs have a top
// that drops a child, which is where the replay of a dropped child's messages
// is exercised.
func TestP1UnusedPreprocessorMessagesAsByDefault(t *testing.T) {
	area := testkit.Corpus(t, "p1/PREPROC-tests")
	m, err := p1run.Load(area, p1run.Focused)
	if err != nil {
		t.Fatal(err)
	}
	var runs, dropping int
	for _, c := range m.Cases {
		for _, run := range c.Runs {
			if run.Raw || run.Has(p1corpus.Unused) || run.Has(p1corpus.Tree) || run.Has(p1corpus.Files) || run.Has(p1corpus.Symbols) {
				continue
			}
			args, err := p1run.UnifiedArgs(run)
			if err != nil {
				continue
			}
			dir, err := p1run.Stage(area, m, c, run, t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			def := testkit.Run(dir, args...)
			pruned := testkit.Run(dir, append(slices.Clone(args), "-u")...)
			runs++
			if report := regexp.MustCompile(`Removed unused code: [^\r]*\bobjects?\b`); report.MatchString(pruned.Stdout) {
				dropping++
			}
			if pruned.Code != def.Code || pruned.Stderr != def.Stderr {
				t.Errorf("%s [%s]: under -u exit %d and stderr %q; by default exit %d and stderr %q",
					c.Name, run.ID(), pruned.Code, pruned.Stderr, def.Code, def.Stderr)
			}
		}
	}
	if runs == 0 {
		t.Error("no run of the preprocessor suite was compared")
	}
	t.Logf("%d runs of PREPROC-tests, %d of them drop a child", runs, dropping)
}

// TestP1UnusedDroppedChildMessagesOnce checks that what the preprocessor says
// of a child -u drops is said once, as the build without -u says it: the
// message of the child's #info, and its warning of a name defined twice.
func TestP1UnusedDroppedChildMessagesOnce(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin": "OBJ\n  a : \"a\"\n  b : \"b\"\nPUB main\n  b.get\n",
		"a.spin":   "#info a is read\n#define FAST\n#define FAST\nPUB go\n  return 1\n",
		"b.spin":   "PUB get\n  return 2\n",
	})
	def := testkit.Run(dir, "-q", "top.spin")
	pruned := testkit.Run(dir, "-q", "-u", "top.spin")
	if def.Code != 0 || pruned.Code != 0 || pruned.Stderr != def.Stderr {
		t.Fatalf("under -u exit %d, stderr %q; by default exit %d, stderr %q", pruned.Code, pruned.Stderr, def.Code, def.Stderr)
	}
	if n := strings.Count(pruned.Stderr, "a is read"); n != 1 || !strings.Contains(pruned.Stderr, "redefining") {
		t.Errorf("the dropped child's messages are not each given once:\n%s", pruned.Stderr)
	}
}

// TestP1UnusedErrorInAnUnusedMethodFails checks that a method nothing calls is
// compiled all the same by the pass that decides what is used: an error in it
// fails the build with the build's own message, once, exit 1, and no file is
// written.
func TestP1UnusedErrorInAnUnusedMethodFails(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": "#info once\nPUB main\n  repeat\n\nPRI spare\n  nosuch := 1\n"})
	def := testkit.Run(dir, "top.spin")
	pruned := testkit.Run(dir, "-u", "top.spin")
	if def.Code != 1 || pruned.Code != 1 || pruned.Stderr != def.Stderr {
		t.Fatalf("under -u exit %d, stderr %q; by default exit %d, stderr %q", pruned.Code, pruned.Stderr, def.Code, def.Stderr)
	}
	if n := strings.Count(pruned.Stderr, "error:Expected an instruction"); n != 1 || strings.Count(pruned.Stderr, "once") != 1 {
		t.Errorf("the error and the message are not each given once:\n%s", pruned.Stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, "top.binary")); err == nil {
		t.Error("a failed -u build wrote top.binary")
	}
	// The same line of OpenSpin's command line gives OpenSpin's message.
	o := testkit.Run(dir, "--openspin", "-q", "-u", "top.spin")
	if o.Code != 1 || !strings.HasPrefix(o.Stdout, "top.spin(6:3) : error : Expected an instruction or variable\n") {
		t.Errorf("--openspin -u: exit %d, stdout %q", o.Code, o.Stdout)
	}
}

// TestUnusedErrorWritesNothing checks the same on P2: a program the build
// without -u refuses is refused under -u with the same message, once, and
// writes nothing.
func TestUnusedErrorWritesNothing(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin2": "PUB main()\n  pinlow(1)\n\nPRI spare()\n  nosuch := 1\n"})
	def := testkit.Run(dir, "top.spin2")
	pruned := testkit.Run(dir, "-u", "top.spin2")
	if def.Code != 1 || pruned.Code != 1 || pruned.Stderr != def.Stderr || strings.Count(pruned.Stderr, "\n") != strings.Count(def.Stderr, "\n") {
		t.Fatalf("under -u exit %d, stderr %q; by default exit %d, stderr %q", pruned.Code, pruned.Stderr, def.Code, def.Stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, "top.bin")); err == nil {
		t.Error("a failed -u build wrote top.bin")
	}
}

// TestP1UnusedCompilesWhatOpenSpinRefused checks the programs OpenSpin's -u
// failed or compiled wrongly: each -u run of those cases compiles, and writes
// an image.
func TestP1UnusedCompilesWhatOpenSpinRefused(t *testing.T) {
	area := testkit.Corpus(t, "p1/UNUSED-tests")
	m, err := p1run.Load(area, p1run.Focused)
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]bool{
		"cognew_order_fail": true, "u_const_suffix_fail": true, "u_string_callbytes_ctl_123": true,
		"u_string_callbytes_ctl_6": true, "um_short_offset": true,
	}
	seen := 0
	for _, c := range m.Cases {
		if !cases[c.Name] {
			continue
		}
		for _, run := range c.Runs {
			if run.Raw || !run.Has(p1corpus.Unused) {
				continue
			}
			args, err := p1run.UnifiedArgs(run)
			if err != nil {
				t.Fatal(err)
			}
			dir, err := p1run.Stage(area, m, c, run, t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			r := testkit.Run(dir, args...)
			image, _ := os.ReadFile(filepath.Join(dir, strings.TrimSuffix(run.Top, ".spin")+".binary"))
			if r.Code != 0 || len(image) == 0 {
				t.Errorf("%s [%s]: exit %d, %d image bytes\n%s", c.Name, run.ID(), r.Code, len(image), output(r))
			}
			seen++
		}
	}
	if seen < len(cases) {
		t.Errorf("%d -u runs compiled, want a run of each of %d cases", seen, len(cases))
	}
}

// TestP1UnusedTreeIsTheProgramThatIsLeft checks that -t under --openspin -u
// prints the tree of the program that is left, without a child it drops, and
// that the unified --tree names the same files; and that the dropped child's
// file is still counted among the files the compile opened (-f).
func TestP1UnusedTreeIsTheProgramThatIsLeft(t *testing.T) {
	dir := testkit.Dir(t, droppedDefine)
	o := testkit.Run(dir, "--openspin", "-u", "-t", "top.spin")
	if want := "top.spin\n|-b.spin\n"; o.Code != 0 || o.Stdout != want {
		t.Fatalf("--openspin -u -t: exit %d, stdout %q, want %q", o.Code, o.Stdout, want)
	}
	if d := testkit.Run(dir, "--openspin", "-t", "top.spin"); d.Stdout != "top.spin\n|-a.spin\n|-b.spin\n" {
		t.Fatalf("--openspin -t: stdout %q", d.Stdout)
	}
	u := testkit.Run(dir, "-u", "--tree", "top.spin")
	_, tree, _ := strings.Cut(u.Stdout, "=== OBJECT TREE ===")
	if u.Code != 0 || !strings.Contains(tree, "b.spin") || strings.Contains(tree, "a.spin") {
		t.Errorf("-u --tree: exit %d, the tree is not the one --openspin prints:\n%s", u.Code, u.Stdout)
	}
	if f := testkit.Run(dir, "--openspin", "-u", "-f", "top.spin"); f.Stdout != "top.spin\na.spin\nb.spin\n" {
		t.Errorf("--openspin -u -f: stdout %q, want every file the compile opened", f.Stdout)
	}
}

// TestP1UnusedOutputsComeFromTheRightCompile checks which compile each output
// of a -u build describes: --intermediate writes the preprocessed text of the
// file of a child the program drops, which the analysis compile loaded, and
// --tree prints the tree of the program that is left, which has not the child.
func TestP1UnusedOutputsComeFromTheRightCompile(t *testing.T) {
	dir := testkit.Dir(t, droppedDefine)
	r := testkit.Run(dir, "-u", "-i", "--tree", "top.spin")
	if r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	for _, name := range []string{"top__pre.spin", "a__pre.spin", "b__pre.spin"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("%s is not written: %v", name, err)
		}
	}
	_, tree, found := strings.Cut(r.Stdout, "=== OBJECT TREE ===")
	if !found || !strings.Contains(tree, "b.spin") || strings.Contains(tree, "a.spin") {
		t.Errorf("the tree is not the pruned program's:\n%s", r.Stdout)
	}
}
