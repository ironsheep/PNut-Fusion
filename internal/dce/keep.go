package dce

import "slices"

// attach attaches each keep comment to the nodes it marks, as markers of its
// object, and returns the first marker the program places wrongly. The
// comments of each object and file are taken in order of position; a Begin
// and the End after it are a pair.
func (ix *index) attach(keeps []keepRecord) error {
	var open *keepRecord
	unclosed := func() error {
		if open == nil {
			return nil
		}
		return &MarkerError{At: open.At, Msg: "keep begin marker has no keep end marker"}
	}
	for _, c := range slices.SortedFunc(slices.Values(keeps), compareKeep) {
		if open != nil && (c.key != open.key || c.At.File != open.At.File) {
			return unclosed()
		}
		switch c.Kind {
		case Keep:
			nodes := ix.keepTargets(c)
			if len(nodes) == 0 {
				return &MarkerError{At: c.At, Msg: "keep marker has nothing to keep"}
			}
			ix.addMarkers(c.key, c.At, nodes)
		case KeepBegin:
			if open != nil {
				return &MarkerError{At: c.At, Msg: "keep begin marker inside a keep begin and end pair"}
			}
			open = &c
		case KeepEnd:
			if open == nil {
				return &MarkerError{At: c.At, Msg: "keep end marker has no keep begin marker"}
			}
			nodes := ix.rangeTargets(open.key, open.At.File, open.Next, c.Prev)
			if len(nodes) == 0 {
				return &MarkerError{At: open.At, Msg: "keep begin and end markers have nothing to keep between them"}
			}
			ix.addMarkers(open.key, open.At, nodes)
			open = nil
		}
	}
	return unclosed()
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
