package compile

import (
	"errors"

	"github.com/ironsheep/PNut-Fusion/internal/cache"
	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/distill"
	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/objtree"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/layout"
	"github.com/ironsheep/PNut-Fusion/internal/p2/objfile"
	"github.com/ironsheep/PNut-Fusion/internal/p2/objlayout"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
	"github.com/ironsheep/PNut-Fusion/internal/source"
	"github.com/ironsheep/PNut-Fusion/internal/trace"
)

// objStackLimit is the levels of objects a program nests, the top object's
// among them.
const objStackLimit = 16

// built is a compiled object.
type built struct {
	// o is the compile of the object, nil for an object served from the cache.
	o *object
	// name is the name of the object's file.
	name string
	// file is the object file, which a parent links. Nil for a PASM object,
	// whose image is the program.
	file []byte
	// program is the bytes of the file's program part.
	program int
	// brk is the object's break sites, at their places in file. A PASM
	// object's are at their places in its image.
	brk []BrkSite
	// lines is the object's line table, at its places in file as brk is; nil
	// when the compile records none.
	lines []linetable.Record
	// forms are the forms the code in file was made of, the children's that
	// file holds among them; nil when the compile records none.
	forms []langform.Key
	// variant is what the object's compile recorded for the memory map, and
	// kids the records of the children the object declares.
	variant layout.Variant
	kids    []*layout.Node
	// key is the object's key in the compile's Analysis; "" without one.
	key dce.Key
	// iface is the interface of an object the used set drops, which is all of
	// it that is compiled: its constants and structures. It has no file.
	iface []objfile.Entry
	// partial is set for an object that ends past the errors it recorded with
	// no file to link, because a child of it has none: like an object the used
	// set drops, it has an interface and no program.
	partial bool
	// baud is the DOWNLOAD_BAUD the object's subtree set last, nil when it
	// set none.
	baud *uint32
}

// compileTree compiles the top object, whose tokens are toks, and the objects
// its OBJ blocks name, and returns it and the bytes the distillers removed
// from the images of all of them: PNut's total of the duplicate objects
// removed, which the listing reports. With the compile's collector, an object
// that fails is reported to it and the walk goes on with its siblings
// (objtree.Compile), and a tree whose objects finished past errors they
// recorded fails with errlist.ErrRecorded.
func (s *Session) compileTree(toks []token.Token) (*built, int, error) {
	top := ObjectSource{Source: s.opts.Source, Lex: func() ([]token.Token, error) {
		if s.opts.LexErrors != nil {
			return toks, s.opts.LexErrors
		}
		return toks, nil
	}}
	limits := objtree.Limits{Levels: objStackLimit, Errors: s.errs}
	b, removed, err := objtree.Compile[ObjectSource, objDecl, *built](treeTarget{s}, top, limits)
	if err == nil && s.errs.Held() {
		// Every object finished past the errors it recorded: the program they
		// make is not the one written, and no image is made of it.
		err = errlist.ErrRecorded
	}
	s.treeDone = err == nil
	return b, removed, err
}

// TreeCompiled reports whether the compile got as far as finishing the top
// object and every object below it. What comes after, the program's image,
// can still fail.
func (s *Session) TreeCompiled() bool { return s.treeDone }

// treeTarget is the P2 compile of the objects of a tree. Each object is
// compiled by a state of its own, and returns what it made; what a parent
// takes of its children is the files they return. PNut compiles an object's
// first pass again after its children, to the same result; one pass here
// takes its place.
type treeTarget struct{ s *Session }

// Load loads the file an OBJ declaration names, from the registry the
// includes are loaded from, and notes the preprocessor symbols it exported.
func (t treeTarget) Load(d objDecl) (ObjectSource, error) {
	if d.absent {
		// The declaration's file was not found, and is reported already.
		return ObjectSource{}, nil
	}
	if tr := t.s.opts.Trace; tr.On(trace.Outline) {
		tr.Printf(trace.Outline, "loading object file %s", d.spec)
	}
	src, err := t.s.opts.Objects.Load(d.spec)
	if err != nil {
		if _, ok := errors.AsType[*Error](err); ok || errors.Is(err, ErrReported) {
			return ObjectSource{}, err
		}
		// The loader could not read or write something it needed, which is no
		// fault of a line of the declaring object: it is reported where PNut
		// is, at the end of the last object compiled.
		return ObjectSource{}, &Error{Msg: err.Error(), Pos: t.s.parserAt}
	}
	t.s.exported = append(t.s.exported, src.Exports...)
	return src, nil
}

// TooDeep is the error of a declaration past the levels objects nest to, at
// the end of the last object compiled, whichever declaration it is.
func (t treeTarget) TooDeep(objDecl) error {
	return &Error{Msg: string(errtext.ObjectNesting), Pos: t.s.parserAt}
}

// Begin is the first part of an object's compile, before its children's: the
// CON blocks' first passes, the OBJ declarations, and the FILE names. d
// carries the constants the parent sets for the object.
func (t treeTarget) Begin(src ObjectSource, d objDecl, depth int) (objtree.Unit[objDecl, *built], error) {
	if d.absent {
		return absentUnit{}, nil
	}
	s := t.s
	baudSets := s.baudSets
	var mark *cacheMark
	if depth > 0 && s.opts.Cache != nil && s.opts.Analysis == nil && s.opts.Used == nil {
		s.noteReads(src)
		hit, m, err := s.cacheLookup(src, d, depth)
		if err != nil {
			return nil, err
		}
		if hit != nil {
			return hit, nil
		}
		mark = m
	}
	var key dce.Key
	if s.opts.Analysis != nil || s.opts.Used != nil || s.prune != nil {
		key = dce.Key(cache.Key(s.keyInputs(src, d)))
	}
	var pruned *subtreeMark
	var order int
	if s.prune != nil && depth > 0 {
		var err error
		if pruned, order, err = s.beginPruned(objectName(src), depth, key); err != nil {
			return nil, err
		}
	}
	toks, err := src.Lex()
	if err != nil {
		if err = s.lexical(toks, err); err != nil {
			return nil, err
		}
	}
	o, err := newObject(s, toks)
	if err != nil {
		return nil, err
	}
	o.overrides = d.overrides
	o.source = src.Source
	if s.opts.Lines {
		s.lineSources = append(s.lineSources, src.Source)
	}
	if o.name = src.Name; o.name == "" && src.Source != nil {
		o.name = src.Source.Base
	}
	o.interfaceOnly = d.dropped
	if a := s.opts.Analysis; a != nil {
		o.rec = newRecorder(a, key, o.name)
		o.rec.keeps(src.Source, toks)
	}
	if !o.interfaceOnly && s.opts.Used != nil {
		o.kept = newKept(s.opts.Used, key)
	}
	o.determinePasmMode()
	if err := o.conFirst(); err != nil {
		return nil, o.cur.at(err)
	}
	decls, err := o.objBlocksID()
	if err != nil {
		return nil, o.cur.at(err)
	}
	if !o.interfaceOnly {
		if err := o.preloadFiles(); err != nil {
			return nil, err
		}
	}
	s.parserAt = o.eofPos()
	if tr := s.opts.Trace; tr.On(trace.Outline) {
		tr.Printf(trace.Outline, "object %s at depth %d declares %d child objects", o.name, depth, len(decls))
	}
	if tr := s.opts.Trace; tr.On(trace.Parser) {
		kind := "Spin object"
		if o.pasmMode {
			kind = "PASM-only object"
		}
		tr.Printf(trace.Parser, "%s: %s of %d tokens, %d OBJ declarations", o.name, kind, len(toks), len(decls))
	}
	if o.pasmMode && depth > 0 {
		return nil, o.atEOF(errtext.PasmObject(src.Name))
	}
	return &objUnit{o: o, decls: decls, top: depth == 0, mark: mark, doc: src.Source, pruned: pruned, order: order,
		baudSets: baudSets}, nil
}

// lexical reports the lexical errors a lexing that went on past them found in
// toks, in source order, and returns the error the compile ends with: nil to go
// on with the tokens, with each element in error a Broken term. A lexing that
// ended at an error that swallows the rest of the text ends the compile there,
// since nothing after it can be told. Any other error is returned as it is.
func (s *Session) lexical(toks []token.Token, err error) error {
	lex, ok := errors.AsType[*token.Errors](err)
	if !ok || s.errs == nil {
		return err
	}
	if s.broken == nil {
		s.broken = make(map[token.Pos]struct{})
	}
	for _, t := range toks {
		if t.Broken {
			s.broken[t.Pos] = struct{}{}
		}
	}
	for i, e := range lex.List {
		if lex.Barrier && i == len(lex.List)-1 {
			return s.errs.Stop(e)
		}
		if end := s.errs.Add(e); end != nil {
			return end
		}
	}
	return nil
}

// limit is err, the error of a limit the program goes past, unless the compile
// holds an error already: the program a limit measures is then not the one the
// source says, so the limit is not reported, and the part of the compile that
// met it ends with errlist.ErrRecorded.
func (s *Session) limit(err error) error {
	if err != nil && s.errs.Held() {
		return errlist.ErrRecorded
	}
	return err
}

// atBrokenTerm reports whether err is found at a Broken term: the lexical
// error recorded for the element, seen again by the compile of its holder.
func (s *Session) atBrokenTerm(err error) bool {
	e, ok := errors.AsType[*Error](err)
	if !ok {
		return false
	}
	_, broken := s.broken[e.Pos]
	return broken
}

// absentUnit is the object of a declaration whose file was not found: it has
// no children and compiles to nothing, so that its parent goes on with the
// other objects it declares.
type absentUnit struct{}

func (absentUnit) Children() []objDecl          { return nil }
func (absentUnit) Adopt([]*built) error         { return nil }
func (absentUnit) Finish() (*built, int, error) { return &built{}, 0, nil }

// objUnit is an object between its passes.
type objUnit struct {
	o     *object
	decls []objDecl
	// children are the object files of the declared children, read.
	children []objfile.File
	// sites are the break sites of each of the children, at their places in
	// the child's file, and lines their line tables, placed likewise.
	sites [][]BrkSite
	lines [][]linetable.Record
	// forms are the forms of all the children linked.
	forms []langform.Key
	// kids are the memory-map records of the children, with the declarations
	// that made them.
	kids []*layout.Node
	// top is set for the program's top object.
	top bool
	// mark is where the compile of the object stands when it began, for an
	// object the cache will keep; nil for one it will not. doc is the object's
	// preprocessed source.
	mark *cacheMark
	doc  *source.Document
	// pruned is where the compile stood when the object began, in a compile
	// a Program runs, and order the object's place in the order the compile
	// began objects; nil for the top object and in any other compile.
	pruned *subtreeMark
	order  int
	// baudSets is the count of DOWNLOAD_BAUD settings when the object began.
	baudSets int
}

// leftBaud is the DOWNLOAD_BAUD the object's subtree set last, nil when it set
// none.
func (u *objUnit) leftBaud() *uint32 {
	if u.o.s.baudSets == u.baudSets {
		return nil
	}
	v := u.o.s.downloadBaud
	return &v
}

// finishPruned ends the object's subtree in a compile a Program runs.
func (u *objUnit) finishPruned() error {
	if u.pruned == nil {
		return nil
	}
	return u.o.s.finishPruned(u.pruned, u.order)
}

// Children returns the declarations of the object's OBJ blocks.
func (u *objUnit) Children() []objDecl { return u.decls }

// Adopt takes the compiled children: a copy of each must fit the buffer PNut
// keeps them in, and the object's FILE data then loads into the buffer for it,
// after them. The interfaces of the children are then entered in the
// object's names.
func (u *objUnit) Adopt(children []*built) error {
	o := u.o
	o.s.parserAt = o.eofPos()
	files := make([][]byte, len(children))
	u.sites = make([][]BrkSite, len(children))
	u.lines = make([][]linetable.Record, len(children))
	offset := 0
	for i, c := range children {
		if u.decls[i].dropped || u.decls[i].absent || c.partial {
			continue
		}
		files[i] = c.file
		u.sites[i] = c.brk
		u.lines[i] = c.lines
		u.forms = langform.Union(u.forms, c.forms)
		if err := o.s.copies.ensureFits("GlbObjData", offset, len(c.file)); err != nil {
			return o.s.limit(o.atEOF(err))
		}
		offset += len(c.file)
	}
	if !o.interfaceOnly {
		if err := o.loadFiles(); err != nil {
			return o.atEOF(err)
		}
	}
	var err error
	u.children, err = o.importChildren(u.decls, files, children)
	if err != nil {
		return err
	}
	u.kids = make([]*layout.Node, 0, len(children))
	for i, c := range children {
		if !u.decls[i].dropped && !u.decls[i].absent && !c.partial {
			u.kids = append(u.kids, u.decls[i].node(i, c))
		}
	}
	o.rec.declareInstances(u.decls, children, u.children)
	return nil
}

// Finish is the second part of the object's compile: the last of its CON
// blocks, and VAR, DAT and the methods, then the link of its children and the
// image. It returns the object and the bytes its own distilling removed, and
// deposits the object file where the object's parents find it.
func (u *objUnit) Finish() (*built, int, error) {
	o := u.o
	if err := o.conLast(); err != nil {
		return nil, 0, err
	}
	if o.interfaceOnly {
		o.s.parserAt = o.eofPos()
		if err := u.finishPruned(); err != nil {
			return nil, 0, err
		}
		return &built{o: o, name: o.name, iface: o.interfaceEntries(), baud: u.leftBaud()}, 0, nil
	}
	if u.top {
		o.noteSettings()
	}
	if o.pasmMode {
		if err := o.compileDat(); err != nil {
			return nil, 0, err
		}
		o.rec.readsDone()
		if err := o.collapseDebug(u.top); err != nil {
			return nil, 0, o.s.limit(o.atEOF(err))
		}
		if tr := o.s.opts.Trace; tr.On(trace.Compile) {
			tr.Printf(trace.Compile, "%s: PASM-only object, image of %d bytes", o.name, o.image.offset())
		}
		if tr := o.s.opts.Trace; tr.On(trace.Distiller) {
			tr.Printf(trace.Distiller, "%s: PASM-only object, nothing to distill", o.name)
		}
		return &built{o: o, name: o.name, brk: o.image.sites, lines: o.image.lineRecords(),
			forms: o.image.forms.Keys(), variant: o.variant(), baud: u.leftBaud()}, 0, nil
	}
	if err := o.varBlocks(); err != nil {
		if errors.Is(err, errtext.VarSpace) || errors.Is(err, errtext.VarSpaceCount) || errors.Is(err, errtext.VarSpaceAlign) {
			if err = o.s.limit(err); errors.Is(err, errlist.ErrRecorded) {
				return nil, 0, err
			}
		}
		return nil, 0, o.cur.at(err)
	}
	b, removed, err := o.compileSpin(u.children, u.sites, u.lines, u.top)
	if err != nil {
		return nil, 0, err
	}
	b.forms = langform.Union(b.forms, u.forms)
	b.variant, b.kids, b.name, b.key, b.baud = o.variant(), u.kids, o.name, o.rec.objectKey(), u.leftBaud()
	if tr := o.s.opts.Trace; tr.On(trace.Compile) {
		tr.Printf(trace.Compile, "%s: object file of %d bytes, program %d bytes, variables %d bytes",
			o.name, len(b.file), b.program, o.varSize)
	}
	o.s.removedTotal += removed
	o.s.parserAt = o.eofPos()
	if err := u.finishPruned(); err != nil {
		return nil, 0, err
	}
	// Once the compile holds an error, it stores nothing more in the cache: an
	// object compiled after a failed one is not kept for a later build.
	if u.mark != nil && !o.s.errs.Held() {
		if err := u.store(b); err != nil {
			return nil, 0, err
		}
	}
	if err := o.s.children.deposit(b.file); err != nil {
		return nil, 0, o.s.limit(o.atEOF(err))
	}
	return b, removed, nil
}

// eofPos is the position of the end of the object's file.
func (o *object) eofPos() token.Pos { return o.cur.toks[len(o.cur.toks)-1].Pos }

// atEOF gives err the position of the end of the object's file, where PNut
// has its source position when it finds an error between its passes.
func (o *object) atEOF(err error) error {
	var e *Error
	if errors.As(err, &e) {
		return err
	}
	return &Error{Msg: err.Error(), Pos: o.eofPos()}
}

// compileSpin compiles an object with methods: the method table, the DAT
// blocks after it, the methods, the children's programs after them, and the
// image's header and interface.
// It also returns the bytes its distilling removed from the image.
func (o *object) compileSpin(children []objfile.File, sites [][]BrkSite, lines [][]linetable.Record, top bool) (*built, int, error) {
	o.memo.clear()
	if err := o.methodTable(); err != nil {
		return nil, 0, o.cur.at(err)
	}
	if top {
		o.rec.setRoot(o.pubs[0].name)
	}
	if err := o.compileDat(); err != nil {
		return nil, 0, err
	}
	if err := o.compileMethods(); err != nil {
		return nil, 0, o.cur.at(err)
	}
	o.rec.readsDone()
	if o.gone.unlinked {
		// A child with no program leaves nothing to link in its place. The
		// object ends here, with its interface, which is what its parent needs
		// of it.
		return &built{o: o, partial: true, iface: o.interfaceEntries()}, 0, nil
	}
	// What comes next is the limits of the program's size: its image, its
	// variables' space, the DEBUG data. A compile that holds an error does not
	// report them, since the program they measure is not complete.
	forms := o.image.forms.Keys() // the object's own code ends here
	if err := o.linkChildren(children, sites, lines); err != nil {
		return nil, 0, o.s.limit(err)
	}
	removed, err := o.distill()
	if err != nil {
		return nil, 0, o.s.limit(o.atEOF(err))
	}
	if err := o.collapseDebug(top); err != nil {
		return nil, 0, o.s.limit(o.atEOF(err))
	}
	file, program, err := o.compileFinal()
	if err != nil {
		return nil, 0, o.s.limit(o.atEOF(err))
	}
	return &built{o: o, file: file, program: program, brk: o.image.sites, lines: o.image.lineRecords(), forms: forms}, removed, nil
}

// importChildren reads the object files of the declared children, enters
// what each names in the object's own names, and returns the files read. A
// child's constant, structure or method is the object's own name for it
// under the child's id. A structure becomes one of the object's own, with
// an id after the ones before it. A declaration the used set drops has no
// file: its child's interface is entered as the child compiled it.
func (o *object) importChildren(decls []objDecl, files [][]byte, children []*built) ([]objfile.File, error) {
	out := make([]objfile.File, len(decls))
	for id, d := range decls {
		invalid := &Error{Msg: string(errtext.InvalidObjectImage(jsstr.Base(d.spec, ""))), Pos: d.pos}
		if d.absent {
			// A child with no file has no interface: every member is there.
			continue
		}
		if c := children[id].o; c != nil {
			// A member whose definition in the child failed is there too.
			for name := range c.gone.failed {
				o.memberGone(id, name)
			}
		}
		if d.dropped || children[id].partial {
			if children[id].partial {
				o.gone.unlinked = true
			}
			if err := o.importEntries(id, children[id].iface, 0, invalid); err != nil {
				return nil, err
			}
			continue
		}
		f, err := objfile.Parse(files[id])
		if unknown, ok := errors.AsType[*objfile.UnknownKindError](err); ok {
			return nil, &Error{Msg: string(errtext.UnknownInterfaceType(unknown.Kind, jsstr.Base(d.spec, ""))), Pos: d.pos}
		} else if err != nil {
			return nil, invalid
		}
		tables, err := objlayout.Read(f.Program, 0)
		if err != nil {
			return nil, invalid
		}
		if err := o.importEntries(id, f.Interface, tables.Subs*2, invalid); err != nil {
			return nil, err
		}
		out[id] = f
	}
	return out, nil
}

// importEntries enters the interface entries of the child declared as id as
// the object's own names, the PUB methods numbered from method on.
func (o *object) importEntries(id int, entries []objfile.Entry, method int, invalid error) error {
	for _, e := range entries {
		switch e.Kind {
		case objfile.ConInt, objfile.ConFloat:
			typ := spin2.TypeObjConInt
			if e.Kind == objfile.ConFloat {
				typ = spin2.TypeObjConFloat
			}
			o.main.Add(e.Name, id, symbol{Type: typ, Value: e.Value})
		case objfile.ConStruct:
			if len(o.structRecords) >= maxStructures {
				return o.atLineOne(errtext.StructImportLimit)
			}
			rec, ok := parseStructRecord(e.Record)
			if !ok {
				return invalid
			}
			if err := o.structEnter(len(e.Record)); err != nil {
				return o.atEOF(err)
			}
			o.main.Add(e.Name, id, symbol{Type: spin2.TypeObjConStruct, Value: o.addStruct(rec)})
		case objfile.Pub:
			if e.Params > methodParamsLimit || e.Results > methodResultsLimit {
				return invalid
			}
			o.main.Add(e.Name, id, symbol{
				Type:  spin2.TypeObjPub,
				Value: uint32(e.Params)<<24 | uint32(e.Results)<<20 | uint32(method),
			})
			method++
		}
	}
	return nil
}

// atLineOne gives err the first line of the object's file, where PNut
// reports an error it finds with its source position cleared.
func (o *object) atLineOne(err error) error {
	return &Error{Msg: err.Error(), Pos: token.Pos{File: o.cur.toks[0].Pos.File, Line: 1}}
}

// linkChildren appends the programs of the declared children to the object's
// image, each at a long, and fills the object's table of child instances: for
// each instance, the offset of its child's program and the offset of its
// variables, which follow the object's own, each instance after the one before.
//
// A child's break sites go with its program: a site that lies in the program,
// which the file's 8-byte header comes before, is listed at its place in the
// object's image. So do the records of its line table, by the same move.
func (o *object) linkChildren(children []objfile.File, sites [][]BrkSite, lines [][]linetable.Record) error {
	o.image.beginOther(linetable.Fill)
	for o.image.offset()&3 != 0 {
		o.image.put(0)
	}
	o.image.endLine()
	at := make([]int, len(children))
	for i, f := range children {
		if f.Program == nil {
			// The declaration is dropped: it has no instance to link.
			continue
		}
		at[i] = o.image.offset()
		if err := imageFull(at[i] + len(f.Program)); err != nil {
			return o.atEOF(err)
		}
		o.image.putAll(f.Program)
		for _, s := range sites[i] {
			if rel := s.Offset - objfile.HeaderSize; rel >= 0 && rel < len(f.Program) {
				s.Offset = at[i] + rel
				o.image.addBrk(s)
			}
		}
		if o.image.lines != nil {
			o.image.lines.Place(lines[i], []distill.Move{{From: objfile.HeaderSize, To: at[i], Size: len(f.Program)}})
		}
	}
	for k := range o.instances {
		entry := k * 8
		file := int(o.image.readLong(entry))
		o.image.replaceLong(entry, uint32(at[file]))
		o.image.replaceLong(entry+4, uint32(o.varSize))
		if o.varSize += int(children[file].VarSize); o.varSize > objSizeLimit {
			return o.atEOF(errtext.ObjectVarSpace)
		}
	}
	return nil
}

// distill removes the duplicate objects from the object's image, and
// returns the bytes that took out. The break sites and the line records move
// with the bytes they are in; those of an object removed go with it.
func (o *object) distill() (int, error) {
	before := o.image.bytes()
	img, moves, err := distill.Distill(objlayout.Layout{}, before, distill.Options{})
	if err != nil {
		return 0, err
	}
	var sites []BrkSite
	for _, s := range o.image.sites {
		for _, m := range moves {
			if s.Offset >= m.From && s.Offset < m.From+m.Size {
				s.Offset += m.To - m.From
				sites = append(sites, s)
				break
			}
		}
	}
	lines := o.image.lines
	if lines != nil {
		lines.Move(moves)
	}
	o.image = objImage{lines: lines}
	o.image.putAll(img)
	o.image.sites = sites
	if tr := o.s.opts.Trace; tr.On(trace.Distiller) {
		tr.Printf(trace.Distiller, "%s: image of %d bytes distilled to %d bytes, %d bytes removed",
			o.name, len(before), len(img), len(before)-len(img))
	}
	return len(before) - len(img), nil
}

// compileFinal ends a Spin object's image: a checksum byte and the
// interface follow the code, and the variable size and the code size are
// put before it. It returns the object file and the size of the program,
// which the listing shows.
func (o *object) compileFinal() ([]byte, int, error) {
	o.image.beginOther(linetable.Fill)
	for o.image.offset()&3 != 0 {
		o.image.put(0)
	}
	o.image.endLine()
	f := objfile.File{
		VarSize:   uint32(o.varSize),
		Program:   o.image.bytes(),
		Interface: o.interfaceEntries(),
	}
	file := f.Encode()
	if err := imageFull(len(file)); err != nil {
		return nil, 0, err
	}
	sites, lines := o.image.sites, o.image.lines
	o.image = objImage{lines: lines}
	o.image.putAll(file)
	o.image.sites = sites
	o.image.shiftBrk(objfile.HeaderSize)
	if lines != nil {
		lines.Shift(objfile.HeaderSize)
	}
	return file, len(f.Program), nil
}

// interfaceEntries is the object's interface as its file holds it: the
// constants and structures the CON blocks defined, then the PUB methods.
func (o *object) interfaceEntries() []objfile.Entry {
	out := make([]objfile.Entry, 0, len(o.exports)+len(o.pubs))
	for _, e := range o.exports {
		entry := objfile.Entry{Kind: objfile.ConInt, Name: e.name, Value: e.value}
		switch {
		case e.record != nil:
			entry.Kind, entry.Record = objfile.ConStruct, e.record
		case e.float:
			entry.Kind = objfile.ConFloat
		}
		out = append(out, entry)
	}
	for _, p := range o.pubs {
		out = append(out, objfile.Entry{Kind: objfile.Pub, Name: p.name, Params: p.params, Results: p.results})
	}
	return out
}
