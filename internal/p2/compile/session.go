package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
)

// defaultDownloadBaud is DOWNLOAD_BAUD when no object has defined it.
const defaultDownloadBaud = 2_000_000

// Session is one compile of a program: the state that lives from the first
// object compiled to the last. Objects compile one after another, children
// before their parent, and the Session carries between them what PNut lets
// one object leave to the next.
type Session struct {
	// seq numbers every symbol of the compile as it is defined. The
	// listing shows an object's symbols in this order.
	seq symbols.Sequence

	// downloadBaud is DOWNLOAD_BAUD as the last object compiled that
	// defined it set it. An object that does not define it inherits it, and
	// the DEBUG baud defaults to it.
	downloadBaud uint32

	// loc is the DAT location counter as the last assembler pass, of any
	// object, left it. A $ outside DAT, in a VAR block, reads it there.
	loc location
}

// NewSession returns the state of a new compile.
func NewSession() *Session {
	return &Session{downloadBaud: defaultDownloadBaud}
}

// symbol is what a name the program defines stands for: its type and its
// value, packed as PNut packs it, which the listing prints.
type symbol struct {
	Type  spin2.ElementType
	Value uint32
}
