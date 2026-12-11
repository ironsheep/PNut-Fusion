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
	// objects are the objects held, in the order they were stored, and at the
	// place of each in objects, by its name's key.
	objects []*Object
	at      map[string]int
	// found are the places in objects of the objects a store found held under
	// its name already, one for each such store, in order. The object cache
	// reads them to tell an object whose subtree linked an object stored before
	// the subtree began.
	found []int
}

// heapMark is how far the heap's records had come at a point of the compile:
// how many objects it held, and how many finds it had made.
type heapMark struct{ objects, found int }

func (h *heap) mark() heapMark { return heapMark{objects: len(h.objects), found: len(h.found)} }

// key is the name the heap knows a file name by.
func (heap) key(name string) string { return jsstr.LowerASCII(name) }

// holds reports whether the heap has an object of the name.
func (h *heap) holds(name string) bool {
	_, ok := h.at[h.key(name)]
	return ok
}

// store keeps obj under name, unless the heap has an object of that name,
// and returns the object the heap holds under name. It reports false when the
// heap is full.
func (h *heap) store(name string, obj *Object) (*Object, bool) {
	key := h.key(name)
	if i, ok := h.at[key]; ok {
		h.found = append(h.found, i)
		return h.objects[i], true
	}
	if len(h.objects) == heapLimit {
		return nil, false
	}
	if h.at == nil {
		h.at = make(map[string]int)
	}
	h.at[key] = len(h.objects)
	h.objects = append(h.objects, obj)
	return obj, true
}
