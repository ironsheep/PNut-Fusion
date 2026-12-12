package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

func TestParseKeepList(t *testing.T) {
	got, err := parseKeepList("# a comment\n\nAlpha\tthe first reason\nBeta\tthe second\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got["Alpha"] != "the first reason" || got["Beta"] != "the second" {
		t.Errorf("parsed %v", got)
	}
	for _, tc := range []struct{ name, text, want string }{
		{"no tab", "Alpha\n", "line 1"},
		{"no reason", "Alpha\t\n", "line 1"},
		{"blank reason", "Alpha\t \n", "line 1"},
		{"no name", "\treason\n", "line 1"},
		{"duplicate", "Alpha\tone\nBeta\ttwo\nAlpha\tthree\n", "line 3: Alpha is listed twice"},
		{"empty", "# nothing\n", "no case folder"},
	} {
		if _, err := parseKeepList(tc.text); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want one holding %q", tc.name, err, tc.want)
		}
	}
}

// TestCommittedKeepListParses holds the embedded list to its format: every
// line names one folder and gives a reason.
func TestCommittedKeepListParses(t *testing.T) {
	list, err := parseKeepList(keepText)
	if err != nil {
		t.Fatal(err)
	}
	for name, reason := range list {
		if name != strings.TrimSpace(name) || strings.TrimSpace(reason) == "" {
			t.Errorf("%q: reason %q", name, reason)
		}
	}
}

// keepListProblems returns what is wrong with list as the corpus's list: each
// name that is no case of the manifest, and each case the list lacks.
func keepListProblems(list map[string]string, cases []string) []string {
	var problems []string
	for name := range list {
		if !slices.Contains(cases, name) {
			problems = append(problems, name+" is listed but is no case of the manifest")
		}
	}
	for _, name := range cases {
		if _, ok := list[name]; !ok {
			problems = append(problems, name+" is a case of the manifest but is not listed")
		}
	}
	slices.Sort(problems)
	return problems
}

// TestManifestCasesAreExactlyTheKeepList requires the corpus to hold the case
// folders keep.txt lists and no other, each listed with a reason.
func TestManifestCasesAreExactlyTheKeepList(t *testing.T) {
	list, err := parseKeepList(keepText)
	if err != nil {
		t.Fatal(err)
	}
	m, err := p1corpus.Load(programsDir)
	if err != nil {
		t.Fatal(err)
	}
	var cases []string
	for _, mc := range m.Cases {
		cases = append(cases, mc.Name)
	}
	for _, p := range keepListProblems(list, cases) {
		t.Error(p)
	}
	for name, reason := range list {
		if strings.TrimSpace(reason) == "" {
			t.Errorf("%s has no reason", name)
		}
	}
	if len(cases) == 0 {
		t.Error("the manifest holds no case")
	}
}

func TestKeepListProblemsFindsBothDirections(t *testing.T) {
	list := map[string]string{"Alpha": "x", "Beta": "y", "Typo": "z"}
	got := keepListProblems(list, []string{"Alpha", "Beta", "Gamma"})
	want := []string{
		"Gamma is a case of the manifest but is not listed",
		"Typo is listed but is no case of the manifest",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := keepListProblems(list, []string{"Alpha", "Beta", "Typo"}); len(got) != 0 {
		t.Errorf("a matching list gave %q", got)
	}
}

func testLayout(names ...string) *layout {
	l := &layout{byName: map[string]*caseFolder{}, marks: map[string]map[int]runMark{}}
	for _, n := range names {
		cf := &caseFolder{name: n, tops: []*candidate{{top: n + "/" + n + ".spin"}}}
		l.cases = append(l.cases, cf)
		l.byName[n] = cf
		l.marks[cf.tops[0].top] = map[int]runMark{}
	}
	return l
}

func TestKeepDropsTheFoldersTheListLeavesOut(t *testing.T) {
	l := testLayout("Alpha", "Beta", "Gamma")
	gone, err := l.keep(map[string]string{"Alpha": "x", "Gamma": "y"})
	if err != nil {
		t.Fatal(err)
	}
	var kept, left []string
	for _, cf := range l.cases {
		kept = append(kept, cf.name)
	}
	for _, cf := range gone {
		left = append(left, cf.name)
	}
	if !slices.Equal(kept, []string{"Alpha", "Gamma"}) || !slices.Equal(left, []string{"Beta"}) {
		t.Errorf("kept %v, left out %v", kept, left)
	}
	if l.byName["Beta"] != nil || l.byName["Alpha"] == nil {
		t.Errorf("byName holds %v", l.byName)
	}
	if _, ok := l.marks["Beta/Beta.spin"]; ok {
		t.Error("the marks of a folder left out remain")
	}
}

func TestKeepRefusesAListedNameThatIsNoCaseFolder(t *testing.T) {
	l := testLayout("Alpha", "Beta")
	_, err := l.keep(map[string]string{"Alpha": "x", "Alfa": "typo", "Zeta": "typo"})
	if err == nil || !strings.Contains(err.Error(), "Alfa, Zeta") {
		t.Fatalf("error %v, want one naming Alfa and Zeta", err)
	}
	if len(l.cases) != 2 {
		t.Errorf("a refused list changed the layout: %d cases", len(l.cases))
	}
}

func TestLeaveOutPlacesTheTopsOfDroppedFolders(t *testing.T) {
	l := testLayout("Alpha", "Beta")
	p := &pipeline{
		disp: map[string]disposition{
			"Alpha/Alpha.spin": {kind: dispCase},
			"Beta/Beta.spin":   {kind: dispCase},
			"Other/Alpha.spin": {kind: dispDuplicate, detail: "Alpha/Alpha.spin"},
			"Other/Beta.spin":  {kind: dispDuplicate, detail: "Beta/Beta.spin"},
		},
		dupOf: map[string]string{"Other/Alpha.spin": "Alpha/Alpha.spin", "Other/Beta.spin": "Beta/Beta.spin"},
		cases: []*candidate{l.cases[0].tops[0], l.cases[1].tops[0]},
	}
	gone, err := l.keep(map[string]string{"Alpha": "x"})
	if err != nil {
		t.Fatal(err)
	}
	p.leaveOut(gone)
	want := map[string]disposition{
		"Alpha/Alpha.spin": {kind: dispCase},
		"Beta/Beta.spin":   {kind: dispNotKept, class: "Beta"},
		"Other/Alpha.spin": {kind: dispDuplicate, detail: "Alpha/Alpha.spin"},
		"Other/Beta.spin":  {kind: dispNotKept, class: "Beta", detail: "Beta/Beta.spin"},
	}
	for top, d := range want {
		if p.disp[top] != d {
			t.Errorf("%s: %+v, want %+v", top, p.disp[top], d)
		}
	}
	if len(p.dupOf) != 1 || p.dupOf["Other/Alpha.spin"] == "" {
		t.Errorf("duplicates left: %v", p.dupOf)
	}
	if len(p.cases) != 1 || p.cases[0].top != "Alpha/Alpha.spin" {
		t.Errorf("cases left: %v", p.cases)
	}
}

func TestUnmodifiedFindingNamesOnlyWhatTheTreeHolds(t *testing.T) {
	file := func(text string) committed { return committed{path: "c/x.spin", src: "p/x.spin", data: []byte(text)} }
	if got := unmodifiedFinding([]committed{file("{ nothing special }")}); got != "" {
		t.Errorf("no licence text gave %q", got)
	}
	got := unmodifiedFinding([]committed{file("Redistribution of unmodified code is permitted")})
	if !strings.Contains(got, "4D Systems") || strings.Contains(got, "Distribute Freely") || !strings.Contains(got, " is committed ") {
		t.Errorf("one family gave %q", got)
	}
	got = unmodifiedFinding([]committed{file("Distribute Freely Unmodified"), file("Redistribution of unmodified code is permitted")})
	if !strings.HasPrefix(got, "- Files under") || !strings.Contains(got, " and the 4D Systems") || !strings.Contains(got, " are committed ") {
		t.Errorf("two families gave %q", got)
	}
}
