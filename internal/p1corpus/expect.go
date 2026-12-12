package p1corpus

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// A run whose reference output is wrong, by an entry of the defect ledger,
// carries corrects= (Run.Corrects). Its goldens keep the reference's output,
// so that the reference is still held to them, and an expected file beside a
// golden holds what PNut-Fusion's compiler must produce in its place. An
// expected file is named like the golden it stands for, with ExpectSuffix in
// place of the golden suffix. An artifact the golden has and the corrected run
// does not produce is written as an empty file named with AbsentSuffix
// instead: an empty .EXPECT file is an artifact that must be empty, such as
// an empty stdout. A golden with no expected file beside it still holds.
const (
	ExpectSuffix = ".EXPECT"
	AbsentSuffix = ".EXPECT-ABSENT"
)

// ProvenanceName is the file of an area directory that records, for each
// expected file of the area, how it was derived and on what authority.
const ProvenanceName = "EXPECT-PROVENANCE.md"

// goldSuffix ends the name of every golden file.
const goldSuffix = ".GOLD"

// isExpected reports whether name is an expected file's: it ends in
// ExpectSuffix or AbsentSuffix.
func isExpected(name string) bool {
	return strings.HasSuffix(name, ExpectSuffix) || strings.HasSuffix(name, AbsentSuffix)
}

// goldenOf returns the golden name the expected file name stands for.
func goldenOf(name string) string {
	if stem, ok := strings.CutSuffix(name, AbsentSuffix); ok {
		return stem + goldSuffix
	}
	return strings.TrimSuffix(name, ExpectSuffix) + goldSuffix
}

// Expected returns the file PNut-Fusion's compiler is held to in place of the
// golden at path: the .EXPECT file beside it when there is one, else the
// golden itself. absent is set, and path is "", when an .EXPECT-ABSENT file
// says the compiler does not produce the artifact. A test that holds the
// compiler to a golden reads it through Expected, so a corrected run is held
// to its correction.
func Expected(golden string) (path string, absent bool) {
	stem := strings.TrimSuffix(golden, goldSuffix)
	if _, err := os.Stat(stem + AbsentSuffix); err == nil {
		return "", true
	}
	if _, err := os.Stat(stem + ExpectSuffix); err == nil {
		return stem + ExpectSuffix, false
	}
	return golden, false
}

// GoldenNames are the names one run's goldens can have: slash paths relative
// to its case folder, each ending in .GOLD.
type GoldenNames struct {
	// All is every golden name the run can have.
	All []string
	// Outcome are the names that say how the run ends; a run's goldens hold
	// one of them. A corrected run with no golden must have an expected file,
	// not an .EXPECT-ABSENT one, for one of them.
	Outcome []string
}

// Namer returns the golden names of a run. The names follow the harness's
// naming rule, which this package does not hold.
type Namer func(Run) (GoldenNames, error)

// VerifyExpected holds the expected files of the area directory dir to the
// manifest, by the golden names names gives each run:
//   - every expected file in a case folder stands for a golden name of a run
//     of the case, and that run carries corrects=;
//   - no golden name has both an .EXPECT and an .EXPECT-ABSENT file, and an
//     .EXPECT-ABSENT file is empty;
//   - every run that carries corrects= has an expected file; one that also
//     carries a no-golden marker has no golden to fall back on, so it has an
//     .EXPECT file for one of its Outcome names.
//
// A run with a no-golden marker and no corrects= list has no expected file,
// and is not judged. VerifyExpected reports every problem it finds, each
// naming the path concerned.
func (m *Manifest) VerifyExpected(dir string, names Namer) error {
	tree, err := scan(dir)
	if err != nil {
		return err
	}
	v := verifier{area: filepath.Base(dir), tree: tree}
	expected := map[string][]string{} // case -> its expected files, relative to the case folder
	for _, f := range sortedKeys(tree.files) {
		if top, rel, inFolder := strings.Cut(f, "/"); inFolder && isExpected(f) {
			expected[top] = append(expected[top], rel)
		}
	}
	for _, c := range m.Cases {
		owner := map[string]Run{} // golden name -> the run it is a golden of
		for _, r := range c.Runs {
			g, err := names(r)
			if err != nil {
				v.errs = append(v.errs, fmt.Errorf("%s:%d: case %s: %w", m.Name, r.Line, c.Name, err))
				continue
			}
			for _, name := range g.All {
				owner[name] = r
			}
			if r.Corrected() {
				v.verifyCorrected(dir, c, r, g)
			}
		}
		for _, rel := range expected[c.Name] {
			path := c.Name + "/" + rel
			r, ok := owner[goldenOf(rel)]
			switch {
			case !ok:
				v.errorf(path, "expected file stands for no golden of a run of case %s", c.Name)
			case !r.Corrected():
				v.errorf(path, "expected file of the run on line %d, which carries no corrects=", r.Line)
			}
		}
	}
	return errors.Join(v.errs...)
}

// verifyCorrected checks the expected files of r, a run of c that carries
// corrects=, whose golden names are g.
func (v *verifier) verifyCorrected(dir string, c Case, r Run, g GoldenNames) {
	present := func(name string) bool { return v.tree.files[c.Name+"/"+name] }
	found, decided := false, false
	for _, gold := range g.All {
		stem := strings.TrimSuffix(gold, goldSuffix)
		expect, absent := stem+ExpectSuffix, stem+AbsentSuffix
		if present(absent) {
			found = true
			if present(expect) {
				v.errorf(c.Name+"/"+absent, "the golden has both an %s and an %s file", ExpectSuffix, AbsentSuffix)
			}
			if info, err := os.Stat(filepath.Join(dir, c.Name, filepath.FromSlash(absent))); err == nil && info.Size() != 0 {
				v.errorf(c.Name+"/"+absent, "an %s file is empty; this one holds %d bytes", AbsentSuffix, info.Size())
			}
		}
		if present(expect) {
			found = true
			for _, outcome := range g.Outcome {
				decided = decided || outcome == gold
			}
		}
	}
	entries := entryList(r.Corrects)
	switch {
	case !found:
		v.errorf(c.Name, "the run on line %d carries corrects=%s and has no expected file", r.Line, entries)
	case r.NoGolden != 0 && !decided:
		v.errorf(c.Name, "the run on line %d carries no-golden=%d and corrects=%s, and has no %s file for how it ends (%s)",
			r.Line, r.NoGolden, entries, ExpectSuffix, strings.Join(g.Outcome, " or "))
	}
}

// entryList writes entries as a corrects= list.
func entryList(entries []int) string {
	s := make([]string, len(entries))
	for i, n := range entries {
		s[i] = strconv.Itoa(n)
	}
	return strings.Join(s, ",")
}
