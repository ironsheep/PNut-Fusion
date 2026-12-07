package spinc

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strings"
)

// Entry is one line of the baseline: the leg of a case that disagrees, and
// one class that accounts for it. A leg with two causes has two entries.
type Entry struct {
	Case  string // the top's committed path: the area, the case folder and the top
	Leg   string // the leg's label within the case
	Class string // the name of a class of Classes
}

// Observation is what a run found for one leg.
type Observation struct {
	Case   string
	Leg    string
	Kind   Kind   // "" where spinc agreed with OpenSpin
	Detail string // for a disagreement, what it was, on one line
}

// Disagrees reports whether spinc differed from OpenSpin on the leg.
func (o Observation) Disagrees() bool { return o.Kind != "" }

type legKey struct{ caseName, leg string }

func (e Entry) key() legKey       { return legKey{e.Case, e.Leg} }
func (o Observation) key() legKey { return legKey{o.Case, o.Leg} }

func (k legKey) String() string { return fmt.Sprintf("%s [%s]", k.caseName, k.leg) }

// ParseBaseline reads a baseline: lines of case, leg and class separated by
// tabs, with blank lines and lines that start with # ignored. A class that is
// not in Classes, a line of another shape and an entry given twice are
// errors.
func ParseBaseline(name string, r io.Reader) ([]Entry, error) {
	var entries []Entry
	seen := map[Entry]int{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for line := 1; sc.Scan(); line++ {
		text := sc.Text()
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		fields := strings.Split(text, "\t")
		if len(fields) != 3 || fields[0] == "" || fields[1] == "" {
			return nil, fmt.Errorf("%s:%d: want case, leg and class separated by tabs, got %q", name, line, text)
		}
		if _, ok := ClassNamed(fields[2]); !ok {
			return nil, fmt.Errorf("%s:%d: %q is not a class", name, line, fields[2])
		}
		e := Entry{Case: fields[0], Leg: fields[1], Class: fields[2]}
		if first, dup := seen[e]; dup {
			return nil, fmt.Errorf("%s:%d: the entry is already given on line %d", name, line, first)
		}
		seen[e] = line
		entries = append(entries, e)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return entries, nil
}

// FormatEntries writes entries, sorted by case, leg and the class order of
// Classes, one per line, in the form ParseBaseline reads.
func FormatEntries(entries []Entry) string {
	order := map[string]int{}
	for i, c := range Classes {
		order[c.Name] = i
	}
	sorted := append([]Entry(nil), entries...)
	sort.Slice(sorted, func(i, j int) bool {
		a, b := sorted[i], sorted[j]
		if a.Case != b.Case {
			return a.Case < b.Case
		}
		if a.Leg != b.Leg {
			return a.Leg < b.Leg
		}
		return order[a.Class] < order[b.Class]
	})
	var b strings.Builder
	for _, e := range sorted {
		fmt.Fprintf(&b, "%s\t%s\t%s\n", e.Case, e.Leg, e.Class)
	}
	return b.String()
}

// Compare holds a run's observations to the baseline and returns each
// difference as one line that names the case and the leg, in a fixed order:
//
//   - a leg that disagrees and is not in the baseline;
//   - a leg that is in the baseline and now agrees;
//   - a leg that is in the baseline and was not judged;
//   - a leg whose observed kind one of its classes does not admit, which is
//     how a case that moved to another class shows.
//
// A leg observed twice is also reported: the run's legs must be told apart.
func Compare(baseline []Entry, observed []Observation) []string {
	classes := map[legKey][]string{}
	for _, e := range baseline {
		classes[e.key()] = append(classes[e.key()], e.Class)
	}
	seen := map[legKey]Observation{}
	var problems []string
	for _, o := range observed {
		k := o.key()
		if _, dup := seen[k]; dup {
			problems = append(problems, fmt.Sprintf("%s: judged twice; the legs of a run must be told apart", k))
			continue
		}
		seen[k] = o
		have := classes[k]
		switch {
		case !o.Disagrees() && len(have) > 0:
			problems = append(problems, fmt.Sprintf("%s: in the baseline as %s but now agrees with OpenSpin", k, strings.Join(have, ", ")))
		case o.Disagrees() && len(have) == 0:
			problems = append(problems, fmt.Sprintf("%s: new disagreement, %s: %s", k, o.Kind, o.Detail))
		case o.Disagrees():
			for _, name := range have {
				if c, _ := ClassNamed(name); !c.Admits(o.Kind) {
					problems = append(problems, fmt.Sprintf("%s: in the baseline as %s, which does not admit %s (it admits %s): %s",
						k, name, o.Kind, kindList(c.Kinds), o.Detail))
				}
			}
		}
	}
	for k, have := range classes {
		if _, ok := seen[k]; !ok {
			problems = append(problems, fmt.Sprintf("%s: in the baseline as %s but not judged in this run", k, strings.Join(have, ", ")))
		}
	}
	sort.Strings(problems)
	return problems
}

func kindList(kinds []Kind) string {
	names := make([]string, len(kinds))
	for i, k := range kinds {
		names[i] = string(k)
	}
	return strings.Join(names, ", ")
}

// FormatObserved writes the legs of observed that disagree, one per line, as
// the case, the leg, the kind and the detail separated by tabs, sorted by case
// and leg: the complete disagreement list of a run. The first lines are
// comments that count the legs judged and the legs that agreed, then one
// comment line for each of notes; one comment line for each of appendix ends
// the list.
func FormatObserved(observed []Observation, notes, appendix []string) string {
	var disagree []Observation
	for _, o := range observed {
		if o.Disagrees() {
			disagree = append(disagree, o)
		}
	}
	sort.Slice(disagree, func(i, j int) bool {
		a, b := disagree[i], disagree[j]
		if a.Case != b.Case {
			return a.Case < b.Case
		}
		return a.Leg < b.Leg
	})
	var b strings.Builder
	fmt.Fprintf(&b, "# legs judged: %d\n# legs where spinc agrees with OpenSpin: %d\n# legs where it disagrees: %d\n",
		len(observed), len(observed)-len(disagree), len(disagree))
	for _, n := range notes {
		fmt.Fprintf(&b, "# %s\n", n)
	}
	for _, o := range disagree {
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\n", o.Case, o.Leg, o.Kind, o.Detail)
	}
	for _, line := range appendix {
		fmt.Fprintf(&b, "# %s\n", line)
	}
	return b.String()
}
