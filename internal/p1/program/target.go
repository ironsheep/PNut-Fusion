package program

import (
	"errors"
	"slices"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/cache"
	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/objtree"
	"github.com/ironsheep/PNut-Fusion/internal/p1/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/compose"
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

// runtimeLimit is the most bytes an object, its variables and its stack may
// take at run time, for an EEPROM of eeprom bytes: the EEPROM, and, for an
// object whose image is written with its header and tables, never more than
// their 16-bit words can address. OpenSpin holds an object to the EEPROM
// alone, so with an -M above 64 KiB it writes an image whose header and
// tables keep only the low 16 bits of its sizes and offsets (ledger entry 8).
// A compile of DAT blocks alone writes their bytes and no table, so it is
// held to the EEPROM alone.
func runtimeLimit(eeprom int, datOnly bool) uint32 {
	if datOnly {
		return uint32(eeprom)
	}
	return uint32(min(eeprom, compile.OffsetLimit))
}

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
	// out is the state the load ended in: the defines of the file and its
	// #includes added to in.
	out preproc.State
	// doc is the ID of the document of the file, for a compile that records
	// line tables; the documents of the files its preprocess read follow it,
	// in the order of files.
	doc int
	// dropped is set for a child the emit compile of a Program does not
	// compile, whose subtree it has replayed in its place: name alone is set.
	dropped bool
	// absent is set for a child whose file was not found, in a compile that
	// goes on past errors: name alone is set.
	absent bool
	// files are the names of the files the text was read from, the file
	// itself first, then its #includes as the preprocess read them, and
	// origins where each line of the text came from: origins[n-1] is line
	// n's, and its File an index of files. A file compiled as written has
	// neither: each line of its text is its own.
	files   []string
	origins []preproc.Origin
	// own are the files the load read, the file and its #includes, for a
	// compile that keeps objects in the cache.
	own []fileRead
}

// origin is the origin of line n of the text; ok is false for a line past
// the last the load knows of, which is line n of the file.
func (l *loaded) origin(n int) (o preproc.Origin, ok bool) {
	if n >= 1 && n <= len(l.origins) {
		return l.origins[n-1], true
	}
	return preproc.Origin{Line: n}, false
}

// lineOf names line n of the text, for a line table, by the document of the
// file it came from and its number there.
func (l *loaded) lineOf(n int) (file, line int) {
	o, _ := l.origin(n)
	return l.doc + o.File, o.Line
}

// placeOf names line n of the text, for an error, by the name of the file it
// came from and its number there.
func (l *loaded) placeOf(n int) (file string, line int) {
	o, ok := l.origin(n)
	if !ok || o.File >= len(l.files) {
		return l.name, n
	}
	return l.files[o.File], o.Line
}

// decl is a child file an object's OBJ lines name, as written, and where they
// first name it: the bytes at of the text of parent, which is nil when the
// place is not known.
type decl struct {
	name   string
	parent *loaded
	at     token.Span
}

// file is the name the child's file is loaded by.
func (d decl) file() string { return childFile(d.name) }

// blame gives err, an error about the file d names, the place of d.
func (d decl) blame(err error) error { return named(err, d.parent, d.at) }

// childFile is the name the file an OBJ line names as name is loaded by, and
// the heap knows it by: the name as written, with ".spin" added when it holds
// none anywhere (OpenSpin d1991aa CompileSpin.cpp:276).
func childFile(name string) string {
	if strings.Contains(name, ".spin") {
		return name
	}
	return name + ".spin"
}

// target is the P1 compile of the objects of one program.
type target struct {
	cfg   Config
	roots source.Roots
	opens *source.OpenLog
	// state is the preprocessor's state the next load starts from: the
	// defines of every file preprocessed so far, less those of the children
	// of an object whose second load has undone them.
	state    preproc.State
	messages []preproc.Message
	// begun are the objects being compiled, the top object's first, as deep as
	// the object last begun.
	begun []*loaded
	// level is the level below the top object of the object whose children
	// the walk is compiling: 0 for the top's.
	level int
	heap  heap
	// listFlag is the error flag the objects' listings share, which stays raised
	// once a listing refuses a line.
	listFlag listing.Flag
	// docs are the documents of the files the loads have read, for a compile
	// that records line tables, each ID its index.
	docs []*source.Document
	// trail is what the object cache needs of the compile as it goes, for a
	// compile that uses the cache; nil otherwise.
	trail *trail
	// keys are the keys of the objects finished, in the compile's Analysis,
	// for a parent to declare its instances of them by; nil without one.
	keys map[*Object]dce.Key
	// units are the objects being compiled, the top object's first, as deep
	// as the object last begun, in a compile a Program runs.
	units []*unit
	// errs are the errors the compile has found, nil when it ends at its first
	// (Config.Errors).
	errs *errlist.Collector
}

var (
	_ objtree.Target[*loaded, decl, *Object] = (*target)(nil)
	_ objtree.Resumer                        = (*unit)(nil)
)

func newTarget(cfg Config) *target {
	t := &target{
		cfg:   cfg,
		roots: source.Roots{Order: source.OpenSpin, Includes: cfg.Includes},
		opens: &source.OpenLog{Max: source.MaxOpens},
		state: preproc.State{Defs: cfg.Defines},
		errs:  cfg.errs,
	}
	if t.errs == nil {
		t.errs = errlist.New(cfg.Errors)
	}
	t.errs.Cascade(t.cascade)
	if cfg.caches() || cfg.prune != nil {
		t.trail = &trail{}
	}
	if cfg.Analysis != nil {
		t.keys = make(map[*Object]dce.Key)
	}
	return t
}

// Load loads the child file d names.
func (t *target) Load(d decl) (*loaded, error) {
	if t.cfg.prune != nil {
		return t.loadPruned(d)
	}
	t.reached(d)
	l, err := t.loadChild(d)
	if err != nil && t.errs != nil {
		return t.absent(d, err)
	}
	return l, err
}

// loadChild loads the child file d names. An error about the file itself is
// placed on the OBJ line that names it.
func (t *target) loadChild(d decl) (*loaded, error) {
	l, err := t.load(d.file(), source.Object)
	return l, d.blame(err)
}

// absent is Load's answer to the error err of loading the child file d names,
// for a compile that reports each error it can go on from. A file that cannot
// be found or opened is reported, once, as the walk reaches it, and the child
// is left to its parent as a child with no program, every member of which is
// there. Any other error ends the object as it did.
func (t *target) absent(d decl, err error) (*loaded, error) {
	e, ok := errors.AsType[*Error](err)
	if !ok || e.Msg != msgCannotOpen || e.Encoding {
		return nil, err
	}
	if end := t.errs.Add(err); end != nil {
		return nil, end
	}
	return &loaded{name: d.file(), absent: true}, nil
}

// reached tells Config.Reached of the child file d names.
func (t *target) reached(d decl) { t.reach(t.level+1, d.file()) }

// reach tells Config.Reached of the child file reached at the level, and
// keeps it for the object cache.
func (t *target) reach(level int, file string) {
	if t.cfg.Reached != nil {
		t.cfg.Reached(level, file)
	}
	if t.trail != nil {
		t.trail.reached = append(t.trail.reached, reachedFile{Level: level, File: text(file)})
	}
}

// open searches for the file name as a file of kind kind, as OpenSpin
// searches, and records the open, found or not, as the path OpenSpin records
// (OpenSpin d1991aa openspin.cpp:59-103): the real path of a file found by
// its name as given, the folder and the name joined of one found in a folder
// of the search, and the name of one not found. found is false for a file
// not found.
func (t *target) open(kind source.Kind, name string) (file source.Located, recorded string, found bool, err error) {
	file, err = source.LocateAs(kind, t.roots, name, t.cfg.Files)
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
		return nil, cannotOpen(name, "Cannot find "+name)
	}
	data, err := t.cfg.Files.LoadBinary(file.Path)
	switch {
	case err != nil:
		return nil, cannotOpen(name, "Cannot read "+name)
	case len(data) == 0:
		return nil, cannotOpen(name, "Cannot compile "+name+"; the file is empty")
	}
	firstRead := t.noteRead(kind, file, data)
	in := t.state
	var text []byte
	l := &loaded{name: name, path: recorded, kind: kind, in: in, doc: len(t.docs)}
	if t.cfg.NoPreprocess {
		var ok bool
		if text, ok = token.FromFile(data); !ok {
			e := cannotOpen(name, "Cannot read the text of "+name+"; save it as UTF-8")
			e.Encoding = true
			return nil, e
		}
		if t.cfg.Lines {
			t.addFile(name, file.Path, text)
		}
		if t.cfg.Preprocessed != nil {
			t.cfg.Preprocessed(file.Path, data)
		}
	} else {
		env := preproc.Env{Files: t.cfg.Files, Roots: t.roots, Path: file.Path, Opens: t.opens, Options: t.cfg.Preprocess, Lines: t.cfg.Lines}
		if t.trail != nil {
			env.Read = func(found source.Located, data []byte) { t.noteRead(source.Include, found, data) }
		}
		res, err := preproc.Run(name, data, in, env)
		t.messages = append(t.messages, res.Messages...)
		var include *preproc.IncludeError
		switch {
		case errors.As(err, &include):
			// The files the preprocessor reads are not known past this error, so
			// it ends the compile where it stands.
			return nil, t.errs.Stop(&Error{File: include.File, Line: include.Line, Msg: include.Error()})
		case err != nil:
			return nil, err
		case res.Stop:
			return nil, ErrStopped
		}
		t.state = res.State
		if t.cfg.Preprocessed != nil {
			t.cfg.Preprocessed(file.Path, res.Source())
		}
		text = token.FromUTF8(res.Text)
		l.origins = res.Lines
		for _, f := range res.Files {
			l.files = append(l.files, f.Name)
		}
		if t.cfg.Lines {
			t.addPreprocessed(res)
		}
	}
	l.out = t.state
	if t.errs != nil {
		l.text = token.LexAll(name, text)
	} else {
		l.text = token.Lex(name, text)
	}
	l.key = newKey(l.text.Src, in, t.cfg.DatOnly)
	if t.trail != nil {
		l.own = slices.Clone(t.trail.reads[firstRead:])
	}
	if t.cfg.Lines {
		t.recordComments(l)
	}
	return l, nil
}

// recordComments records, in the documents of the files the load read, the
// block comment each of their lines begins inside, as the lexer found it in
// the load's text.
func (t *target) recordComments(l *loaded) {
	for _, c := range l.text.Comments {
		file, line := l.lineOf(c.Line)
		if file < 0 || file >= len(t.docs) || line < 1 {
			continue
		}
		a := &t.docs[file].Activity
		if line > len(a.Comments) {
			continue
		}
		kind := source.PlainComment
		if c.Doc {
			kind = source.DocComment
		}
		a.Comments[line-1] = source.BlockComment{Kind: kind, Depth: c.Depth}
	}
}

// addPreprocessed adds the documents of the files a preprocess read, in the
// order it read them.
func (t *target) addPreprocessed(res preproc.Result) {
	for _, f := range res.Files {
		doc := t.addDocument(f.Name, f.Path, f.Lines)
		doc.Activity.Active, doc.Activity.Tests = f.Activity.Active, f.Activity.Tests
	}
}

// addFile adds the document of a file compiled as written, read from path,
// whose text is the text the lexer reads. Each line of the text is the same
// line of the file, as (*loaded).lineOf gives it for a load with no origins.
func (t *target) addFile(name, path string, text []byte) {
	lines := strings.Split(string(text), "\r")
	if len(lines) > 1 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	t.addDocument(name, path, lines)
}

// addDocument adds and returns the document of the file name, read from
// path, whose lines are lines. The document has room to record the block
// comment each line begins inside.
func (t *target) addDocument(name, path string, lines []string) *source.Document {
	doc := &source.Document{ID: len(t.docs), Base: name, Path: path, Lines: make([]source.Line, len(lines))}
	doc.Activity.Comments = make([]source.BlockComment, len(lines))
	for i, text := range lines {
		doc.Lines[i] = source.Line{Text: text, Num: i + 1, File: doc.ID}
	}
	t.docs = append(t.docs, doc)
	return doc
}

// TooDeep is the error of the child file d names, past the levels objects
// nest to.
func (t *target) TooDeep(d decl) error {
	t.reached(d)
	return d.blame(&Error{File: d.file(), Msg: msgNesting})
}

// Begin checks that the object is not one it is declared under, and runs its
// first pass.
func (t *target) Begin(src *loaded, d decl, depth int) (objtree.Unit[decl, *Object], error) {
	if src.dropped || src.absent {
		return droppedUnit{}, nil
	}
	t.begun = append(t.begun[:depth], src)
	if t.under(depth, src.path) {
		return nil, d.blame(&Error{File: src.name, Msg: msgCircular})
	}
	t.level = depth
	u := &unit{t: t, depth: depth}
	if depth > 0 && t.cfg.caches() {
		served, mark, err := t.cacheLookup(src, depth)
		if err != nil || served != nil {
			return served, err
		}
		u.mark = mark
	}
	if pr := t.cfg.prune; pr != nil {
		u.order = len(t.trail.begun)
		u.pruned, pr.pending = pr.pending, nil
		t.units = append(t.units[:depth], u)
	}
	t.trail.begin(src.path, depth)
	if err := t.lexical(src); err != nil {
		return nil, err
	}
	if err := u.begin(src); err != nil {
		return nil, err
	}
	return u, nil
}

// lexical reports the lexical errors of the object's text, which the lexer
// went on past, in the order of the text: the first stage of OpenSpin reads
// the whole text, so they come before any error a later stage finds. An error
// that swallows the rest of the text (the last of them, when the lexer ended
// there) ends the compile, since nothing after it can be told.
func (t *target) lexical(src *loaded) error {
	errs := src.text.Errs
	for i, e := range errs {
		err := compileError(src, e)
		if src.text.Barrier && i == len(errs)-1 {
			return t.errs.Stop(err)
		}
		if end := t.errs.Add(err); end != nil {
			return end
		}
	}
	return nil
}

// cascade reports whether err is one an error already recorded explains, and
// the collector drops it. That is an error found at an element the lexer went
// on past, which is the lexical error recorded for it, seen again by the
// compile of the statement or block that holds it; and a limit, once the
// compile holds an error, since the program a limit measures is then not the
// one the source says.
func (t *target) cascade(err error) bool {
	e, ok := errors.AsType[*Error](err)
	if !ok {
		return false
	}
	if t.errs.Held() && (e.overLimit || e.limit()) {
		return true
	}
	return e.At != nil && !e.At.Lexical && e.Text != nil && e.Text.Broken(e.At.Start, e.At.End)
}

// under reports whether an object depth levels below the top is declared
// under the object read from path: whether one of the objects being compiled
// above it was read from there.
func (t *target) under(depth int, path string) bool {
	return slices.ContainsFunc(t.begun[:depth], func(l *loaded) bool { return l.path == path })
}

// unit is one object between its passes.
type unit struct {
	t   *target
	src *loaded
	o   *compile.Object
	// depth is the object's level below the top object.
	depth int
	// datFiles are the files the object's FILE lines name, and children the
	// objects it links, in the order of its file numbers.
	datFiles []compile.NamedFile
	children []*Object
	// mark is where the compile stood when the object began, for an object
	// the cache keeps; nil for one it does not.
	mark *cacheMark
	// key is the object's key in the compile's Analysis; "" without one.
	key dce.Key

	// In a compile a Program runs: order is the object's place in the order
	// the compile began objects, which is the analysis compile's; pruned is
	// where the analysis compile stood when it loaded the object, nil for the
	// top object and in the emit compile; names are the files the object's
	// children are compiled for, in the analysis compile's order, and loads
	// how many have been loaded; dropped marks those of them the emit compile
	// does not compile.
	order   int
	pruned  *pendingMark
	names   []string
	loads   int
	dropped []bool
}

// begin makes the object of the text src and runs its first pass.
func (u *unit) begin(src *loaded) error {
	t := u.t
	var lines *linetable.Table
	if t.cfg.Lines {
		lines = &linetable.Table{}
	}
	o := &compile.Object{
		Text:    src.text,
		Symbols: symbols.NewTableSharing(&t.listFlag),
		Image:   compile.NewImage(max(t.cfg.EepromSize, objLimit), lines),
		Doc:     src.doc,
		LineOf:  src.lineOf,
		Options: compile.Options{DatOnly: t.cfg.DatOnly, Doc: t.cfg.Doc, Title: title(t.cfg.Top)},
	}
	if t.cfg.Forms {
		o.Image.RecordForms()
	}
	if t.cfg.Analysis != nil || t.cfg.Used != nil {
		u.key = dce.Key(cache.Key(t.keyInputs(src)))
	}
	if a := t.cfg.Analysis; a != nil {
		o.Record = a.Object(u.key, u.depth == 0, src.placeOf)
		o.Record.Keeps(src.text)
	}
	if t.errs != nil {
		o.Report = func(at *token.Error) bool { return t.errs.Add(compileError(src, at)) == nil }
	}
	if t.cfg.Used != nil {
		o.Used = compile.NewKept(t.cfg.Used, u.key)
		o.Interface = t.cfg.Interface
		if pr := t.cfg.prune; pr != nil {
			o.Interface = pr.interfaceOf(u.order)
		}
	}
	// The object's first long, which LinkChildren fills; an image holds at
	// least 128 KiB, so it has room for it.
	_ = o.Image.ReserveFirstLong()
	u.src, u.o = src, o
	if err := u.firstPass(); err != nil {
		return stageError(src, err)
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

// Children are the files the object's OBJ lines name, each once. In the emit
// compile of a Program they are the files the analysis compile compiled the
// object's children for, in its order, those the used set drops among them.
func (u *unit) Children() []decl {
	files := u.o.ObjFiles
	if pr := u.t.cfg.prune; pr != nil {
		files = pr.children(u, files)
	}
	out := make([]decl, len(files))
	for i, f := range files {
		out[i] = u.declOf(f)
	}
	return out
}

// declOf is the declaration of the child file name, as an OBJ line of the
// object's last first pass writes it. A name none of them writes has no place:
// the emit compile of a Program drops some the analysis compile found.
func (u *unit) declOf(name string) decl {
	d := decl{name: name}
	if i := slices.Index(u.o.ObjFiles, name); i >= 0 {
		d.parent, d.at = u.src, u.o.ObjFileAt[i]
	}
	return d
}

// Adopt takes the compiled children. OpenSpin loads and preprocesses an
// object with children again after them, and runs its first pass again
// (OpenSpin d1991aa CompileSpin.cpp:290-313), because its compiler state is
// one the children overwrite. Config.ReloadParents makes the walk do the
// same: the second load starts from the defines in force before the first, so
// the defines the children made are undone, and its text is the first load's.
// Its file and #includes are opened, and counted, again, and its messages are
// told again.
//
// Otherwise the object keeps its first pass, which the children have not
// touched, and the defines the children made are undone by the state the
// first load ended in. The children's files must then fit the buffer OpenSpin
// links them from.
//
// A child whose file was not found is nil among the children: the walk went
// on past it, and the second pass takes every member of it as there.
func (u *unit) Adopt(children []*Object) error {
	if len(children) == 0 {
		return nil
	}
	t := u.t
	if t.cfg.ReloadParents {
		t.state = u.src.in
		src, err := t.load(u.src.name, u.src.kind)
		if err != nil {
			return err
		}
		src.path = u.src.path
		if err := u.begin(src); err != nil {
			return err
		}
	} else {
		t.state = u.src.out
	}
	if pr := t.cfg.prune; pr != nil {
		var err error
		if children, err = pr.adopt(u, children); err != nil {
			return err
		}
	}
	total := 0
	for i, c := range children {
		if c == nil {
			continue
		}
		if total += len(c.Bytes); total > dataLimit {
			err := &Error{File: u.src.name, Msg: msgObjFilesBig}
			if i < len(u.o.ObjFiles) {
				return named(err, u.src, u.o.ObjFileAt[i])
			}
			return err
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
	o.ChildLines = make([][]linetable.Record, len(u.children))
	for i, c := range u.children {
		if c != nil {
			o.ChildLines[i] = c.Lines
		}
	}
	if t.keys != nil {
		keys := make([]dce.Key, len(u.children))
		interfaces := make([]objfile.Interface, len(u.children))
		for i, c := range u.children {
			if c != nil {
				keys[i], interfaces[i] = t.keys[c], c.File.Interface
			}
		}
		o.Record.Children(keys, interfaces)
	}
	if err := u.secondPass(u.childFiles()); err != nil {
		return nil, 0, err
	}
	if !t.cfg.SkipSizeCheck {
		need := uint32(stackHeader + len(o.File.Program) + o.File.VarSize + int(o.Clock.StackRequirement)<<2)
		if size := runtimeLimit(t.cfg.EepromSize, t.cfg.DatOnly); need > size {
			return nil, 0, overRuntimeLimit(name, (need-size)>>2)
		}
	}
	childFiles := make([]string, len(o.ObjFiles))
	for i, f := range o.ObjFiles {
		childFiles[i] = childFile(f)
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
		Lines:          o.Image.Lines(),
		Forms:          u.forms(),
	}
	if u.src.doc < len(t.docs) {
		obj.Activity = t.docs[u.src.doc].Activity
	}
	if t.keys != nil {
		t.keys[obj] = u.key
	}
	if t.cfg.Compiled != nil {
		t.cfg.Compiled(obj)
	}
	heapAt := t.heap.mark()
	held, ok := t.heap.store(name, obj)
	if !ok {
		return nil, 0, &Error{File: name, Msg: msgHeapOverflow}
	}
	t.level = u.depth - 1
	if t.trail != nil {
		t.trail.distilled += o.Distilled
	}
	// Once the compile holds an error, it stores nothing more in the cache: an
	// object compiled after a failed one is not kept for a later build.
	if u.mark != nil && !t.errs.Held() {
		if err := t.store(u.mark, obj, heapAt); err != nil {
			return nil, 0, err
		}
	}
	if u.pruned != nil {
		t.cfg.prune.keep(u.pruned.at, t.leftBehind(&u.pruned.mark, samePath), u.key)
	}
	if u.depth == 0 {
		obj.Report = report(o)
		return obj, o.Distilled, nil
	}
	return held, o.Distilled, nil
}

// Resume puts the compile back as the object's failed child would have left
// it had it compiled, for the walk to go on with the object's next child: the
// walk at the object's level, and the preprocessor's state the child's load
// ended in, without the defines of any object below the child. A child that
// failed before it began leaves the state of the sibling begun before it, or
// of none, which is the state in force.
func (u *unit) Resume() {
	t := u.t
	t.level = u.depth
	if child := u.depth + 1; child < len(t.begun) {
		t.state = t.begun[child].out
	}
}

// childFiles are the files the second pass links, one for each file the
// object's last first pass named. The children were compiled for the files
// its first load named; a second load whose text names more files than that
// links no file for each one more, which the second pass refuses as an
// invalid object file, where OpenSpin reads a heap entry that is not there.
func (u *unit) childFiles() [][]byte {
	files := make([][]byte, len(u.o.ObjFiles))
	for i := range files {
		if i < len(u.children) && u.children[i] != nil {
			files[i] = u.children[i].Bytes
		}
	}
	return files
}

// forms are the forms of the finished object's program: its own and its
// children's, and for the top object those of the clock and the stack it sets. A
// compile of DAT blocks alone keeps only the object's own DAT bytes, and
// the forms in them.
func (u *unit) forms() []langform.Key {
	own := u.o.Image.Forms()
	if u.t.cfg.DatOnly {
		return own.Within(compose.DatSpan(u.o.File.Program))
	}
	all := own.Keys()
	if u.depth == 0 {
		all = langform.Union(all, u.o.ClockForms())
	}
	for _, c := range u.children {
		if c != nil {
			all = langform.Union(all, c.Forms)
		}
	}
	return all
}

// secondPass runs the object's stages after its children are compiled, whose
// files are files.
//
// An object with a child whose file was not found, or whose OBJ line failed, or
// with a method whose body was not compiled, is compiled through its methods,
// which finds the errors of its own source, and goes no further: its program is
// not whole, and cannot be linked. It ends with errlist.ErrRecorded, the cause
// being reported already.
func (u *unit) secondPass(files [][]byte) error {
	o := u.o
	for i, c := range u.children {
		if c == nil {
			o.MarkAbsent(i)
		}
	}
	if err := o.AdoptChildren(files); err != nil {
		return stageError(u.src, err)
	}
	read := []func() *token.Error{
		func() *token.Error { return o.CompileCon(expr.SecondPass) },
		o.DeclareVars, o.CompileDat, o.CompileMethods,
	}
	link := []func() *token.Error{o.LinkChildren, o.Distill, o.Final}
	if !o.Options.DatOnly {
		link = append(link, o.DetermineClock, o.PrintObject, o.Document)
	}
	run := func(stages []func() *token.Error) error {
		for _, stage := range stages {
			if err := stage(); err != nil {
				return stageError(u.src, err)
			}
		}
		return nil
	}
	if err := run(read); err != nil {
		return err
	}
	if o.Unfinished() {
		return errlist.ErrRecorded
	}
	return run(link)
}

// loadDatFiles loads the files the object's FILE lines name, in the order
// first named, each searched for as OpenSpin searches and counted as an
// open. An empty file loads as no bytes. An error about a file is placed on
// the FILE line that names it.
func (u *unit) loadDatFiles() (map[string][]byte, error) {
	t := u.t
	data := make(map[string][]byte, len(u.datFiles))
	total := 0
	for _, f := range u.datFiles {
		name := f.Name
		file, _, found, err := t.open(source.Data, name)
		if err != nil {
			return nil, named(err, u.src, f.At)
		}
		var b []byte
		if found {
			b, err = t.cfg.Files.LoadBinary(file.Path)
		}
		if !found || err != nil {
			e := &Error{File: u.src.name, Msg: "Cannot find/open dat file: " + name + " ", Wording: "Cannot find " + name, Bare: true}
			if found {
				e.Wording = "Cannot read " + name
			}
			return nil, named(e, u.src, f.At)
		}
		t.noteRead(source.Data, file, b)
		if total += len(b); total > dataLimit {
			return nil, named(&Error{File: u.src.name, Msg: msgDatFilesBig}, u.src, f.At)
		}
		data[name] = b
	}
	return data, nil
}
