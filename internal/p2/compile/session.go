package compile

import (
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/cache"
	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/p2/debugdata"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
	"github.com/ironsheep/PNut-Fusion/internal/source"
	"github.com/ironsheep/PNut-Fusion/internal/trace"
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

	// debug holds the DEBUG records of every object of the compile, which
	// the statements of all of them share. debugData is the table as the
	// debugger is given it, which the top object's compile makes of it.
	debug     *debugdata.Table
	debugData []byte

	// blockCompiles counts the flow-control blocks compiled, each until its
	// size settled; a block replayed from a kept compile is not counted.
	blockCompiles int

	// The program's object buffers, as PNut keeps them: the distinct object
	// files finished so far, and the copies a parent takes of its children.
	// What they hold decides when a program too large for them is refused.
	children *store
	copies   buffer
	// dataFiles is the buffer each object's FILE data is loaded into, from
	// its start, once the object's children are compiled.
	dataFiles buffer

	// parserAt is where the compile of the last object ended, the end of its
	// file, which an error of the compile between objects is reported at.
	parserAt token.Pos

	// exported are the preprocessor symbols the object files read since the
	// compile began exported.
	exported []string

	// What the object cache needs of the compile as it goes. They are kept only
	// when the compile has a cache.
	//
	// injects is every DEBUG record entered in the table, with the number it
	// got, in order; the part from where an object began is the records of its
	// subtree. manifests are the files the finished objects of the level being
	// compiled were made of. removedTotal is the bytes the distillers have
	// removed from every object finished. baudSets counts the settings of
	// DOWNLOAD_BAUD. deepest is the deepest level of an object begun. reads
	// are the reads of the objects begun below the top, each object's file and
	// includes as it begins and its data files as it finds them, and the reads
	// an object served from the cache stands for, in that order: the part from
	// where an object began is what its subtree read, a file the build had read
	// before among them.
	reads        []source.Reading
	injects      []injection
	manifests    [][]cache.File
	removedTotal int
	baudSets     int
	deepest      int
	// treeDone is set once the tree of objects has compiled.
	treeDone bool
	// prune is set for a compile a Program runs: what it keeps of the objects
	// below the top.
	prune *pruning

	// verifyMemo makes the first replay of each kept block compile compile
	// the block too, and compare.
	verifyMemo bool
	// kept, when set, is given each block compile as it is kept, which a
	// test of the verification alters.
	kept func(*memoEntry)
	// lineSources are the documents of the objects compiled, whose lines the
	// line tables name, when the compile records them.
	lineSources []*source.Document

	// errs are the errors the compile has found, nil when it ends at its first
	// (Options.Errors).
	errs *errlist.Collector
	// broken are the places of the Broken terms of every object read: an error
	// found at one is the lexical error already recorded, seen again.
	broken map[token.Pos]struct{}
}

// ReplayCheck makes a compile check its replays of kept block compiles: the
// first replay of each also compiles the block, and a compile whose bytes or
// state differ from the kept one ends with an internal error. It exists for
// tests: no option of the command line reaches it. One ReplayCheck may be
// shared by many compiles, concurrent ones included.
type ReplayCheck struct {
	checked atomic.Int64
}

// Checked is the number of replays checked so far, in the compiles given
// this ReplayCheck, whose block compiled again to the kept compile.
func (r *ReplayCheck) Checked() int64 { return r.checked.Load() }

// Options are what a compile is given besides its source.
type Options struct {
	// Debug and Flash are the -d and -F options: the build is a DEBUG build,
	// and its image is also made into a flash image.
	Debug, Flash bool
	// Source is the top object's preprocessed source, whose lines the text of
	// a DEBUG statement is read from.
	Source *source.Document
	// Defined are the preprocessor symbols of -D and exportdef, upper case,
	// which a FILE name written as a name is told to be.
	Defined []string
	// DataFile finds and reads the file a FILE statement names, in the
	// folders a data file is searched for in. The error is one that wraps
	// source.ErrNotFound when no folder holds the file; any other error is
	// reported at the statement as it is.
	DataFile func(name string) (DataFile, error)
	// Objects finds and loads the files of the OBJ blocks.
	Objects ObjectFiles
	// Cache, when set, keeps the objects the compile finishes, and serves them
	// to a later compile that finds them unchanged.
	Cache *CacheOptions
	// Trace, when set, is told what the compile does as it goes. It only
	// reports: what the compile makes does not depend on it.
	Trace *trace.Tracer
	// VerifyReplays, when set, makes the compile check each replay of a kept
	// block compile against a real compile, and count the replays it checked.
	VerifyReplays *ReplayCheck
	// Lines makes the compile record the source line each byte of an object's
	// image came from, which Result.Lines reports. A compile without it
	// records nothing. A compile with it compiles every object, and keeps it
	// in the cache, but is served none from the cache, whose entries hold no
	// line table.
	Lines bool
	// Forms makes the compile record the forms of the language it emits, which
	// Result.Forms reports. A compile without it records nothing. As with
	// Lines, it compiles every object and is served none from the cache.
	Forms bool
	// Analysis, when set, is given what the program's code names, for
	// dead-code removal, and the compile uses no object cache. What the
	// compile makes is the same with it and without, but that it leaves out
	// the checks of the limits removal can cure, which the compile that applies
	// the used set makes: a program that is too large for the hub, or whose DEBUG
	// records are too many or too long, compiles, to an image that is not to be
	// downloaded.
	Analysis *Analysis
	// Used, when set, is what the program keeps, as the analysis of a compile
	// of the same program with an Analysis decided it, and the compile makes
	// the program of what it keeps: only the methods, variables and DAT regions
	// the set keeps are compiled, and an OBJ declaration it drops makes no
	// instance and no image, and its object is compiled for its constants and
	// structures alone. The compile uses no object cache and enforces every
	// limit. A compile without a set keeps everything.
	Used UsedSet
	// Errors, when set, lets the compile go on past an error and report the
	// errors it finds, up to the Policy's limit (package errlist). Without it,
	// as with a limit of 1, the compile ends at its first error and returns it
	// as it is.
	Errors *errlist.Policy
	// LexErrors, when set, are the lexical errors LexAll found in the top
	// object's text, whose tokens the compile is given: it reports them first,
	// as it reports those of each object it loads.
	LexErrors *token.Errors
}

// defersLimits reports whether the compile leaves out the checks of the limits
// that removing code can cure: it is the analysis of a program, whose emit
// compile will make them.
func (s *Session) defersLimits() bool { return s.opts.Analysis != nil && s.opts.Used == nil }

// CacheOptions are what a compile is given to use the object cache.
type CacheOptions struct {
	Store *cache.Store
	// Version is the compiler's version, which is part of every key.
	Version string
	// Includes are the -I folders, absolute, in the order given, and Undefines
	// the -U symbols. Both decide what an object compiles to, and are part of
	// every key.
	Includes, Undefines []string
	// NoPreprocess says the object files are compiled as written, which is
	// part of every key.
	NoPreprocess bool
	// Now is the time the entries are stamped with in their notes.
	Now time.Time
	// Files is the build's file system, whose record of the files the build
	// reads, if it keeps one, is told of the reads an object served from the
	// cache stands for. The zero Tree keeps no record.
	Files source.Tree
}

// ExportReplayer is what an ObjectFiles implements to be told the preprocessor
// symbols a cached object's subtree exported. The compile does not read the
// files of the subtree, so the files read after it would not otherwise be
// preprocessed with those symbols.
type ExportReplayer interface {
	// Replay adds the symbols to those the files read from now on are
	// preprocessed with.
	Replay(symbols []string)
}

// ObjectFiles is where the object files of OBJ blocks come from.
type ObjectFiles interface {
	// Find returns where the file called name is, searching the folders an
	// object file is searched for in. The error is one that wraps
	// source.ErrNotFound when no folder holds the file; any other error is
	// reported at the declaration as it is.
	Find(name string) (spec string, err error)
	// Load reads and preprocesses the file found at spec. A file already
	// loaded, by spec, is not preprocessed again. A failure the caller has
	// reported is ErrReported; any other error ends the compile, reported at
	// the end of the last object compiled.
	Load(spec string) (ObjectSource, error)
}

// ObjectSource is an object file after preprocessing.
type ObjectSource struct {
	// Name is the file's name as messages give it.
	Name string
	// Source is the file's preprocessed text, which a DEBUG statement of the
	// file takes its source from.
	Source *source.Document
	// Lex returns the file's tokens. It is called once the compile has
	// reached the file, which is when its lexical errors are found. A lexing
	// that goes on past the errors of one element (token.LexAll) returns its
	// tokens with a *token.Errors, which the compile reports.
	Lex func() ([]token.Token, error)
	// Exports are the preprocessor symbols the file's preprocessing
	// exported, in the order it did.
	Exports []string
	// Read is how the search found the file, and so how a read of it is
	// recorded, whether or not the build reads it again; the zero Reading when
	// the loader does not say.
	Read source.Reading
}

// DataFile is a data file found.
type DataFile struct {
	Path     string // where it was found, as the folders spell it
	Data     []byte // its bytes, if they could be read
	Readable bool
	// Name is the file's name as the statement wrote it, which messages give;
	// empty means the last element of Path.
	Name string
	// Rel is the name the search found the file by, below the folder it found
	// it in (source.Located.Rel).
	Rel string
}

// NewSession returns the state of a new compile.
func NewSession() *Session {
	return &Session{
		downloadBaud: defaultDownloadBaud,
		debug:        debugdata.New(),
		children:     newStore(),
		copies:       newBuffer(errtext.ChildObjectsTooLarge),
		dataFiles:    newBuffer(errtext.ChildObjectsTooLarge),
	}
}

// Configure sets the options of the compile.
func (s *Session) Configure(o Options) {
	s.opts = o
	s.verifyMemo = o.VerifyReplays != nil
}

// defined reports whether name is a preprocessor symbol of the compile.
func (s *Session) defined(name string) bool {
	name = strings.ToUpper(name)
	return slices.Contains(s.opts.Defined, name) || slices.Contains(s.exported, name)
}

// symbol is what a name the program defines stands for: its type and its
// value, packed as PNut packs it, which the listing prints.
type symbol struct {
	Type  spin2.ElementType
	Value uint32
}
