package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// Object is one object being compiled. Its stages run in OpenSpin's order
// (OpenSpin d1991aa PropellerCompiler.cpp:111-197), each one a method that
// reads the object's tokens from the start and writes Image on from where the
// stage before left it: the object's tables are reserved first, the DAT
// blocks follow them (CompileDat), and the methods follow the DAT blocks.
// DatFileNames, which runs with the first stages, names the files Files must
// hold before the DAT blocks are assembled.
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
}
