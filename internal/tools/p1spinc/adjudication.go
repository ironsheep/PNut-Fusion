package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
	"github.com/ironsheep/PNut-Fusion/internal/regress/spinc"
)

// The research's adjudication of the committed corpus, beside its findings on
// the OBEX programs: both files are in the research's spinc folder, and either
// may be absent.
const (
	// focusedFile holds one line per disagreeing leg of a focused area:
	// top|leg|kind|class, the top and leg as the baseline writes them.
	focusedFile = "focused.txt"
	// agreesFile holds one line per leg of a committed program that the
	// research found disagreeing but that agrees in the committed corpus:
	// top|leg|why.
	agreesFile = "agrees.txt"
)

// focusedLeg is an adjudicated disagreement of a focused case.
type focusedLeg struct {
	spinc.Entry
	kind spinc.Kind
}

// agreeingLeg is a research disagreement the committed corpus does not show.
type agreeingLeg struct {
	top, leg, why string
	res           legResult
}

// adjudication is what the two files say.
type adjudication struct {
	focused []focusedLeg
	agrees  map[[2]string]string // top and leg -> why
}

func loadAdjudication(researchDir string) (*adjudication, error) {
	a := &adjudication{agrees: map[[2]string]string{}}
	dir := filepath.Join(researchDir, "spinc")
	err := readOptional(filepath.Join(dir, focusedFile), 4, func(f []string) error {
		a.focused = append(a.focused, focusedLeg{Entry: spinc.Entry{Case: f[0], Leg: f[1], Class: f[3]}, kind: spinc.Kind(f[2])})
		return nil
	})
	if err != nil {
		return nil, err
	}
	err = readOptional(filepath.Join(dir, agreesFile), 3, func(f []string) error {
		key := [2]string{f[0], f[1]}
		if _, dup := a.agrees[key]; dup {
			return fmt.Errorf("%s [%s] is listed twice", f[0], f[1])
		}
		a.agrees[key] = f[2]
		return nil
	})
	if err != nil {
		return nil, err
	}
	return a, nil
}

// readOptional reads name as readLines does; a file that does not exist has
// no lines.
func readOptional(name string, fields int, fn func(f []string) error) error {
	if _, err := os.Stat(name); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return readLines(name, fields, fn)
}

// addFocused adds the lines of the focused cases. Each must name a leg the
// spinc run judges in a focused area, a class of the baseline, and a kind the
// class admits; the problems are returned, all of them.
func (b *baseline) addFocused(corpusDir string, focused []focusedLeg) []string {
	legs, err := focusedLegs(corpusDir)
	if err != nil {
		return []string{err.Error()}
	}
	var problems []string
	seen := map[spinc.Entry]bool{}
	tops := map[string]map[string]bool{} // class -> focused tops with a line of it
	for _, f := range focused {
		label := fmt.Sprintf("%s: %s [%s] %s", focusedFile, f.Case, f.Leg, f.Class)
		class, ok := spinc.ClassNamed(f.Class)
		switch {
		case !legs[[2]string{f.Case, f.Leg}]:
			problems = append(problems, label+": not a leg the spinc run judges in a focused area")
			continue
		case !ok:
			problems = append(problems, label+": not a class of the baseline")
			continue
		case !class.Admits(f.kind):
			problems = append(problems, fmt.Sprintf("%s: the class does not admit the kind %s", label, f.kind))
			continue
		case seen[f.Entry]:
			problems = append(problems, label+": listed twice")
			continue
		}
		seen[f.Entry] = true
		b.entries = append(b.entries, f.Entry)
		b.stats[f.Class].lines[f.kind]++
		if tops[f.Class] == nil {
			tops[f.Class] = map[string]bool{}
		}
		tops[f.Class][f.Case] = true
	}
	for name, set := range tops {
		b.stats[name].focused = len(set)
	}
	b.focusedLines = len(seen)
	return problems
}

// focusedLegs returns the top and leg of every leg the spinc run judges in
// the focused areas: every area directory but PROGRAMS that holds a manifest.
func focusedLegs(corpusDir string) (map[[2]string]bool, error) {
	dirs, err := os.ReadDir(corpusDir)
	if err != nil {
		return nil, err
	}
	legs := map[[2]string]bool{}
	for _, d := range dirs {
		if !d.IsDir() || d.Name() == programsArea {
			continue
		}
		area := filepath.Join(corpusDir, d.Name())
		if _, err := os.Stat(filepath.Join(area, p1corpus.ManifestName)); err != nil {
			continue
		}
		m, err := p1corpus.Load(area)
		if err != nil {
			return nil, err
		}
		for _, c := range m.Cases {
			for _, run := range c.Runs {
				if run.NoGolden != 0 || !p1run.DefaultCompile(run, p1corpus.Unused) || !p1run.SpincComparable(run) {
					continue
				}
				legs[[2]string{p1run.SpincTop(d.Name(), c.Name, run), p1run.SpincLeg(run)}] = true
			}
		}
	}
	return legs, nil
}

// unusedAgrees returns a problem for each leg the agrees file lists that no
// research case reached as a disagreeing leg of a committed top.
func (b *baseline) unusedAgrees(a *adjudication) []string {
	used := map[[2]string]bool{}
	for _, g := range b.agreesNow {
		used[[2]string{g.top, g.leg}] = true
	}
	var problems []string
	for key := range a.agrees {
		if !used[key] {
			problems = append(problems, fmt.Sprintf("%s: %s [%s] is not a disagreeing leg of a committed top", agreesFile, key[0], key[1]))
		}
	}
	sort.Strings(problems)
	return problems
}
