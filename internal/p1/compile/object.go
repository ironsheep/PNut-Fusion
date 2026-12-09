package compile

import (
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
}

// Object is one object being compiled. Its stages run in OpenSpin's order
// (OpenSpin d1991aa PropellerCompiler.cpp:111-197), each one a method that
// reads the object's tokens from the start and writes Image on from where the
// stage before left it:
//
//   - the first pass, before the object's children are compiled: the CON
//     blocks' first reading (expr.Constants), DeclareMethods, which enters the
//     method table after the object's first long, the object table, and
//     DatFileNames, which names the files Files must hold;
//   - the second pass: the CON blocks' second reading, DeclareVars,
//     CompileDat, which assembles the DAT blocks after the tables, and
//     CompileMethods, which compiles the methods after the DAT blocks.
//
// The fields after Doc are what the stages leave for the stages after them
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
	// table names as each line's file.
	Doc int
	// Options are the settings of the compile the object is part of.
	Options Options
	// Keep is the set of methods the object keeps; nil keeps every method. A
	// method not kept has no symbol, no entry in the method table and no
	// code, and the methods after it take its place in the table. A compile
	// that removes methods compiles the object again with the set it keeps.
	Keep MethodSet

	// Vars is the size of the object's variables, which DeclareVars lays out.
	Vars Vars
	// Methods are the object's methods, PUBs then PRIs, each in the order of
	// the text, kept or not: DeclareMethods declares them and CompileMethods
	// places their code.
	Methods []Method
	// FirstPubParams is the number of parameters of the object's first PUB,
	// which a program's top object starts in.
	FirstPubParams int
	// Edges are the calls the object's methods make, which CompileMethods
	// records.
	Edges Edges

	// passes are the passes each flow-control block took to settle, in the
	// order the blocks settled. A block in another block settles on each of
	// the other's passes.
	passes []int
}

// MethodSet is a set of an object's methods, by name in upper case, as
// symbols.Fold makes it.
type MethodSet map[string]bool

// keeps reports whether the object keeps the method name, in upper case.
func (o *Object) keeps(name string) bool { return o.Keep == nil || o.Keep[name] }
