package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
	"github.com/ironsheep/PNut-Fusion/internal/regress/spinc"
)

// classStats are the counts of one class: the research's cases, the committed
// tops, and where the difference went.
type classStats struct {
	research  int // research cases with the class on a leg
	committed int // committed tops with a line of the class
	gone      int // research cases that are not committed tops
	noGolden  int // committed tops whose legs of the class have no golden
	agree     int // committed tops whose legs of the class agree in the corpus
	focused   int // focused tops with a line of the class
	lines     map[spinc.Kind]int
}

// goneCase is a research case that is not a committed top.
type goneCase struct {
	rep, why string
	res      groupResult
}

// noGoldenLeg is a leg of a committed top that has no golden, so no line.
type noGoldenLeg struct {
	top, leg string
	entry    int
	res      legResult
}

// baseline is the generated baseline and what went into it.
type baseline struct {
	// legKinds counts the research cases' legs ("default" and "unused") by
	// kind; "" counts the legs where the compilers agreed.
	legKinds     map[string]map[spinc.Kind]int
	entries      []spinc.Entry
	stats        map[string]*classStats
	gone         []goneCase
	noGolden     []noGoldenLeg
	agreesNow    []agreeingLeg
	researchTop  int // research cases
	committed    int // research cases that are committed tops
	focusedLines int // lines of the focused cases
}

// generate joins the research's findings to the committed corpus and returns
// the baseline. Every research case is either a committed top, whose legs give
// lines, or is listed with the reason it is gone; every committed top has a
// research case. The focused cases' lines and the research legs the committed
// corpus no longer shows come from the research's adjudication. A problem
// anywhere stops the generation with all of them.
func generate(researchDir, corpusDir string) (*baseline, error) {
	r, err := loadResearch(researchDir)
	if err != nil {
		return nil, err
	}
	adj, err := loadAdjudication(researchDir)
	if err != nil {
		return nil, err
	}
	c, err := loadCommitted(corpusDir)
	if err != nil {
		return nil, err
	}
	b := &baseline{stats: map[string]*classStats{}, researchTop: len(r.groups),
		legKinds: map[string]map[spinc.Kind]int{"default": {}, "unused": {}}}
	for _, class := range spinc.Classes {
		b.stats[class.Name] = &classStats{lines: map[spinc.Kind]int{}}
	}
	var problems []string
	matched := map[string]bool{} // case folder/top of every committed top a research case reached
	for _, g := range r.groups {
		res, err := r.resolve(g)
		if err != nil {
			problems = append(problems, err.Error())
			continue
		}
		classes := res.classes()
		for _, name := range classes {
			b.stats[name].research++
		}
		b.legKinds["default"][res.def.kind]++
		b.legKinds["unused"][res.unused.kind]++
		tr, ok, err := c.find(g.rep)
		switch {
		case err != nil:
			problems = append(problems, err.Error())
			continue
		case !ok:
			for _, name := range classes {
				b.stats[name].gone++
			}
			b.gone = append(b.gone, goneCase{rep: g.rep, why: c.whyGone(g.rep), res: res})
			continue
		}
		key := tr.caseName + "/" + tr.def.Top
		if matched[key] {
			problems = append(problems, fmt.Sprintf("%s is reached by two research cases", key))
		}
		matched[key] = true
		b.committed++
		b.addLegs(tr, res, classes, adj.agrees)
	}
	problems = append(problems, c.unmatched(matched)...)
	problems = append(problems, b.unusedAgrees(adj)...)
	problems = append(problems, b.addFocused(corpusDir, adj.focused)...)
	if len(problems) > 0 {
		sort.Strings(problems)
		return nil, errors.New(strings.Join(problems, "\n"))
	}
	return b, nil
}

// addLegs adds the lines of the two legs of a committed top, and counts the
// classes of the top. A leg agrees lists has no line.
func (b *baseline) addLegs(tr topRuns, res groupResult, classes []string, agrees map[[2]string]string) {
	counted, agreed := map[string]bool{}, map[string]bool{}
	for _, leg := range []struct {
		run    p1corpus.Run
		result legResult
	}{{tr.def, res.def}, {tr.unused, res.unused}} {
		if leg.result.kind == "" {
			continue
		}
		top := p1run.SpincTop(programsArea, tr.caseName, leg.run)
		label := p1run.SpincLeg(leg.run)
		if leg.run.NoGolden != 0 {
			b.noGolden = append(b.noGolden, noGoldenLeg{top: top, leg: label, entry: leg.run.NoGolden, res: leg.result})
			continue
		}
		if why, ok := agrees[[2]string{top, label}]; ok {
			b.agreesNow = append(b.agreesNow, agreeingLeg{top: top, leg: label, why: why, res: leg.result})
			for _, name := range leg.result.classes {
				agreed[name] = true
			}
			continue
		}
		for _, name := range leg.result.classes {
			b.entries = append(b.entries, spinc.Entry{Case: top, Leg: label, Class: name})
			b.stats[name].lines[leg.result.kind]++
			counted[name] = true
		}
	}
	for _, name := range classes {
		switch {
		case counted[name]:
			b.stats[name].committed++
		case agreed[name]:
			b.stats[name].agree++
		default:
			b.stats[name].noGolden++
		}
	}
}

// unmatched returns a problem for each committed top that no research case
// reached: the research must have a finding for every case.
func (c *committed) unmatched(matched map[string]bool) []string {
	var problems []string
	for _, mc := range c.m.Cases {
		seen := map[string]bool{}
		for _, run := range mc.Runs {
			if run.Raw || run.Dir != "" || seen[run.Top] || !p1run.DefaultCompile(run) {
				continue
			}
			seen[run.Top] = true
			if !matched[mc.Name+"/"+run.Top] {
				problems = append(problems, fmt.Sprintf("the committed top %s/%s has no research case", mc.Name, run.Top))
			}
		}
	}
	return problems
}

// classes returns the classes on either leg of the group, each once, in the
// order of spinc.Classes.
func (g groupResult) classes() []string {
	have := map[string]bool{}
	for _, name := range append(append([]string(nil), g.def.classes...), g.unused.classes...) {
		have[name] = true
	}
	var names []string
	for _, class := range spinc.Classes {
		if have[class.Name] {
			names = append(names, class.Name)
		}
	}
	return names
}
