package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p1/clock"
	"github.com/ironsheep/PNut-Fusion/internal/p1/expr"
	"github.com/ironsheep/PNut-Fusion/internal/p1/listing"
	"github.com/ironsheep/PNut-Fusion/internal/p1/objfile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// Options are the settings of a whole compile, which every object it
// compiles shares.
type Options struct {
	// DatOnly compiles the objects' DAT blocks alone, as OpenSpin's -c does:
	// their methods are declared, so that their names are taken, but enter no
	// method table and are not compiled.
	DatOnly bool
	// Doc builds each object's documentation (Document), as OpenSpin's -d does.
	// A compile of DAT blocks alone builds none.
	Doc bool
	// Title is the name the documentation gives the object it is for: the top
	// file's name, as the command line gives it, up to its first ".spin". It is
	// the same for every object of the compile.
	Title string
}

// Object is one object being compiled. Its stages run in OpenSpin's order
// (OpenSpin d1991aa PropellerCompiler.cpp:111-249), each one a method that
// reads the object's tokens from the start and writes Image on from where the
// stage before left it:
//
//   - the first pass, before the object's children are compiled: the CON
//     blocks' first reading (CompileCon), DeclareMethods, which enters the
//     method table after the object's first long, DeclareObjects, which
//     enters the object table and names the children in ObjFiles, and
//     DatFileNames, which names the files Files must hold;
//   - the second pass: AdoptChildren, which enters the children's
//     interfaces, the CON blocks' second reading, DeclareVars, CompileDat,
//     which assembles the DAT blocks after the tables, CompileMethods, which
//     compiles the methods after the DAT blocks, LinkChildren, which writes
//     the object's first long and appends the children's programs, Distill,
//     Final, which makes the object's file, DetermineClock, PrintObject, which
//     ends the object's listing, and Document, which builds its documentation.
//
// The fields after Record are what the stages leave for the stages after them
// and for the object's compile result.
type Object struct {
	// Text is the object's lexed text.
	Text *token.File
	// Symbols are the object's symbols. The stages before the DAT blocks have
	// defined the object's constants, children and variables in it, and
	// CompileDat adds the DAT labels.
	Symbols *symbols.Table
	// Image is the object's image.
	Image *Image
	// Files returns the bytes of the file a FILE line names, by the name as
	// written, and false for a name it has none for. Nil holds no file.
	Files func(name string) ([]byte, bool)
	// Doc is the ID of the source document Text was read from, which the line
	// table names as each line's file when LineOf is nil.
	Doc int
	// LineOf names line n of Text, for the line table, by the ID of the
	// document of the file it came from and its number there: a preprocess
	// merges the files an #include reads into the object's text. Nil names
	// it line n of Doc.
	LineOf func(n int) (file, line int)
	// ChildLines are the line tables of the children's programs, in the
	// order of the files AdoptChildren reads, each at its offsets in its
	// program, for LinkChildren to place in the object's table. A child it
	// holds no table for has no lines in it.
	ChildLines [][]linetable.Record
	// Options are the settings of the compile the object is part of.
	Options Options
	// Used, when set, is the used set the object compiles to: only the methods
	// and variables it keeps are declared, a DAT region it removes emits
	// nothing and defines no label, and an OBJ line it removes takes its child
	// as the interface Interface gives. A method not kept has no symbol, no
	// entry in the method table and no code, and the methods after it take its
	// place in the table. Nil keeps everything.
	Used *Kept
	// Interface returns the interface of the child of the file an OBJ line
	// names, as written, for a line Used removes.
	Interface func(file string) (objfile.Interface, bool)
	// Record, when set, is given what the object declares and what its code
	// names, for dead-code removal (Analysis.Object); nil records nothing.
	// Recording changes no byte of what the object compiles to.
	Record *Recorder
	// Report, when set, is given each error of a method's body the compile can
	// go on from: a statement, or a flow-control block whose header fails, is
	// passed over as if its lines were blank, when Report returns true. When it
	// returns false, or is nil, the error ends the compile and is returned as
	// it is.
	//
	// A compile with a Report also goes on past a name the object does not
	// have, which it reports once: the expression that holds it is unknown, takes
	// part in no check, and a later use of the name is silent. A child file not
	// found is told by MarkAbsent.
	//
	// It goes on past a definition that fails, too, which it reports once, as
	// the source would have it repaired in place: a CON or VAR item is passed
	// over, with its name unknown; an OBJ line is a child that is not there; a
	// method's header is the method's, with every parameter count when its
	// parameters were not counted, and its body is not compiled.
	Report func(err *token.Error) bool

	// Vars is the size of the object's variables, which DeclareVars lays out.
	Vars Vars
	// Methods are the object's methods, PUBs then PRIs, each in the order of
	// the text, kept or not: DeclareMethods declares them and CompileMethods
	// places their code.
	Methods []Method
	// Names are the declarations, labels and variables the stages found, by the
	// names the source gives them.
	Names Names
	// FirstPubParams is the number of parameters of the object's first PUB,
	// which a program's top object starts in.
	FirstPubParams int
	// Edges are the calls the object's methods make, which CompileMethods
	// records.
	Edges Edges
	// ObjFiles are the files of the children the object's OBJ lines name,
	// each once, as written, in the order first named, which DeclareObjects
	// reads: the children the compile walks. A child an OBJ line's file
	// number names is the child at that index. A dropped child is not among
	// them.
	ObjFiles []string
	// DroppedFiles are the files the object's OBJ lines name that the used set
	// took as interfaces only, as written, one for each such line, in the order
	// of the lines: the same file named by two lines is in it twice.
	DroppedFiles []string
	// VarSize is the bytes the variables of the object and of its child
	// instances take, a multiple of 4, which LinkChildren lays out.
	VarSize int
	// Distilled is the bytes Distill removed from the object's image.
	Distilled int
	// File is the object's file, as its parents link it, which Final makes.
	File objfile.File
	// Clock is what the rules of DetermineClock settled.
	Clock clock.Result
	// Info is the records of the object's constants, DAT labels and methods,
	// which the symbol dump shows.
	Info listing.InfoLog
	// Documentation is the object's documentation, which Document builds when
	// Options.Doc is set.
	Documentation *listing.Buffer

	// passes are the passes each flow-control block took to settle, in the
	// order the blocks settled. A block in another block settles on each of
	// the other's passes.
	passes []int
	// listed is the bytes of the list of PUB methods and constants the stages
	// have entered so far: a method's name and parameter count, a constant's
	// name, type and value.
	listed int
	// constants are the constants each reading of the CON blocks defined,
	// in the order it defined them, which the object's interface lists.
	constants [2][]expr.Constant
	// uses are what the elements of the text name where their symbols do not
	// say, by index, and constantNames the built-in names the values of the
	// object's constants were made of, by the constant's name. Both are nil until
	// there is one, and in a compile that records no forms.
	uses          []nameUse
	constantNames map[string][]langform.Key
	// objStart is where the object table starts in the image, and objCount
	// the entries it has, one for each child instance.
	objStart, objCount int
	// dropped are the interfaces of the children the object takes as their
	// interface only, in the order of their OBJ lines.
	dropped []objfile.Interface
	// objFileAt is where each of ObjFiles is first named: the bytes of the
	// quoted name on its OBJ line, which an error about the file blames.
	objFileAt []span
	// children are the files of the children AdoptChildren read, in the order
	// of ObjFiles.
	children []objfile.File
	// regions numbers the DAT regions the compile of a used set applies.
	regions regionCursor
	// gone is what the object's source uses that is not there, each cause
	// reported once.
	gone absences
}
