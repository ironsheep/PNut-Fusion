package program

import (
	"errors"
	"fmt"
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/cache"
	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/p1/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/objfile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/prune"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// Program is a program to compile under dead-code removal, as prune.Run
// compiles it, with the settings of cfg. Its compiles read each file once:
// the first compile reads it from cfg.Files, and the later ones are given
// the bytes the first read.
//
// The analysis compile is the program's default compile. The emit compile
// compiles the objects the used set keeps, and walks each object's children
// in the order the analysis compile did. A child that only dropped OBJ lines
// name is not loaded or compiled: what its subtree left for the objects after
// it in the analysis compile is replayed in its place (replayLeft): the
// preprocessor's state and messages, and the files opened and read. The files
// the subtree reached are not told to Config.Reached, so a tree is the program
// that is left. The child's key, made from its text as the
// emit compile would preprocess it, must be the analysis compile's, or the
// emit compile stops: the replay is the subtree's only where its inputs are
// the same.
//
// The preprocessor's messages are the analysis compile's, given once: those
// of the emit compile are not reported. Config.Preprocessed is given each
// file as the analysis compile loads it; Config.Reached and Config.Compiled
// are told of the compile whose result is returned.
type Program struct {
	cfg      Config
	pr       *pruning
	messages []preproc.Message
	// rekey, when set, gives the emit compile's key of each dropped child in
	// its place.
	rekey func(file string, key dce.Key) dce.Key
}

var _ prune.Program[*Result] = (*Program)(nil)

// NewProgram returns the program cfg compiles. Removal uses no object cache,
// so cfg.Cache is not used; cfg.Analysis, cfg.Used and cfg.Interface are the
// program's to set.
func NewProgram(cfg Config) *Program {
	p := &Program{cfg: cfg}
	p.cfg.Cache, p.cfg.Analysis, p.cfg.Used, p.cfg.Interface = nil, nil, nil, nil
	if cfg.Files != nil {
		p.cfg.Files = newOnceFiles(cfg.Files)
	}
	return p
}

// Messages are the preprocessor's messages of the analysis compile, which are
// the program's, whether or not it failed.
func (p *Program) Messages() []preproc.Message { return p.messages }

// Analyze compiles the whole program, recording what its code names into g.
// It is the compile of the program that reports its errors, every one the
// Config's Errors policy lets it (Compile); the compiles after it run only on
// a program it found no error in, and end at their first. A compile that fails
// has a root when it named one.
func (p *Program) Analyze(g *dce.Graph) (prune.Facts, error) {
	graph := &rootGraph{Graph: g}
	p.pr = &pruning{
		kids:       make(map[int][]string),
		interfaces: make(map[int]map[string]objfile.Interface),
		left:       make(map[childAt]leftRecord),
	}
	cfg := p.cfg
	cfg.Analysis, cfg.prune = &compile.Analysis{Graph: graph}, p.pr
	cfg.Reached, cfg.Compiled = nil, nil
	// An object too big for the memory it runs in may be small enough once the
	// code nothing reaches is out: the emit compile checks the limit.
	cfg.SkipSizeCheck = true
	cfg.errs = errlist.New(cfg.Errors)
	res, err := Compile(cfg)
	p.messages = res.Messages
	f := prune.Facts{Root: graph.root, Errors: cfg.errs}
	if err != nil {
		return f, err
	}
	f.Bytes = res.Sizes()
	return f, nil
}

// Sizes are the sizes of the compiled program: the bytes of the top object's
// program, its children's linked in, and of its variables.
func (r *Result) Sizes() prune.Bytes {
	return prune.Bytes{Program: len(r.Top.File.Program), Variables: r.Top.File.VarSize}
}

// Emit compiles the program keeping what used keeps. It ends at its first
// error.
func (p *Program) Emit(used *dce.Result) (*Result, error) {
	cfg := p.cfg
	cfg.Used, cfg.Preprocessed, cfg.Errors = used, nil, nil
	cfg.prune = &pruning{emit: true, kids: p.pr.kids, interfaces: p.pr.interfaces, left: p.pr.left, rekey: p.rekey}
	res, err := Compile(cfg)
	if err != nil {
		if overLimit(err) {
			// Still too big with what the program keeps: the program's own
			// error, which the build without removal gives in its own words.
			plain := p.cfg
			plain.Preprocessed, plain.Reached, plain.Compiled, plain.Errors = nil, nil, nil, nil
			if _, perr := Compile(plain); perr != nil {
				return nil, perr
			}
		}
		return nil, err
	}
	res.Messages = p.messages
	return res, nil
}

// overLimit reports whether err is an object too big for the memory it runs
// in.
func overLimit(err error) bool {
	e, ok := errors.AsType[*Error](err)
	return ok && e.overLimit
}

// Plain compiles the program as a build without removal does, but for the
// object cache, which removal does not use. It ends at its first error.
func (p *Program) Plain() (*Result, error) {
	cfg := p.cfg
	cfg.Preprocessed, cfg.Errors = nil, nil
	res, err := Compile(cfg)
	if err != nil {
		return nil, err
	}
	return res, nil
}

// Deferred reports whether err is an object too big for the memory it runs in,
// the one limit the analysis compile leaves unchecked: the whole program may
// fit once the code nothing reaches is out.
func (p *Program) Deferred(err error) bool { return overLimit(err) }

// rootGraph is the graph of an analysis, which notes whether the program has
// a root: a top object with a PUB.
type rootGraph struct {
	*dce.Graph
	root bool
}

func (g *rootGraph) SetRoot(n dce.Node) {
	g.root = true
	g.Graph.SetRoot(n)
}

// childAt names a child of an object: the object's place in the order the
// compile began objects, and the child's place among its children.
type childAt struct{ parent, child int }

// pendingMark is where the analysis compile stood when it loaded the child at.
type pendingMark struct {
	mark subtreeMark
	at   childAt
}

// leftRecord is what a child's subtree left for the objects after it in the
// analysis compile, and the child's key.
type leftRecord struct {
	payload replayPayload
	key     dce.Key
}

// pruning is what the compiles of a Program share of the objects, each by its
// place in the order the analysis compile began objects.
type pruning struct {
	emit bool
	// kids are the files each object's children are compiled for, as its
	// first load named them; interfaces are the interfaces of its children as
	// it linked them, by file; left are the records of its children's
	// subtrees.
	kids       map[int][]string
	interfaces map[int]map[string]objfile.Interface
	left       map[childAt]leftRecord
	// pending is the mark of the child the analysis compile loaded last,
	// which its Begin takes.
	pending *pendingMark
	rekey   func(file string, key dce.Key) dce.Key
}

// samePath is a path as the record of a subtree keeps it, which is as the
// compile found it.
func samePath(p string) string { return p }

// keep keeps what the subtree of the child at left behind, and its key.
func (pr *pruning) keep(at childAt, p replayPayload, key dce.Key) {
	pr.left[at] = leftRecord{payload: p, key: key}
}

// interfaceOf is the interfaces of the children of the object begun order-th,
// by the file an OBJ line names, as written.
func (pr *pruning) interfaceOf(order int) func(file string) (objfile.Interface, bool) {
	return func(file string) (objfile.Interface, bool) {
		in, ok := pr.interfaces[order][file]
		return in, ok
	}
}

// children returns the files the children of u are compiled for, files being
// the ones its OBJ lines name that the compile links. The analysis compile
// keeps them; the emit compile returns the analysis compile's, and marks those
// it does not link.
func (pr *pruning) children(u *unit, files []string) []string {
	if !pr.emit {
		pr.kids[u.order] = slices.Clone(files)
		u.names = pr.kids[u.order]
		return files
	}
	u.names = pr.kids[u.order]
	u.dropped = make([]bool, len(u.names))
	for i, f := range u.names {
		u.dropped[i] = !slices.Contains(files, f)
	}
	return u.names
}

// adopt returns the children u links, of children, the results of the walk of
// the files Children gave. The analysis compile keeps their interfaces. The
// emit compile links them in the order of the files its OBJ lines name; a
// file that the analysis compile did not compile for u is an error.
func (pr *pruning) adopt(u *unit, children []*Object) ([]*Object, error) {
	if !pr.emit {
		in := make(map[string]objfile.Interface, len(children))
		for i, c := range children {
			if c != nil {
				in[u.names[i]] = c.File.Interface
			}
		}
		pr.interfaces[u.order] = in
		return children, nil
	}
	linked := make([]*Object, 0, len(u.o.ObjFiles))
	for _, f := range u.o.ObjFiles {
		i := slices.Index(u.names, f)
		if i < 0 || children[i] == nil {
			return nil, fmt.Errorf("the emit compile links object %s, which the analysis compile did not compile there", decl(f).file())
		}
		linked = append(linked, children[i])
	}
	return linked, nil
}

// loadPruned loads the child file d names in a compile a Program runs. The
// analysis compile marks where it stands first, so that the record of the
// child's subtree holds the child's own load. The emit compile replays a
// dropped child's record in place of its load.
func (t *target) loadPruned(d decl) (*loaded, error) {
	pr := t.cfg.prune
	parent := t.units[t.level]
	at := childAt{parent: parent.order, child: parent.loads}
	parent.loads++
	switch {
	case pr.emit && at.child < len(parent.dropped) && parent.dropped[at.child]:
		return t.replayDropped(d, at)
	case !pr.emit:
		m := t.markSubtree(t.level + 1)
		t.measure(&m)
		pr.pending = &pendingMark{mark: m, at: at}
	}
	t.reached(d)
	l, err := t.load(d.file(), source.Object)
	if err != nil && t.errs != nil {
		// A child not found has no unit to take the mark.
		pr.pending = nil
		return t.absent(d, err)
	}
	return l, err
}

// replayDropped replays the subtree of the child at, which d names, which the
// emit compile does not compile, once its key is found to be the one the
// analysis compile gave it.
func (t *target) replayDropped(d decl, at childAt) (*loaded, error) {
	pr := t.cfg.prune
	name := d.file()
	rec, ok := pr.left[at]
	if !ok {
		return nil, fmt.Errorf("the emit compile dropped object %s, which the analysis compile did not compile there", name)
	}
	key, err := t.keyOf(name)
	if err != nil {
		return nil, err
	}
	if pr.rekey != nil {
		key = pr.rekey(name, key)
	}
	if key != rec.key {
		return nil, fmt.Errorf("the emit compile gave object %s the key %.12s…, the analysis compile %.12s…", name, key, rec.key)
	}
	// The analysis compile made the opens the record holds, so they fit. The
	// files the subtree reached are kept for the cache's record but not told to
	// Config.Reached: the tree of a program under removal is the program that is
	// left, without the child.
	reached := t.cfg.Reached
	t.cfg.Reached = nil
	err = t.replayLeft(&rec.payload, t.level+1, samePath)
	t.cfg.Reached = reached
	if err != nil {
		return nil, err
	}
	return &loaded{name: name, dropped: true}, nil
}

// keyOf is the key in an Analysis of the object file name, loaded from where
// the compile stands, which the load leaves as it was: no open is counted,
// no message given, no file recorded and the preprocessor's state not moved.
func (t *target) keyOf(name string) (dce.Key, error) {
	opens, messages, state, tr, docs, pre := t.opens, t.messages, t.state, t.trail, t.docs, t.cfg.Preprocessed
	defer func() {
		t.opens, t.messages, t.state, t.trail, t.docs, t.cfg.Preprocessed = opens, messages, state, tr, docs, pre
	}()
	t.opens, t.trail, t.cfg.Preprocessed = &source.OpenLog{}, nil, nil
	l, err := t.load(name, source.Object)
	if err != nil {
		return "", err
	}
	return dce.Key(cache.Key(t.keyInputs(l))), nil
}

// droppedUnit stands in for a child the emit compile of a Program does not
// compile, and for a child whose file was not found: it has no children and
// links nothing.
type droppedUnit struct{}

func (droppedUnit) Children() []decl { return nil }

func (droppedUnit) Adopt([]*Object) error { return nil }

func (droppedUnit) Finish() (*Object, int, error) { return nil, 0, nil }

// onceFiles reads each file once for the compiles of a Program: what the
// first compile finds, lists and reads, each later compile is given again.
type onceFiles struct {
	Files
	exists map[string]bool
	names  map[string]listed
	data   map[string]fileBytes
}

type listed struct {
	names []string
	err   error
}

type fileBytes struct {
	data []byte
	err  error
}

func newOnceFiles(f Files) *onceFiles {
	return &onceFiles{Files: f, exists: make(map[string]bool), names: make(map[string]listed), data: make(map[string]fileBytes)}
}

func (f *onceFiles) Exists(path string) bool {
	if ok, known := f.exists[path]; known {
		return ok
	}
	ok := f.Files.Exists(path)
	f.exists[path] = ok
	return ok
}

func (f *onceFiles) Names(dir string) ([]string, error) {
	if l, known := f.names[dir]; known {
		return l.names, l.err
	}
	names, err := f.Files.Names(dir)
	f.names[dir] = listed{names, err}
	return names, err
}

func (f *onceFiles) LoadBinary(name string) ([]byte, error) {
	if r, known := f.data[name]; known {
		return r.data, r.err
	}
	data, err := f.Files.LoadBinary(name)
	f.data[name] = fileBytes{data, err}
	return data, err
}

// ReplayAll tells Files nothing: every file a compile reads is one the first
// compile read, which Files was told of as it read it.
func (f *onceFiles) ReplayAll([]source.Reading) error { return nil }
