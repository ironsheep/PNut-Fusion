package regress

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/tools/dcrprune/prunetree"
)

// The DCR cases are shown able to fail: each rule is broken in a copy of a
// committed case, by a gold, a pruned tree, a manifest, a name or a compiler made
// to err, and the check must name the case and the rule.

// seededArea copies the committed P2 case from into a new area folder as the
// case as, with a manifest of its own, lets mutate change the copy, and returns
// the case loaded from it.
func seededArea(t *testing.T, from, as string, mutate func(dir string)) dcrCase {
	t.Helper()
	return seededAreaOf(t, dcrP2Area, from, as, mutate)
}

// seededAreaOf is seededArea for the committed case of any chip's area.
func seededAreaOf(t *testing.T, committed dcrArea, from, as string, mutate func(dir string)) dcrCase {
	t.Helper()
	cases, err := committed.load()
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(cases, func(c dcrCase) bool { return c.Name == from })
	if i < 0 {
		t.Fatalf("the committed corpus has no case %s", from)
	}
	src := cases[i]
	// The P1 defect ledger is read from beside the area folder.
	root := t.TempDir()
	area := dcrArea{target: committed.target, dir: filepath.Join(root, "area"), chip: committed.chip}
	ledger, err := os.ReadFile(filepath.Join(repoRoot, "testdata", "p1", p1corpus.LedgerName))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, p1corpus.LedgerName), ledger, 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(area.dir, as)
	var manifest strings.Builder
	fmt.Fprintf(&manifest, "case %s\n", as)
	err = filepath.WalkDir(filepath.Join(committed.dir, from), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(filepath.Join(committed.dir, from), p)
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		name := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			return err
		}
		return os.WriteFile(name, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range src.Files {
		fmt.Fprintf(&manifest, "\tfile %s\n", quoted(f))
	}
	fmt.Fprintf(&manifest, "\trun %s\n", manifestRun(src.run))
	if err := os.WriteFile(filepath.Join(area.dir, p1corpus.ManifestName), []byte(manifest.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	if mutate != nil {
		mutate(dir)
	}
	loaded, err := area.load()
	if err != nil {
		t.Fatal(err)
	}
	return loaded[0]
}

func seededCheck(runner Runner) dcrCaseCheck {
	return dcrCaseCheck{runner: runner, prune: prunetree.Prune}
}

// problemsWith fails t unless one of the problems holds text.
func problemsWith(t *testing.T, problems []string, text string) {
	t.Helper()
	if !slices.ContainsFunc(problems, func(p string) bool { return strings.Contains(p, text) }) {
		t.Errorf("no problem holds %q: %q", text, problems)
	}
}

// appendTo adds text to the file name of dir.
func appendTo(t *testing.T, dir, name, text string) {
	t.Helper()
	path := filepath.Join(dir, name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, text...), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Every committed case passes its own check on the in-process compiler, and a
// copy of one that is not touched passes.
func TestDCRCasesPassTheirChecks(t *testing.T) {
	cases, err := dcrP2Area.load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) < 60 {
		t.Errorf("the corpus holds %d cases, fewer than the 60 it is sized for", len(cases))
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

// A report gold that was edited is not the report the compiler gives, and the
// check says which gold.
func TestDCRCaseFailsAnEditedReportGold(t *testing.T) {
	c := seededArea(t, "cycle_live", "cycle_live", func(dir string) {
		appendTo(t, dir, "top.spin2.report.GOLD", "Removed method INVENTED at top.spin2:1\n")
	})
	problemsWith(t, seededCheck(InProcess{Bare: true}).check(t, c), "differs from top.spin2.report.GOLD")
}

// An image gold that was edited is not the image -u makes, and the check says
// where they differ.
func TestDCRCaseFailsAnEditedImageGold(t *testing.T) {
	c := seededArea(t, "cycle_live", "cycle_live", func(dir string) {
		appendTo(t, dir, "top.spin2.bin.GOLD", "\x00")
	})
	problemsWith(t, seededCheck(InProcess{Bare: true}).check(t, c), "top.spin2.bin.GOLD holds")
}

// A pruned tree that is not the one the tool writes now fails, whether a file
// was edited or one was left out.
func TestDCRCaseFailsAStalePrunedTree(t *testing.T) {
	c := seededArea(t, "cycle_live", "cycle_live", func(dir string) {
		appendTo(t, dir, "pruned/top.spin2", "\nPRI added()\n")
	})
	problemsWith(t, seededCheck(InProcess{Bare: true}).check(t, c), "pruned/top.spin2 is not what the tool writes now")
}

// A case named as a pin or a keep case whose report gives no reason for what it
// keeps fails the check.
func TestDCRCaseFailsAPinCaseWithNoReason(t *testing.T) {
	for _, name := range []string{"pin_without_reason", "keep_without_reason"} {
		c := seededArea(t, "var_by_name", name, nil)
		problemsWith(t, seededCheck(InProcess{Bare: true}).check(t, c), "gives no reason for what it keeps")
	}
	c := seededArea(t, "pin_var_address", "pin_var_address", nil)
	if problems := seededCheck(InProcess{Bare: true}).check(t, c); len(problems) != 0 {
		t.Errorf("a pin case that gives its reason: %q", problems)
	}
}

// A case named as one whose -u build fails must fail it, and one that is not
// must not.
func TestDCRCaseFailsABuildThatDisagreesWithItsName(t *testing.T) {
	c := seededArea(t, "var_by_name", "err_succeeds", nil)
	problemsWith(t, seededCheck(InProcess{Bare: true}).check(t, c), "says it fails")
	c = seededArea(t, "err_marker_nothing_to_keep", "marker_fails", nil)
	problemsWith(t, seededCheck(InProcess{Bare: true}).check(t, c), "says it succeeds")
}

// A case with nothing to remove makes the image of its default build, and a -u
// build that makes other bytes fails naming where they differ.
func TestDCRCaseNothingRemovedIsTheDefaultBuild(t *testing.T) {
	c := seededArea(t, "nothing_removed", "nothing_removed", nil)
	if problems := seededCheck(InProcess{Bare: true}).check(t, c); len(problems) != 0 {
		t.Fatalf("a case with nothing to remove: %q", problems)
	}
	flipped := tweakRunner{Runner: InProcess{Bare: true}, tweak: func(_ string, args []string, r Result) Result {
		if !slices.Contains(args, "-u") {
			return r
		}
		image, err := os.ReadFile(outputOf(args))
		if err != nil {
			return r
		}
		image[len(image)-1] ^= 0xff
		if err := os.WriteFile(outputOf(args), image, 0o644); err != nil {
			t.Fatal(err)
		}
		return r
	}}
	problemsWith(t, seededCheck(flipped).check(t, c), "the -u image is not the default one")
}

// A MANIFEST that names a file the folder lacks, or a folder holds a file the
// MANIFEST does not name, fails the allow-list check; and so does a case with two
// runs.
func TestDCRManifestIsAnAllowList(t *testing.T) {
	area := dcrArea{target: TargetP2, dir: t.TempDir(), chip: dcrP2}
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
	write("one/top.spin2", "PUB main()\n  repeat\n")
	write(p1corpus.ManifestName, "case one\n\tfile top.spin2\n\tfile missing.spin2\n\trun top.spin2 unused\n")
	if _, err := area.load(); err == nil || !strings.Contains(err.Error(), "one/missing.spin2: named file is missing") {
		t.Errorf("a MANIFEST naming a missing file: %v", err)
	}
	write(p1corpus.ManifestName, "case one\n\tfile top.spin2\n\trun top.spin2 unused\n")
	write("one/extra.spin2", "PUB other()\n")
	if _, err := area.load(); err == nil || !strings.Contains(err.Error(), "one/extra.spin2: file is not named by the manifest") {
		t.Errorf("a file the MANIFEST does not name: %v", err)
	}
	if err := os.Remove(filepath.Join(area.dir, "one", "extra.spin2")); err != nil {
		t.Fatal(err)
	}
	if _, err := area.load(); err != nil {
		t.Errorf("a MANIFEST that names exactly its files: %v", err)
	}
	write(p1corpus.ManifestName, "case one\n\tfile top.spin2\n\trun top.spin2 unused\n\trun top.spin2 unused debug\n")
	if _, err := area.load(); err == nil || !strings.Contains(err.Error(), "has 2 runs") {
		t.Errorf("a case with two runs: %v", err)
	}
	write(p1corpus.ManifestName, "case one\n\tfile top.spin2\n\trun top.spin2 quiet\n")
	if _, err := area.load(); err == nil || !strings.Contains(err.Error(), "does not name unused") {
		t.Errorf("a run that is not a -u run: %v", err)
	}
}

// A case whose pruned tree the reference refuses fails Leg B and names the case.
func TestDCRCaseFailsWhenTheReferenceRefusesItsTree(t *testing.T) {
	c := seededArea(t, "cycle_live", "cycle_live", nil)
	refuses := tweakRunner{Runner: InProcess{Bare: true}, tweak: func(_ string, _ []string, r Result) Result {
		r.ExitCode = 1
		return r
	}}
	p := c.stage(t)
	o := seedDCR(refuses).check(t, p)
	dcrProblemWith(t, o, "the reference refuses the pruned tree")
	if p.name != "P2/DCR/cycle_live" {
		t.Errorf("the program is named %q", p.name)
	}
	if got := p.name + ": " + o.problems[0]; !strings.HasPrefix(got, "P2/DCR/cycle_live: ") {
		t.Errorf("the failure does not name the case: %q", got)
	}
}

// An image gold the reference does not make again from the committed pruned tree
// fails, and so does a pruned tree it refuses.
func TestDCRCaseRegoldFailsAGoldTheReferenceDoesNotMake(t *testing.T) {
	c := seededArea(t, "cycle_live", "cycle_live", nil)
	if problems := c.regoldProblems(t, InProcess{Bare: true}); len(problems) != 0 {
		t.Fatalf("a gold the reference makes again: %q", problems)
	}
	c = seededArea(t, "cycle_live", "cycle_live", func(dir string) {
		appendTo(t, dir, "top.spin2.bin.GOLD", "\x00")
	})
	problemsWith(t, c.regoldProblems(t, InProcess{Bare: true}), "top.spin2.bin.GOLD holds")
	refuses := tweakRunner{Runner: InProcess{Bare: true}, tweak: func(_ string, _ []string, r Result) Result {
		r.ExitCode = 1
		return r
	}}
	problemsWith(t, c.regoldProblems(t, refuses), "the reference refuses the committed pruned tree")
}

// recordTB is a test whose errors are kept, so that a test of the update can see
// what it reports.
type recordTB struct {
	testing.TB
	errs []string
}

func (r *recordTB) Errorf(format string, args ...any) {
	r.errs = append(r.errs, fmt.Sprintf(format, args...))
}

// The update writes the golds and the pruned tree of a case from the reference's
// compile, writes nothing for a reference that refuses the tree, and rewrites
// the manifest to name what it wrote.
func TestDCRUpdateWritesGoldsFromTheReference(t *testing.T) {
	src, err := os.ReadFile(filepath.Join(dcrP2Area.dir, "cycle_live", "top.spin2"))
	if err != nil {
		t.Fatal(err)
	}
	fresh := func() (dcrArea, *p1corpus.Manifest, dcrCase) {
		area := dcrArea{target: TargetP2, dir: t.TempDir(), chip: dcrP2}
		if err := os.MkdirAll(filepath.Join(area.dir, "cycle_live"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(area.dir, "cycle_live", "top.spin2"), src, 0o644); err != nil {
			t.Fatal(err)
		}
		manifest := filepath.Join(area.dir, p1corpus.ManifestName)
		if err := os.WriteFile(manifest, []byte("case cycle_live\n\tfile top.spin2\n\trun top.spin2 unused\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		m, err := p1corpus.ReadFile(manifest)
		if err != nil {
			t.Fatal(err)
		}
		cases, err := area.cases(m)
		if err != nil {
			t.Fatal(err)
		}
		return area, m, cases[0]
	}

	area, m, c := fresh()
	updateDCRCase(t, c, InProcess{Bare: true}, InProcess{Bare: true}, prunetree.Prune)
	if err := writeDCRManifest(area, m); err != nil {
		t.Fatal(err)
	}
	if _, err := area.load(); err != nil {
		t.Fatalf("the manifest the update wrote: %v", err)
	}
	for _, name := range []string{"top.spin2.bin.GOLD", "top.spin2.report.GOLD", "pruned/top.spin2"} {
		got, err := os.ReadFile(filepath.Join(area.dir, "cycle_live", filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(filepath.Join(dcrP2Area.dir, "cycle_live", filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(want) {
			t.Errorf("the update wrote %s with %d bytes, and the committed one has %d", name, len(got), len(want))
		}
	}

	area, _, c = fresh()
	refuses := tweakRunner{Runner: InProcess{Bare: true}, tweak: func(_ string, _ []string, r Result) Result {
		r.ExitCode = 1
		return r
	}}
	rec := &recordTB{TB: t}
	updateDCRCase(rec, c, InProcess{Bare: true}, refuses, prunetree.Prune)
	if len(rec.errs) != 1 || !strings.Contains(rec.errs[0], "the reference refuses the pruned tree") || !strings.Contains(rec.errs[0], "P2/DCR/cycle_live") {
		t.Errorf("a reference that refuses the tree: %q", rec.errs)
	}
	if entries, _ := os.ReadDir(filepath.Join(area.dir, "cycle_live")); len(entries) != 1 {
		t.Errorf("the update wrote beside the source for a tree the reference refuses: %d entries", len(entries))
	}
}
