package main

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// A run's report from the sanitizer build of OpenSpin is read for the
// undefined behaviour the run executed. Some of it gives every host the same
// result and some does not; a golden of a run whose result depends on the host
// would be a golden of this machine, so such a run has none.

// class is how a finding bears on whether a golden can be trusted.
type class int

const (
	// uniformWrap is undefined behaviour in the C++ standard that every
	// two's-complement host defines the same way: signed overflow in + - and *,
	// negation of INT_MIN, a left shift into the sign bit, and memcpy with a
	// null source and a size of 0.
	uniformWrap class = iota
	// hostVarying is everything else: a shift count of the operand width or
	// more, division by zero, INT_MIN / -1, a float-to-int conversion out of
	// range, an access out of bounds, a null dereference, a crash. What it
	// leaves behind depends on the host.
	hostVarying
	// exempt is the one out-of-bounds access that is not held against a
	// golden: the math stack read and written at index -1, which lands on the
	// adjacent mathCurrent field (PropellerCompilerInternal.h).
	exempt
)

func (c class) String() string {
	switch c {
	case uniformWrap:
		return "uniform-wrap"
	case hostVarying:
		return "host-varying"
	default:
		return "exempt mathStack"
	}
}

// finding is one undefined operation the sanitizer reported.
type finding struct {
	file  string // base name of the source file; empty for a crash
	line  int
	msg   string // the sanitizer's message
	class class
}

// location is where the finding is, as a person would look for it.
func (f finding) location() string {
	if f.file == "" {
		return f.msg
	}
	return fmt.Sprintf("%s:%d %s", f.file, f.line, f.msg)
}

// site is the finding with the numbers of this run's operands removed, so the
// same operation in two runs is one site.
func (f finding) site() string {
	if f.file == "" {
		return f.class.String() + " " + numbers.ReplaceAllString(f.msg, "N")
	}
	return fmt.Sprintf("%s %s:%d %s", f.class, f.file, f.line, numbers.ReplaceAllString(f.msg, "N"))
}

var (
	numbers       = regexp.MustCompile(`-?\d{2,}`)
	runtimeError  = regexp.MustCompile(`(\w+\.(?:cpp|h)):(\d+):\d+: runtime error: (.*)`)
	asanError     = regexp.MustCompile(`ERROR: AddressSanitizer: ([\w-]+)`)
	asanSummary   = regexp.MustCompile(`SUMMARY: AddressSanitizer: \S+ \S*?(\w+\.(?:cpp|h)):(\d+)`)
	uniformPrefix = []string{"signed integer overflow", "negation of", "left shift of", "null pointer passed as argument"}
)

// The math stack's index -1 (ExpressionResolver.cpp: the reads at lines 48,
// 373 and 624, the writes at lines 604, 620 and 954). Only these lines with
// this message are exempt.
const (
	mathStackFile    = "ExpressionResolver.cpp"
	mathStackMessage = "index -1 out of bounds for type 'int [16]'"
)

var mathStackLines = []int{48, 373, 604, 620, 624, 954}

// classify returns the class of an undefined operation the sanitizer reported
// at file:line.
func classify(file string, line int, msg string) class {
	if file == mathStackFile && slices.Contains(mathStackLines, line) && strings.HasPrefix(msg, mathStackMessage) {
		return exempt
	}
	for _, p := range uniformPrefix {
		if strings.HasPrefix(msg, p) {
			return uniformWrap
		}
	}
	return hostVarying
}

// parseReport returns the findings in what a sanitizer run printed, one for
// each distinct site in the order first reported. A crash is a finding when the
// sanitizer reported it (AddressSanitizer reports a fault before it ends the
// run); a run that was killed from outside is not a finding at all, and the
// caller refuses it before reading a report.
func parseReport(stdout, stderr []byte) []finding {
	var found []finding
	seen := map[string]bool{}
	add := func(f finding) {
		if key := f.location(); !seen[key] {
			seen[key] = true
			found = append(found, f)
		}
	}
	lastASan := -1
	for _, text := range strings.Split(string(bytes.Join([][]byte{stderr, stdout}, []byte("\n"))), "\n") {
		if m := runtimeError.FindStringSubmatch(text); m != nil {
			var line int
			_, _ = fmt.Sscan(m[2], &line)
			msg := strings.TrimSpace(m[3])
			add(finding{file: m[1], line: line, msg: msg, class: classify(m[1], line, msg)})
			continue
		}
		if m := asanError.FindStringSubmatch(text); m != nil {
			add(finding{msg: "AddressSanitizer " + m[1], class: hostVarying})
			lastASan = len(found) - 1
			continue
		}
		if m := asanSummary.FindStringSubmatch(text); m != nil && lastASan >= 0 && found[lastASan].file == "" {
			// The finding takes the place the summary names; the key it was
			// recorded under is replaced with the new one.
			delete(seen, found[lastASan].location())
			found[lastASan].file = m[1]
			_, _ = fmt.Sscan(m[2], &found[lastASan].line)
			seen[found[lastASan].location()] = true
		}
	}
	return found
}

// legScan is what the report of one run comes to.
type legScan struct {
	uniform, varying, exempt bool
	hostVarying              []finding // the non-exempt host-varying findings
	sites                    []string  // site keys of every host-varying and exempt finding
}

func summarize(found []finding) legScan {
	var s legScan
	for _, f := range found {
		switch f.class {
		case uniformWrap:
			s.uniform = true
		case hostVarying:
			s.varying = true
			s.hostVarying = append(s.hostVarying, f)
			s.sites = append(s.sites, f.site())
		case exempt:
			s.exempt = true
			s.sites = append(s.sites, f.site())
		}
	}
	return s
}

// scanTally counts the legs the sanitizer pass covered, by what it found.
type scanTally struct {
	legs, noGolden int
	clean          int // no finding of any class
	uniform        int // legs with a uniform-wrap finding
	varying        int // legs with a non-exempt host-varying finding
	exempt         int // legs with an exempt mathStack finding
	sites          map[string]int
	stale          []string // no-golden legs with no non-exempt host-varying finding
}

func (t *scanTally) add(label string, noGolden bool, s legScan, found []finding) {
	t.legs++
	if noGolden {
		t.noGolden++
		if !s.varying {
			t.stale = append(t.stale, label)
		}
	}
	if len(found) == 0 {
		t.clean++
	}
	for _, hit := range []struct {
		seen bool
		n    *int
	}{{s.uniform, &t.uniform}, {s.varying, &t.varying}, {s.exempt, &t.exempt}} {
		if hit.seen {
			*hit.n++
		}
	}
	for _, site := range s.sites {
		if t.sites == nil {
			t.sites = map[string]int{}
		}
		t.sites[site]++
	}
}

func (t *scanTally) merge(o scanTally) {
	t.legs += o.legs
	t.noGolden += o.noGolden
	t.clean += o.clean
	t.uniform += o.uniform
	t.varying += o.varying
	t.exempt += o.exempt
	t.stale = append(t.stale, o.stale...)
	for site, n := range o.sites {
		if t.sites == nil {
			t.sites = map[string]int{}
		}
		t.sites[site] += n
	}
}

// report prints the tally: the legs per class with the exempt mathStack
// findings counted apart, each host-varying or exempt site with the legs that
// reach it, and the no-golden legs that the sanitizer found nothing in.
func (t *scanTally) report() string {
	var b strings.Builder
	fmt.Fprintf(&b, "sanitizer: %d legs scanned (%d with a golden, %d without): %d clean; %d with a uniform-wrap finding; %d with a host-varying finding (every one a no-golden leg); %d with an exempt mathStack finding, counted apart and golden kept\n",
		t.legs, t.legs-t.noGolden, t.noGolden, t.clean, t.uniform, t.varying, t.exempt)
	sites := make([]string, 0, len(t.sites))
	for site := range t.sites {
		sites = append(sites, site)
	}
	slices.Sort(sites)
	for _, site := range sites {
		fmt.Fprintf(&b, "  %5d legs  %s\n", t.sites[site], site)
	}
	fmt.Fprintf(&b, "%d no-golden legs without a host-varying sanitizer finding (marker possibly stale)\n", len(t.stale))
	for _, label := range t.stale {
		fmt.Fprintf(&b, "  %s\n", label)
	}
	return b.String()
}
