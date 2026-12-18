package main

import (
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/ironsheep/PNut-Fusion/internal/tools/langcov"
)

// comparison is one figure of this run beside the last release's.
type comparison struct {
	title string
	now   string
	was   string
	worse bool
}

// share compares two counts as shares of their wholes. A figure the last release
// did not record has nothing to be worse than; one it recorded and this run
// does not have is worse.
func share(title string, now, was count) comparison {
	c := comparison{title: title, now: fmt.Sprintf("%v (%s)", now, now.percent()), was: "not recorded"}
	if was.all > 0 {
		c.was = fmt.Sprintf("%v (%s)", was, was.percent())
		c.worse = now.all == 0 || now.covered*was.all < was.covered*now.all
	}
	return c
}

// compareCode compares the coverage of our own code: its statements, or the one
// decimal the releases before 0.4.1 recorded.
func compareCode(now, was release) (comparison, error) {
	const title = "our code, statements"
	if was.Statements.all > 0 {
		return share(title, now.Statements, was.Statements), nil
	}
	nowShare, nowErr := strconv.ParseFloat(now.Coverage, 64)
	wasShare, wasErr := strconv.ParseFloat(was.Coverage, 64)
	if nowErr != nil || wasErr != nil {
		return comparison{}, notEvaluable("coverage %q and %q of %s are not both percentages", now.Coverage, was.Coverage, was.Version)
	}
	return comparison{title: title, now: now.Coverage + "%", was: was.Coverage + "%", worse: nowShare < wasShare}, nil
}

// compareWithLast compares every figure of a run with the last release's.
func compareWithLast(now, was release) ([]comparison, error) {
	code, err := compareCode(now, was)
	if err != nil {
		return nil, err
	}
	return []comparison{
		code,
		share("OpenSpin, lines", now.OpenSpin, was.OpenSpin),
		share("P1 names", now.P1Names, was.P1Names),
		share("P1 forms", now.P1Forms, was.P1Forms),
		share("P2 names", now.P2Names, was.P2Names),
		share("P2 forms", now.P2Forms, was.P2Forms),
	}, nil
}

// lastReleased returns the figures and the language record of the last release
// before version, as they are at its tag: what the tree says of it does not
// count.
func lastReleased(o options) (release, lastLanguage, error) {
	none := func(err error) (release, lastLanguage, error) { return release{}, lastLanguage{}, err }
	file := filepath.Join(o.historyDir, historyName)
	h, err := readHistory(file)
	if err != nil {
		return none(notEvaluable("%v", err))
	}
	last := h.before(o.version)
	if last == nil {
		return none(notEvaluable("%s has no release before %s to compare with", file, o.version))
	}
	data, err := atTag(o.in.root, last.Version, file)
	if err != nil {
		return none(notEvaluable("the figures of %s cannot be read from its tag: %v", last.Version, err))
	}
	if h, err = parseHistory(file, data); err != nil {
		return none(notEvaluable("at v%s, %v", last.Version, err))
	}
	i := slices.IndexFunc(h.Releases, func(r release) bool { return r.Version == last.Version })
	if i < 0 {
		return none(notEvaluable("at v%s, %s has no figures of that release", last.Version, file))
	}
	was := h.Releases[i]
	if was.P1Names == (count{}) && was.P2Names == (count{}) {
		return was, lastLanguage{}, nil
	}
	file = filepath.Join(o.historyDir, was.Version, languageRecordName)
	if data, err = atTag(o.in.root, was.Version, file); err != nil {
		return none(notEvaluable("the language record of %s cannot be read from its tag: %v", was.Version, err))
	}
	items, err := langcov.Parse(file, data)
	if err != nil {
		return none(notEvaluable("at v%s, %v", was.Version, err))
	}
	return was, lastLanguage{was.Version, items}, nil
}

// runCompare holds the run to the last release: no figure may be lower, and no
// name or form that was covered may be uncovered, even where the share rose. It
// names everything that is worse.
func runCompare(o options, out, errw io.Writer) int {
	if !versionPattern.MatchString(o.version) {
		return fail(errw, notEvaluable("-version %q is not a release version x.y.z", o.version))
	}
	was, last, err := lastReleased(o)
	if err != nil {
		return fail(errw, err)
	}
	now, err := readFigures(o, last)
	if err != nil {
		return fail(errw, err)
	}
	rows, err := compareWithLast(now.release, was)
	if err != nil {
		return fail(errw, err)
	}
	_, _ = fmt.Fprintf(out, "coverage of %s beside %s:\n", o.version, was.Version)
	worse := 0
	for _, c := range rows {
		_, _ = fmt.Fprintf(out, "  %s: %s, was %s\n", c.title, c.now, c.was)
		if c.worse {
			_, _ = fmt.Fprintf(errw, "covercheck: %s: %s, worse than %s at %s\n", c.title, c.now, c.was, was.Version)
			worse++
		}
	}
	for _, e := range now.language.changed {
		if e.lost {
			_, _ = fmt.Fprintf(errw, "covercheck: %v: covered at %s and not now\n", e.Key, was.Version)
			worse++
		}
	}
	for _, k := range now.language.delisted {
		_, _ = fmt.Fprintf(out, "  %v was covered at %s and is off the list, which is no loss\n", k, was.Version)
	}
	for _, k := range now.language.staleNotes {
		_, _ = fmt.Fprintf(out, "  the note of %v is out of date: it is covered, or not on the list\n", k)
	}
	if worse > 0 {
		_, _ = fmt.Fprintf(errw, "covercheck: coverage is worse than at %s; add the tests that bring it back\n", was.Version)
		return exitWorse
	}
	_, _ = fmt.Fprintf(out, "nothing is worse than at %s\n", was.Version)
	return exitReviewed
}
