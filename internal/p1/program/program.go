// Package program compiles a P1 program: the tree of objects its top file
// declares, each object compiled by internal/p1/compile and walked by
// internal/objtree, and the image the program is loaded as, which
// internal/p1/compose makes.
//
// The walk is OpenSpin's (OpenSpin d1991aa CompileSpin.cpp:207-386). Each
// object is loaded and preprocessed, checked against the objects it is
// declared under for a circular reference, and compiled to the end of its
// first pass; then each child it names is compiled the same way, depth
// first, in the order the object first names it; then the object is taken
// through its second pass, which links the children's files. OpenSpin loads,
// preprocesses and takes an object with children through its first pass again
// before its second pass; that is done under Config.ReloadParents, and
// otherwise the object keeps its first pass. A child named by two
// parents is compiled for each, but the heap of compiled objects keeps the
// first compile of each file name, which every parent links. The objects a
// run opens, the top file, the children, the files their #includes and FILE
// lines name, and, under ReloadParents, the file of each object with
// children again, after them, are counted against OpenSpin's limit of 2048.
//
// An object can be taken as its interface only: its parent names it, and
// its OBJ symbol gives the constants an interface supplied for it, but it is
// not loaded or compiled, and it has no file number, no entry in the object
// table, no variables and no bytes in the image. A compile that removes
// unused code takes its dropped objects so (Config.Used).
package program

import (
	"slices"
	"strings"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/cache"
	"github.com/ironsheep/PNut-Fusion/internal/distill"
	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/objtree"
	"github.com/ironsheep/PNut-Fusion/internal/p1/clock"
	"github.com/ironsheep/PNut-Fusion/internal/p1/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/compose"
	"github.com/ironsheep/PNut-Fusion/internal/p1/listing"
	"github.com/ironsheep/PNut-Fusion/internal/p1/objfile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// Files is the file system a compile reads. source.Tree is one.
type Files interface {
	preproc.FS
	// Resolve returns the absolute path of a name.
	Resolve(name string) string
	// ReplayAll tells the compile's record of the files it reads, if it has
	// one, of the reads an object served from the object cache stands for.
	ReplayAll(reads []source.Reading) error
}

// DefaultEepromSize is the EEPROM size of a compile that gives none.
const DefaultEepromSize = 32768

// objLimit is the least the image of an object may hold, whatever the EEPROM
// size (OpenSpin d1991aa CompileSpin.cpp:640).
const objLimit = 0x20000

// Config is what a compile of a program reads and the settings it follows.
type Config struct {
	// Top is the name of the top file, as the command line gives it.
	Top string
	// Files is the file system the compile reads.
	Files Files
	// Includes are the folders the files of the compile are searched in after
	// the working folder, in OpenSpin's order: each -I and -L folder as given,
	// then the folder of the top file's name, when it has one.
	Includes []string
	// Defines are the names the command line defines, in force when the top
	// file's preprocess begins.
	Defines preproc.Defs
	// Preprocess are the rules of the preprocessor.
	Preprocess preproc.Options
	// EepromSize is the size of the EEPROM, which is also the most memory an
	// object and its stack may take at run time: DefaultEepromSize unless the
	// command line gives another. It is taken as given, 0 included.
	EepromSize int
	// DatOnly compiles the objects' DAT blocks alone.
	DatOnly bool
	// Doc builds the documentation of each object, which can fail an object as
	// its listing can. It has no effect on a compile of DAT blocks alone.
	Doc bool
	// NoPreprocess compiles each file's text as written, with no
	// preprocessor, read as OpenSpin reads a file under its -p
	// (token.FromFile).
	NoPreprocess bool
	// ReloadParents makes an object with children load and preprocess its file
	// again after them, and run its first pass again, as OpenSpin does: the
	// preprocessor's messages of the object and its #includes are told twice,
	// and each of its files is opened, and counted against the most a compile
	// may open, twice. Without it the object keeps its first load, and every
	// file is opened once.
	ReloadParents bool
	// Reached, when set, is told of each child file as the walk reaches it,
	// before its depth is checked or its file loaded: its level below the top
	// object, 1 for the top's own children, and its name as OpenSpin names it
	// (Error.File). A file named by two objects is reached for each. OpenSpin
	// prints its object tree from these.
	Reached func(level int, file string)
	// Preprocessed, when set, is given each file the walk loads, as the path it
	// was read from and its text after the preprocessor: the merged text of the
	// file and its #includes as a source file (preproc.Result.Source), or the
	// file's own bytes under NoPreprocess. Under ReloadParents a file loaded
	// twice is given twice, the second time being the text the compile goes on
	// with.
	Preprocessed func(path string, text []byte)
	// Compiled, when set, is given each object as its compile ends, in the order
	// the compiles end, children before their parent. A file the walk compiles
	// for each parent that names it is given for each, though the heap keeps the
	// first compile: here is each compile's own object.
	Compiled func(*Object)
	// SkipSizeCheck leaves out the check that each object fits the runtime
	// memory, as the analysis compile of a removal (Program) does: the emit
	// compile checks it, when the unused code is out.
	SkipSizeCheck bool
	// Lines records the line table of each object's image, and of the
	// program's (Result.Lines). It changes no byte of what the compile makes.
	// An object served from the object cache has no line table, and the files
	// of the objects below it are not among the documents of the compile.
	Lines bool
	// Forms records the forms of the language the compile emits (Result.Forms).
	// It changes no byte of what the compile makes. Every object compiles, and
	// is kept in the object cache, but none is served from it, as an entry
	// holds no forms.
	Forms bool
	// Cache, when set, keeps each object the compile finishes below the top in
	// the object cache, and serves an object from it, with the objects below
	// it, where it finds the object unchanged (cache.go). A compile of DAT
	// blocks alone, and the compiles of a removal of unused code (Analysis,
	// Used and SkipSizeCheck), use no cache.
	Cache *CacheOptions
	// Analysis, when set, is given what each object declares and what its
	// code names, for dead-code removal. An object's key there is its object
	// cache key, made without a store (cache.Key), so it names no folder
	// relative to a cache's; the program's root is the top object's first
	// PUB. A compile with an Analysis uses no cache, and makes the same bytes
	// as one without.
	Analysis *compile.Analysis
	// Used, when set, is the used set the compile applies, as the analysis of a
	// compile of the same program, made with Analysis, decided it (*dce.Result
	// is one): only the methods and variables it keeps are compiled, a DAT
	// region it removes emits nothing and defines no label, and an OBJ line it
	// removes takes its child as its interface only, which Interface gives. The
	// two compiles must read the same objects, so they are given the same
	// settings but for Analysis and Used. A compile with a used set uses no
	// cache. It is not given together with Analysis.
	Used compile.UsedSet
	// Interface returns, for the file an OBJ line names, as written, the
	// interface of the object it names, as the compile that analysed made it,
	// for an OBJ line Used removes.
	Interface func(file string) (objfile.Interface, bool)
	// Errors, when set, lets the compile go on past an error in a child
	// object and report the errors it finds, up to the Policy's limit
	// (package errlist). Without it, as with a limit of 1, the compile ends at
	// its first error and returns it as it is.
	Errors *errlist.Policy

	// prune is set for a compile a Program runs: what the analysis compile
	// records of each object's children, and the emit compile replays.
	prune *pruning
	// errs, when set, is the collector the compile reports its errors to, in
	// place of one made from Errors: the analysis compile's, which reports the
	// keep markers after the compile.
	errs *errlist.Collector
}

// CacheOptions are what a compile is given to use the object cache.
type CacheOptions struct {
	Store *cache.Store
	// Version is the compiler's version, which is part of every key.
	Version string
	// Now is the time the entries are stamped with in their notes.
	Now time.Time
	// NoServe makes the compile serve no object from the cache. Every object
	// compiles, and is kept.
	NoServe bool
}

// caches reports whether the compile uses the object cache.
func (cfg *Config) caches() bool {
	return cfg.Cache != nil && !cfg.DatOnly && !cfg.SkipSizeCheck && cfg.Analysis == nil && cfg.Used == nil
}

// Object is a compiled object: what a parent links of it, and what the
// stages after the compile read.
type Object struct {
	// Name is the name of the object's file, as OpenSpin names it (Error.File).
	Name string
	// Path is the path of the file the walk recorded, which tells two objects
	// apart for the circular reference check.
	Path string
	// Key is the object's compile key.
	Key Key
	// File is the object's file, and Bytes its encoding, which is what the
	// object's parents link.
	File  objfile.File
	Bytes []byte
	// Children are the objects the object links, in the order of its file
	// numbers: each the heap's object of the file named.
	Children []*Object
	// ChildFiles are the names of the files its OBJ lines name, in the order of
	// its file numbers, as OpenSpin prints them in its tree: as written, with
	// ".spin" added when the name has none. A file named in another letter case
	// than the heap's first object of it has the name its line gave here, and
	// the first's in Children.
	ChildFiles []string
	// Methods, FirstPubParams and Edges are the object's methods, the
	// parameter count of its first PUB, and the calls its methods make.
	Methods        []compile.Method
	FirstPubParams int
	Edges          []compile.Edge
	// Names are the declarations, labels and variables of the object, by the
	// names its source gives them.
	Names compile.Names
	// Dropped are the files the object's OBJ lines name that the compile took
	// as interfaces only (Config.Used), as written, one for each such line.
	Dropped []string
	// Clock is the clock and stack the object's constants set.
	Clock clock.Result
	// Distilled is the bytes distilling removed from the object's own image.
	Distilled int
	// Report is the text OpenSpin prints of the object on request. Only the top
	// object of a compile has one.
	Report *Report
	// Lines is the line table of the object's program, File.Program, at its
	// offsets there, the programs of its children among them; nil unless the
	// compile records line tables (Config.Lines).
	Lines []linetable.Record
	// Forms are the forms of the language the code of the object's program was
	// made of, its children's among them, for a compile that records them
	// (Config.Forms); nil otherwise.
	Forms []langform.Key
	// Activity is what the preprocessor decided about the lines of the
	// object's own file, for a compile that records line tables; without them
	// every line is taken as active.
	Activity source.Activity
}

// Report is the text OpenSpin prints of an object on request, each as the
// compile built it: the listing, the documentation and the records of the
// symbol dump.
type Report struct {
	// Listing is the listing, and Documentation the documentation, which is nil
	// unless Config.Doc was set. Their Lines are what OpenSpin prints.
	Listing, Documentation *listing.Buffer
	// Info is the records the symbol dump is read from.
	Info *listing.InfoLog
	// Symbols are the symbols the object added, to either scope, in the order
	// it added them: the symbols of Listing's lines, as records.
	Symbols []symbols.Entry
}

// report returns the report of the object o, which has compiled.
func report(o *compile.Object) *Report {
	return &Report{Listing: o.Symbols.List(), Documentation: o.Documentation, Info: &o.Info, Symbols: o.Symbols.Added()}
}

// title is the name the documentation of a compile of the top file top gives
// each object: the file's name up to its first ".spin" (OpenSpin d1991aa
// CompileSpin.cpp:644-649).
func title(top string) string {
	if i := strings.Index(top, ".spin"); i >= 0 {
		return top[:i]
	}
	return top
}

// Result is a compiled program. A compile that found any error, however many
// it reports, fills Opened, Messages and State alone: no Top and no Image.
type Result struct {
	// Top is the compile of the top object.
	Top *Object
	// Distilled is the bytes distilling removed from the images of every
	// object compiled.
	Distilled int
	// Image is the program's RAM image, or, for a compile of DAT blocks
	// alone, the bytes of the top object's DAT blocks (compose.Dat).
	Image []byte
	// Opened is every file the compile opened, in order, found or not.
	Opened []string
	// Messages are the messages of the preprocessor, in the order it gave
	// them.
	Messages []preproc.Message
	// State is the preprocessor's state when the compile ended, whether or not
	// it failed.
	State preproc.State
	// Lines is the line table of Image, for a compile that records one
	// (Config.Lines); nil otherwise.
	Lines *Lines
	// Forms are the forms of the language Image was made of, each once and in
	// order, for a compile that records them (Config.Forms); nil otherwise. A
	// compile of DAT blocks alone has those of the top object's DAT blocks.
	Forms []langform.Key
}

// Lines is the line table of a program's image: the source line, or other
// kind, each run of the image's code came from, at its offset in the code.
type Lines struct {
	Records []linetable.Record
	// Code is the bytes the records' offsets are in, and HubBase the hub
	// address the image holds Code's first byte at: the top object's program,
	// after the image's header, or, for a compile of DAT blocks alone, the
	// image itself, from 0.
	Code    []byte
	HubBase int
	// Tables is set when Code is the top object's program, which starts with
	// the tables objlayout reads; it is clear for a compile of DAT blocks
	// alone.
	Tables bool
	// Sources are the files the compile read, the objects' and their
	// #includes', each a document whose lines are the file's own, as read,
	// numbered from 1. The records' files are their IDs. An object compiled
	// twice, as one with children is under ReloadParents, was read twice: the
	// records name the documents of the reads its program was compiled from.
	Sources []*source.Document
}

// Compile compiles the program whose top file cfg names. The error is an
// *Error, source.ErrTooManyFiles for the open past OpenSpin's limit, which
// OpenSpin reports as "Too many files!", or ErrStopped. A compile given
// Config.Errors goes on past an error in a child object, and returns the
// errors it found as an *errlist.List; an error that ends it and is not an
// *Error is the List's End, or, with no error before it, returned as it is.
//
// What the compile opened and the preprocessor's messages are in the Result
// whether or not it fails.
func Compile(cfg Config) (*Result, error) {
	t := newTarget(cfg)
	res := &Result{}
	defer func() {
		res.Opened, res.Messages, res.State = t.opens.Opened(), t.messages, t.state
	}()
	return res, t.errs.Err(t.compile(res))
}

// compile is Compile's run, which fills res: it ends at the first error it
// cannot go on from.
func (t *target) compile(res *Result) error {
	cfg := t.cfg
	top, err := t.load(cfg.Top, source.Data)
	if err != nil {
		return err
	}
	limits := objtree.Limits{Levels: nestLimit, DepthBeforeLoad: true, Errors: t.errs}
	obj, distilled, err := objtree.Compile[*loaded, decl, *Object](t, top, limits)
	if err != nil {
		return err
	}
	if t.errs.Held() {
		// Every object finished past the errors it recorded: the program they
		// make is not the one written, and no image is made of it.
		return errlist.ErrRecorded
	}
	res.Top, res.Distilled, res.Forms = obj, distilled, obj.Forms
	if cfg.DatOnly {
		res.Image = compose.Dat(obj.File.Program)
	} else {
		res.Image = compose.RAM(res.program())
	}
	if cfg.Lines {
		res.Lines = res.lines(t.docs, cfg.DatOnly)
	}
	return nil
}

// lines is the line table of the compiled program's image, whose lines are
// in docs. The top object's table is at its offsets in its program, which
// the image holds after its header; the image of a compile of DAT blocks
// alone (datOnly) is the part of the program its DAT bytes are, and the
// records are moved with those bytes, the others dropped.
func (r *Result) lines(docs []*source.Document, datOnly bool) *Lines {
	program := r.Top.File.Program
	if !datOnly {
		return &Lines{Records: slices.Clone(r.Top.Lines), Code: program, HubBase: pbase, Tables: true, Sources: docs}
	}
	start, end := compose.DatSpan(program)
	moves := []distill.Move{{From: start, To: 0, Size: max(end-start, 0)}}
	return &Lines{Records: linetable.Moved(r.Top.Lines, moves), Code: r.Image, Sources: docs}
}

// Eeprom returns the program's EEPROM image of size bytes, or the
// *compose.SizeError of an EEPROM too small for it. A compile of DAT blocks
// alone has none.
func (r *Result) Eeprom(size int) ([]byte, error) {
	return compose.Eeprom(r.program(), size)
}

// Constant returns the value the compile gave the top object's own integer
// constant name, written in any case, and false when the top object has no
// integer constant of that name.
func (r *Result) Constant(name string) (int32, bool) {
	if r.Top == nil || r.Top.Report == nil {
		return 0, false
	}
	name = symbols.Fold(name)
	for _, s := range r.Top.Report.Symbols {
		if s.Type == symbols.Con && s.Name == name {
			return s.Value, true
		}
	}
	return 0, false
}

// program is what the program's images are made from.
func (r *Result) program() compose.Program {
	top := r.Top
	return compose.Program{
		Code:           top.File.Program,
		Tail:           top.Bytes[objfile.HeaderSize+len(top.File.Program):],
		VarSize:        top.File.VarSize,
		FirstPubParams: top.FirstPubParams,
		ClkFreq:        top.Clock.ClkFreq,
		ClkMode:        top.Clock.ClkMode,
	}
}
