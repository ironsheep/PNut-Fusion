package compile

import (
	"cmp"
	"maps"
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/p2/objfile"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// Analysis is what a compile records of a program for dead-code removal: the
// nodes its objects declare and what their methods name, into Graph, and the
// places $ is read outside a DAT block. A compile given one keeps no object
// cache: every object is compiled, so every object is recorded. A compile
// without one records nothing, and what it makes is the same either way.
//
// Every name recorded is upper case. An object's key is its object cache key
// with the paths of the compile as given (cache.Key): objects with one key
// compile to the same bytes.
type Analysis struct {
	// Graph is given the records. A nil Graph is set to a new *dce.Graph
	// when the compile begins.
	Graph Graph
	// FileName names the file of a document ID as messages name it, for the
	// positions of the records. Nil, or an empty name, names a position by the
	// file of the object being compiled.
	FileName func(id int) string
	// Dollars are the places a $ was read outside a DAT block, in a VAR block
	// or a method, once each, in the order the compile read them. Such a $
	// reads the location counter as the last assembler pass of any object
	// left it, which removing a DAT region would move. A compile that goes on
	// past its errors adds every $ of the lines outside DAT it passed over.
	Dollars []DollarRead
	// Instances are the OBJ declarations of every object, each recorded once,
	// in the order each object declares them: what the child supplies its
	// parent, as data.
	Instances []Instance

	// ownBaud are the keys of the objects whose CON blocks define
	// DOWNLOAD_BAUD.
	ownBaud map[dce.Key]bool

	// declared are the keys whose objects have declared their nodes. Objects
	// of one key compile alike, but two files of one name and one text, found
	// in two folders, are each declared at their own lines: the nodes are the
	// first compile's, and a later compile of the key records its code alone.
	declared map[dce.Key]bool
}

// Graph is what an Analysis records into, as *dce.Graph takes the records:
// the declarations of an object's nodes first, then the edges, pins and
// joins of its code.
type Graph interface {
	DeclareMethod(key dce.Key, name string, at dce.Span)
	DeclareInstance(key dce.Key, name string, child dce.Key, count int, at dce.Span)
	DeclareVarStatement(key dce.Key, ordinal int, at dce.Span)
	DeclareVariable(key dce.Key, name string, statement, place int, at dce.Span)
	DeclareLayout(key dce.Key, start int, items ...dce.LayoutItem)
	DeclareAlignedAccess(key dce.Key, name string, limit int)
	DeclareDatRegion(key dce.Key, ordinal int, at dce.Span)
	SetRoot(n dce.Node)
	AddEdge(e dce.Edge)
	AddPin(p dce.Pin)
	AddJoin(j dce.Join)
	AddKeeps(key dce.Key, comments ...dce.KeepComment)
}

// Instance is an OBJ declaration of an object: where it is, the interface of
// the object it declares (its constants and structures, with the exact value
// bits and structure records the compile holds), and the DOWNLOAD_BAUD the
// object's subtree set last, nil when it set none.
type Instance struct {
	// Parent is the compile key of the declaring object, and Name the symbol,
	// upper case.
	Parent dce.Key
	Name   string
	File   string
	Line   int
	// Interface is the child's interface entries.
	Interface []objfile.Entry
	Baud      *uint32
}

// DollarRead is a $ read outside a DAT block: the object it is in and where.
type DollarRead struct {
	Key dce.Key
	At  dce.Pos
}

// recorder records what one object's compile names into an Analysis. A nil
// recorder records nothing, which is what a compile without an Analysis has.
type recorder struct {
	a    *Analysis
	key  dce.Key
	file string // the object's file, which names a position FileName does not
	// declares is set for the first compile of the key, which declares the
	// object's nodes; a later one lays them out alone, for its code to name.
	declares bool
	// method is the method being compiled, and "" outside a method: only a
	// method's code makes edges and pins.
	method string
	vars   varLayout
	// children are the keys of the objects the OBJ lines declare, by
	// declaration number.
	children []dce.Key
	// baseOpen is set while the base of a BYTE, WORD or LONG[@var] access
	// compiles: the @ in it is classed by the access, which knows its reach.
	baseOpen bool
	// muted counts the compiles under way that write nothing to the image,
	// which records nothing: the code they read is compiled again, and
	// recorded then, where it is part of the image.
	muted int

	// dat is the object's DAT blocks, partitioned into regions.
	dat datLayout
	// reads are the reads of a DAT label's name, by token index, that no use
	// has classed yet; classed are the token indexes a use has classed. A
	// read no use classes is pinned when the object's code is done.
	reads   map[int]labelRead
	classed map[int]bool
	// launches are the token indexes of the labels whose @ is a cog launch's
	// entry in Spin: @label alone as COGINIT's code address, or as the hub
	// address of REGLOAD or REGEXEC.
	launches map[int]bool
	// form is what the PASM2 operand being read does with its address.
	form operandForm
	// skipping is set while a line is read and compiled to nothing.
	skipping bool
}

func newRecorder(a *Analysis, key dce.Key, file string) *recorder {
	if a.Graph == nil {
		a.Graph = &dce.Graph{}
	}
	if a.declared == nil {
		a.declared = make(map[dce.Key]bool)
	}
	r := &recorder{
		a: a, key: key, file: cmp.Or(file, "?"), declares: !a.declared[key],
		reads: make(map[int]labelRead), classed: make(map[int]bool), launches: make(map[int]bool),
	}
	a.declared[key] = true
	return r
}

// objectKey is the key of the object, or "" with no recorder.
func (r *recorder) objectKey() dce.Key {
	if r == nil {
		return ""
	}
	return r.key
}

// pos is p as the graph holds a position.
func (r *recorder) pos(p token.Pos) dce.Pos {
	name := ""
	if r.a.FileName != nil {
		name = r.a.FileName(p.File)
	}
	return dce.Pos{File: cmp.Or(name, r.file), Line: p.Line}
}

// span is the lines from p's to end, in p's file.
func (r *recorder) span(p token.Pos, end int) dce.Span {
	at := r.pos(p)
	return dce.Span{File: at.File, Line: at.Line, End: max(end, at.Line)}
}

// keeps records the keep markers of the object's source doc, whose tokens are
// toks: the first compile of the key records them, and a later compile of the
// key has the same.
func (r *recorder) keeps(doc *source.Document, toks []token.Token) {
	if r == nil || !r.declares || doc == nil {
		return
	}
	markers := token.Markers(doc)
	if len(markers) == 0 {
		return
	}
	var code []token.Token // the tokens that are not ends
	for _, t := range toks {
		if t.Type != spin2.TypeEnd && t.Type != spin2.TypeEndFile {
			code = append(code, t)
		}
	}
	comments := make([]dce.KeepComment, 0, len(markers))
	for _, m := range markers {
		c := dce.KeepComment{At: r.pos(m.Pos), Col: m.Pos.Col}
		switch m.Kind {
		case source.KeepOne:
			c.Kind = dce.Keep
		case source.KeepBegin:
			c.Kind = dce.KeepBegin
		case source.KeepEnd:
			c.Kind = dce.KeepEnd
		}
		if m.At > 0 {
			c.Prev = lineIn(code[m.At-1].Pos, m.Pos.File)
		}
		if m.At < len(code) {
			c.Next = lineIn(code[m.At].Pos, m.Pos.File)
		}
		comments = append(comments, c)
	}
	r.a.Graph.AddKeeps(r.key, comments...)
}

// lineIn is the line of p, or 0 when p is not in the file with ID file.
func lineIn(p token.Pos, file int) int {
	if p.File != file {
		return 0
	}
	return p.Line
}

// declareMethod declares the method name, at its lines.
func (r *recorder) declareMethod(name string, p token.Pos, end int) {
	if r == nil || !r.declares {
		return
	}
	r.a.Graph.DeclareMethod(r.key, name, r.span(p, end))
}

// setRoot names the method name the program's root.
func (r *recorder) setRoot(name string) {
	if r == nil {
		return
	}
	r.a.Graph.SetRoot(dce.MethodNode(r.key, name))
}

// declareInstances declares the object's OBJ lines, each of the object its
// child compiled to, whose object file is files[i].
func (r *recorder) declareInstances(decls []objDecl, children []*built, files []objfile.File) {
	if r == nil {
		return
	}
	r.children = make([]dce.Key, len(decls))
	for i, d := range decls {
		r.children[i] = children[i].key
		if !r.declares {
			continue
		}
		at := r.span(d.at, d.at.Line)
		r.a.Graph.DeclareInstance(r.key, d.name, children[i].key, d.count, at)
		r.a.Instances = append(r.a.Instances, Instance{
			Parent: r.key, Name: d.name, File: at.File, Line: at.Line,
			Interface: files[i].Interface, Baud: children[i].baud,
		})
	}
}

// setsBaud notes that the object sets DOWNLOAD_BAUD itself.
func (r *recorder) setsBaud() {
	if r == nil {
		return
	}
	if r.a.ownBaud == nil {
		r.a.ownBaud = make(map[dce.Key]bool)
	}
	r.a.ownBaud[r.key] = true
}

// SetsBaud reports whether the object of the key sets DOWNLOAD_BAUD itself.
func (a *Analysis) SetsBaud(key dce.Key) bool { return a.ownBaud[key] }

// varStatement declares the next VAR statement, at its lines.
func (r *recorder) varStatement(p token.Pos, end int) {
	if r == nil {
		return
	}
	if r.declares {
		r.a.Graph.DeclareVarStatement(r.key, len(r.vars.stmts), r.span(p, end))
	}
	r.vars.stmts = append(r.vars.stmts, varStmt{first: len(r.vars.vars)})
}

// variable declares the variable name of the last VAR statement, of size
// bytes at offset among the object's variables.
func (r *recorder) variable(name string, offset, size int, p token.Pos) {
	if r == nil || len(r.vars.stmts) == 0 {
		return
	}
	stmt := len(r.vars.stmts) - 1
	if r.declares {
		r.a.Graph.DeclareVariable(r.key, name, stmt, len(r.vars.vars), r.span(p, p.Line))
	}
	r.vars.vars = append(r.vars.vars, varDecl{name: name, stmt: stmt, offset: offset, size: size})
	r.vars.items = append(r.vars.items, dce.LayoutItem{Name: name, Bytes: size})
}

// align notes that the next variable is aligned with mask, the alignment less
// one.
func (r *recorder) align(mask int) {
	if r != nil {
		r.vars.items = append(r.vars.items, dce.LayoutItem{Mask: mask})
	}
}

// varsEnd notes where the object's own variables end, and declares the layout
// they were laid out in.
func (r *recorder) varsEnd(end int) {
	if r == nil {
		return
	}
	r.vars.end = end
	if r.declares {
		r.a.Graph.DeclareLayout(r.key, varsStart, r.vars.items...)
	}
}

// varsStart is the offset of an object's first variable: after the long that
// points to the object.
const varsStart = 4

// shortVarLimit is the offset below which an access to a long variable at a
// multiple of four takes one byte: the setup the first sixteen longs have.
const shortVarLimit = 16 * 4

// alignedAccess notes that the code accesses a variable as a long, which the
// compiler encodes shorter at a long-aligned offset: the variable name, or when
// the access names none, the one whose bytes hold offset addr.
func (r *recorder) alignedAccess(name string, addr uint32) {
	if !r.recording() {
		return
	}
	if v := r.vars.resolve(name, addr); v >= 0 {
		r.a.Graph.DeclareAlignedAccess(r.key, r.vars.vars[v].name, shortVarLimit)
	}
}

// enter notes the method being compiled from now on; "" after the last.
func (r *recorder) enter(method string) {
	if r != nil {
		r.method = method
	}
}

// from is the method being compiled, as the graph names it.
func (r *recorder) from() dce.Node { return dce.MethodNode(r.key, r.method) }

// recording reports whether a method's code is being recorded.
func (r *recorder) recording() bool { return r != nil && r.method != "" && r.muted == 0 }

// mute stops recording until the unmute it pairs with.
func (r *recorder) mute() {
	if r != nil {
		r.muted++
	}
}

// unmute ends the mute it pairs with.
func (r *recorder) unmute() {
	if r != nil {
		r.muted--
	}
}

// call records a call of the object's own method callee.
func (r *recorder) call(callee string) {
	if r.recording() {
		r.a.Graph.AddEdge(dce.Edge{Kind: dce.Call, From: r.from(), To: dce.MethodNode(r.key, callee)})
	}
}

// methodAddress records @callee of the object's own method, which COGSPIN
// and TASKSPIN take too.
func (r *recorder) methodAddress(callee string) {
	if r.recording() {
		r.a.Graph.AddEdge(dce.Edge{Kind: dce.MethodAddress, From: r.from(), To: dce.MethodNode(r.key, callee)})
	}
}

// childMethod records a call of, or with address set, @, the method member of
// the child obj names: obj.member or obj[i].member, indexed set for the
// second.
func (r *recorder) childMethod(obj token.Token, member string, indexed, address bool) {
	if !r.recording() {
		return
	}
	kind := dce.ChildCall
	switch {
	case address:
		kind = dce.MethodAddress
	case indexed:
		kind = dce.IndexedChildCall
	}
	r.a.Graph.AddEdge(dce.Edge{Kind: kind, From: r.from(), To: dce.MethodNode(r.child(obj), member), Via: obj.Name})
}

// child is the key of the object obj names.
func (r *recorder) child(obj token.Token) dce.Key {
	if id := int(obj.Bits() >> 24); id < len(r.children) {
		return r.children[id]
	}
	return ""
}

// constantUse records a use of a constant or structure of the child obj
// names.
func (r *recorder) constantUse(obj token.Token) {
	if r.recording() {
		r.a.Graph.AddEdge(dce.Edge{Kind: dce.ConstantUse, From: r.from(), To: dce.InstanceNode(r.key, obj.Name)})
	}
}

// dollar records a $ read outside a DAT block, at p.
func (r *recorder) dollar(p token.Pos) {
	if r == nil {
		return
	}
	d := DollarRead{Key: r.key, At: r.pos(p)}
	if !slices.Contains(r.a.Dollars, d) {
		r.a.Dollars = append(r.a.Dollars, d)
	}
}

// passedOver records each $ of toks, the tokens of lines outside a DAT block
// that the compile passed over after an error, as a $ read: the program, once
// the error is repaired, may read the location counter there.
func (r *recorder) passedOver(toks []token.Token) {
	if r == nil {
		return
	}
	for _, t := range toks {
		if t.Type == spin2.TypeDollar {
			r.dollar(t.Pos)
		}
	}
}

// isVarSymbol reports whether a symbol of type t is a VAR variable.
func isVarSymbol(t spin2.ElementType) bool {
	return t >= spin2.TypeVarByte && t <= spin2.TypeVarStructPtr
}

// variableNamed records a use of the variable name, which code named. A name
// read in a line that compiles to nothing, a DEBUG statement of a build without
// DEBUG, is no use.
func (r *recorder) variableNamed(name string, p token.Pos) {
	if !r.recording() || r.skipping {
		return
	}
	if v := r.vars.byName(name); v >= 0 {
		r.use(v)
		return
	}
	r.unclassed(r.pos(p))
}

// use records a use of variable v.
func (r *recorder) use(v int) {
	r.a.Graph.AddEdge(dce.Edge{Kind: dce.VariableUse, From: r.from(), To: dce.VariableNode(r.key, r.vars.vars[v].name)})
}

// access records an access the code sets up to one of the object's
// variables, at p: the variable's use, and a pin of its statement and the
// joins its reach makes when the access is not bounded by the variable.
func (r *recorder) access(a varAccess, p token.Pos) {
	if !r.recording() {
		return
	}
	if a.kind == accessAddress && r.baseOpen {
		// The @ of a BYTE[@var] base: the access it is the base of classes
		// it.
		if v := r.vars.resolve(a.name, a.addr); v >= 0 {
			r.use(v)
		}
		return
	}
	d := r.vars.classify(a)
	at := r.pos(p)
	if d.v >= 0 {
		r.use(d.v)
	}
	if d.pin && d.reason == dce.Unclassed {
		r.unclassed(at)
		return
	}
	if !d.pin {
		return
	}
	r.a.Graph.AddPin(dce.Pin{From: r.from(), To: r.variableNode(d.v), Reason: d.reason, Class: d.class, At: at})
	for s := d.lo; s < d.hi; s++ {
		r.a.Graph.AddJoin(dce.Join{
			A: dce.VarStatementNode(r.key, s), B: dce.VarStatementNode(r.key, s+1),
			Reason: dce.ConstantCrossing, At: at,
		})
	}
}

// unclassed pins every VAR statement of the object whole, for an access the
// layout cannot class: what it reaches cannot be told, so nothing it could
// reach is removed.
func (r *recorder) unclassed(at dce.Pos) {
	for i, s := range r.vars.stmts {
		if s.first < len(r.vars.vars) && r.vars.vars[s.first].stmt == i {
			r.a.Graph.AddPin(dce.Pin{
				From: r.from(), To: r.variableNode(s.first), Reason: dce.Unclassed, Class: dce.RunTime, At: at,
			})
		}
	}
}

func (r *recorder) variableNode(v int) dce.Node { return dce.VariableNode(r.key, r.vars.vars[v].name) }

// openBase notes that the base of a BYTE, WORD or LONG[@var] access is
// compiling, when name, the variable, is one.
func (r *recorder) openBase(name string) {
	if r != nil {
		r.baseOpen = name != ""
	}
}

// closeBase notes that the base has compiled.
func (r *recorder) closeBase() {
	if r != nil {
		r.baseOpen = false
	}
}

// varLayout is the object's variables as its VAR blocks laid them out.
type varLayout struct {
	vars  []varDecl // by place: source order
	stmts []varStmt // by ordinal
	// items are the variables and the alignments between them, in source order.
	items []dce.LayoutItem
	// end is the end of the object's own variables, past the padding to a
	// long.
	end int
}

// varDecl is one variable: its name, its VAR statement, and the bytes it
// takes among the object's variables.
type varDecl struct {
	name         string
	stmt         int
	offset, size int
}

// varStmt is one VAR statement: first is the place of its first variable,
// which is the place after the statement for one with none.
type varStmt struct{ first int }

// byName is the place of the variable name, or -1.
func (l *varLayout) byName(name string) int {
	return slices.IndexFunc(l.vars, func(v varDecl) bool { return v.name == name })
}

// resolve is the place of the variable an access names: by name when it
// gives one the layout holds, else the variable whose bytes hold addr; -1 for
// neither.
func (l *varLayout) resolve(name string, addr uint32) int {
	if name != "" {
		if v := l.byName(name); v >= 0 {
			return v
		}
	}
	return slices.IndexFunc(l.vars, func(v varDecl) bool {
		return v.size > 0 && int64(addr) >= int64(v.offset) && int64(addr) < int64(v.offset+v.size)
	})
}

// stmtAt is the VAR statement whose bytes hold the byte at offset b, or -1
// for a byte outside the object's variables. A statement's bytes run from
// its first variable to the first variable of the next statement that has
// one, or to the end of the variables.
func (l *varLayout) stmtAt(b int64) int {
	if b < 0 || b >= int64(l.end) {
		return -1
	}
	found := -1
	for _, v := range l.vars {
		if int64(v.offset) > b {
			break
		}
		found = v.stmt
	}
	return found
}

// accessKind is what an access to a variable does with it.
type accessKind uint8

const (
	// accessData reads or writes a constant reach: an element, a size
	// override, a bitfield, a structure or a member.
	accessData accessKind = iota + 1
	// accessRunTime is an index or a bitfield whose value is known only at
	// run time.
	accessRunTime
	// accessAddress takes the variable's address, with @ or ^@, for code to
	// use as it will.
	accessAddress
	// accessBase is the base of BYTE, WORD or LONG[@var]: a reach from the
	// variable's address, constant or not.
	accessBase
)

// varAccess is an access to one of the object's variables, as the method
// compiler sets it up.
type varAccess struct {
	kind accessKind
	// name is the variable the code named, and addr the offset among the
	// variables of the byte the setup names; name is "" when only addr is
	// known.
	name string
	addr uint32
	// start and length are the bytes the access reaches, among the object's
	// variables; length is 0 when the reach is not known.
	start, length int64
	// reason is why an accessData that reaches past its variable does:
	// dce.ConstantIndex or dce.SizeOverride.
	reason dce.Reason
}

// verdict is what an access keeps: the variable it uses, v, or -1 when it
// names none the layout holds; and, with pin, a pin of the variable's
// statement, of reason and class, with statements lo to hi joined, each to
// the next.
type verdict struct {
	v      int
	pin    bool
	reason dce.Reason
	class  dce.Class
	lo, hi int
}

// classify decides what an access keeps. A reach within the variable keeps
// the variable alone. A constant reach past it pins its statement: inside,
// or crossing into the statements it reaches, which are joined to it. A
// reach known only at run time, an address taken, and a reach past the
// object's variables pin the statement as run-time. An access it cannot
// class has an unclassed verdict, which pins every statement.
func (l *varLayout) classify(a varAccess) verdict {
	v := l.resolve(a.name, a.addr)
	if v < 0 {
		return verdict{v: -1, pin: true, reason: dce.Unclassed, class: dce.RunTime}
	}
	s := l.vars[v].stmt
	d := verdict{v: v, pin: true, class: dce.RunTime, lo: s, hi: s}
	switch a.kind {
	case accessData:
		if a.length <= 0 || (a.reason != dce.ConstantIndex && a.reason != dce.SizeOverride) {
			d.reason = dce.Unclassed
			return d
		}
		if va := l.vars[v]; a.start >= int64(va.offset) && a.start+a.length <= int64(va.offset+va.size) {
			return verdict{v: v, lo: s, hi: s}
		}
		d.reason = a.reason
		d.class, d.lo, d.hi = l.reach(s, a.start, a.length)
	case accessBase:
		d.reason = dce.AddressTaken
		if a.length > 0 {
			d.class, d.lo, d.hi = l.reach(s, a.start, a.length)
		}
	case accessAddress:
		d.reason = dce.AddressTaken
	case accessRunTime:
		d.reason = dce.RunTimeIndex
	default:
		d.reason = dce.Unclassed
	}
	return d
}

// reach classes a constant reach of length bytes from start, by an access to
// a variable of statement s: inside s, or crossing from statement lo to hi;
// run-time when it runs outside the object's variables.
func (l *varLayout) reach(s int, start, length int64) (dce.Class, int, int) {
	first, last := l.stmtAt(start), l.stmtAt(start+length-1)
	if first < 0 || last < 0 {
		return dce.RunTime, s, s
	}
	lo, hi := min(s, first), max(s, last)
	if lo == hi {
		return dce.Inside, s, s
	}
	return dce.Crossing, lo, hi
}

// lastDatPass is the assembler pass over the DAT blocks whose code is
// recorded: the one that needs every name.
const lastDatPass = 1

// regionStart is what a DAT region begins with.
type regionStart uint8

const (
	startDat  regionStart = iota // a DAT statement's first line other than ORG or ORGH
	startOrg                     // ORG
	startOrgh                    // ORGH
)

// datRegion is one DAT region: from the line at to line end of at's file,
// and the image bytes from start to stop.
type datRegion struct {
	at          token.Pos
	end         int
	start, stop int
	begins      regionStart
	// code is set when the region holds an instruction.
	code bool
}

// datLayout is the object's DAT blocks as one pass of the assembler
// partitions them into regions: a region starts at each DAT statement, and
// at each ORG and ORGH line other than the one that opens a DAT statement,
// whose region then begins with it.
type datLayout struct {
	regions []datRegion
	// labels is the region of each DAT label, by its name as the symbol table
	// holds it: a local label's with its scope.
	labels map[string]int
	// pass is the pass under way while active is set. The cursor numbers the
	// regions of the pass.
	pass   int
	active bool
	regionCursor
}

func (l *datLayout) add(g datRegion) {
	if n := len(l.regions); n > 0 {
		l.regions[n-1].stop = g.start
	}
	l.regions = append(l.regions, g)
}

// current is the region being assembled.
func (l *datLayout) current() *datRegion { return &l.regions[len(l.regions)-1] }

// regionAt is the region whose bytes hold the byte at image offset b, or -1
// for a byte outside the DAT blocks.
func (l *datLayout) regionAt(b int64) int {
	return slices.IndexFunc(l.regions, func(g datRegion) bool {
		return b >= int64(g.start) && b < int64(g.stop)
	})
}

// reach classes a constant reach of length bytes from image offset start, by
// an access to a label of region s: inside s, or crossing from region lo to
// hi; run-time when it runs outside the DAT blocks.
func (l *datLayout) reach(s int, start, length int64) (dce.Class, int, int) {
	first, last := l.regionAt(start), l.regionAt(start+length-1)
	if first < 0 || last < 0 {
		return dce.RunTime, s, s
	}
	lo, hi := min(s, first), max(s, last)
	if lo == hi {
		return dce.Inside, s, s
	}
	return dce.Crossing, lo, hi
}

// region is DAT region ordinal i of the object, as the graph names it.
func (r *recorder) region(i int) dce.Node { return dce.DatRegionNode(r.key, i) }

// datBegin notes that pass pass of the assembler over the DAT blocks begins.
func (r *recorder) datBegin(pass int) {
	if r == nil {
		return
	}
	r.dat.pass, r.dat.active = pass, true
	r.dat.begin()
	r.dat.regions = r.dat.regions[:0]
}

// datStatement starts a region at the DAT statement whose keyword is at p,
// at image offset.
func (r *recorder) datStatement(p token.Pos, offset int) {
	if r == nil || !r.dat.active {
		return
	}
	r.dat.add(datRegion{at: p, end: p.Line, start: offset, stop: offset})
	r.dat.statement()
}

// datOrg notes an ORG line, or with hub an ORGH line, at p and image offset,
// before it is assembled: it starts a region, but the line that opens a DAT
// statement begins the statement's region.
func (r *recorder) datOrg(p token.Pos, offset int, hub bool) {
	if r == nil || !r.dat.open {
		return
	}
	begins := startOrg
	if hub {
		begins = startOrgh
	}
	if !r.dat.org() {
		r.dat.current().begins = begins
		return
	}
	r.dat.add(datRegion{at: p, end: p.Line, start: offset, stop: offset, begins: begins})
}

// datLine notes that a line of the region being assembled is done, its last
// token at p.
func (r *recorder) datLine(p token.Pos) {
	if r == nil || !r.dat.open {
		return
	}
	r.dat.line()
	if g := r.dat.current(); p.File == g.at.File && p.Line > g.end {
		g.end = p.Line
	}
}

// datCode notes that the region being assembled holds an instruction.
func (r *recorder) datCode() {
	if r != nil && r.dat.open {
		r.dat.current().code = true
	}
}

// datLabel notes that the DAT label name is defined in the region being
// assembled.
func (r *recorder) datLabel(name string) {
	if r == nil || !r.dat.open {
		return
	}
	if r.dat.labels == nil {
		r.dat.labels = make(map[string]int)
	}
	r.dat.labels[name] = len(r.dat.regions) - 1
}

// datBlockEnd notes that the lines of a DAT block are done.
func (r *recorder) datBlockEnd() {
	if r != nil {
		r.dat.open = false
	}
}

// datEnd ends a pass of the assembler over the DAT blocks, at image offset
// end. The last pass declares the regions, and joins to the region before it
// each region code can run into: one after a region that holds an
// instruction, unless it begins with ORG, and every one that begins with
// ORGH. The object's DAT blocks are one assembly whose cog address runs on
// across them, so such a region is never removed alone.
func (r *recorder) datEnd(end int) {
	if r == nil {
		return
	}
	r.dat.active, r.dat.open = false, false
	if r.dat.pass != lastDatPass {
		return
	}
	regions := r.dat.regions
	if n := len(regions); n > 0 {
		regions[n-1].stop = end
	}
	for i, g := range regions {
		if r.declares {
			r.a.Graph.DeclareDatRegion(r.key, i, r.span(g.at, g.end))
		}
	}
	for i := 1; i < len(regions); i++ {
		if g := regions[i]; g.begins == startOrgh || regions[i-1].code && g.begins != startOrg {
			r.a.Graph.AddJoin(dce.Join{A: r.region(i - 1), B: r.region(i), Reason: dce.RunOn, At: r.pos(g.at)})
		}
	}
}

// source is the node whose code is being recorded: the method being
// compiled, its inline blocks included, or in the last pass over the DAT
// blocks the region being assembled. It reports false when no code is.
func (r *recorder) source() (dce.Node, bool) {
	switch {
	case r == nil || r.muted > 0:
		return dce.Node{}, false
	case r.method != "":
		return r.from(), true
	case r.dat.open && r.dat.pass == lastDatPass:
		return r.region(len(r.dat.regions) - 1), true
	}
	return dce.Node{}, false
}

// labelRead is a read of a DAT label's name that no use has classed yet: the
// label, the code that read it, and where.
type labelRead struct {
	name string
	from dce.Node
	at   dce.Pos
}

// nameRead notes that the name of the DAT label name was read, as the token
// at index tok at p. A use of the label classes the read. A read in a line
// that compiles to nothing, a DEBUG statement of a build without DEBUG, is no
// use.
func (r *recorder) nameRead(name string, tok int, p token.Pos) {
	from, ok := r.source()
	if !ok || r.classed[tok] {
		return
	}
	if _, isLabel := r.dat.labels[name]; !isLabel {
		return
	}
	if r.skipping {
		return
	}
	r.reads[tok] = labelRead{name: name, from: from, at: r.pos(p)}
}

// defined notes that the token at index tok is a label's definition, which
// no use classes.
func (r *recorder) defined(tok int) {
	if r != nil {
		r.class(tok)
	}
}

// class notes that the token at index tok, -1 for none, has been classed.
func (r *recorder) class(tok int) {
	if tok >= 0 {
		r.classed[tok] = true
		delete(r.reads, tok)
	}
}

// readsDone pins the region of each DAT label whose read no use classed, as
// unclassed: what the code does with the label cannot be told.
func (r *recorder) readsDone() {
	if r == nil {
		return
	}
	for _, tok := range slices.Sorted(maps.Keys(r.reads)) {
		rd := r.reads[tok]
		r.a.Graph.AddPin(dce.Pin{
			From: rd.from, To: r.region(r.dat.labels[rd.name]), Reason: dce.Unclassed, Class: dce.RunTime, At: rd.at,
		})
	}
	clear(r.reads)
}

// skip notes, with on, that the line being read compiles to nothing; without,
// that the line is done.
func (r *recorder) skip(on bool) {
	if r != nil {
		r.skipping = on
	}
}

// useKind is what code does with a DAT label it uses.
type useKind uint8

const (
	useNamed  useKind = iota + 1 // names the label: an edge to its region
	useLaunch                    // starts a cog at the label: a cog launch
	usePin                       // keeps the label's region whole: a pin
)

// labelUse is a use of a DAT label: its kind, and a pin's reason and class.
// A use of no kind is one that cannot be classed.
type labelUse struct {
	kind   useKind
	reason dce.Reason
	class  dce.Class
}

// label records u, a use of the DAT label name, whose name is the token at
// index tok (-1 for none) at p; pasm is set for a PASM2 operand or a data
// directive. The use classes the token's read. It reports whether it
// recorded the use of a label the layout holds. A use of no kind pins the
// label's region as unclassed, and a label the layout does not hold pins
// every region.
func (r *recorder) label(name string, tok int, p token.Pos, pasm bool, u labelUse) bool {
	from, ok := r.source()
	if !ok {
		return false
	}
	r.class(tok)
	at := r.pos(p)
	s, known := r.dat.labels[name]
	if !known {
		r.unclassedRegions(from, at)
		return false
	}
	to := r.region(s)
	switch u.kind {
	case useNamed:
		kind := dce.LabelUse
		if pasm || from.Kind == dce.DatRegion {
			kind = dce.OperandUse
		}
		r.a.Graph.AddEdge(dce.Edge{Kind: kind, From: from, To: to})
	case useLaunch:
		r.a.Graph.AddEdge(dce.Edge{Kind: dce.CogLaunch, From: from, To: to})
	case usePin:
		r.a.Graph.AddPin(dce.Pin{From: from, To: to, Reason: u.reason, Class: u.class, At: at})
	default:
		r.a.Graph.AddPin(dce.Pin{From: from, To: to, Reason: dce.Unclassed, Class: dce.RunTime, At: at})
	}
	return true
}

// unclassedRegions pins every region of the object whole, for a use of a
// label the layout cannot place: what it reaches cannot be told, so nothing
// it could reach is removed.
func (r *recorder) unclassedRegions(from dce.Node, at dce.Pos) {
	for i := range r.dat.regions {
		r.a.Graph.AddPin(dce.Pin{From: from, To: r.region(i), Reason: dce.Unclassed, Class: dce.RunTime, At: at})
	}
}

// operandForm is what a PASM2 operand does with the address it reads.
type operandForm uint8

const (
	formPlain  operandForm = iota // a value: data, a register, a hub address to read, write or keep
	formBranch                    // the address a jump, a call or a REP block goes to
	formLaunch                    // the address COGINIT starts a cog at
)

// setForm notes what the PASM2 operand read next does with its address.
func (r *recorder) setForm(f operandForm) {
	if r != nil {
		r.form = f
	}
}

// labelTerm records the DAT label name read as a term of a constant
// expression, the token at index tok at p: in PASM2 (pasm), an operand or a
// datum; otherwise a method's expression. hub is set when the term is the
// label's hub address or offset, and clear when it is its cog address. A cog
// address, and a hub address a branch goes to, name the label; the hub
// address COGINIT starts a cog at is a launch; any other hub address pins the
// label's region.
func (r *recorder) labelTerm(name string, tok int, p token.Pos, pasm, hub bool) {
	if r == nil {
		return
	}
	u := labelUse{kind: useNamed}
	switch {
	case !hub:
	case !pasm:
		u = labelUse{kind: usePin, reason: dce.AddressTaken, class: dce.RunTime}
	case r.form == formLaunch:
		u.kind = useLaunch
	case r.form == formBranch:
	default:
		u = labelUse{kind: usePin, reason: dce.HubAddress, class: dce.RunTime}
	}
	r.label(name, tok, p, pasm, u)
}

// launch notes that the token at index tok, -1 for none, is the label of a
// cog launch's @entry in a method.
func (r *recorder) launch(tok int) {
	if r != nil && tok >= 0 {
		r.launches[tok] = true
	}
}

// labelAccess records an access a method sets up to a DAT label of the
// object, at p: a, whose label's name is the token at index tok (-1 for
// none). An @label alone as a cog launch's entry is a launch. Any other
// address taken pins the label's region, and so does a run-time index; a
// constant reach within the region names the label, and one past it pins the
// region and joins it to the regions it reaches.
func (r *recorder) labelAccess(a varAccess, tok int, p token.Pos) {
	if r == nil {
		return
	}
	u := labelUse{kind: usePin, class: dce.RunTime}
	s, known := r.dat.labels[a.name]
	lo, hi := s, s
	switch a.kind {
	case accessAddress:
		switch {
		case r.baseOpen:
			// The @ of a BYTE[@label] base: the access it is the base of
			// classes it.
			u.kind = useNamed
		case r.launches[tok]:
			u.kind = useLaunch
		default:
			u.reason = dce.AddressTaken
		}
	case accessRunTime:
		u.reason = dce.RunTimeIndex
	case accessBase:
		u.reason = dce.AddressTaken
		if a.length > 0 && known {
			u.class, lo, hi = r.dat.reach(s, a.start, a.length)
		}
	case accessData:
		if a.length <= 0 || (a.reason != dce.ConstantIndex && a.reason != dce.SizeOverride) {
			u.kind = 0
			break
		}
		u.reason = a.reason
		if known {
			u.class, lo, hi = r.dat.reach(s, a.start, a.length)
		}
		if u.class == dce.Inside {
			u.kind = useNamed
		}
	default:
		u.kind = 0
	}
	if !r.label(a.name, tok, p, false, u) {
		return
	}
	for i := lo; i < hi; i++ {
		r.a.Graph.AddJoin(dce.Join{A: r.region(i), B: r.region(i + 1), Reason: dce.ConstantCrossing, At: r.pos(p)})
	}
}
