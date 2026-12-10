package program

import (
	"errors"
	"slices"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/objtree"
	"github.com/ironsheep/PNut-Fusion/internal/p1/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/expr"
	"github.com/ironsheep/PNut-Fusion/internal/p1/listing"
	"github.com/ironsheep/PNut-Fusion/internal/p1/objfile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// Limits of the walk (OpenSpin d1991aa CompileSpin.cpp:23,
// PropellerCompiler.h:47).
const (
	// nestLimit is the most levels of objects a program nests, the top
	// object's among them.
	nestLimit = 16
	// dataLimit is the most bytes the files of an object's children, or of
	// its FILE lines, may take together.
	dataLimit = 0x20000
	// stackHeader is the bytes of the image before the program, which the
	// runtime memory check counts.
	stackHeader = 0x10
)

// loaded is a loaded and preprocessed object file.
type loaded struct {
	// name is the file's name as OpenSpin names it, and path the path the
	// walk recorded for it.
	name, path string
	// kind is the kind of file it was searched for as.
	kind source.Kind
	// text is the preprocessed text, lexed.
	text *token.File
	// key is the object's compile key.
	key Key
	// in is the preprocessor's state the load began from.
	in preproc.State
}

// decl is a child file an object's OBJ lines name, as written.
type decl string

// file is the name the child's file is loaded by, and the heap knows it by:
// the name as written, with ".spin" added when it holds none anywhere
// (OpenSpin d1991aa CompileSpin.cpp:276).
func (d decl) file() string {
	if strings.Contains(string(d), ".spin") {
		return string(d)
	}
	return string(d) + ".spin"
}

// target is the P1 compile of the objects of one program.
type target struct {
	cfg   Config
	roots source.Roots
	opens *source.OpenLog
	// state is the preprocessor's state the next load starts from: the
	// defines of every file preprocessed so far, less those of the children
	// of an object whose second load has undone them, and the brace comment
	// the last text ended inside.
	state    preproc.State
	messages []preproc.Message
	// paths are the recorded paths of the objects being compiled, the top
	// object's first, as deep as the object last begun.
	paths []string
	// level is the level below the top object of the object whose children
	// the walk is compiling: 0 for the top's.
	level int
	heap  heap
	// docArray is the array every object's documentation is written into, when
	// the compile builds any.
	docArray []byte
	// listFlag is the error flag the objects' listings share, which stays raised
	// once a listing refuses a line.
	listFlag listing.Flag
}

var _ objtree.Target[*loaded, decl, *Object] = (*target)(nil)

func newTarget(cfg Config) *target {
	t := &target{
		cfg:   cfg,
		roots: source.Roots{Order: source.OpenSpin, Includes: cfg.Includes},
		opens: &source.OpenLog{Max: source.MaxOpens, Before: cfg.OpensBefore},
		state: preproc.State{Defs: cfg.Defines},
	}
	if cfg.Doc && !cfg.DatOnly {
		t.docArray = make([]byte, listing.Limit)
	}
	if cfg.Continue != nil {
		t.state = *cfg.Continue
	}
	return t
}

// Load loads the child file d names.
func (t *target) Load(d decl) (*loaded, error) {
	t.reached(d)
	return t.load(d.file(), source.Object)
}

// reached tells Config.Reached of the child file d names.
func (t *target) reached(d decl) {
	if t.cfg.Reached != nil {
		t.cfg.Reached(t.level+1, d.file())
	}
}

// open searches for the file name as a file of kind kind, as OpenSpin
// searches, and records the open, found or not, as the path OpenSpin records
// (OpenSpin d1991aa openspin.cpp:59-103): the real path of a file found by
// its name as given, the folder and the name joined of one found in a folder
// of the search, and the name of one not found. found is false for a file
// not found.
func (t *target) open(kind source.Kind, name string) (file source.Found, recorded string, found bool, err error) {
	file, err = source.Locate(kind, t.roots, name, t.cfg.Files)
	recorded = name
	switch {
	case err == nil && file.Spec == name:
		recorded = source.RealPath(t.cfg.Files.Resolve(file.Path))
	case err == nil:
		recorded = file.Path
	case !errors.Is(err, source.ErrNotFound):
		return file, "", false, &Error{File: name, Msg: err.Error()}
	}
	if rerr := t.opens.Record(recorded); rerr != nil {
		return file, "", false, rerr
	}
	return file, recorded, err == nil, nil
}

// load opens and preprocesses the file name, searched for as a file of kind
// kind, and lexes its text. A file not found, or empty, is not loaded.
// Without the preprocessor, the text is the file's own, read as OpenSpin
// reads it (token.FromFile).
func (t *target) load(name string, kind source.Kind) (*loaded, error) {
	file, recorded, found, err := t.open(kind, name)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, &Error{File: name, Msg: msgCannotOpen}
	}
	data, err := t.cfg.Files.LoadBinary(file.Path)
	if err != nil || len(data) == 0 {
		return nil, &Error{File: name, Msg: msgCannotOpen}
	}
	in := t.state
	var text []byte
	if t.cfg.NoPreprocess {
		var ok bool
		if text, ok = token.FromFile(data); !ok {
			return nil, &Error{File: name, Msg: msgCannotOpen, Encoding: true}
		}
	} else {
		res, err := preproc.Run(name, data, in, preproc.Env{Files: t.cfg.Files, Roots: t.roots, Opens: t.opens, Options: t.cfg.Preprocess})
		t.messages = append(t.messages, res.Messages...)
		var ambiguous *source.AmbiguousError
		switch {
		case errors.As(err, &ambiguous):
			return nil, &Error{File: name, Msg: err.Error()}
		case err != nil:
			return nil, err
		case res.Stop:
			return nil, ErrStopped
		}
		t.state = res.State
		text = token.FromUTF8(res.Text)
	}
	lexed := token.Lex(name, text)
	return &loaded{
		name: name,
		path: recorded,
		kind: kind,
		text: lexed,
		key:  newKey(lexed.Src, in, t.cfg.DatOnly),
		in:   in,
	}, nil
}

// TooDeep is the error of the child file d names, past the levels objects
// nest to.
func (t *target) TooDeep(d decl) error {
	t.reached(d)
	return &Error{File: d.file(), Msg: msgNesting}
}

// Begin checks that the object is not one it is declared under, and runs its
// first pass.
func (t *target) Begin(src *loaded, _ decl, depth int) (objtree.Unit[decl, *Object], error) {
	t.paths = append(t.paths[:depth], src.path)
	if slices.Contains(t.paths[:depth], src.path) {
		return nil, &Error{File: src.name, Msg: msgCircular}
	}
	t.level = depth
	u := &unit{t: t, depth: depth}
	if err := u.begin(src); err != nil {
		return nil, err
	}
	return u, nil
}

// unit is one object between its passes.
type unit struct {
	t   *target
	src *loaded
	o   *compile.Object
	// depth is the object's level below the top object.
	depth int
	// datFiles are the names the object's FILE lines give, and children the
	// objects it links, in the order of its file numbers.
	datFiles []string
	children []*Object
}

// begin makes the object of the text src and runs its first pass.
func (u *unit) begin(src *loaded) error {
	t := u.t
	o := &compile.Object{
		Text:    src.text,
		Symbols: symbols.NewTableSharing(&t.listFlag),
		Image:   compile.NewImage(max(t.cfg.EepromSize, objLimit), nil),
		Options: compile.Options{DatOnly: t.cfg.DatOnly, Doc: t.cfg.Doc, Title: title(t.cfg.Top), DocArray: t.docArray},
	}
	if t.cfg.Keep != nil {
		o.Keep = t.cfg.Keep(src.key, src.name)
	}
	if t.cfg.Drop != nil {
		o.Drop = func(file string) (objfile.Interface, bool) { return t.cfg.Drop(src.key, file) }
	}
	// The object's first long, which LinkChildren fills; an image holds at
	// least 128 KiB, so it has room for it.
	_ = o.Image.Reserve(4)
	u.src, u.o = src, o
	if err := u.firstPass(); err != nil {
		return compileError(src.name, src.text, err)
	}
	return nil
}

// firstPass runs the object's stages before its children are compiled.
func (u *unit) firstPass() *token.Error {
	o := u.o
	if err := o.DevBlocks(); err != nil {
		return err
	}
	if err := o.CompileCon(expr.FirstPass); err != nil {
		return err
	}
	if err := o.DeclareMethods(); err != nil {
		return err
	}
	if err := o.DeclareObjects(); err != nil {
		return err
	}
	names, err := compile.DatFileNames(o.Text, o.Symbols)
	u.datFiles = names
	return err
}

// Children are the files the object's OBJ lines name, each once.
func (u *unit) Children() []decl {
	out := make([]decl, len(u.o.ObjFiles))
	for i, f := range u.o.ObjFiles {
		out[i] = decl(f)
	}
	return out
}

// Adopt takes the compiled children. OpenSpin loads and preprocesses an
// object with children again after them, and runs its first pass again
// (OpenSpin d1991aa CompileSpin.cpp:290-313). The second load starts from the
// defines in force before the first, so the defines the children made are
// undone, but from the brace comment the last child's text ended inside,
// which may make its text another. Its file and #includes are opened, and
// counted, again. The children's files must then fit the buffer OpenSpin
// links them from.
func (u *unit) Adopt(children []*Object) error {
	if len(children) == 0 {
		return nil
	}
	t := u.t
	t.state = preproc.State{Defs: u.src.in.Defs, InComment: t.state.InComment}
	src, err := t.load(u.src.name, u.src.kind)
	if err != nil {
		return err
	}
	src.path = u.src.path
	if err := u.begin(src); err != nil {
		return err
	}
	total := 0
	for _, c := range children {
		if total += len(c.Bytes); total > dataLimit {
			return &Error{File: u.src.name, Msg: msgObjFilesBig}
		}
	}
	u.children = children
	return nil
}

// Finish loads the files of the object's FILE lines, runs its second pass,
// checks that it fits the runtime memory, and stores it in the heap. A child
// returns the heap's object of its file's name, which its parent links.
func (u *unit) Finish() (*Object, int, error) {
	t, o, name := u.t, u.o, u.src.name
	data, err := u.loadDatFiles()
	if err != nil {
		return nil, 0, err
	}
	o.Files = func(file string) ([]byte, bool) {
		b, ok := data[file]
		return b, ok
	}
	if err := u.secondPass(u.childFiles()); err != nil {
		return nil, 0, compileError(name, o.Text, err)
	}
	if !t.cfg.SkipSizeCheck {
		need := uint32(stackHeader + len(o.File.Program) + o.File.VarSize + int(o.Clock.StackRequirement)<<2)
		if size := uint32(t.cfg.EepromSize); need > size {
			return nil, 0, &Error{File: name, Msg: msgRuntimeLimit((need - size) >> 2)}
		}
	}
	childFiles := make([]string, len(o.ObjFiles))
	for i, f := range o.ObjFiles {
		childFiles[i] = decl(f).file()
	}
	obj := &Object{
		Name:           name,
		Path:           u.src.path,
		Key:            u.src.key,
		File:           o.File,
		Bytes:          o.File.Encode(),
		Children:       u.children,
		ChildFiles:     childFiles,
		Methods:        o.Methods,
		Names:          o.Names,
		FirstPubParams: o.FirstPubParams,
		Edges:          o.Edges.All(),
		Dropped:        o.DroppedFiles,
		Clock:          o.Clock,
		Distilled:      o.Distilled,
	}
	if t.cfg.Compiled != nil {
		t.cfg.Compiled(obj)
	}
	held, ok := t.heap.store(name, obj)
	if !ok {
		return nil, 0, &Error{File: name, Msg: msgHeapOverflow}
	}
	t.level = u.depth - 1
	if u.depth == 0 {
		obj.Report = report(o)
		return obj, o.Distilled, nil
	}
	return held, o.Distilled, nil
}

// childFiles are the files the second pass links, one for each file the
// object's last first pass named. The children were compiled for the files
// its first load named; a second load whose text names more files than that
// links no file for each one more, which the second pass refuses as an
// invalid object file, where OpenSpin reads a heap entry that is not there.
func (u *unit) childFiles() [][]byte {
	files := make([][]byte, len(u.o.ObjFiles))
	for i := range files {
		if i < len(u.children) {
			files[i] = u.children[i].Bytes
		}
	}
	return files
}

// secondPass runs the object's stages after its children are compiled, whose
// files are files.
func (u *unit) secondPass(files [][]byte) *token.Error {
	o := u.o
	if err := o.AdoptChildren(files); err != nil {
		return err
	}
	stages := []func() *token.Error{
		func() *token.Error { return o.CompileCon(expr.SecondPass) },
		o.DeclareVars, o.CompileDat, o.CompileMethods, o.LinkChildren, o.Distill, o.Final,
	}
	if !o.Options.DatOnly {
		stages = append(stages, o.DetermineClock, o.PrintObject, o.Document)
	}
	for _, stage := range stages {
		if err := stage(); err != nil {
			return err
		}
	}
	return nil
}

// loadDatFiles loads the files the object's FILE lines name, in the order
// first named, each searched for as OpenSpin searches and counted as an
// open. An empty file loads as no bytes.
func (u *unit) loadDatFiles() (map[string][]byte, error) {
	t := u.t
	data := make(map[string][]byte, len(u.datFiles))
	total := 0
	for _, name := range u.datFiles {
		file, _, found, err := t.open(source.Data, name)
		if err != nil {
			return nil, err
		}
		var b []byte
		if found {
			b, err = t.cfg.Files.LoadBinary(file.Path)
		}
		if !found || err != nil {
			return nil, &Error{File: u.src.name, Msg: "Cannot find/open dat file: " + name + " ", Bare: true}
		}
		if total += len(b); total > dataLimit {
			return nil, &Error{File: u.src.name, Msg: msgDatFilesBig}
		}
		data[name] = b
	}
	return data, nil
}
