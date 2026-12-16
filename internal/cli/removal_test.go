package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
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
