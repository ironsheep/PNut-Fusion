package compile

import "strconv"

// CallKind is how a method names the method it calls: each kind is a place
// the method compiler emits a method's index.
type CallKind uint8

const (
	// Call is a call of a method of the same object, sub(...) or \sub(...),
	// which names the method's index after bytecode 05.
	Call CallKind = iota
	// CallChild is a call of a child object's PUB, obj.pub(...), which names
	// the child and the PUB's index after bytecode 06.
	CallChild
	// CallChildIndexed is a call of a PUB of one of an array of children,
	// obj[i].pub(...), which names them after bytecode 07.
	CallChildIndexed
	// CogSpin is COGNEW or COGINIT of a Spin method, sub(...), whose index is
	// in the constant the instruction pushes: the method runs in a cog of its
	// own.
	CogSpin
)

var callKindNames = [...]string{Call: "call", CallChild: "child call", CallChildIndexed: "indexed child call", CogSpin: "cog start"}

func (k CallKind) String() string {
	if int(k) < len(callKindNames) {
		return callKindNames[k]
	}
	return "call kind " + strconv.Itoa(int(k))
}

// OwnObject is the Child of an edge to a method of the object itself.
const OwnObject = -1

// Edge is one method naming another: a node of the call graph is an object
// and a method name, which is unique within the object and the same on
// every compile, where a method's index is not.
type Edge struct {
	// Caller is the method being compiled, by name in upper case.
	Caller string
	// Child is the object the callee is a method of: OwnObject, or the
	// child's number among the object's child files, from 0, as its symbols
	// are named (symbols.ObjectName).
	Child int
	// Callee is the method named, by name in upper case.
	Callee string
	Kind   CallKind
}

// Edges is the set of an object's edges. Each edge is in it once, however
// many times the method compiler emits it: a call compiled on every pass of
// a block, a recursive call and the calls of a cycle all give one edge each.
// Recording an edge writes no byte.
type Edges struct {
	list []Edge
	seen map[Edge]bool
}

// record adds e to the set, if it is not in it.
func (s *Edges) record(e Edge) {
	if s.seen[e] {
		return
	}
	if s.seen == nil {
		s.seen = make(map[Edge]bool)
	}
	s.seen[e] = true
	s.list = append(s.list, e)
}

// All returns every edge, in the order each was first recorded.
func (s *Edges) All() []Edge { return append([]Edge(nil), s.list...) }

// From returns the edges of the method caller, by name in upper case, in the
// order each was first recorded.
func (s *Edges) From(caller string) []Edge {
	var out []Edge
	for _, e := range s.list {
		if e.Caller == caller {
			out = append(out, e)
		}
	}
	return out
}
