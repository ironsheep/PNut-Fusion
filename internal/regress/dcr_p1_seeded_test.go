package regress

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/tools/dcrprune/prunetree"
)

// The P1 half of the DCR cases is shown able to fail in the same way as the P2
// half (dcr_cases_seeded_test.go): each rule is broken in a copy of a committed
// case, or the compiler is made to err, and the check must name the case and the
// rule.

// seedDCRP1 is the reference legs for P1 programs with the real tool, ours the
// compiler under test and ref the stand-in for OpenSpin.
func seedDCRP1(ref Runner) dcrCheck {
	return dcrCheck{
		chip: dcrP1, ours: InProcess{Bare: true}, ref: ref, prune: prunetree.Prune,
		minimal: func(string) bool { return true },
	}
}

// Every committed P1 case passes its own check on the in-process compiler.
func TestDCRP1CasesPassTheirChecks(t *testing.T) {
	cases, err := dcrP1Area.load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) < 96 {
		t.Errorf("the corpus holds %d cases, fewer than the 41 re-cast and the 55 others it was built with", len(cases))
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			t.Parallel()
			if problems := seededCheck(InProcess{Bare: true}).check(t, c); len(problems) != 0 {
				t.Errorf("%s: %q", c.name(), problems)
			}
		})
	}
}

// The re-cast cases are counted against the two lists they come from: each case
// of UNUSED-tests, and each case of PROGRAMS with a -u run, has its DCR case, whose
// top is one the source case runs with -u. There are 16 and 25.
func TestDCRP1RecastsCoverTheSourceLists(t *testing.T) {
	cases, err := dcrP1Area.load()
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]dcrCase{}
	for _, c := range cases {
		have[c.Name] = c
	}
	for _, src := range []struct {
		area, prefix string
		want         int
	}{{"UNUSED-tests", "", 16}, {"PROGRAMS", "prog_", 25}} {
		m, err := p1corpus.ReadFile(filepath.Join(repoRoot, "testdata", "p1", src.area, p1corpus.ManifestName))
		if err != nil {
			t.Fatal(err)
		}
		if len(m.Cases) < src.want {
			t.Fatalf("%s holds %d cases, fewer than the %d the DCR corpus re-casts", src.area, len(m.Cases), src.want)
		}
		recast := 0
		for _, c := range m.Cases {
			var tops []string
			for _, r := range c.Runs {
				if r.Has(p1corpus.Unused) {
					tops = append(tops, r.Top)
				}
			}
			if len(tops) == 0 && src.area == "PROGRAMS" {
				continue
			}
			recast++
			k, ok := have[src.prefix+c.Name]
			switch {
			case !ok:
				t.Errorf("%s/%s has no DCR case %s", src.area, c.Name, src.prefix+c.Name)
			case len(tops) > 0 && !slices.Contains(tops, k.run.Top):
				t.Errorf("%s/%s: the DCR case runs %s, and the source case runs %q with -u", src.area, c.Name, k.run.Top, tops)
			}
		}
		if recast != src.want {
			t.Errorf("%s: %d cases are re-cast, want %d", src.area, recast, src.want)
		}
	}
}

// A case whose pruned tree OpenSpin refuses fails Leg B and names the case.
func TestDCRP1CaseFailsWhenOpenSpinRefusesItsTree(t *testing.T) {
	c := seededAreaOf(t, dcrP1Area, "cycle_live", "cycle_live", nil)
	refuses := tweakRunner{Runner: InProcess{Bare: true}, tweak: func(_ string, _ []string, r Result) Result {
		r.ExitCode = 1
		return r
	}}
	p := c.stage(t)
	o := seedDCRP1(refuses).check(t, p)
	dcrProblemWith(t, o, "the reference refuses the pruned tree")
	if got := p.name + ": " + o.problems[0]; !strings.HasPrefix(got, "P1/DCR/cycle_live: ") {
		t.Errorf("the failure does not name the case: %q", got)
	}
}

// A P1 MANIFEST that names a file the folder lacks, or an include folder it
// lacks, fails the allow-list check; and a file it does not name does too.
func TestDCRP1ManifestIsAnAllowList(t *testing.T) {
	area := dcrArea{target: TargetP1, dir: t.TempDir(), chip: dcrP1}
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(area.dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("one/top.spin", "PUB main\n  repeat\n")
	write(p1corpus.ManifestName, "case one\n\tfile top.spin\n\tfile missing.spin\n\trun top.spin unused\n")
	if _, err := area.load(); err == nil || !strings.Contains(err.Error(), "one/missing.spin: named file is missing") {
		t.Errorf("a MANIFEST naming a missing file: %v", err)
	}
	write(p1corpus.ManifestName, "case one\n\tfile top.spin\n\trun top.spin unused\n")
	write("one/extra.spin", "PUB other\n")
	if _, err := area.load(); err == nil || !strings.Contains(err.Error(), "one/extra.spin: file is not named by the manifest") {
		t.Errorf("a file the MANIFEST does not name: %v", err)
	}
	if err := os.Remove(filepath.Join(area.dir, "one", "extra.spin")); err != nil {
		t.Fatal(err)
	}
	write(p1corpus.ManifestName, "case one\n\tfile top.spin\n\trun top.spin unused include=lib\n")
	if _, err := area.load(); err == nil || !strings.Contains(err.Error(), "include folder") {
		t.Errorf("an include folder the case lacks: %v", err)
	}
	write("one/lib/obj.spin", "PUB go\n")
	write(p1corpus.ManifestName, "case one\n\tfile top.spin\n\tfile lib/obj.spin\n\trun top.spin unused include=lib\n")
	if _, err := area.load(); err != nil {
		t.Errorf("a MANIFEST that names exactly its files and an include folder of the case: %v", err)
	}
	write(p1corpus.ManifestName, "case one\n\tfile top.spin\n\tfile lib/obj.spin\n\trun top.spin unused listing\n")
	if _, err := area.load(); err == nil || !strings.Contains(err.Error(), "which no DCR case uses") {
		t.Errorf("a run with an option no DCR case uses: %v", err)
	}
}

// A run that carries corrects= needs the expected image beside its image gold,
// and an expected image is allowed only to a run that carries it.
func TestDCRP1ExpectedImageGoesWithCorrects(t *testing.T) {
	c := seededAreaOf(t, dcrP1Area, "prog_MPU-9150_Driver_Spin", "prog_MPU-9150_Driver_Spin", nil)
	if problems := seededCheck(InProcess{Bare: true}).check(t, c); len(problems) != 0 {
		t.Fatalf("the committed case: %q", problems)
	}
	c = seededAreaOf(t, dcrP1Area, "prog_MPU-9150_Driver_Spin", "prog_MPU-9150_Driver_Spin", func(dir string) {
		if err := os.Remove(filepath.Join(dir, "MPU-9150_Spin.spin"+dcrImageExpect)); err != nil {
			t.Fatal(err)
		}
	})
	problemsWith(t, seededCheck(InProcess{Bare: true}).check(t, c), "the run carries corrects=")
	c = seededAreaOf(t, dcrP1Area, "cycle_live", "cycle_live", func(dir string) {
		if err := os.WriteFile(filepath.Join(dir, "top.spin"+dcrImageExpect), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	})
	problemsWith(t, seededCheck(InProcess{Bare: true}).check(t, c), "carries no corrects=")
}

// A leg whose -u class holds no build of the DCR cases is named: the cases did
// not reach it.
func TestDCRUnusedClassMustBeNonEmpty(t *testing.T) {
	var lines lineLeg
	var cache cacheLeg
	var archives archiveLeg
	var legs dcrUnusedLegs
	problems := unusedClassProblems(&lines, &cache, &archives, &legs)
	for _, leg := range []string{"line-table", "object-cache", "archive", "object-tree", "unified"} {
		problemsWith(t, problems, "the "+leg+" leg held no -u build")
	}
	lines.countUnused()
	cache.countUnused()
	archives.unused.Add(1)
	legs.trees.Add(1)
	legs.unified.Add(1)
	if problems := unusedClassProblems(&lines, &cache, &archives, &legs); len(problems) != 0 {
		t.Errorf("every class holds a build: %q", problems)
	}
}

// A VAR block that follows a {{ comment holding another {{ is written, each of its
// lines split: the program's names are the ones the pruned tree must lose one at
// a time.
func TestDCRP1VarLinesAfterADocCommentAreWritten(t *testing.T) {
	c := seededAreaOf(t, dcrP1Area, "prog_Clock__Clock_Clock_v1.2_-_Archive_Date_2013.05.02_Time_08.04",
		"prog_Clock__Clock_Clock_v1.2_-_Archive_Date_2013.05.02_Time_08.04", nil)
	p := c.stage(t)
	res, err := prunetree.Prune(p.config(filepath.Join(t.TempDir(), "pruned")))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, k := range res.Kept {
		if k.Node.Kind == dce.Variable {
			names = append(names, k.Node.Name)
		}
	}
	for _, name := range []string{"CMIDX", "STACK"} {
		i := slices.IndexFunc(res.Kept, func(k prunetree.Kept) bool { return k.Node.Kind == dce.Variable && k.Node.Name == name })
		if i < 0 {
			t.Fatalf("the program keeps %q, not %s", names, name)
		}
		node := res.Kept[i].Node
		for _, unpinned := range []bool{false, true} {
			cfg := p.config(filepath.Join(t.TempDir(), "without"))
			cfg.Without, cfg.Unpinned = &node, unpinned
			if _, err := prunetree.Prune(cfg); err != nil {
				t.Errorf("the tree without variable %s (pins left out: %v) is not written: %v", name, unpinned, err)
			}
		}
	}
}
