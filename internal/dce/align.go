package dce

import (
	"maps"
	"slices"
)

// keepAligned adds to marked the variables whose removal would move a variable
// kept off an alignment its accesses encode shorter at: the compiler encodes an
// access to a long at a multiple of four, below a limit, in less than at any
// other offset, so a layout that packs variables in source order can make an
// image larger by removing one.
//
// An object is laid out as its source says: a removed variable takes no room,
// and an alignment pads to what it names. A kept variable with aligned accesses
// whose offset is a multiple of four below its limit with everything declared
// is misplaced when that is no longer so with what is kept. For the first such
// variable in source order, the nearest removed variable before it is kept,
// preferring one whose size is not a multiple of four, which is the one that
// moves it; then the layout is read again, so each variable kept is the one
// that makes the next misplaced one fit, and the loop ends when none is
// misplaced. A run of removed variables whose sizes sum to a multiple of four
// moves nothing and is removed whole. No variable is moved: addresses taken in
// the program rely on the order of the declarations.
func (ix *index) keepAligned(marked map[Node]bool) {
	for _, key := range slices.Sorted(maps.Keys(ix.layouts)) {
		lay := ix.layouts[key]
		whole := lay.offsets(func(string) bool { return true })
		// Each pass keeps one more variable, and with every variable kept the layout
		// is the whole one, so the loop ends within one pass more than there are items.
		for range len(lay.items) + 1 {
			kept := func(name string) bool { return marked[VariableNode(key, name)] }
			now := lay.offsets(kept)
			w, ok := ix.misplaced(key, lay, whole, now, kept)
			if !ok {
				break
			}
			v := lay.nearestRemoved(w, kept)
			node := VariableNode(key, v)
			marked[node] = true
			marked[VarStatementNode(key, ix.decls[node].statement)] = true
			ix.misaligned[node] = Cause{Reason: Misaligned, At: ix.decls[VariableNode(key, lay.items[w].Name)].at.Pos()}
		}
	}
}

// offsets is the offset of each variable of the layout that keep says is laid
// out, by name.
func (l layout) offsets(keep func(name string) bool) map[string]int {
	at := make(map[string]int, len(l.items))
	off := l.start
	for _, it := range l.items {
		switch {
		case it.Name == "":
			off = (off + it.Mask) &^ it.Mask
		case keep(it.Name):
			at[it.Name] = off
			off += it.Bytes
		}
	}
	return at
}

// misplaced is the first item of the layout, as an index, that is a variable
// kept with aligned accesses and at an offset that is shorter to access at with
// the whole layout (whole) and is not now.
func (ix *index) misplaced(key Key, lay layout, whole, now map[string]int, kept func(string) bool) (int, bool) {
	for i, it := range lay.items {
		if it.Name == "" || !kept(it.Name) {
			continue
		}
		limit := ix.aligned[VariableNode(key, it.Name)]
		if short(whole[it.Name], limit) && !short(now[it.Name], limit) {
			return i, true
		}
	}
	return 0, false
}

// short reports whether an access to a variable at offset has the shorter
// encoding: a multiple of four below limit.
func short(offset, limit int) bool { return offset&3 == 0 && offset < limit }

// nearestRemoved is the name of the variable that is not kept and is nearest
// before item w of the layout, of those whose size is not a multiple of four
// when there is one. There is one whenever the variable at w has moved.
func (l layout) nearestRemoved(w int, kept func(string) bool) string {
	fallback := ""
	for i := w - 1; i >= 0; i-- {
		it := l.items[i]
		if it.Name == "" || kept(it.Name) {
			continue
		}
		if it.Bytes&3 != 0 {
			return it.Name
		}
		if fallback == "" {
			fallback = it.Name
		}
	}
	return fallback
}
