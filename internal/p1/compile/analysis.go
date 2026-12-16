package compile

import (
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/p1/objfile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// Analysis is what a compile records of a program for dead-code removal: the
// nodes its objects declare and what their code names, into Graph. A compile
// given one keeps no object cache: every object is compiled, so every object
// is recorded. A compile without one records nothing, and what it makes is the
// same either way.
//
// Every name recorded is upper case, as the objects' symbols hold it.
type Analysis struct {
	// Graph is given the records. A nil Graph is set to a new *dce.Graph when
	// the first object is recorded.
	Graph Graph
	// Instances are the OBJ declarations of every object, each recorded once, in
	// the order each object declares them: what the child supplies its parent,
	// as data.
	Instances []Instance
}

// Instance is an OBJ declaration of an object: where it is, and the interface
// of the object it declares, with the exact bits of its constants.
type Instance struct {
	// Parent is the compile key of the declaring object, and Name the symbol,
	// upper case.
	Parent    dce.Key
	Name      string
	File      string
	Line      int
	Interface objfile.Interface
}

// Graph is what an Analysis records into, as *dce.Graph takes the records:
// the declarations of an object's nodes first, then the edges, pins and
// joins of its code.
type Graph interface {
	DeclareMethod(key dce.Key, name string, at dce.Span)
	DeclareInstance(key dce.Key, name string, child dce.Key, count int, at dce.Span)
	DeclareVarStatement(key dce.Key, ordinal int, at dce.Span)
	DeclareVariable(key dce.Key, name string, statement, place int, at dce.Span)
	DeclareDatRegion(key dce.Key, ordinal int, at dce.Span)
	SetRoot(n dce.Node)
	AddEdge(e dce.Edge)
	AddPin(p dce.Pin)
	AddJoin(j dce.Join)
	AddKeeps(key dce.Key, comments ...dce.KeepComment)
}

// Object returns the recorder of one object's compile: key is the object's
// compile key, top is set for the program's top object, whose first PUB is
// the program's root, and place names line n of the object's text by the
// file it came from, as messages name it, and its line there.
func (a *Analysis) Object(key dce.Key, top bool, place func(n int) (file string, line int)) *Recorder {
	if a.Graph == nil {
		a.Graph = &dce.Graph{}
	}
	return &Recorder{a: a, g: a.Graph, key: key, top: top, place: place, launches: make(map[int]bool)}
}

// Recorder records what one object's compile names into an Analysis. A nil
// Recorder records nothing, which is what a compile without an Analysis has.
type Recorder struct {
	a     *Analysis
	g     Graph
	key   dce.Key
	top   bool
	place func(n int) (string, int)

	// instances are the object's OBJ declarations, which Children declares
	// once the keys of the children are known, and children those keys, by
	// the child's file number.
	instances []instanceDecl
	children  []dce.Key
	vars      varLayout
	dat       datLayout

	// method is the method being compiled, and "" outside a method: only a
	// method's code, and a DAT region's on the last pass of the assembler,
	// makes edges and pins.
	method string
	// muted counts the compiles under way whose bytes are thrown away, which
	// record nothing: the code they read is compiled again, and recorded then.
	muted int
	// base is set while the address of a BYTE, WORD or LONG[@var] access
	// compiles: the @ in it is classed by the access, which knows its reach.
	base bool
	// launches are the token indexes of the elements that begin the code
	// address of a COGNEW or COGINIT of PASM: an @label there alone is the
	// entry of a cog launch.
	launches map[int]bool
}

// instanceDecl is an OBJ declaration: its symbol, the number of its child's
// file, how many it declares, and its line.
type instanceDecl struct {
	name              string
	file, count, line int
}

// pos is line n of the object's text as the graph holds a position.
func (r *Recorder) pos(n int) dce.Pos {
	file, line := r.place(n)
	return dce.Pos{File: file, Line: line}
}

// Keeps records the keep markers of the object's text, which the graph attaches
// to what they mark.
func (r *Recorder) Keeps(text *token.File) {
	if r == nil || len(text.Markers) == 0 {
		return
	}
	comments := make([]dce.KeepComment, len(text.Markers))
	for i, m := range text.Markers {
		c := dce.KeepComment{At: r.pos(m.Pos.Line), Col: m.Pos.Col}
		switch m.Kind {
		case source.KeepOne:
			c.Kind = dce.Keep
		case source.KeepBegin:
			c.Kind = dce.KeepBegin
		case source.KeepEnd:
			c.Kind = dce.KeepEnd
		}
		c.Prev = r.codeLine(text.Tokens, m.At-1, -1, c.At.File)
		c.Next = r.codeLine(text.Tokens, m.At, 1, c.At.File)
		comments[i] = c
	}
	r.g.AddKeeps(r.key, comments...)
}

// codeLine is the line of the first token from index from, in direction step,
// that is not the end of a line or of the text, when it is in file; 0 when it
// is not, or there is none.
func (r *Recorder) codeLine(toks []token.Token, from, step int, file string) int {
	for i := from; i >= 0 && i < len(toks); i += step {
		if toks[i].Type != symbols.End {
			if at := r.pos(toks[i].Pos.Line); at.File == file {
				return at.Line
			}
			return 0
		}
	}
	return 0
}

// span is the lines from line n to line end of the object's text, in the
// file of line n: a span whose end is in another file ends where it starts.
func (r *Recorder) span(n, end int) dce.Span {
	at := r.pos(n)
	s := dce.Span{File: at.File, Line: at.Line, End: at.Line}
	if file, line := r.place(end); file == at.File && line > at.Line {
		s.End = line
	}
	return s
}

// declareMethod declares the method name, from line n to line end.
func (r *Recorder) declareMethod(name string, n, end int) {
	if r != nil {
		r.g.DeclareMethod(r.key, name, r.span(n, end))
	}
}

// root names the method name, the object's first PUB, the program's root
// when the object is the top object.
func (r *Recorder) root(name string) {
	if r != nil && r.top {
		r.g.SetRoot(dce.MethodNode(r.key, name))
	}
}

// instance notes the OBJ declaration of the child name, count of the object
// of file number file, at line n.
func (r *Recorder) instance(name string, file, count, n int) {
	if r != nil {
		r.instances = append(r.instances, instanceDecl{name: name, file: file, count: count, line: n})
	}
}

// Children declares the object's OBJ declarations, each of the object its
// file compiled to: keys are the keys of the objects the object links, by
// the number of the child's file, and interfaces the interfaces of the
// children, by the same number. A declaration of a file keys has no key for
// declares no object, which the mark reports as a wrong record.
func (r *Recorder) Children(keys []dce.Key, interfaces []objfile.Interface) {
	if r == nil {
		return
	}
	r.children = keys
	for _, d := range r.instances {
		at := r.span(d.line, d.line)
		r.g.DeclareInstance(r.key, d.name, r.child(d.file), d.count, at)
		if d.file < 0 || d.file >= len(interfaces) || slices.ContainsFunc(r.a.Instances, func(in Instance) bool {
			return in.Parent == r.key && in.Name == d.name
		}) {
			continue
		}
		r.a.Instances = append(r.a.Instances, Instance{
			Parent: r.key, Name: d.name, File: at.File, Line: at.Line, Interface: interfaces[d.file],
		})
	}
}

// child is the key of the object of the child file number file, or "".
func (r *Recorder) child(file int) dce.Key {
	if file >= 0 && file < len(r.children) {
		return r.children[file]
	}
	return ""
}

// enter notes the method being compiled from now on, by its name in upper
// case; "" after the last.
func (r *Recorder) enter(method string) {
	if r != nil {
		r.method = method
	}
}

// recording reports whether a method's code is being recorded.
func (r *Recorder) recording() bool { return r != nil && r.method != "" && r.muted == 0 }

// from is the method being compiled, as the graph names it.
func (r *Recorder) from() dce.Node { return dce.MethodNode(r.key, r.method) }

// mute stops recording until the unmute it pairs with.
func (r *Recorder) mute() {
	if r != nil {
		r.muted++
	}
}

// unmute ends the mute it pairs with.
func (r *Recorder) unmute() {
	if r != nil {
		r.muted--
	}
}

// openBase notes, with on, that the address of a BYTE, WORD or LONG[@var]
// access is compiling.
func (r *Recorder) openBase(on bool) {
	if r != nil {
		r.base = on
	}
}

// closeBase notes that the address has compiled.
func (r *Recorder) closeBase() { r.openBase(false) }

// callEdge records the call of kind kind of the method callee: of the
// object's own method for Call and CogSpin, else of a PUB of the child the
// OBJ symbol obj names, whose file is number file.
func (r *Recorder) callEdge(kind CallKind, obj string, file int, callee string) {
	if !r.recording() {
		return
	}
	e := dce.Edge{From: r.from(), To: dce.MethodNode(r.key, callee)}
	switch kind {
	case Call:
		e.Kind = dce.Call
	case CogSpin:
		e.Kind = dce.MethodAddress
	case CallChild, CallChildIndexed:
		e.Kind, e.Via = dce.ChildCall, obj
		if kind == CallChildIndexed {
			e.Kind = dce.IndexedChildCall
		}
		e.To.Key = r.child(file)
	}
	r.g.AddEdge(e)
}

// launchAt notes that the token at index i begins the code address of a
// COGNEW or COGINIT of PASM.
func (r *Recorder) launchAt(i int) {
	if r != nil {
		r.launches[i] = true
	}
}

// isLaunch reports whether the token at index i begins the code address of
// a COGNEW or COGINIT of PASM.
func (r *Recorder) isLaunch(i int) bool { return r != nil && r.launches[i] }

// accessKind is what an access to a variable or a DAT label does with it.
type accessKind uint8

const (
	// accessData reads or writes a constant reach: the variable, an element
	// at a constant index, or either through a size override.
	accessData accessKind = iota + 1
	// accessRunTime reads or writes at an index known only at run time.
	accessRunTime
	// accessAddress takes the address, with @, for code to use as it will.
	accessAddress
	// accessBase is the address of BYTE, WORD or LONG[@var]: a reach from
	// the variable's address, at an index constant or not.
	accessBase
)

// access is an access the method compiler compiles to one of the object's
// variables or DAT labels.
type access struct {
	kind accessKind
	// name is the variable or label the code named.
	name string
	// base is where the label is in the object's image; a variable's place
	// is the layout's to say.
	base int64
	// start and length are the bytes the access reaches: among the object's
	// variables, or in the object's image for a label; length is 0 when the
	// reach is not known.
	start, length int64
	// reason is why an accessData that reaches past its variable does:
	// dce.ConstantIndex or dce.SizeOverride.
	reason dce.Reason
	// launch is set for the @label alone that is a cog launch's entry.
	launch bool
	// line is the line of the object's text the access is on.
	line int
}

// varLayout is the object's variables as its VAR blocks laid them out: the
// longs, then the words, then the bytes, each in the order of the text.
type varLayout struct {
	vars []layoutVar // by place
	// stmts is the number of VAR statements, and first the place of a
	// variable of each, -1 for a statement with none.
	stmts []int
	// used is the bytes the variables take: past them is no variable of the
	// object's, but the padding to a long and the variables of its children.
	used int64
	// declared are the variables as the text declares them, each its VAR
	// statement and line, before they are laid out.
	declared []declaredVar
}

// layoutVar is one variable laid out: its name, its VAR statement and the
// bytes it takes among the object's variables.
type layoutVar struct {
	name         string
	stmt         int
	offset, size int64
}

// declaredVar is a variable as the text declares it.
type declaredVar struct{ stmt, line int }

// varStatement declares the next VAR statement, from line n to line end.
func (r *Recorder) varStatement(n, end int) {
	if r == nil {
		return
	}
	r.g.DeclareVarStatement(r.key, len(r.vars.stmts), r.span(n, end))
	r.vars.stmts = append(r.vars.stmts, -1)
}

// variable notes the next variable the text declares, in the last VAR
// statement, at line n.
func (r *Recorder) variable(n int) {
	if r == nil || len(r.vars.stmts) == 0 {
		return
	}
	r.vars.declared = append(r.vars.declared, declaredVar{stmt: len(r.vars.stmts) - 1, line: n})
}

// varsPlaced declares the object's variables, vars, laid out, each at its
// offset among the object's variables, which take used bytes. vars are in
// the order of the text, as variable noted them.
func (r *Recorder) varsPlaced(vars []VarDecl, used int32) {
	if r == nil || len(vars) != len(r.vars.declared) {
		return
	}
	order := make([]int, len(vars))
	for i := range order {
		order[i] = i
	}
	// Longs, then words, then bytes, each in the order of the text.
	slices.SortStableFunc(order, func(a, b int) int { return int(vars[b].Size - vars[a].Size) })
	for place, i := range order {
		v, d := vars[i], r.vars.declared[i]
		r.g.DeclareVariable(r.key, v.Name, d.stmt, place, r.span(d.line, d.line))
		r.vars.vars = append(r.vars.vars, layoutVar{name: v.Name, stmt: d.stmt, offset: int64(v.Offset), size: int64(v.Bytes())})
		if r.vars.stmts[d.stmt] < 0 {
			r.vars.stmts[d.stmt] = place
		}
	}
	r.vars.used = int64(used)
}

// byName is the place of the variable name, or -1.
func (l *varLayout) byName(name string) int {
	return slices.IndexFunc(l.vars, func(v layoutVar) bool { return v.name == name })
}

// verdict is what an access keeps besides its variable or label: nothing,
// or with pin a pin of its unit, of reason and class, with the units lo to
// hi joined, each to the next. everything is set for an access that may
// reach any unit of its kind in the object.
type verdict struct {
	pin        bool
	reason     dce.Reason
	class      dce.Class
	lo, hi     int
	everything bool
}

// classify decides what an access to the variable at place v keeps. A reach
// within the variable keeps the variable alone. A constant reach past it pins
// its statement: inside, when every variable between the variable and the
// end of the reach is of its statement, or crossing, with every statement of
// a variable there joined. A reach known only at run time, and an address
// taken, pin the statement as run-time; an address at a constant index also
// joins the statements up to the element it is the address of. A reach that
// runs outside the object's variables, and an access the layout cannot class,
// may reach any variable.
func (l *varLayout) classify(v int, a access) verdict {
	s := l.vars[v].stmt
	d := verdict{pin: true, class: dce.RunTime, lo: s, hi: s}
	switch a.kind {
	case accessData:
		if a.length <= 0 || (a.reason != dce.ConstantIndex && a.reason != dce.SizeOverride) {
			return verdict{everything: true}
		}
		if w := l.vars[v]; a.start >= w.offset && a.start+a.length <= w.offset+w.size {
			return verdict{}
		}
		d.reason = a.reason
		d.class, d.lo, d.hi, d.everything = l.reach(v, a.start, a.length)
	case accessBase:
		d.reason = dce.AddressTaken
		if a.length > 0 {
			d.class, d.lo, d.hi, d.everything = l.reach(v, a.start, a.length)
		}
	case accessAddress:
		d.reason = dce.AddressTaken
		if a.length > 0 {
			_, d.lo, d.hi, d.everything = l.reach(v, a.start, a.length)
		}
	case accessRunTime:
		d.reason = dce.RunTimeIndex
	default:
		return verdict{everything: true}
	}
	return d
}

// reach classes a constant reach of length bytes from start by an access to
// the variable at place v: the bytes from the variable's start to the
// reach's end, or from the reach's start to the variable's, are what removal
// must not move. Inside the variable's statement when every variable there is
// of the statement; otherwise crossing, from the lowest statement of a
// variable there to the highest, the statements between them included. P1
// lays out the longs, the words and the bytes apart, so the variables a
// reach runs over may be of statements on either side of its own. A reach
// outside the object's variables may reach any of them.
func (l *varLayout) reach(v int, start, length int64) (dce.Class, int, int, bool) {
	base := l.vars[v]
	s := base.stmt
	from, to := min(base.offset, start), max(base.offset, start+length)
	if from < 0 || to > l.used {
		return dce.RunTime, s, s, true
	}
	lo, hi := s, s
	for _, w := range l.vars {
		if w.size > 0 && w.offset < to && w.offset+w.size > from {
			lo, hi = min(lo, w.stmt), max(hi, w.stmt)
		}
	}
	if lo == hi {
		return dce.Inside, s, s, false
	}
	return dce.Crossing, lo, hi, false
}

// varAccess records a, an access of the method being compiled to one of the
// object's variables: the variable's use, and the pin and joins its verdict
// gives. The @ of a BYTE, WORD or LONG[@var] address records the use alone:
// the access it is the address of is classed apart.
func (r *Recorder) varAccess(a access) {
	if !r.recording() {
		return
	}
	at := r.pos(a.line)
	v := r.vars.byName(a.name)
	if v < 0 {
		r.unclassedVars(at)
		return
	}
	r.g.AddEdge(dce.Edge{Kind: dce.VariableUse, From: r.from(), To: dce.VariableNode(r.key, a.name)})
	if a.kind == accessAddress && r.base {
		return
	}
	d := r.vars.classify(v, a)
	switch {
	case d.everything:
		r.unclassedVars(at)
	case d.pin:
		r.g.AddPin(dce.Pin{From: r.from(), To: dce.VariableNode(r.key, a.name), Reason: d.reason, Class: d.class, At: at})
		for s := d.lo; s < d.hi; s++ {
			r.g.AddJoin(dce.Join{
				A: dce.VarStatementNode(r.key, s), B: dce.VarStatementNode(r.key, s+1),
				Reason: dce.ConstantCrossing, At: at,
			})
		}
	}
}

// unclassedVars pins every VAR statement of the object that has a variable,
// as unclassed, for an access whose reach cannot be told: nothing it could
// reach is removed.
func (r *Recorder) unclassedVars(at dce.Pos) {
	for _, place := range r.vars.stmts {
		if place >= 0 {
			r.g.AddPin(dce.Pin{
				From: r.from(), To: dce.VariableNode(r.key, r.vars.vars[place].name),
				Reason: dce.Unclassed, Class: dce.RunTime, At: at,
			})
		}
	}
}

// regionStart is what a DAT region begins with.
type regionStart uint8

const (
	startDat  regionStart = iota // a DAT statement's first line other than ORG or ORGX
	startOrg                     // ORG
	startOrgx                    // ORGX
)

// datRegion is one DAT region: from line n of the object's text to line end,
// and the image bytes from start to stop.
type datRegion struct {
	n, end      int
	start, stop int64
	begins      regionStart
	// code is set when the region holds an instruction.
	code bool
}

// datLayout is the object's DAT blocks as one pass of the assembler
// partitions them into regions: a region starts at each DAT statement, and
// at each ORG and ORGX line, but for the one that opens its DAT statement,
// whose region then begins with it.
type datLayout struct {
	regions []datRegion
	// labels is the region of each DAT label, by its name as the symbols
	// hold it: a local label's with its scope. The first pass, which defines
	// the labels, fills it.
	labels map[string]int
	// active is set while a pass is under way, and final on the last pass,
	// whose code is recorded.
	active, final bool
	// cursor numbers the regions as the compile that applies the analysis
	// does.
	cursor regionCursor
}

// current is the region being assembled.
func (l *datLayout) current() *datRegion { return &l.regions[len(l.regions)-1] }

// start begins a region, g, which ends the one before it.
func (l *datLayout) start(g datRegion) {
	if n := len(l.regions); n > 0 {
		l.regions[n-1].stop = g.start
	}
	l.regions = append(l.regions, g)
}

// regionAt is the region whose bytes hold the byte at image offset b, or -1
// for a byte outside the DAT blocks.
func (l *datLayout) regionAt(b int64) int {
	return slices.IndexFunc(l.regions, func(g datRegion) bool { return b >= g.start && b < g.stop })
}

// reach classes a constant reach of length bytes from image offset start, by
// an access to a label at offset base in region s: the bytes from the label
// to the reach's end, or from the reach's start to the label, are what
// removal must not move. Inside s, or crossing from region lo to hi; a reach
// outside the DAT blocks may reach any region.
func (l *datLayout) reach(s int, base, start, length int64) (dce.Class, int, int, bool) {
	first, last := l.regionAt(min(base, start)), l.regionAt(max(base, start+length)-1)
	if first < 0 || last < 0 {
		return dce.RunTime, s, s, true
	}
	lo, hi := min(s, first), max(s, last)
	if lo == hi {
		return dce.Inside, s, s, false
	}
	return dce.Crossing, lo, hi, false
}

// region is DAT region ordinal i of the object, as the graph names it.
func (r *Recorder) region(i int) dce.Node { return dce.DatRegionNode(r.key, i) }

// datBegin notes that a pass of the assembler over the DAT blocks begins,
// the last with final.
func (r *Recorder) datBegin(final bool) {
	if r == nil {
		return
	}
	r.dat.active, r.dat.final = true, final
	r.dat.regions = r.dat.regions[:0]
	r.dat.cursor.begin()
}

// datStatement starts a region at the DAT statement whose designator is on
// line n, at image offset.
func (r *Recorder) datStatement(n, offset int) {
	if r == nil || !r.dat.active {
		return
	}
	r.dat.start(datRegion{n: n, end: n, start: int64(offset), stop: int64(offset)})
	r.dat.cursor.statement()
}

// datOrg notes an ORG line, or with orgx an ORGX line, on line n, at image
// offset, before it is assembled: it starts a region, but the line that opens
// a DAT statement begins the statement's region instead.
func (r *Recorder) datOrg(n, offset int, orgx bool) {
	if r == nil || !r.dat.active || len(r.dat.regions) == 0 {
		return
	}
	begins := startOrg
	if orgx {
		begins = startOrgx
	}
	if !r.dat.cursor.org() {
		r.dat.current().begins = begins
		return
	}
	r.dat.start(datRegion{n: n, end: n, start: int64(offset), stop: int64(offset), begins: begins})
}

// datLine notes that line n of the region being assembled is done.
func (r *Recorder) datLine(n int) {
	if r == nil || !r.dat.active || len(r.dat.regions) == 0 {
		return
	}
	r.dat.cursor.line()
	if g := r.dat.current(); n > g.end {
		g.end = n
	}
}

// datCode notes that the region being assembled holds an instruction.
func (r *Recorder) datCode() {
	if r != nil && r.dat.active && len(r.dat.regions) > 0 {
		r.dat.current().code = true
	}
}

// datLabel notes that the DAT label name is defined in the region being
// assembled.
func (r *Recorder) datLabel(name string) {
	if r == nil || !r.dat.active || len(r.dat.regions) == 0 {
		return
	}
	if r.dat.labels == nil {
		r.dat.labels = make(map[string]int)
	}
	r.dat.labels[name] = len(r.dat.regions) - 1
}

// datEnd ends a pass of the assembler over the DAT blocks, at image offset
// end. The last pass declares the regions, and joins to the region before it
// each region code can run into: one that does not begin with ORG, after a
// region that holds an instruction or that code runs through, holding no
// byte. The object's DAT blocks are one assembly whose cog address runs on
// across them, so such a region is never removed alone. An ORGX region is
// joined as a DAT statement's is: code run from the hub, which ORGX
// assembles, runs on into it.
func (r *Recorder) datEnd(end int) {
	if r == nil || !r.dat.active {
		return
	}
	r.dat.active = false
	regions := r.dat.regions
	if n := len(regions); n > 0 {
		regions[n-1].stop = int64(end)
	}
	if !r.dat.final {
		return
	}
	for i, g := range regions {
		r.g.DeclareDatRegion(r.key, i, r.span(g.n, g.end))
	}
	runsOn := false
	for i, g := range regions {
		joined := i > 0 && runsOn && g.begins != startOrg
		if joined {
			r.g.AddJoin(dce.Join{A: r.region(i - 1), B: r.region(i), Reason: dce.RunOn, At: r.pos(g.n)})
		}
		runsOn = g.code || (joined && g.start == g.stop)
	}
}

// source is the node whose code is being recorded: the method being
// compiled, or on the last pass over the DAT blocks the region being
// assembled. It reports false when no code is.
func (r *Recorder) source() (dce.Node, bool) {
	switch {
	case r == nil || r.muted > 0:
		return dce.Node{}, false
	case r.method != "":
		return r.from(), true
	case r.dat.active && r.dat.final && len(r.dat.regions) > 0:
		return r.region(len(r.dat.regions) - 1), true
	}
	return dce.Node{}, false
}

// labelTerm records the DAT label tok, read as a term of a constant
// expression: of a DAT operand or datum, or of a method's constant. hub is
// set when the term is the label's offset in the image, and clear when it is
// its cog address. A cog address names the label: an edge to its region. An
// offset in the image is an address taken for code to use as it will: a pin
// of the label's region, a hub address in PASM. A label the layout does not
// place may be any region.
func (r *Recorder) labelTerm(tok token.Token, hub bool) {
	from, ok := r.source()
	if !ok {
		return
	}
	at := r.pos(tok.Pos.Line)
	s, known := r.dat.labels[tok.Name]
	switch {
	case !known:
		r.unclassedRegions(from, at)
	case !hub:
		r.g.AddEdge(dce.Edge{Kind: dce.OperandUse, From: from, To: r.region(s)})
	case from.Kind == dce.DatRegion:
		r.g.AddPin(dce.Pin{From: from, To: r.region(s), Reason: dce.HubAddress, Class: dce.RunTime, At: at})
	default:
		r.g.AddPin(dce.Pin{From: from, To: r.region(s), Reason: dce.AddressTaken, Class: dce.RunTime, At: at})
	}
}

// callTargets records the labels a PASM CALL names, its target and its
// return label, each a symbol of the object: their cog addresses.
func (r *Recorder) callTargets(target token.Token, ret symbols.Entry) {
	for _, tok := range []token.Token{target, {Entry: ret, Pos: target.Pos}} {
		if isDatSymbol(tok.Type) {
			r.labelTerm(tok, false)
		}
	}
}

// labelAccess records a, an access of the method being compiled to one of
// the object's DAT labels. A read or write within the label's region names
// the label; one past it pins the region and joins it to the regions it
// reaches. An @label alone as a cog launch's entry is a launch: an edge to
// the region. Any other address taken pins the region, and so does an index
// known only at run time. The @ of a BYTE, WORD or LONG[@label] address names
// the label: the access it is the address of is classed apart. An access
// that may reach any region, or of a label the layout does not place, pins
// every region.
func (r *Recorder) labelAccess(a access) {
	if !r.recording() {
		return
	}
	from, at := r.from(), r.pos(a.line)
	s, known := r.dat.labels[a.name]
	if !known {
		r.unclassedRegions(from, at)
		return
	}
	named := dce.Edge{Kind: dce.LabelUse, From: from, To: r.region(s)}
	base := a.base
	d := verdict{pin: true, class: dce.RunTime, lo: s, hi: s}
	switch a.kind {
	case accessAddress:
		switch {
		case r.base:
			r.g.AddEdge(named)
			return
		case a.launch:
			r.g.AddEdge(dce.Edge{Kind: dce.CogLaunch, From: from, To: r.region(s)})
			return
		}
		d.reason = dce.AddressTaken
		if a.length > 0 {
			_, d.lo, d.hi, d.everything = r.dat.reach(s, base, a.start, a.length)
		}
	case accessRunTime:
		d.reason = dce.RunTimeIndex
	case accessBase:
		d.reason = dce.AddressTaken
		if a.length > 0 {
			d.class, d.lo, d.hi, d.everything = r.dat.reach(s, base, a.start, a.length)
		}
	case accessData:
		if a.length <= 0 || (a.reason != dce.ConstantIndex && a.reason != dce.SizeOverride) {
			d.everything = true
			break
		}
		d.reason = a.reason
		d.class, d.lo, d.hi, d.everything = r.dat.reach(s, base, a.start, a.length)
		if d.class == dce.Inside {
			r.g.AddEdge(named)
			return
		}
	default:
		d.everything = true
	}
	if d.everything {
		r.unclassedRegions(from, at)
		return
	}
	r.g.AddPin(dce.Pin{From: from, To: r.region(s), Reason: d.reason, Class: d.class, At: at})
	for i := d.lo; i < d.hi; i++ {
		r.g.AddJoin(dce.Join{A: r.region(i), B: r.region(i + 1), Reason: dce.ConstantCrossing, At: at})
	}
}

// objectOffset records @@ at line n: the method adds the object's address to
// a value known only at run time, which may be the offset of any byte of the
// object's DAT blocks, so every region is pinned.
func (r *Recorder) objectOffset(n int) {
	if r.recording() {
		r.unclassedRegions(r.from(), r.pos(n))
	}
}

// unclassedRegions pins every region of the object whole, as unclassed, for
// a use whose reach cannot be told: nothing it could reach is removed.
func (r *Recorder) unclassedRegions(from dce.Node, at dce.Pos) {
	for i := range r.dat.regions {
		r.g.AddPin(dce.Pin{From: from, To: r.region(i), Reason: dce.Unclassed, Class: dce.RunTime, At: at})
	}
}
