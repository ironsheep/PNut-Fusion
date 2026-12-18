package regress

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// A P1 multi-error run may carry one ledger mark, corrects=39, for D9 of that
// entry: OpenSpin numbers the lines of an object by the one text its
// preprocessor makes of the object's file and the files it includes, and names
// the object's file. Errors in an included file, and errors in the includer
// after an #include, are printed at another place than where they are.
// The run's chain places each error OpenSpin prints at its place in the
// source (d9Origins) and judges it there, and its list, .errlist.GOLD, keeps
// the places OpenSpin printed. The list PNut-Fusion's compiler must report is
// .errlist.EXPECT beside it: the gold with each place D9 moved made its place
// in the source, which expectProblems holds the gold to.

// d9Entry is the defect ledger's entry whose D9 a multi-error run may correct.
const d9Entry = 39

// correctsD9 reports whether run carries corrects=39 and no other entry.
func correctsD9(run p1corpus.Run) bool { return slices.Equal(run.Corrects, []int{d9Entry}) }

// expectPath is where the expected list of a run that corrects D9 lies: beside
// its gold, named like it with p1corpus.ExpectSuffix in place of .GOLD.
func expectPath(gold string) string {
	return strings.TrimSuffix(gold, ".GOLD") + p1corpus.ExpectSuffix
}

// conditionalDirectives are the preprocessor's directives that can leave an
// #include unread. The D9 map does not model them.
var conditionalDirectives = []string{"ifdef", "ifndef", "else", "elseifdef", "elseifndef", "endif"}

// isWordRune reports whether r continues a directive's word, as the
// preprocessor reads one: a letter, a digit or an underscore.
func isWordRune(r rune) bool {
	return r == '_' || 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9'
}

// d9Origins returns, for each line of the text OpenSpin's preprocessor makes of
// the file name in the working folder work, the place it comes from: a slash
// path relative to work and a line numbered from 1. Every line of a file is
// one line of the text; an #include line is an empty one, and the included
// file's lines follow it, read from work, before the includer's next line
// (preprocess.cpp, pp_run and handle_include).
//
// The map holds only where that is the whole of the numbering. It fails
// closed, with the reason, on a source it does not model: a carriage return,
// a brace (a brace comment can hide a directive), a byte order mark, a
// conditional directive, an included file that does not end in a line feed
// (its last line runs on into the includer's next), an include of a file not
// in work or of a file being read, or an #include with no quoted name.
func d9Origins(work, name string) ([]p1corpus.Place, error) {
	var origins []p1corpus.Place
	var read func(name string, reading []string) error
	read = func(name string, reading []string) error {
		if slices.Contains(reading, name) {
			return fmt.Errorf("%s includes itself", name)
		}
		data, err := os.ReadFile(filepath.Join(work, filepath.FromSlash(name)))
		if err != nil {
			return err
		}
		text := string(data)
		switch {
		case strings.ContainsAny(text, "\r{"):
			return fmt.Errorf("%s holds a carriage return or a brace, which the map does not model", name)
		case strings.HasPrefix(text, "\uFEFF"):
			return fmt.Errorf("%s begins with a byte order mark, which the map does not model", name)
		case len(reading) > 0 && text != "" && !strings.HasSuffix(text, "\n"):
			return fmt.Errorf("%s is included and does not end in a line feed: its last line runs on", name)
		}
		lines := strings.SplitAfter(text, "\n")
		if lines[len(lines)-1] == "" {
			lines = lines[:len(lines)-1]
		}
		for i, line := range lines {
			origins = append(origins, p1corpus.Place{File: name, Line: i + 1})
			directive, ok := strings.CutPrefix(line, "#")
			if !ok {
				continue
			}
			directive = strings.TrimLeft(directive, " \t")
			n := strings.IndexFunc(directive, func(r rune) bool { return !isWordRune(r) })
			if n < 0 {
				n = len(directive)
			}
			word, rest := directive[:n], strings.TrimSpace(directive[n:])
			switch {
			case slices.Contains(conditionalDirectives, word):
				return fmt.Errorf("%s:%d: #%s, a conditional, which the map does not model", name, i+1, word)
			case word != "include":
				continue
			}
			inc, ok := strings.CutPrefix(rest, `"`)
			end := strings.Index(inc, `"`)
			if !ok || end < 0 {
				return fmt.Errorf("%s:%d: #include names no quoted file", name, i+1)
			}
			if err := read(inc[:end], append(slices.Clone(reading), name)); err != nil {
				return err
			}
		}
		return nil
	}
	if err := read(name, nil); err != nil {
		return nil, err
	}
	return origins, nil
}

// d9Placer returns how errors of run are placed in its working folder work:
// for a run that corrects D9, an error OpenSpin printed is placed at its place
// in the source, by the map of the file it names (d9Origins); for any other
// run, and for an error with no place, where it was printed.
func d9Placer(run p1corpus.Run, work string) func(listError) (listError, error) {
	return func(e listError) (listError, error) {
		if !correctsD9(run) || e.Line == 0 {
			return e, nil
		}
		origins, err := d9Origins(work, e.File)
		if err != nil {
			return listError{}, fmt.Errorf("the D9 map of %s: %w", e.File, err)
		}
		if e.Line > len(origins) {
			return listError{}, fmt.Errorf("the D9 map of %s: %s lies past the text's %d lines", e.File, e, len(origins))
		}
		o := origins[e.Line-1]
		return listError{File: path.Base(o.File), Line: o.Line, Text: e.Text}, nil
	}
}

// listPlaces are the places of the errors case c's list holds, in order: its
// steps', then a barrier's.
func listPlaces(c p1corpus.Case) []p1corpus.Place {
	places := make([]p1corpus.Place, 0, len(c.Steps)+1)
	for _, s := range c.Steps {
		places = append(places, s.At)
	}
	if c.Stop != nil && c.Stop.Class == p1corpus.StopBarrier {
		places = append(places, c.Stop.At)
	}
	return places
}

// expectProblems holds a run's expected list to its gold: the same errors in
// the same order, each with the gold's text, at the place place gives the
// gold's error (its place in the source, which differs from the gold's only
// where D9 moved it), and that place the place of its step in places.
func expectProblems(gold, expect []listError, place func(listError) (listError, error), places []p1corpus.Place) []string {
	var problems []string
	if len(expect) != len(gold) {
		problems = append(problems, fmt.Sprintf("%d errors, and the gold has %d", len(expect), len(gold)))
	}
	for i := range min(len(expect), len(gold)) {
		g, x := gold[i], expect[i]
		if x.Text != g.Text {
			problems = append(problems, fmt.Sprintf("error %d: the text is not the gold's:\n    expect: %s\n    gold:   %s", i+1, x, g))
			continue
		}
		t, err := place(g)
		switch {
		case err != nil:
			problems = append(problems, fmt.Sprintf("error %d: %v", i+1, err))
		case x != t:
			problems = append(problems, fmt.Sprintf("error %d: the gold's %s lies at %s in the source; the expected list says %s",
				i+1, g, p1corpus.Place{File: t.File, Line: t.Line}, x))
		case i < len(places) && !x.at(places[i]):
			problems = append(problems, fmt.Sprintf("error %d: %s is not at its step's place %s", i+1, x, places[i]))
		}
	}
	return problems
}

// checkExpect reads case c's expected list and holds it to the gold, in a
// staged copy of the case under scratch. It returns the list and its
// problems, each naming the expected file; a list it cannot read is a problem
// and no list.
func (a *multiErrorArea) checkExpect(c p1corpus.Case, gold []listError, scratch string) ([]listError, []string) {
	name := expectPath(a.goldPath(c))
	expect, err := readErrList(name)
	if err != nil {
		return nil, []string{err.Error()}
	}
	work, err := a.stage(c, scratch)
	if err != nil {
		return nil, []string{err.Error()}
	}
	var problems []string
	for _, p := range expectProblems(gold, expect, d9Placer(c.Runs[0], work), listPlaces(c)) {
		problems = append(problems, filepath.Base(name)+": "+p)
	}
	return expect, problems
}
