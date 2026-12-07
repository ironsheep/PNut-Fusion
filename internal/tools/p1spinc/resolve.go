package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/regress/spinc"
)

// legResult is what one leg of a group showed: the kind of disagreement, ""
// where spinc agreed, and the classes that account for it.
type legResult struct {
	kind    spinc.Kind
	classes []string
}

// groupResult is the research's finding for both legs of a group.
type groupResult struct {
	rep         string
	def, unused legResult
}

// resolve returns the findings for group g: from the research's first run and
// its member lists when the group's top was in it, and from the reviewed
// table when it was not. A class a member list gives and the baseline does
// not know, a disagreement without a class, a class that cannot show the leg's
// kind and a record that contradicts the review are errors.
func (r *research) resolve(g group) (groupResult, error) {
	if r.notRun[g.rep] {
		return r.resolveReviewed(g)
	}
	var row resultRow
	found := false
	for _, m := range g.members {
		if row, found = r.rows[m]; found {
			break
		}
	}
	if !found {
		return groupResult{}, fmt.Errorf("no member of the group of %s is in the research's first run", g.rep)
	}
	res := groupResult{rep: g.rep}
	var err error
	if res.def.kind, err = kindOf(row.def, row.osDef, row.spincDef); err != nil {
		return res, fmt.Errorf("%s: default leg: %w", g.rep, err)
	}
	if res.unused.kind, err = kindOf(row.unused, row.osUnused, row.spincUsd); err != nil {
		return res, fmt.Errorf("%s: unused leg: %w", g.rep, err)
	}
	var carried, own []string
	for _, t := range r.tags[row.n] {
		if t.unused {
			own = append(own, t.class)
		} else {
			carried = append(carried, t.class)
		}
	}
	if res.def.kind != "" {
		res.def.classes = carried
	}
	if res.unused.kind != "" {
		res.unused.classes = own
		if res.def.kind != "" {
			// A default cause carries into the unused leg only where it can
			// show that leg's kind: a LABEL difference is no part of a leg
			// OpenSpin rejects.
			for _, name := range carried {
				if class, ok := spinc.ClassNamed(name); ok && class.Admits(res.unused.kind) {
					res.unused.classes = append(res.unused.classes, name)
				}
			}
		}
	}
	return res, res.check()
}

// resolveReviewed reads group g from the reviewed table against the record
// of its tops outside the first run.
func (r *research) resolveReviewed(g group) (groupResult, error) {
	rec, ok := r.other[g.rep]
	if o, again := withLib2[g.rep]; again {
		rec, ok = o, true
	}
	if !ok {
		return groupResult{}, fmt.Errorf("%s: no record of its outcome", g.rep)
	}
	rev := reviewedTops[g.rep]
	res := groupResult{rep: g.rep}
	var err error
	if res.def, err = rev.def.leg(rec.def, legResult{}); err != nil {
		return res, fmt.Errorf("%s: default leg: %w", g.rep, err)
	}
	if res.unused, err = rev.unused.leg(rec.unused, res.def); err != nil {
		return res, fmt.Errorf("%s: unused leg: %w", g.rep, err)
	}
	return res, res.check()
}

// leg returns the result a review gives for a leg whose recorded outcome is
// outcome, where def is the default leg's result for a carried leg.
func (lr legReview) leg(outcome string, def legResult) (legResult, error) {
	agrees := outcome == identical || outcome == bothFail
	switch {
	case agrees && (len(lr.classes) > 0 || lr.carry):
		return legResult{}, fmt.Errorf("reviewed as %v but recorded as %s", lr.classes, outcome)
	case agrees:
		return legResult{}, nil
	case len(lr.classes) == 0 && !lr.carry:
		return legResult{}, fmt.Errorf("recorded as %s and not reviewed", outcome)
	}
	size := [2]int{}
	switch {
	case lr.carry && def.kind == spinc.SpincLarger, lr.larger:
		size = [2]int{1, 2}
	case lr.carry && def.kind == spinc.SpincSmaller, lr.smaller:
		size = [2]int{2, 1}
	}
	kind, err := kindOf(outcome, size[0], size[1])
	if err != nil {
		return legResult{}, err
	}
	if lr.carry {
		if def.kind == "" {
			return legResult{}, fmt.Errorf("carried from a default leg that agrees")
		}
		return legResult{kind: kind, classes: slices.Clone(def.classes)}, nil
	}
	return legResult{kind: kind, classes: lr.classes}, nil
}

// check requires each leg that disagrees to have classes, each of them a class
// of the baseline that admits the leg's kind.
func (g groupResult) check() error {
	var problems []string
	for _, leg := range []struct {
		name string
		legResult
	}{{"default", g.def}, {"unused", g.unused}} {
		if leg.kind == "" {
			if len(leg.classes) > 0 {
				problems = append(problems, fmt.Sprintf("%s leg agrees but has classes %v", leg.name, leg.classes))
			}
			continue
		}
		if len(leg.classes) == 0 {
			problems = append(problems, fmt.Sprintf("%s leg (%s) has no class", leg.name, leg.kind))
		}
		for _, name := range leg.classes {
			c, ok := spinc.ClassNamed(name)
			switch {
			case !ok:
				problems = append(problems, fmt.Sprintf("%s leg: %s is not a class of the baseline", leg.name, name))
			case !c.Admits(leg.kind):
				problems = append(problems, fmt.Sprintf("%s leg (%s): class %s does not admit it", leg.name, leg.kind, name))
			}
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("%s: %s", g.rep, strings.Join(problems, "; "))
	}
	return nil
}
