package dce

import (
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/errlist"
)

// The texts of the errors of a marker the program places wrongly.
const (
	msgNothingToKeep = "Spin2_Keep has nothing to keep; put it at the end of a PUB or PRI line, or above the variable, object or data it keeps"
	msgNothingInPair = "Spin2_Keep_Begin and Spin2_Keep_End have nothing to keep between them; put the variables or data to keep there"
	msgBeginInPair   = "Spin2_Keep_Begin is not allowed inside another keep pair; put a Spin2_Keep_End before it"
	msgNoBegin       = "Spin2_Keep_End has no Spin2_Keep_Begin; add one above what it keeps, or remove it"
	msgNoEnd         = "Spin2_Keep_Begin has no Spin2_Keep_End; add one below what it keeps"
)

// CheckMarkerPairs reports to errs each keep marker of g that does not pair up
// with the others of its object and file: an End with no Begin, a Begin with no
// End, and a Begin inside a pair, each the first of its group, in the walk Mark
// makes. It reads only the keep comments, so it holds for a program whose
// compile failed, as what a marker keeps does not. It returns the error errs
// ended the walk with, nil when the walk went to its end.
func (g *Graph) CheckMarkerPairs(errs *errlist.Collector) error {
	return walkKeeps(g.keeps.list, nil, errs)
}

// walkKeeps takes the keep comments in compareKeep's order, a group at a time:
// the comments of one object in one file, in order of position, where a Begin
// and the End after it are a pair. With ix it attaches each comment to the
// nodes it marks, as markers of its object; without, it checks only how the
// comments pair up.
//
// Each marker the program places wrongly is reported to errs, and the walk ends
// where errs ends it, with the error errs returns; with no collector, that is
// the first. A Begin with no End, an End with no Begin and a Begin inside a pair
// end their group: the walk goes on at the next group, with no Begin open, since
// a fix of the marker may pair the markers after it. A marker with nothing to
// keep, and a pair with nothing between, end the walk.
func walkKeeps(keeps []keepRecord, ix *index, errs *errlist.Collector) error {
	var open, ended *keepRecord
	for _, c := range slices.SortedFunc(slices.Values(keeps), compareKeep) {
		if ended != nil && sameGroup(c, *ended) {
			continue
		}
		ended = nil
		if open != nil && !sameGroup(c, *open) {
			if err := errs.Add(unclosed(*open)); err != nil {
				return err
			}
			open = nil
		}
		var wrong *MarkerError
		switch c.Kind {
		case Keep:
			if ix == nil {
				continue
			}
			nodes := ix.keepTargets(c)
			if len(nodes) == 0 {
				return errs.Stop(&MarkerError{At: c.At, Msg: msgNothingToKeep})
			}
			ix.addMarkers(c.key, c.At, nodes)
		case KeepBegin:
			if open != nil {
				wrong = &MarkerError{At: c.At, Msg: msgBeginInPair}
				break
			}
			open = &c
		case KeepEnd:
			if open == nil {
				wrong = &MarkerError{At: c.At, Msg: msgNoBegin}
				break
			}
			if ix != nil {
				nodes := ix.rangeTargets(open.key, open.At.File, open.Next, c.Prev)
				if len(nodes) == 0 {
					return errs.Stop(&MarkerError{At: open.At, Msg: msgNothingInPair})
				}
				ix.addMarkers(open.key, open.At, nodes)
			}
			open = nil
		}
		if wrong != nil {
			if err := errs.Add(wrong); err != nil {
				return err
			}
			open, ended = nil, &c
		}
	}
	if open != nil {
		return errs.Add(unclosed(*open))
	}
	return nil
}

// sameGroup reports whether keep comments a and b are of one object and one
// file.
func sameGroup(a, b keepRecord) bool { return a.key == b.key && a.At.File == b.At.File }

// unclosed is the error of the Begin open, which has no End in its group.
func unclosed(open keepRecord) *MarkerError {
	return &MarkerError{At: open.At, Msg: msgNoEnd}
}

func (ix *index) addMarkers(key Key, at Pos, nodes []Node) {
	for _, n := range nodes {
		ix.markers[key] = append(ix.markers[key], Marker{Node: n, At: at})
	}
}

// keepTargets is what a Keep marks: the method whose PUB or PRI line holds
// the token before it; otherwise what the line of the token after it
// declares: an instance, else the variables, else the region holding the
// line.
func (ix *index) keepTargets(c keepRecord) []Node {
	if c.Prev > 0 {
		for _, n := range ix.nodes[c.key] {
			if at := ix.decls[n].at; n.Kind == Method && at.File == c.At.File && at.Line == c.Prev {
				return []Node{n}
			}
		}
	}
	if c.Next == 0 {
		return nil
	}
	for _, kind := range [...]Kind{Instance, Variable} {
		var nodes []Node
		for _, n := range ix.nodes[c.key] {
			if at := ix.decls[n].at; n.Kind == kind && at.File == c.At.File && at.Line == c.Next {
				nodes = append(nodes, n)
			}
		}
		if len(nodes) > 0 {
			return nodes
		}
	}
	var regions []Node
	for _, n := range ix.nodes[c.key] {
		if n.Kind == DatRegion && ix.holds(n, c.At.File, c.Next, c.Next) {
			regions = append(regions, n)
		}
	}
	return regions
}

// rangeTargets is what a Begin and End pair marks: the variables declared on
// a line from first to last, and the regions holding any of those lines, of
// the object key in file.
func (ix *index) rangeTargets(key Key, file string, first, last int) []Node {
	if first == 0 || last == 0 || first > last {
		return nil
	}
	var nodes []Node
	for _, n := range ix.nodes[key] {
		at := ix.decls[n].at
		switch {
		case n.Kind == Variable && at.File == file && at.Line >= first && at.Line <= last,
			n.Kind == DatRegion && ix.holds(n, file, first, last):
			nodes = append(nodes, n)
		}
	}
	return nodes
}

// holds reports whether region n holds a line of file from first to last.
func (ix *index) holds(n Node, file string, first, last int) bool {
	at := ix.decls[n].at
	return at.File == file && at.Line <= last && max(at.End, at.Line) >= first
}
