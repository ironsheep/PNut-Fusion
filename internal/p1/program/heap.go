package program

import "github.com/ironsheep/PNut-Fusion/internal/jsstr"

// heapLimit is the most objects the heap holds (OpenSpin d1991aa
// objectheap.h:16).
const heapLimit = 256

// heap holds the compiled objects of one compile, by the name of each one's
// file, which a parent links (OpenSpin d1991aa objectheap.cpp:28-96). Names
// are compared with no regard to the case of the letters A to Z. The first
// object stored under a name is the one the name gives: a parent that names
// the file again, or names another file of a name that differs only in case,
// links that first object, though the compile of the file it named ran again.
type heap struct {
	byName map[string]*Object
}

// store keeps obj under name, unless the heap has an object of that name,
// and returns the object the heap holds under name. It reports false when the
// heap is full.
func (h *heap) store(name string, obj *Object) (*Object, bool) {
	key := jsstr.LowerASCII(name)
	if held, ok := h.byName[key]; ok {
		return held, true
	}
	if len(h.byName) == heapLimit {
		return nil, false
	}
	if h.byName == nil {
		h.byName = make(map[string]*Object)
	}
	h.byName[key] = obj
	return obj, true
}
