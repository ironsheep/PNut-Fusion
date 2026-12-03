package compile

import (
	"slices"
	"strings"
	"sync/atomic"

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

	opts Options

	// blockCompiles counts the flow-control blocks compiled, each until its
	// size settled; a block replayed from a kept compile is not counted.
	blockCompiles int

	// verifyMemo makes the first replay of each kept block compile compile
	// the block too, and compare.
	verifyMemo bool
	// kept, when set, is given each block compile as it is kept, which a
	// test of the verification alters.
	kept func(*memoEntry)
}

// verifyReplays is whether the sessions made from now on check their
// replays of kept block compiles: the first replay of each also compiles
// the block, and a compile whose bytes or state differ from the kept one
// ends with an internal error. Only the package's tests set it; no option
// of the command line or the environment reaches it.
var verifyReplays atomic.Bool

// Options are what a compile is given besides its source.
type Options struct {
	// Debug and Flash are the -d and -F options. A build with either goes no
	// further than the stages of the compiler built for the plain build.
	Debug, Flash bool
	// Defined are the preprocessor symbols of -D and exportdef, upper case,
	// which a FILE name written as a name is told to be.
	Defined []string
	// DataFile finds and reads the file a FILE statement names, in the
	// folders a data file is searched for in.
	DataFile func(name string) (DataFile, bool)
}

// DataFile is a data file found.
type DataFile struct {
	Path     string // where it was found
	Data     []byte // its bytes, if they could be read
	Readable bool
}

// NewSession returns the state of a new compile.
func NewSession() *Session {
	return &Session{downloadBaud: defaultDownloadBaud, verifyMemo: verifyReplays.Load()}
}

// Configure sets the options of the compile.
func (s *Session) Configure(o Options) { s.opts = o }

// defined reports whether name is a preprocessor symbol of the compile.
func (s *Session) defined(name string) bool {
	return slices.Contains(s.opts.Defined, strings.ToUpper(name))
}

// symbol is what a name the program defines stands for: its type and its
// value, packed as PNut packs it, which the listing prints.
type symbol struct {
	Type  spin2.ElementType
	Value uint32
}
