package compile

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/objfile"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
	"github.com/ironsheep/PNut-Fusion/internal/prune"
)

// Program is a program to compile under dead-code removal, as prune.Run
// compiles it: the options and the top object's tokens its compiles share.
// The first compile finds, reads and preprocesses the objects' files and data
// files; each later compile is given what the first was, in the order it was,
// so every compile reads the same sources and is told the same exports.
//
// The emit compile compiles a dropped OBJ line's object for its interface,
// with the objects below it, so the subtree leaves the objects after it what
// it left in the analysis compile: its DOWNLOAD_BAUD, its exports and its
// depth. Each object below the top is checked for it against the record the
// analysis compile made of it (leftBehind), and one that differs stops the
// emit compile. So does an object whose key differs from the analysis
// compile's for it: its nodes are not the ones the used set names.
type Program struct {
	opts     Options
	toks     []token.Token
	fileName func(id int) string
	files    *onceFiles
	// left is what each object below the top left behind in the analysis
	// compile, and keys their keys, by the order the compile began them.
	left []dbgPayload
	keys []dce.Key
	// rekey, when set, gives the emit compile's key of each object in its
	// place.
	rekey func(name string, key dce.Key) dce.Key
}

var _ prune.Program[*Result] = (*Program)(nil)

// NewProgram returns the program whose top object's tokens are toks, to be
// compiled with opts. Removal uses no object cache, so opts.Cache is not used;
// opts.Analysis and opts.Used are the program's to set, but for the
// Analysis's FileName, which names the positions the analysis records.
func NewProgram(opts Options, toks []token.Token) *Program {
	p := &Program{opts: opts, toks: toks}
	if opts.Analysis != nil {
		p.fileName = opts.Analysis.FileName
	}
	p.files = &onceFiles{host: opts.Objects, dataFile: opts.DataFile,
		finds: make(map[string]found), data: make(map[string]dataFound)}
	p.opts.Cache, p.opts.Analysis, p.opts.Used = nil, nil, nil
	if opts.Objects != nil {
		p.opts.Objects = p.files
	}
	if opts.DataFile != nil {
		p.opts.DataFile = p.files.dataFileOnce
	}
	return p
}

// Analyze compiles the whole program, recording what its code names into g,
// and the $ reads outside DAT, which make removal unsafe. It is the compile of
// the program that reports its errors, every one the options' Errors policy
// lets it (Session.Compile); the compiles after it run only on a program it
// found no error in, and end at their first. A compile that fails has a root
// when it named one, and its guards count every $ of the lines it passed over.
func (p *Program) Analyze(g *dce.Graph) (prune.Facts, error) {
	root := &rootGraph{Graph: g}
	a := &Analysis{Graph: root, FileName: p.fileName}
	s := p.session(func(o *Options) { o.Analysis = a })
	s.prune = &pruning{}
	res, err := s.Compile(p.toks)
	f := prune.Facts{Errors: s.errs}
	for _, d := range a.Dollars {
		f.Guards = append(f.Guards, d.At)
	}
	if err != nil {
		f.Root = root.root
		return f, err
	}
	p.left, p.keys = s.prune.left, s.prune.keys
	f.Root, f.Bytes = res.Program.Spin, sizes(res)
	return f, nil
}

// rootGraph is the graph of an analysis, which notes whether the compile named
// the program's root: the first PUB of a top object with methods.
type rootGraph struct {
	*dce.Graph
	root bool
}

func (g *rootGraph) SetRoot(n dce.Node) {
	g.root = true
	g.Graph.SetRoot(n)
}

// sizes are the sizes of the compiled program: a program with methods has
// them in its object file; a PASM-only program is its object, and has no
// variables.
func sizes(res *Result) prune.Bytes {
	obj := res.Program.Object
	if !res.Program.Spin {
		return prune.Bytes{Program: len(obj)}
	}
	f, err := objfile.Parse(obj)
	if err != nil {
		return prune.Bytes{Program: len(obj)}
	}
	return prune.Bytes{Program: len(f.Program), Variables: int(f.VarSize)}
}

// Sizes are the sizes of the compiled program, as removal measures what it
// frees: the bytes of the top object's program with its children's, and of its
// variables.
func (r *Result) Sizes() prune.Bytes { return sizes(r) }

// Emit compiles the program keeping what used keeps. It ends at its first
// error.
func (p *Program) Emit(used *dce.Result) (*Result, error) {
	s := p.session(func(o *Options) { o.Used, o.Errors = used, nil })
	s.prune = &pruning{emit: true, left: p.left, keys: p.keys, rekey: p.rekey}
	return s.Compile(p.toks)
}

// Deferred reports whether err is one of the limits the analysis compile
// leaves unchecked (Session.defersLimits): the hub RAM, and the table of
// DEBUG records and its data.
func (p *Program) Deferred(err error) bool {
	var msg errtext.Error
	if e, ok := errors.AsType[*Error](err); ok {
		msg = errtext.Error(e.Msg)
	} else if e, ok := errors.AsType[errtext.Error](err); ok {
		msg = e
	} else {
		return false
	}
	switch msg {
	case errtext.DebugDataFull, errtext.DebugRecordsFull, errtext.DebugDataTooLong:
		return true
	default:
		return isHubExceeded(msg)
	}
}

// isHubExceeded reports whether msg is errtext.HubExceeded's, of any count.
func isHubExceeded(msg errtext.Error) bool {
	prefix := strings.TrimSuffix(string(errtext.HubExceeded(0)), "0 bytes")
	n, ok := strings.CutPrefix(string(msg), prefix)
	if !ok {
		return false
	}
	over, err := strconv.Atoi(strings.TrimSuffix(n, " bytes"))
	return err == nil && errtext.HubExceeded(over) == msg
}

// Plain compiles the program as a build without removal does, but for the
// object cache, which removal does not use. It ends at its first error.
func (p *Program) Plain() (*Result, error) {
	return p.session(func(o *Options) { o.Errors = nil }).Compile(p.toks)
}

// session is a new compile of the program, with its options set by set.
func (p *Program) session(set func(*Options)) *Session {
	opts := p.opts
	set(&opts)
	p.files.begin()
	s := NewSession()
	s.Configure(opts)
	return s
}

// pruning is what a compile a Program runs keeps of the objects below the
// top, by the order the compile began them: in the analysis compile, what
// each left behind and its key; in the emit compile, the analysis compile's,
// which each object's own are checked against.
type pruning struct {
	emit  bool
	left  []dbgPayload
	keys  []dce.Key
	rekey func(name string, key dce.Key) dce.Key
	begun int
}

// beginPruned marks the object name, begun depth levels below the top, whose
// key is key, and returns the mark and the object's place in the order of
// the compile. In the emit compile, a key other than the analysis compile's
// for the object in that place is an error.
func (s *Session) beginPruned(name string, depth int, key dce.Key) (*subtreeMark, int, error) {
	pr := s.prune
	n := pr.begun
	pr.begun++
	if !pr.emit {
		pr.keys = append(pr.keys, key)
	} else {
		if pr.rekey != nil {
			key = pr.rekey(name, key)
		}
		if n >= len(pr.keys) {
			return nil, 0, fmt.Errorf("the emit compile began object %s, which the analysis compile did not", name)
		}
		if want := pr.keys[n]; key != want {
			return nil, 0, fmt.Errorf("the emit compile gave object %s the key %.12s…, the analysis compile %.12s…", name, key, want)
		}
	}
	m := s.markSubtree(name, depth)
	s.measure(&m)
	return &m, n, nil
}

// finishPruned ends the subtree of the object begun at m, n-th in the order
// of the compile. The analysis compile keeps what the subtree left behind;
// the emit compile checks its own against it.
func (s *Session) finishPruned(m *subtreeMark, n int) error {
	got := s.leftBehind(m, func(p string) string { return p })
	pr := s.prune
	if !pr.emit {
		if n >= len(pr.left) {
			pr.left = append(pr.left, make([]dbgPayload, n+1-len(pr.left))...)
		}
		pr.left[n] = got
		return nil
	}
	if n >= len(pr.left) {
		return fmt.Errorf("the emit compile began object %s, which the analysis compile did not", m.name)
	}
	if what := leftDiffers(pr.left[n], got); what != "" {
		return fmt.Errorf("the emit compile of object %s left the objects after it another %s than the analysis compile", m.name, what)
	}
	return nil
}

// leftDiffers names what of a subtree's leave-behind a compile that does not
// compile the whole subtree replays, that a and b differ in: the
// DOWNLOAD_BAUD, the exports or the depth of the objects below. It is "" when
// they agree. The location counter is not compared: only a $ outside DAT
// reads it, and removal is not applied to a program that has one.
func leftDiffers(a, b dbgPayload) string {
	switch {
	case (a.DownloadBaud == nil) != (b.DownloadBaud == nil),
		a.DownloadBaud != nil && *a.DownloadBaud != *b.DownloadBaud:
		return "DOWNLOAD_BAUD"
	case !slices.Equal(a.SubtreeExports, b.SubtreeExports):
		return "set of exports"
	case a.Levels != b.Levels:
		return "depth of objects"
	}
	return ""
}

// onceFiles finds, reads and preprocesses the program's files once, for the
// compiles of a Program. The first compile's searches and loads go to the
// host; each later compile is given what the first was. Its loads must come
// in the order the first compile's did: one that asks for another file is an
// error, as the two compiles are not compiling the same program.
type onceFiles struct {
	host     ObjectFiles
	dataFile func(name string) (DataFile, error)
	// replaying is set once the first compile is done.
	replaying bool
	compiles  int
	finds     map[string]found
	data      map[string]dataFound
	loads     []loadedFile
	next      int
}

type found struct {
	spec string
	err  error
}

type dataFound struct {
	file DataFile
	err  error
}

type loadedFile struct {
	spec string
	src  ObjectSource
	err  error
}

// begin starts a compile.
func (f *onceFiles) begin() {
	f.replaying = f.compiles > 0
	f.compiles++
	f.next = 0
}

func (f *onceFiles) Find(name string) (string, error) {
	if r, ok := f.finds[name]; ok {
		return r.spec, r.err
	}
	if f.replaying {
		return "", fmt.Errorf("the compile looked for object %s, which the analysis compile did not", name)
	}
	spec, err := f.host.Find(name)
	f.finds[name] = found{spec, err}
	return spec, err
}

func (f *onceFiles) Load(spec string) (ObjectSource, error) {
	if !f.replaying {
		src, err := f.host.Load(spec)
		f.loads = append(f.loads, loadedFile{spec, src, err})
		return src, err
	}
	if f.next >= len(f.loads) || f.loads[f.next].spec != spec {
		return ObjectSource{}, fmt.Errorf("the compile loaded object %s out of the analysis compile's order", spec)
	}
	l := f.loads[f.next]
	f.next++
	return l.src, l.err
}

// dataFileOnce finds and reads the data file name once.
func (f *onceFiles) dataFileOnce(name string) (DataFile, error) {
	if r, ok := f.data[name]; ok {
		return r.file, r.err
	}
	if f.replaying {
		return DataFile{}, fmt.Errorf("the compile looked for data file %s, which the analysis compile did not", name)
	}
	file, err := f.dataFile(name)
	f.data[name] = dataFound{file, err}
	return file, err
}
