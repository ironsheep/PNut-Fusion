package dce

import (
	"slices"
	"strconv"
)

// Graph is what the analysis pass records of a program: the nodes its
// objects declare, the edges and pins its code makes, the joins of its
// layout, its root and its keep comments. The zero Graph is empty and ready
// to use.
//
// Recording is idempotent: an object compiled twice under one key records
// the same declarations and edges twice, and the graph holds each once.
// Recording never fails; a record that is wrong is an internal error Mark
// returns.
type Graph struct {
	decls      map[Node]decl
	redeclared set[Node]
	edges      set[Edge]
	pins       set[Pin]
	joins      set[Join]
	keeps      set[keepRecord]
	roots      set[Node]
	layouts    map[Key]layout
	aligned    map[Node]int
}

// LayoutItem is one thing of an object's VAR layout, in source order: a
// variable, or an alignment that moves the next variable to a multiple of the
// alignment.
type LayoutItem struct {
	// Name is the variable's name, and Bytes the bytes it takes. A variable has
	// a name.
	Name  string
	Bytes int
	// Mask is, for an alignment, the alignment less one: 1 aligns to a word and
	// 3 to a long. An alignment has no name.
	Mask int
}

// layout is an object's VAR layout: where its variables begin and what it
// lays out.
type layout struct {
	start int
	items []LayoutItem
}

// DeclareLayout declares the VAR layout of the object key: its variables and
// alignments in source order, the first variable at offset start. An object
// declared twice has the layout of the first.
func (g *Graph) DeclareLayout(key Key, start int, items ...LayoutItem) {
	if g.layouts == nil {
		g.layouts = make(map[Key]layout)
	}
	if _, ok := g.layouts[key]; !ok {
		g.layouts[key] = layout{start: start, items: slices.Clone(items)}
	}
}

// DeclareAlignedAccess records that code of the object key accesses the
// variable name in a form that is shorter when the variable is at a multiple of
// four bytes below limit. Removal keeps what a variable's alignment needs.
func (g *Graph) DeclareAlignedAccess(key Key, name string, limit int) {
	if g.aligned == nil {
		g.aligned = make(map[Node]int)
	}
	n := VariableNode(key, name)
	g.aligned[n] = max(g.aligned[n], limit)
}

// decl is what a declaration says of its node.
type decl struct {
	at Span
	// child and count are an instance's object and how many it declares.
	child Key
	count int
	// statement and place are a variable's VAR statement, by ordinal, and its
	// place in the object's variable layout.
	statement, place int
}

func (g *Graph) declare(n Node, d decl) {
	if g.decls == nil {
		g.decls = make(map[Node]decl)
	}
	if old, ok := g.decls[n]; ok {
		if old != d {
			g.redeclared.add(n)
		}
		return
	}
	g.decls[n] = d
}

// DeclareMethod declares the method name of the object key, at the lines of
// its declaration and body.
func (g *Graph) DeclareMethod(key Key, name string, at Span) {
	g.declare(MethodNode(key, name), decl{at: at})
}

// DeclareInstance declares the OBJ declaration name of the object key, at its
// line: count objects (1 for a single object) whose key is child.
func (g *Graph) DeclareInstance(key Key, name string, child Key, count int, at Span) {
	g.declare(InstanceNode(key, name), decl{at: at, child: child, count: count})
}

// DeclareVarStatement declares VAR statement ordinal of the object key, at
// its lines.
func (g *Graph) DeclareVarStatement(key Key, ordinal int, at Span) {
	g.declare(VarStatementNode(key, ordinal), decl{at: at})
}

// DeclareVariable declares the variable name of the object key, at its line:
// a variable of VAR statement statement, laid out at place among the object's
// variables, from 0. Variables at places p and p+1 are neighbours in memory:
// on P2 place is source order; on P1, which lays out longs, then words, then
// bytes, it is the rank in that order.
func (g *Graph) DeclareVariable(key Key, name string, statement, place int, at Span) {
	g.declare(VariableNode(key, name), decl{at: at, statement: statement, place: place})
}

// DeclareDatRegion declares DAT region ordinal of the object key, at its
// lines: from the DAT, ORG, ORGX or ORGH line that starts it to the line
// before the next region.
func (g *Graph) DeclareDatRegion(key Key, ordinal int, at Span) {
	g.declare(DatRegionNode(key, ordinal), decl{at: at})
}

// SetRoot names the program's root: the top object's first PUB. A graph has
// one root.
func (g *Graph) SetRoot(n Node) { g.roots.add(n) }

// EdgeKind is how one node's code names another.
type EdgeKind uint8

// The kinds of edge.
const (
	// Call is a method calling a method of its own object.
	Call EdgeKind = iota + 1
	// ChildCall is a method calling a PUB of a child, obj.m.
	ChildCall
	// IndexedChildCall is a method calling a PUB of one of an array of
	// children, obj[i].m.
	IndexedChildCall
	// MethodAddress is a method taking a method's address: @m and @obj.m,
	// COGSPIN and TASKSPIN targets, and P1 COGNEW and COGINIT of a method.
	MethodAddress
	// VariableUse is a method naming a variable.
	VariableUse
	// LabelUse is Spin naming a DAT label, To being the label's region.
	LabelUse
	// OperandUse is a PASM operand or a data directive naming a label, To
	// being the label's region.
	OperandUse
	// CogLaunch is the @entry of a cog launch, To being the entry's region.
	CogLaunch
	// ConstantUse is code naming a child's constant or structure, To being
	// the instance. It marks nothing.
	ConstantUse
)

var edgeKindNames = [...]string{
	Call:             "call",
	ChildCall:        "child call",
	IndexedChildCall: "indexed child call",
	MethodAddress:    "method address",
	VariableUse:      "variable use",
	LabelUse:         "label use",
	OperandUse:       "operand use",
	CogLaunch:        "cog launch",
	ConstantUse:      "constant use",
}

func (k EdgeKind) String() string {
	if int(k) < len(edgeKindNames) && edgeKindNames[k] != "" {
		return edgeKindNames[k]
	}
	return "edge kind " + strconv.Itoa(int(k))
}

// Edge is From's code naming To.
type Edge struct {
	Kind EdgeKind
	// From is the node whose code names To: a method, or for OperandUse and
	// CogLaunch a DAT region.
	From Node
	To   Node
	// Via is the instance To is reached through, by its symbol in From's
	// object, for ChildCall, IndexedChildCall and a MethodAddress of a
	// child's method; "" when To is a node of From's own object.
	Via string
}

func (e Edge) String() string {
	s := e.Kind.String() + " from " + e.From.String() + " to " + e.To.String()
	if e.Via != "" {
		s += " via " + e.Via
	}
	return s
}

// AddEdge records e.
func (g *Graph) AddEdge(e Edge) { g.edges.add(e) }

// Reason is why a pin, a join or a marker keeps what it keeps.
type Reason uint8

// The reasons.
const (
	// AddressTaken is a pin at @var, ^@var, a [@var] base, or an @label
	// other than a cog launch's.
	AddressTaken Reason = iota + 1
	// RunTimeIndex is a pin at an index known only at run time.
	RunTimeIndex
	// ConstantIndex is a pin at a constant index past its variable.
	ConstantIndex
	// SizeOverride is a pin at a size override reaching past its variable.
	SizeOverride
	// HubAddress is a pin at a PASM use of a label's hub address.
	HubAddress
	// Unclassed is a pin at an address use the back end cannot class.
	Unclassed
	// RunOn is a join of a region code can run into to the one before it.
	RunOn
	// ConstantCrossing is a join of a statement or region a constant length
	// runs past to the one after it.
	ConstantCrossing
	// Marked is a keep marker.
	Marked
	// Misaligned is a variable kept because removing it would move a later
	// variable off the alignment its accesses encode shorter at.
	Misaligned
)

var reasonNames = [...]string{
	AddressTaken:     "address taken",
	RunTimeIndex:     "run-time index",
	ConstantIndex:    "constant index past the variable",
	SizeOverride:     "size override past the variable",
	HubAddress:       "hub address",
	Unclassed:        "unclassed address use",
	RunOn:            "code runs on",
	ConstantCrossing: "constant length crosses",
	Marked:           "keep marker",
	Misaligned:       "removing it would misalign a later long",
}

func (r Reason) String() string {
	if int(r) < len(reasonNames) && reasonNames[r] != "" {
		return reasonNames[r]
	}
	return "reason " + strconv.Itoa(int(r))
}

// Class is how far an address use at an exposure site reaches.
type Class uint8

// The classes.
const (
	// Inside is a constant length that ends within its unit: safe.
	Inside Class = iota + 1
	// Crossing is a constant length past its unit's end: the neighbour is
	// joined to the unit.
	Crossing
	// RunTime is a length or an index known only at run time.
	RunTime
)

var classNames = [...]string{Inside: "inside", Crossing: "constant crossing", RunTime: "run-time"}

func (c Class) String() string {
	if int(c) < len(classNames) && classNames[c] != "" {
		return classNames[c]
	}
	return "class " + strconv.Itoa(int(c))
}

// Pin is an address use that keeps its unit whole: when From is marked, To is
// marked and every member of its unit is kept.
type Pin struct {
	// From is the method or region whose code makes the use.
	From Node
	// To is the variable or DAT region used.
	To     Node
	Reason Reason
	Class  Class
	At     Pos
}

// AddPin records p.
func (g *Graph) AddPin(p Pin) { g.pins.add(p) }

// Join makes neighbouring VAR statements or DAT regions of one object one
// unit: B is the one after A.
type Join struct {
	A, B Node
	// Reason is RunOn or ConstantCrossing.
	Reason Reason
	At     Pos
}

// AddJoin records j.
func (g *Graph) AddJoin(j Join) { g.joins.add(j) }

// KeepKind is the kind of a keep comment.
type KeepKind uint8

// The kinds of keep comment.
const (
	// Keep is {Spin2_Keep}: it marks one item.
	Keep KeepKind = iota + 1
	// KeepBegin is {Spin2_Keep_Begin}: it opens a run of marked items.
	KeepBegin
	// KeepEnd is {Spin2_Keep_End}: it closes the run.
	KeepEnd
)

// KeepComment is a keep marker as the lexer read it.
type KeepComment struct {
	Kind KeepKind
	At   Pos
	// Col is the column of the comment on its line, which orders the comments
	// of one line.
	Col int
	// Prev is the line of the last token before the comment, and Next the
	// line of the first token after it, in At's file; 0 where there is none.
	Prev, Next int
}

// keepRecord is a keep comment of an object.
type keepRecord struct {
	key Key
	KeepComment
}

// AddKeeps records the keep comments of the object key. Mark attaches them.
func (g *Graph) AddKeeps(key Key, comments ...KeepComment) {
	for _, c := range comments {
		g.keeps.add(keepRecord{key: key, KeepComment: c})
	}
}

// Marker is a keep comment attached to the node it marks.
type Marker struct {
	Node Node
	At   Pos
}

// set is a list of distinct values, in the order each was first added.
type set[T comparable] struct {
	list []T
	seen map[T]bool
}

func (s *set[T]) add(v T) {
	if s.seen[v] {
		return
	}
	if s.seen == nil {
		s.seen = make(map[T]bool)
	}
	s.seen[v] = true
	s.list = append(s.list, v)
}
