package p1run

import (
	"fmt"
	"path"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// corpusRoot is the P1 corpus, relative to this package's folder.
const corpusRoot = "../../../testdata/p1"

// parseRun returns the run a manifest line writes, in a case that names the
// given files.
func parseRun(t *testing.T, runLine string, files ...string) p1corpus.Run {
	t.Helper()
	var b strings.Builder
	b.WriteString("case c\n")
	for _, f := range files {
		fmt.Fprintf(&b, "\tfile %s\n", f)
	}
	fmt.Fprintf(&b, "\trun %s\n", runLine)
	m, err := p1corpus.Parse("test", strings.NewReader(b.String()))
	if err != nil {
		t.Fatalf("%s: %v", runLine, err)
	}
	return m.Cases[0].Runs[0]
}

func TestNamesOf(t *testing.T) {
	plain := func(key, output string, format Format, image string) Names {
		return Names{Key: key, Output: output, Format: format, Image: image, EepromSize: DefaultEepromSize,
			Errout: key + ".errout.GOLD", Exit: key + ".exit.GOLD", Stderr: key + ".stderr.GOLD"}
	}
	report := func(key, output string, format Format, image string) Names {
		return Names{Key: key, Output: output, Format: format, Image: image, EepromSize: DefaultEepromSize,
			Stdout: key + ".stdout.GOLD", Exit: key + ".exit.GOLD", Stderr: key + ".stderr.GOLD"}
	}
	raw := func(key string) Names {
		return Names{Key: key, Stdout: key + ".stdout.GOLD", Exit: key + ".exit.GOLD", Stderr: key + ".stderr.GOLD"}
	}
	rawOut := func(key string, format Format, size int) Names {
		n := raw(key)
		n.Output, n.Format, n.EepromSize, n.Image = OutName, format, size, key+".out.GOLD"
		return n
	}
	sized := func(n Names, size int) Names {
		n.EepromSize = size
		return n
	}
	for _, tc := range []struct {
		run   string
		files []string
		want  Names
	}{
		{"top.spin quiet", nil, plain("top", "top.binary", FormatBinary, "top.binary.GOLD")},
		{"top.spin quiet unused", nil, plain("top.u", "top.binary", FormatBinary, "top.u.binary.GOLD")},
		{"top.spin unused quiet", nil, plain("top.u", "top.binary", FormatBinary, "top.u.binary.GOLD")},
		{"ctl.spin unused listing", []string{"ctl.spin"},
			report("ctl.loud.u.v", "ctl.binary", FormatBinary, "ctl.loud.u.v.binary.GOLD")},
		{"top.spin unused tree", nil, report("top.loud.u.t", "top.binary", FormatBinary, "top.loud.u.t.binary.GOLD")},
		{"top.spin quiet symbols", nil, report("top.s", "top.binary", FormatBinary, "top.s.binary.GOLD")},
		{"top.spin", nil, report("top.loud", "top.binary", FormatBinary, "top.loud.binary.GOLD")},
		{"top.spin doc listing", nil, report("top.loud.d.v", "top.binary", FormatBinary, "top.loud.d.v.binary.GOLD")},
		{"top.spin quiet eeprom eeprom-size=28", nil,
			sized(plain("top.e.M=28", "top.eeprom", FormatEeprom, "top.e.M=28.binary.GOLD"), 28)},
		{"top.spin quiet eeprom eeprom-size=4294967296", nil,
			sized(plain("top.e.M=4294967296", "top.eeprom", FormatEeprom, "top.e.M=4294967296.binary.GOLD"), 0)},
		{"top.spin eeprom binary", nil, report("top.loud.e.b", "top.binary", FormatBinary, "top.loud.e.b.binary.GOLD")},
		{"top.spin quiet dat-only eeprom-size=262144", nil,
			sized(plain("top.c.M=262144", "top.dat", FormatDat, "top.c.M=262144.dat.GOLD"), 262144)},
		{"top.spin alt-preprocessor quiet define=FOO define=BAR", nil,
			plain("top.a.D=FOO.D=BAR", "top.binary", FormatBinary, "top.a.D=FOO.D=BAR.binary.GOLD")},
		{"top.spin no-preprocessor define=X", nil,
			report("top.loud.p.D=X", "top.binary", FormatBinary, "top.loud.p.D=X.binary.GOLD")},
		{"top.spin quiet include=../_shared/big_children", nil,
			plain("top.I=..%2F_shared%2Fbig_children", "top.binary", FormatBinary, "top.I=..%2F_shared%2Fbig_children.binary.GOLD")},
		{"sub/top.spin tree", []string{"sub/top.spin"},
			report("sub/top.loud.t", "sub/top.binary", FormatBinary, "sub/top.loud.t.binary.GOLD")},
		{"sub/selfref.spin", []string{"sub/selfref.spin"},
			report("sub/selfref.loud", "sub/selfref.binary", FormatBinary, "sub/selfref.loud.binary.GOLD")},
		{"dir=sub selfref.spin", []string{"sub/selfref.spin"},
			report("sub/selfref.dir=sub.loud", "selfref.binary", FormatBinary, "sub/selfref.dir=sub.loud.binary.GOLD")},
		{"no-golden=4 top.spin unused quiet", nil, plain("top.u", "top.binary", FormatBinary, "top.u.binary.GOLD")},
		{"raw:", nil, raw("raw")},
		{"raw: -q nosuch.spin", nil, raw("raw.-q.nosuch.spin")},
		{"raw: -q -o nonexistent_dir/x.binary top.spin", nil, raw("raw.-q.-o.nonexistent_dir%2Fx.binary.top.spin")},
		{"raw: -q -o{out} top.spin", nil, rawOut("raw.-q.-o%7Bout%7D.top.spin", FormatBinary, 0)},
		{"raw: -M65536 -e -q -o {out} top.spin", nil, rawOut("raw.-M65536.-e.-q.-o.%7Bout%7D.top.spin", FormatEeprom, 65536)},
		{"raw: -M 9999999999 -e -o {out} top.spin", nil, rawOut("raw.-M.9999999999.-e.-o.%7Bout%7D.top.spin", FormatRawOut, 0)},
		{"raw: -c -o {out} top.spin", nil, rawOut("raw.-c.-o.%7Bout%7D.top.spin", FormatDat, 0)},
	} {
		files := tc.files
		if files == nil {
			files = []string{"top.spin"}
		}
		got, err := NamesOf(parseRun(t, tc.run, files...), Focused)
		if err != nil {
			t.Errorf("%s: %v", tc.run, err)
			continue
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", tc.run, got, tc.want)
		}
	}
}

func TestNamesOfAnUnknownTermIsAnError(t *testing.T) {
	run := p1corpus.Run{Top: "top.spin", Options: []p1corpus.Option{{Term: "bogus"}}}
	if n, err := NamesOf(run, Focused); err == nil {
		t.Errorf("NamesOf a run with an unknown term = %+v, nil; want an error", n)
	}
}

// TestNamesOfTheProgramsRemovalLeg names the PROGRAMS removal leg's block
// golden, and leaves every other run, and the same run in a focused area,
// as it is.
func TestNamesOfTheProgramsRemovalLeg(t *testing.T) {
	leg := parseRun(t, "Demo.spin unused listing include=../lib", "Demo.spin")
	n, err := NamesOf(leg, Programs)
	if err != nil {
		t.Fatal(err)
	}
	key := "Demo.loud.u.v.I=..%2Flib"
	want := Names{Key: key, Output: "Demo.binary", Format: FormatBinary, Image: key + ".binary.GOLD",
		EepromSize: DefaultEepromSize, Removed: "Demo.u.removed.GOLD", Exit: key + ".exit.GOLD", Stderr: key + ".stderr.GOLD"}
	if !reflect.DeepEqual(n, want) {
		t.Errorf("removal leg:\n got %+v\nwant %+v", n, want)
	}
	if focused, _ := NamesOf(leg, Focused); focused.Removed != "" || focused.Stdout != key+".stdout.GOLD" {
		t.Errorf("the same run in a focused area: %+v", focused)
	}
	for _, line := range []string{"Demo.spin quiet unused listing", "Demo.spin listing", "Demo.spin unused"} {
		if other, _ := NamesOf(parseRun(t, line, "Demo.spin"), Programs); other.Removed != "" {
			t.Errorf("%s: Removed %s; only a non-quiet unused listing run is the removal leg", line, other.Removed)
		}
	}
	if got := n.All(); !reflect.DeepEqual(got, []string{key + ".binary.GOLD", "Demo.u.removed.GOLD", key + ".exit.GOLD", key + ".stderr.GOLD"}) {
		t.Errorf("All = %v", got)
	}
}

func TestNamesAll(t *testing.T) {
	n, err := NamesOf(parseRun(t, "top.spin quiet unused", "top.spin"), Focused)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"top.u.binary.GOLD", "top.u.errout.GOLD", "top.u.exit.GOLD", "top.u.stderr.GOLD"}
	if got := n.All(); !reflect.DeepEqual(got, want) {
		t.Errorf("All = %v, want %v", got, want)
	}
	if n.Report() {
		t.Error("a quiet run is a report run")
	}
}

// TestCorpusGoldenNamesAreDistinctAndPortable names every golden of every run
// of the P1 corpus, no-golden legs included: within a case no two runs share
// a golden, and every golden, beside the case's own files, can be held by a
// checkout on Windows, macOS and Linux.
func TestCorpusGoldenNamesAreDistinctAndPortable(t *testing.T) {
	areas, err := filepath.Glob(filepath.Join(corpusRoot, "*-tests"))
	if err != nil {
		t.Fatal(err)
	}
	if len(areas) == 0 {
		t.Fatalf("no area directory under %s", corpusRoot)
	}
	manifests := map[string]*p1corpus.Manifest{}
	runs := 0
	for _, area := range areas {
		m, err := p1corpus.ReadFile(filepath.Join(area, p1corpus.ManifestName))
		if err != nil {
			t.Fatal(err)
		}
		manifests[path.Join("testdata/p1", filepath.Base(area))] = m
		runs += m.RunCount()
	}
	for _, problem := range goldenNameProblems(manifests) {
		t.Error(problem)
	}
	t.Logf("%d runs named over %d areas", runs, len(areas))
}

// TestGoldenNameProblemsNamesEachCollision feeds the check two runs that share
// their goldens and two cases whose goldens differ only in letter case: each
// is reported.
func TestGoldenNameProblemsNamesEachCollision(t *testing.T) {
	m, err := p1corpus.Parse("MANIFEST", strings.NewReader(`case a
	file top.spin
	run top.spin quiet unused
	run top.spin unused quiet
case b
	file top.spin
	run top.spin quiet define=X
	run top.spin quiet define=x
`))
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(goldenNameProblems(map[string]*p1corpus.Manifest{"testdata/p1/AREA-tests": m}), "\n")
	for _, want := range []string{
		"MANIFEST:4: case a: golden top.u.binary.GOLD is also named by the run of line 3",
		"testdata/p1/AREA-tests/b/top.D=X.binary.GOLD and testdata/p1/AREA-tests/b/top.D=x.binary.GOLD",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("problems lack %q; got:\n%s", want, got)
		}
	}
}

// goldenNameProblems names every golden of every run of the manifests, keyed
// by the area directory's path from the repository root. It reports a golden
// two runs of one case share, a run that cannot be named, and every path,
// goldens and the cases' files together, that a checkout on Windows, macOS or
// Linux could not hold.
func goldenNameProblems(manifests map[string]*p1corpus.Manifest) []string {
	var problems, paths []string
	for prefix, m := range manifests {
		for _, c := range m.Cases {
			owner := map[string]int{} // golden -> line of the run that names it
			for _, f := range c.Files {
				paths = append(paths, path.Join(prefix, c.Name, f))
			}
			for _, r := range c.Runs {
				n, err := NamesOf(r, Focused)
				if err != nil {
					problems = append(problems, fmt.Sprintf("%s:%d: %v", m.Name, r.Line, err))
					continue
				}
				for _, g := range n.All() {
					if line, dup := owner[g]; dup {
						problems = append(problems, fmt.Sprintf("%s:%d: case %s: golden %s is also named by the run of line %d",
							m.Name, r.Line, c.Name, g, line))
						continue
					}
					owner[g] = r.Line
					paths = append(paths, path.Join(prefix, c.Name, g))
				}
			}
		}
	}
	if err := p1corpus.CheckPortable(paths); err != nil {
		problems = append(problems, err.Error())
	}
	return problems
}
