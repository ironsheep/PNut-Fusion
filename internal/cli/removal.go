package cli

import (
	"fmt"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/mapfile"
	"github.com/ironsheep/PNut-Fusion/internal/prune"
)

// removal is what dead-code removal did to a build, as the report of the
// build tells it, whichever chip built it: the mark and why removal was or was
// not applied, and the sizes of the program with and without it.
type removal struct {
	off    prune.Off
	used   *dce.Result // the mark; nil unless off is prune.Applied
	guards []dce.Pos   // the reads that turned removal off
	before prune.Bytes // the program without removal
	after  prune.Bytes // the program as built
}

// newRemoval is the removal of a build that prune.Run compiled to the program
// of sizes after. A build that removal made larger is an *prune.InternalError:
// removal never grows a program, and the report never says it freed less than
// nothing.
func newRemoval[R any](out prune.Outcome[R], after prune.Bytes) (*removal, error) {
	if out.Off == prune.Applied {
		if p, v := out.Bytes.Program-after.Program, out.Bytes.Variables-after.Variables; p < 0 || v < 0 {
			return nil, &prune.InternalError{Err: fmt.Errorf("removal made the program larger: %d program bytes and %d variable bytes freed", p, v)}
		}
	}
	return &removal{off: out.Off, used: out.Used, guards: out.Guards, before: out.Bytes, after: after}, nil
}

// removed is what removal left out, one item for each method, object, variable
// and DAT region, in order of file and line. A VAR statement is not an item of
// its own: its variables are.
func (r *removal) removed() []dce.Item {
	if r.used == nil {
		return nil
	}
	var items []dce.Item
	for _, it := range r.used.Report().Removed {
		if it.Node.Kind != dce.VarStatement {
			items = append(items, it)
		}
	}
	return items
}

// removesMethodAt returns a test of whether removal left out the method
// declared on a given line of file, counted from 1.
func (r *removal) removesMethodAt(file string) func(line int) bool {
	gone := make(map[int]bool)
	for _, it := range r.removed() {
		if it.Node.Kind == dce.Method && it.At.File == file {
			gone[it.At.Line] = true
		}
	}
	return func(line int) bool { return gone[line] }
}

// summary is the lines the report of a build with -u gives on info: the counts
// of what was left out by kind and the hub bytes freed, or "Nothing removed.";
// then a line for each pin or marker that kept something only out of caution.
// A program removal was not applied to has one line that says why.
func (r *removal) summary() []string {
	if r.off == prune.Guarded {
		return []string{r.guardLine()}
	}
	var lines []string
	if items := r.removed(); len(items) > 0 {
		lines = append(lines, "Removed unused code: "+r.counts(items),
			fmt.Sprintf("Hub bytes freed: %d program, %d variables",
				r.before.Program-r.after.Program, r.before.Variables-r.after.Variables))
	} else {
		lines = append(lines, nothingRemoved)
	}
	lines = append(lines, r.cautions()...)
	if n := len(r.runTimeSites()); n > 0 {
		places := "places"
		if n == 1 {
			places = "place"
		}
		lines = append(lines, fmt.Sprintf("Kept whole, reached at run time: %d %s (listed with -v and in the map)", n, places))
	}
	return lines
}

// runTimeSite is a VAR statement or DAT region that a pin of kept code keeps
// whole beside something removal removed, with the accesses to it whose length
// or index is known only at run time.
type runTimeSite struct {
	unit dce.Span
	kind dce.Kind
	pins []dce.Pin
}

// runTimeSites is the exposure sites of the build that have a run-time access,
// in the order of the units' places. A site whose accesses are all settled at
// compile time is not one.
func (r *removal) runTimeSites() []runTimeSite {
	if r.used == nil {
		return nil
	}
	var sites []runTimeSite
	for _, x := range r.used.Exposures() {
		site := runTimeSite{unit: x.At, kind: x.Unit.Kind}
		for _, p := range x.Pins {
			if p.Class == dce.RunTime {
				site.pins = append(site.pins, p)
			}
		}
		if len(site.pins) > 0 {
			sites = append(sites, site)
		}
	}
	return sites
}

// text is the site as a report line says it: the unit, and each access to it
// with where it is.
func (s runTimeSite) text() string {
	parts := []string{s.kind.String() + " at " + s.unit.Pos().String()}
	for _, p := range s.pins {
		parts = append(parts, p.Reason.String()+" at "+p.At.String())
	}
	return strings.Join(parts, ", ")
}

// nothingRemoved is the report of a program from which nothing was left out.
const nothingRemoved = "Nothing removed."

// guardLine says that removal was not applied because the program reads what
// it would move, naming each place.
func (r *removal) guardLine() string {
	places := make([]string, len(r.guards))
	for i, g := range r.guards {
		places[i] = g.String()
	}
	return "Removal not applied: $ is read outside DAT at " + strings.Join(places, ", ") +
		"; removal would move what it reads, so the output is the default build"
}

// counts is the items counted by kind, in the order methods, objects,
// variables, DAT regions, leaving out a kind with none.
func (r *removal) counts(items []dce.Item) string {
	var n [dce.DatRegion + 1]int
	for _, it := range items {
		n[it.Node.Kind]++
	}
	var parts []string
	for _, k := range []struct {
		kind      dce.Kind
		one, many string
	}{
		{dce.Method, "method", "methods"},
		{dce.Instance, "object", "objects"},
		{dce.Variable, "variable", "variables"},
		{dce.DatRegion, "DAT region", "DAT regions"},
	} {
		switch c := n[k.kind]; {
		case c == 1:
			parts = append(parts, "1 "+k.one)
		case c > 1:
			parts = append(parts, fmt.Sprintf("%d %s", c, k.many))
		}
	}
	return strings.Join(parts, ", ")
}

// cautions is a line for each pin or marker that kept something only out of
// caution: what it kept and where, and the reason and where it is.
func (r *removal) cautions() []string {
	if r.used == nil {
		return nil
	}
	var lines []string
	for _, k := range r.used.Report().Kept {
		for _, c := range k.By {
			line := "Kept " + describe(k.Item) + " out of caution: " + c.Reason.String()
			if c.At.IsValid() {
				line += " at " + c.At.String()
			}
			lines = append(lines, line)
		}
	}
	return lines
}

// items is the itemised list of what was left out, a line for each item with
// its place.
func (r *removal) items() []string {
	var lines []string
	for _, it := range r.removed() {
		lines = append(lines, "Removed "+describe(it))
	}
	for _, s := range r.runTimeSites() {
		lines = append(lines, "Reached at run time: "+s.text())
	}
	return lines
}

// describe is an item as a report names it: its kind and name, and where it is
// declared.
func describe(it dce.Item) string {
	var what string
	switch k := it.Node.Kind; k {
	case dce.DatRegion, dce.VarStatement:
		what = k.String()
	default:
		what = k.String() + " " + it.Node.Name
	}
	return what + " at " + it.At.Pos().String()
}

// mapRows is what removal left out as the map's REMOVED section lists it.
func (r *removal) mapRows() []mapfile.Removed {
	var rows []mapfile.Removed
	for _, it := range r.removed() {
		row := mapfile.Removed{Name: it.Node.Name, File: it.At.File, Line: it.At.Line}
		switch it.Node.Kind {
		case dce.Method:
			row.Kind = "METHOD"
		case dce.Instance:
			row.Kind = "OBJECT"
		case dce.Variable:
			row.Kind = "VAR"
		case dce.DatRegion:
			row.Kind, row.Name = "DAT", "-"
		}
		rows = append(rows, row)
	}
	for _, s := range r.runTimeSites() {
		for _, p := range s.pins {
			rows = append(rows, mapfile.Removed{
				Kind: "REACHED", Name: p.Reason.String() + " of " + s.kind.String() + " at " + s.unit.Pos().String(),
				File: p.At.File, Line: p.At.Line,
			})
		}
	}
	return rows
}

// lines is the whole report, without line ends: the summary, and with verbose
// the itemised list.
func (r *removal) lines(verbose bool) []string {
	lines := r.summary()
	if verbose {
		lines = append(lines, r.items()...)
	}
	return lines
}

// reportRemoval tells what removal did: the summary on info and, under -v, the
// itemised list; -q leaves both out.
func (s *session) reportRemoval(r *removal) {
	if s.opts.Quiet {
		return
	}
	for _, line := range r.summary() {
		s.report.info(line)
	}
	for _, line := range r.items() {
		s.report.verboseLine(line)
	}
}
