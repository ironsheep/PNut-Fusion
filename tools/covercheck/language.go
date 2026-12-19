package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	p1symbols "github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	p2symbols "github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/tools/langcov"
)

// languageRecordName is the language record's name in a report's folder.
const languageRecordName = "language.tsv"

// languageElements are the names and forms of both languages, the list the
// language record is held to. The errors among them are read from the source of
// the repository at root.
func languageElements(root string) ([]langform.Key, error) {
	keys := slices.Concat(p1symbols.LanguageNames(), p1symbols.LanguageForms(),
		p2symbols.LanguageNames(), p2symbols.LanguageForms(), p2symbols.LanguageVersions())
	for _, chip := range []langform.Chip{langform.P1, langform.P2} {
		texts, err := langcov.ReadErrorTexts(root, chip)
		if err != nil {
			return nil, notEvaluable("the errors of the compiler: %v", err)
		}
		keys = append(keys, texts.Keys()...)
	}
	return keys, nil
}

// count is how many of a number of things are covered. Its text, in the files
// the reports keep, is "covered/all".
type count struct{ covered, all int }

func (c count) String() string { return fmt.Sprintf("%d of %d", c.covered, c.all) }

// percent is the covered share to one decimal place. It is 100.0 only when
// everything is covered, and "–" when there is nothing to cover.
func (c count) percent() string {
	switch {
	case c.all == 0:
		return "–"
	case c.covered < c.all:
		return fmt.Sprintf("%.1f%%", min(99.9, 100*float64(c.covered)/float64(c.all)))
	}
	return "100.0%"
}

func (c count) plus(d count) count { return count{c.covered + d.covered, c.all + d.all} }

// MarshalText writes the count as "covered/all".
func (c count) MarshalText() ([]byte, error) {
	if c.covered > c.all {
		return nil, fmt.Errorf("%v is not a count of covered things", c)
	}
	return fmt.Appendf(nil, "%d/%d", c.covered, c.all), nil
}

// UnmarshalText reads what MarshalText writes.
func (c *count) UnmarshalText(text []byte) error {
	before, after, _ := strings.Cut(string(text), "/")
	covered, coveredErr := strconv.Atoi(before)
	all, allErr := strconv.Atoi(after)
	if coveredErr != nil || allErr != nil || covered < 0 || covered > all {
		return fmt.Errorf("%q is not a count covered/all", text)
	}
	*c = count{covered, all}
	return nil
}

// note says why no reference compiler can judge an element of the language. A
// noted element is shown apart and is in no percentage.
type note struct {
	Chip   string `json:"chip"`
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	Form   string `json:"form,omitempty"`
	Reason string `json:"reason"`
}

// readNotes reads the notes, by the element each is of. Every note names an
// element and has a real reason.
func readNotes(file string) (map[langform.Key]string, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, notEvaluable("no language notes: %v", err)
	}
	var doc struct {
		Notes []note `json:"notes"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&doc); err != nil {
		return nil, notEvaluable("%s: %v", file, err)
	}
	notes := make(map[langform.Key]string, len(doc.Notes))
	for _, n := range doc.Notes {
		k, err := langform.Parse(strings.TrimSpace(strings.Join([]string{n.Chip, n.Kind, n.Name, n.Form}, " ")))
		if err != nil {
			return nil, notEvaluable("%s: %v", file, err)
		}
		if problem := reasonProblem(n.Reason); problem != "" {
			return nil, &exitError{code: exitEntryNoReason, msg: fmt.Sprintf("%s: the note of %v %s", file, k, problem)}
		}
		if _, dup := notes[k]; dup {
			return nil, notEvaluable("%s: %v has two notes", file, k)
		}
		notes[k] = n.Reason
	}
	return notes, nil
}

// element is one name or form of the list.
type element struct {
	langcov.Item        // Cases is 0 when no case proves it
	note         string // why no reference can judge it, if that is so
	isNew, lost  bool   // covered now and not at the last release, or the reverse
}

// group is the elements of one kind of one chip: those not covered first, each
// part in the order of the keys. Noted elements are not among them.
type group struct {
	chip         langform.Chip
	kind         langform.Kind
	elements     []element
	names, forms count
	isNew, lost  int
}

func (g *group) uncovered() int { return g.names.all + g.forms.all - g.names.covered - g.forms.covered }

// language is the judged state of both languages.
type language struct {
	// last is the release the changes are since, "" when no release before this
	// one recorded its language.
	last   string
	groups []*group // by chip, then kind
	// changed are the elements covered at one of the two releases only, noted
	// those no reference can judge.
	changed, noted []element
	// delisted were covered at the last release and are on the list no more,
	// staleNotes are of elements that are covered or not on the list.
	delisted, staleNotes []langform.Key
}

// judgeLanguage holds the record's items and the notes to the list of elements.
func judgeLanguage(list []langform.Key, items []langcov.Item, notes map[langform.Key]string, last lastLanguage) (*language, error) {
	covered := byKey(items)
	before := byKey(last.items)
	l := &language{last: last.version}
	listed := make(map[langform.Key]bool, len(list))
	byGroup := make(map[langform.Key]*group)
	list = slices.SortedFunc(slices.Values(list), langform.Compare)
	for _, k := range list {
		listed[k] = true
		e := element{Item: covered[k], note: notes[k]}
		e.Key = k
		isCovered, wasCovered := e.Cases > 0, before[k].Cases > 0
		e.isNew = last.version != "" && isCovered && !wasCovered
		e.lost = !isCovered && wasCovered
		if e.isNew || e.lost {
			l.changed = append(l.changed, e)
		}
		if e.note != "" {
			if !isCovered {
				l.noted = append(l.noted, e)
				continue
			}
			l.staleNotes = append(l.staleNotes, k)
		}
		at := langform.Key{Chip: k.Chip, Kind: k.Kind}
		g := byGroup[at]
		if g == nil {
			g = &group{chip: k.Chip, kind: k.Kind}
			byGroup[at] = g
			l.groups = append(l.groups, g)
		}
		g.add(e)
	}
	for _, g := range l.groups {
		slices.SortStableFunc(g.elements, func(a, b element) int { return cmp.Compare(min(a.Cases, 1), min(b.Cases, 1)) })
	}
	for _, it := range items {
		if it.Key.Form == "" && !listed[it.Key] {
			return nil, notEvaluable("the language record has the name %v, which the language does not: it is not this tree's record", it.Key)
		}
	}
	for _, it := range last.items {
		if !listed[it.Key] {
			l.delisted = append(l.delisted, it.Key)
		}
	}
	for k := range notes {
		if !listed[k] {
			l.staleNotes = append(l.staleNotes, k)
		}
	}
	slices.SortFunc(l.staleNotes, langform.Compare)
	return l, nil
}

func (g *group) add(e element) {
	g.elements = append(g.elements, e)
	one := count{min(e.Cases, 1), 1}
	if e.Key.Form == "" {
		g.names = g.names.plus(one)
	} else {
		g.forms = g.forms.plus(one)
	}
	if e.isNew {
		g.isNew++
	}
	if e.lost {
		g.lost++
	}
}

func byKey(items []langcov.Item) map[langform.Key]langcov.Item {
	m := make(map[langform.Key]langcov.Item, len(items))
	for _, it := range items {
		m[it.Key] = it
	}
	return m
}

// totals are the names and the forms of one chip.
func (l *language) totals(chip langform.Chip) (names, forms count) {
	for _, g := range l.groups {
		if g.chip == chip {
			names, forms = names.plus(g.names), forms.plus(g.forms)
		}
	}
	return names, forms
}

// readRecord reads the language record of the run.
func readRecord(file string) ([]langcov.Item, error) {
	items, err := langcov.Read(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, notEvaluable("no language record: %v (the suites write it when all of them run whole and pass)", err)
	}
	if err != nil {
		return nil, notEvaluable("%v", err)
	}
	if len(items) == 0 {
		return nil, notEvaluable("%s holds nothing", file)
	}
	return items, nil
}

// lastLanguage is the language record of the last release. Its version is "" when
// there is no such release or it recorded no language.
type lastLanguage struct {
	version string
	items   []langcov.Item
}

// lastRecord returns the record of the last release of h before version ("" for
// the last of all). The report of a release is at its tag; until it is tagged it
// is only in the tree, under dir.
func lastRecord(root, dir string, h history, version string) (lastLanguage, error) {
	last := h.before(version)
	if last == nil || last.P1Names == (count{}) {
		return lastLanguage{}, nil
	}
	file := filepath.Join(dir, last.Version, languageRecordName)
	data, err := atTag(root, last.Version, file)
	if err != nil {
		data, err = os.ReadFile(file)
	}
	if err != nil {
		return lastLanguage{}, notEvaluable("the language record of %s is neither at its tag nor in the tree: %v", last.Version, err)
	}
	items, err := langcov.Parse(file, data)
	if err != nil {
		return lastLanguage{}, notEvaluable("%v", err)
	}
	return lastLanguage{last.Version, items}, nil
}

// atTag returns what file, a path under root, holds at the tag of the release
// version.
func atTag(root, version, file string) ([]byte, error) {
	rel, err := filepath.Rel(root, file)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command("git", "-C", root, "show", "v"+version+":./"+filepath.ToSlash(rel))
	var stderr strings.Builder
	cmd.Stderr = &stderr
	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git show: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return data, nil
}
