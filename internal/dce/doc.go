// Package dce decides what a program keeps under dead-code removal, for
// either chip. A back end records into a Graph what its code names while it
// compiles the whole program once (the analysis pass); Mark marks the graph
// from the program's root, and the Result tells the back end's second
// compile (the emit pass) what to keep. The package imports neither back end
// and knows nothing of bytecode, PASM or image layout: what a node is made of
// on a chip is the back end's to say.
//
// # Nodes
//
// A Node is a unit the analysis keeps or removes. Its identity is its
// object's compile key (Key) and a name that is the same on every compile of
// the object; never an index or an offset, which removal changes:
//
//   - Method: a PUB or PRI, by its name.
//   - Instance: an OBJ declaration, one object or an array of them, by its
//     symbol, as a node of the object that declares it. It names the key of
//     the object it declares and how many it declares.
//   - VarStatement: a VAR statement, by its ordinal among the object's VAR
//     statements, from 0, in source order.
//   - Variable: a variable, by its name. It names its VAR statement and its
//     place in the object's variable layout.
//   - DatRegion: a DAT region, by its ordinal, from 0, in source order. A
//     region starts at each DAT statement and at each ORG and ORGX (P1), or
//     ORG and ORGH (P2), and runs to the next.
//
// A VAR statement is kept when a variable of it is. An object's VAR
// statements and its regions are numbered from 0 without a gap, and so are
// its variables' places.
//
// Names are compared exactly; Spin ignores the case of names, so a back end
// gives every use of a name in one case (P1 uses upper case). CON is no node:
// constants and structures take no hub bytes and are never removed, and an
// object the analysis drops stays as its interface.
//
// A key is an object, not an OBJ line: two OBJ lines whose objects have one
// key compile to the same bytes, so every node of that object is one node,
// whichever line it is reached through.
//
// # Edges
//
// An Edge is code of one node naming another. It is recorded where the back
// end emits or resolves the name, with the node being compiled as From:
//
//   - Call: a method calls a method of its own object.
//   - ChildCall, IndexedChildCall: a method calls a PUB of a child, obj.m or
//     obj[i].m; Via names the instance.
//   - MethodAddress: a method takes a method's address: @m and @obj.m, the
//     targets of COGSPIN and TASKSPIN, and on P1 a Spin method COGNEW or
//     COGINIT starts. Via names the instance for a child's method.
//   - VariableUse: a method reads or writes a variable by name.
//   - LabelUse: Spin names a DAT label; To is the label's region.
//   - OperandUse: a PASM operand or a data directive names a label; From is
//     the region the instruction or data is in, or the method an inline
//     block belongs to.
//   - CogLaunch: the @entry of a cog launch (COGNEW and COGINIT, and on P2
//     REGLOAD and REGEXEC); To is the entry's region. A launch is an edge,
//     not a pin: it keeps its region only while the launching code is kept.
//   - ConstantUse: code names a child's constant or structure; To is the
//     instance. It marks nothing: a child used for its constants alone is
//     dropped and stays as its interface.
//
// Every edge but ConstantUse marks its To, and the instance Via names, when
// its From is marked. An edge's nodes must fit its kind: a call reaches a
// method of From's own object; a call through Via reaches a method of the
// object the instance declares.
//
// # Pins
//
// A Pin is an address use whose reach the back end cannot bound to one
// variable or label: @var, ^@var, a [@var] base, a run-time index, a
// constant index or size override past its variable, an @label other than a
// cog launch's, a PASM use of a label's hub address, or a use the back end
// cannot class. Its To is the variable or region used. When its From is
// marked, a pin marks To and keeps To's unit whole: every variable of the
// variable's VAR statement, or the region. A pin never keeps more than its
// own unit; the joins below are what widen a unit. Every pin carries its
// Reason, its Class and its position, and a pin with no position is an
// internal error.
//
// # Joins
//
// A Join makes two neighbouring units of one object one unit, before
// marking, whichever code makes them so: B is the statement or region after
// A. Two reasons join:
//
//   - RunOn: code can run from region A into region B: a region after one
//     that holds instructions, unless it begins with ORG or ORGX, and every P2
//     ORGH region. The object's DAT is one assembly whose cog address runs on
//     across regions, so such a region is never removed alone.
//   - ConstantCrossing: an address use with a constant length runs past the
//     end of A into B, so the two are one unit and the use stays inside it.
//
// A region of a joined unit is marked with the unit, and a unit kept whole
// keeps every member whole. A join is structural: it holds whether or not the
// code that makes it is kept, and it keeps nothing by itself. A join's nodes
// must be neighbours of one kind in one object, and a join carries its
// position.
//
// # Exposure sites
//
// An exposure site is a unit kept whole by a pin of kept code whose layout
// neighbour was removed: a variable placed next to one of the unit's own, or
// the region before or after it, that the analysis removed. Removal changes
// what a computed address past the unit's end, or before its start, reaches,
// so a site is the only place removal can break a program the compiler
// cannot see into. Each pin at a site is classed: Inside (a constant length
// that ends within the unit: safe), Crossing (a constant length past the
// unit's end: the back end joined the neighbour, so it is inside the joined
// unit) or RunTime (a length or index known only at run time: the residual
// risk). The result lists every site with its pins, for the census.
//
// # Keep markers
//
// A KeepComment is a {Spin2_Keep}, {Spin2_Keep_Begin} or {Spin2_Keep_End}
// comment, as the lexer read it: its kind, its position, and the lines of
// the tokens before and after it. Mark attaches each to the item it marks:
// a Keep whose token before it is on a method's PUB or PRI line marks the
// method (the marker is in the method's doc comments); otherwise a Keep marks
// the item whose declaration the token after it begins: an instance (and the
// object it declares is then kept unreduced: every method, variable and
// region of it), the variables declared on that line, or the region holding
// that line. Begin and End mark every variable declared, and every region
// holding a line, between them: from the line of the token after Begin to
// the line of the token before End. A marker with nothing to attach to (a
// pair included), an End with no Begin, a Begin with no End in its file, and
// a pair inside a pair are a MarkerError naming the marker's line: an error
// of the program, not of the compiler.
//
// The markers are taken in groups: the markers of one object in one file, in
// order of position. Three errors depend only on how the markers of a group
// pair up: an End with no Begin, a Begin with no End, and a Begin inside a
// pair. Each ends its group, whose later markers are not looked at, since a
// fix of the marker may pair them. The other two, a marker with nothing to
// keep and a pair with nothing between, depend on what the program declares,
// and end the walk. Mark returns the first error; MarkReporting reports each
// to a collector of errors (package errlist) until it ends the walk, and
// CheckMarkerPairs reports the pairing errors alone, for a program whose
// compile failed, whose declarations are not the program written.
//
// An attached marker is a root of its object, and takes effect when its
// object is live (below). A marker only adds: it never removes, and a node it
// marks keeps what the node names, as any marked node does.
//
// # Alignment
//
// A back end that lays its variables out in source order, packed, can make an
// image larger by removing a variable: a later variable then falls off an offset
// its accesses are shorter at. It declares each object's layout (DeclareLayout:
// the variables with their sizes, and the alignments, in source order) and the
// variables whose accesses are shorter at a multiple of four below a limit
// (DeclareAlignedAccess). After the mark, for each object, the first marked
// variable with such an access that was at such an offset with every variable
// laid out, and no longer is with the ones kept, keeps the nearest removed
// variable before it, preferring one whose size is not a multiple of four, and
// the layout is read again until no variable is misplaced. The variable kept is
// a node kept only out of caution, whose cause is Misaligned at the place of the
// variable it keeps the alignment of; no variable moves, since addresses taken
// in the program rely on the order of the declarations. A run of removed
// variables whose sizes sum to a multiple of four moves nothing, and goes. A
// graph with no layout, as a chip that groups its variables by size has, is
// unchanged.
//
// # The mark
//
// Mark validates the graph, merges the joins, and marks from one root: the
// top object's first PUB, which SetRoot names. A worklist marks each node
// once, so the mark is exact on cycles, and a set's closure does not depend
// on the order of declarations or records. Marking an instance makes the
// object it declares live; the top object is live from the start; and an
// object's markers take effect when it becomes live. A marker therefore
// never keeps an object that kept code does not reach: a library's marker
// keeps its method in every program that keeps an instance of the library,
// and in no other.
//
// Usage is the union per compile key: a method, variable or region is kept
// when any marked node names it, through any instance of its object. Every
// instance of one key is therefore the same object in the emit pass, and
// two OBJ lines that compiled to equal bytes still do.
//
// Instances are kept or dropped one OBJ declaration at a time, not per key.
// An instance is kept when kept code calls through it or takes a method's
// address through it, or a marker keeps it; otherwise it is dropped, even
// when another instance of the same key is kept. A dropped instance gets no
// instance slot, no variables and no image, and its subtree is not compiled:
// those are per OBJ line, and a line used for its constants alone costs them
// for nothing. An object with no kept instance is not live, and nothing of
// it is kept.
//
// # The result
//
// A Result answers, for every declared node, whether it is kept (Kept), and
// gives each key's used set (Used), the dropped instances (Dropped), the
// report model (Report) and the exposure sites (Exposures). The report lists
// every removed node of a live object, and each dropped instance of a live
// object; a dropped instance stands for its whole subtree, whose nodes are
// not listed. It lists apart every node kept only out of caution: a node
// Mark keeps that a mark from the root over the edges alone, with each pin a
// use of its To and no join, whole unit or marker, would not keep; each such
// node names the pins, joins and markers whose keep reaches it.
//
// Every list a Result returns is sorted: nodes by key, kind, ordinal and
// name; report items by file, line, kind, name and key; causes and pins by
// position. Nothing a Result returns depends on the order of a Go map, of
// declarations or of records.
//
// # Internal errors
//
// What the back end recorded wrongly is an *InternalError, and Mark returns
// no result with it; it is never answered by keeping or dropping something.
// Its sentinels, for errors.Is: ErrUnknownNode (a record names a node never
// declared), ErrRedeclared (one node declared twice, differently), ErrRoot
// (no root, or two), ErrMismatch (a record whose nodes do not fit its kind,
// object or neighbour, or a declaration that breaks the numbering above) and
// ErrNoPosition (a pin, a join or a keep comment
// with no source position).
package dce
