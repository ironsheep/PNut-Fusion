package regress

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// P1Class is a class of P1 run, by what the run asks of the compiler.
type P1Class string

// The run classes. A run is in the first that fits, in this order:
// reference-only, error, report, plain.
const (
	// P1ClassReferenceOnly is a run whose options include -u, whatever its
	// golden. Its goldens are OpenSpin's: they record OpenSpin's unused method
	// elimination, which PNut-Fusion's -u does not follow (referenceOnlyReason).
	// Only a reference compiler is sent it, and no gate admits it.
	P1ClassReferenceOnly P1Class = "reference-only"
	// P1ClassError is a run whose golden is an error (an errout golden),
	// whatever its switches.
	P1ClassError P1Class = "error"
	// P1ClassReport is a run of a report mode (-v, -s, -d, -t, -f) that is in
	// neither of the classes above.
	P1ClassReport P1Class = "report"
	// P1ClassPlain is every other run: a plain compile.
	P1ClassPlain P1Class = "plain"
)

// referenceOnlyReason is why the reference-only class is not sent to
// PNut-Fusion's compiler, as the harness's summary tells it.
const referenceOnlyReason = "the goldens are OpenSpin's unused method elimination, and PNut-Fusion's -u is its own dead-code removal"

// P1Classes is every class a gate lists, in the order the harness reports
// them. The reference-only class is not among them: no gate lists it, and it is
// reported as what it is, not as held back.
var P1Classes = []P1Class{P1ClassPlain, P1ClassReport, P1ClassError}

// P1EnabledAreas names the P1 areas (p1run.Areas) whose runs TestP1 executes on
// PNut-Fusion's compiler. An area is listed when its runs pass on the binary,
// and a listed area must not regress. A reference compiler is always sent
// every area.
var P1EnabledAreas = []string{"PREPROC", "CON", "DAT-PASM", "SPIN", "VAR", "OBJ", "CLI", "EXCEPT", "PROGRAMS", "UNUSED"}

// P1EnabledClasses names the run classes TestP1 executes on PNut-Fusion's
// compiler. A run executes when its area and its class are both listed; the
// others are counted as held back. The reference-only class is not held back:
// it is never sent (admits).
var P1EnabledClasses = []P1Class{P1ClassPlain, P1ClassReport, P1ClassError}

// p1Gate is the choice of which P1 runs execute: an area and a class both
// listed, and never the reference-only class. A nil gate executes every run.
type p1Gate struct {
	areas   []string
	classes []P1Class
}

// enabledP1Gate is the gate PNut-Fusion's compiler runs under.
func enabledP1Gate() *p1Gate {
	return &p1Gate{areas: P1EnabledAreas, classes: P1EnabledClasses}
}

// unlisted names what the gate holds back: each area of the corpus and each
// run class it does not list, the areas first.
func (g *p1Gate) unlisted() []string {
	var names []string
	for _, a := range p1run.Areas {
		if !slices.Contains(g.areas, a.Name) {
			names = append(names, "area "+a.Name)
		}
	}
	for _, class := range P1Classes {
		if !slices.Contains(g.classes, class) {
			names = append(names, "class "+string(class))
		}
	}
	return names
}

// admits reports whether a run of class in area executes. A gate never admits
// the reference-only class, whatever it lists.
func (g *p1Gate) admits(area string, class P1Class) bool {
	if g == nil {
		return true
	}
	return class != P1ClassReferenceOnly && slices.Contains(g.areas, area) && slices.Contains(g.classes, class)
}

// class returns the class of the leg's run on PNut-Fusion's compiler, the only
// compiler the classes gate: a -u run is reference-only, whatever else it
// asks; for any other, an errout is read through expectPath, so a corrected
// run is in the error class when its expected files say it fails.
func (l p1Leg) class() P1Class {
	terms := l.terms()
	if slices.Contains(terms, p1corpus.Unused) {
		return P1ClassReferenceOnly
	}
	if names, err := p1run.NamesOf(l.run, l.kind); err == nil && names.Errout != "" {
		if path, absent, _ := l.expectPath(names.Errout, true); !absent && fileExists(path) {
			return P1ClassError
		}
	}
	if slices.ContainsFunc(terms, isReportTerm) {
		return P1ClassReport
	}
	return P1ClassPlain
}

// isReportTerm reports whether term asks for a report: -v, -s, -d, -t or -f.
func isReportTerm(term p1corpus.Term) bool {
	switch term {
	case p1corpus.Listing, p1corpus.Symbols, p1corpus.Doc, p1corpus.Tree, p1corpus.Files:
		return true
	}
	return false
}

// p1Tally counts, across the suites of one run, the runs a gate executed and
// those it held back, by class, and the reference-only runs it did not send.
type p1Tally struct {
	mu            sync.Mutex
	executed      int
	referenceOnly int
	heldBack      map[P1Class]int
	// started is when the first admitted run began, for the report's elapsed
	// time; it is zero until one has.
	started time.Time
}

// begin notes that a run has started; the first call sets the clock the report
// reads.
func (t *p1Tally) begin() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.started.IsZero() {
		t.started = time.Now()
	}
}

// admit returns the legs the gate admits for area, and counts the rest: the
// reference-only legs as such, and the others as held back.
func (t *p1Tally) admit(g *p1Gate, area string, legs []p1Leg) []p1Leg {
	if g == nil {
		return legs
	}
	var admitted []p1Leg
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.heldBack == nil {
		t.heldBack = map[P1Class]int{}
	}
	for _, leg := range legs {
		class := leg.class()
		switch {
		case g.admits(area, class):
			admitted = append(admitted, leg)
			t.executed++
		case class == P1ClassReferenceOnly:
			t.referenceOnly++
		default:
			t.heldBack[class]++
		}
	}
	return admitted
}

// report returns the lines that say how many runs executed, how many were
// reference-only and why, and how many each unlisted class held back; the count
// of a class is its runs in any area.
func (t *p1Tally) report(g *p1Gate) string {
	t.mu.Lock()
	defer t.mu.Unlock()
	areas := "none"
	if len(g.areas) > 0 {
		areas = strings.Join(g.areas, ", ")
	}
	var elapsed time.Duration
	if !t.started.IsZero() {
		elapsed = time.Since(t.started)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %d runs executed on the binary in %s; areas listed: %s\n", TargetP1.Name, t.executed, seconds(elapsed), areas)
	fmt.Fprintf(&b, "%s: %s: %d runs, sent to the reference compiler only: %s\n", TargetP1.Name, P1ClassReferenceOnly, t.referenceOnly, referenceOnlyReason)
	for _, class := range P1Classes {
		if !slices.Contains(g.classes, class) {
			fmt.Fprintf(&b, "%s: class %s is not listed: %d runs held back\n", TargetP1.Name, class, t.heldBack[class])
		}
	}
	return b.String()
}

// seconds is d in seconds to one decimal, as the summary lines give a time.
func seconds(d time.Duration) string { return fmt.Sprintf("%.1fs", d.Seconds()) }

// workSeconds is the time a leg took, summed over its parallel runs, so that
// it can exceed the wall time of the suite it ran inside.
func workSeconds(d time.Duration) string {
	return "the leg took " + seconds(d) + ", summed over its parallel runs"
}
