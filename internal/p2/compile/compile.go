package compile

import (
	"cmp"
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/distill"
	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	model "github.com/ironsheep/PNut-Fusion/internal/layout"
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compose"
	"github.com/ironsheep/PNut-Fusion/internal/p2/debugdata"
	"github.com/ironsheep/PNut-Fusion/internal/p2/flash"
	"github.com/ironsheep/PNut-Fusion/internal/p2/layout"
	"github.com/ironsheep/PNut-Fusion/internal/p2/listing"
	"github.com/ironsheep/PNut-Fusion/internal/p2/objfile"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// Result is what a compile makes of a program: the program to compose the
// image of, the object file, and what the listing reports. A compile that
// found any error, however many it reports, makes no Result.
type Result struct {
	Program compose.Program
	// Image is the program as it is downloaded: the file the .bin holds.
	Image []byte
	// Flash is the flash image of the program, made when the compile is
	// asked for one.
	Flash   []byte
	Listing listing.Listing
	// BrkSites are the places in the object file where the break codes of the
	// DEBUG statements are, for a DEBUG build: the places in the image of a
	// PASM-only program.
	BrkSites []BrkSite
	// End is the end of the top object's file, where an error that comes
	// after the compile, such as one writing an output file, is reported.
	End token.Pos
	// Record is what the compile kept for the memory map: the final image and
	// the tree of objects with their symbols and overrides.
	Record layout.Input
	// Lines is the line table of the program's code, for a compile asked to
	// record one (Options.Lines); nil otherwise.
	Lines *Lines
	// Forms are the forms of the language the program's code was made of, its
	// children's among them, each once and in order, for a compile asked to
	// record them (Options.Forms); nil otherwise.
	Forms []langform.Key
	// structSizes are the sizes in bytes of the top object's structures, by
	// the ids its symbols give them.
	structSizes []uint32
	// version is the Spin2 language version the top object was compiled at.
	version int
	// activity is what the preprocessor decided about the lines of the top
	// object's file.
	activity source.Activity
}

// Lines is the line table of a program's code, Record.Image: the source line,
// or other kind, each run of the code came from, at its offset in the code,
// which the downloaded image holds from hub address Record.HubBase on. The
// code of a PASM-only program is its object; that of a program with methods
// is the program part of its object file, its children's programs linked
// after it.
type Lines struct {
	Records []linetable.Record
	// Sources are the preprocessed documents the records' lines are in.
	Sources []*source.Document
	// Spin is set for a program with methods, whose code holds the tables
	// objlayout reads.
	Spin bool
}

// Object is the object file of the program as the compiler writes it.
func (r *Result) Object() []byte { return r.Program.Object }

// Layout reads the memory layout of the program from its final image and the
// record of its compile. An error is a record that disagrees with the image,
// not a fault in the program.
func (r *Result) Layout() (*model.Layout, error) { return layout.Build(r.Record) }

// Constant returns the value the compile gave the top object's own integer
// constant name, written in any case, and false when the top object has no
// integer constant of that name.
func (r *Result) Constant(name string) (int32, bool) {
	if s, ok := r.ownSymbol(name, spin2.TypeConInt); ok {
		return int32(s.Value), true
	}
	return 0, false
}

// StructSize returns the size in bytes the compile gave the top object's own
// structure name, written in any case, and false when the top object has no
// structure of that name.
func (r *Result) StructSize(name string) (int, bool) {
	s, ok := r.ownSymbol(name, spin2.TypeConStruct)
	if !ok || int(s.Value) >= len(r.structSizes) {
		return 0, false
	}
	return int(r.structSizes[s.Value]), true
}

// ownSymbol returns the top object's own symbol name, written in any case, of
// type typ.
func (r *Result) ownSymbol(name string, typ spin2.ElementType) (listing.Symbol, bool) {
	s, ok := listing.OwnSymbol(r.Listing.Symbols, name)
	return s, ok && s.Type == typ
}

// RequiredVersion returns the Spin2 language version the top object asks for
// beyond the base language, spin2.MinVersion: the version its {Spin2_vNN}
// tag selected, which the compile read it at, or 0 when it selected none or
// the base version.
func (r *Result) RequiredVersion() int {
	if r.version > spin2.MinVersion {
		return r.version
	}
	return 0
}

// Activity returns what the preprocessor decided about the lines of the top
// object's file: which are active, and which symbols its conditionals tested.
func (r *Result) Activity() source.Activity { return r.activity }

// sourceActivity is what the preprocessor decided about the object's lines.
func (o *object) sourceActivity() source.Activity {
	if o.source != nil {
		return o.source.Activity
	}
	return source.Activity{}
}

// sourceVersion is the language version the object is compiled at.
func (o *object) sourceVersion() int {
	if o.source != nil {
		return o.source.Version
	}
	return spin2.MinVersion
}

// structSizes are the sizes in bytes of the object's structures, by id.
func (o *object) structSizes() []uint32 {
	sizes := make([]uint32, len(o.structRecords))
	for id, rec := range o.structRecords {
		sizes[id] = rec.size
	}
	return sizes
}

// mapRecord is the compile's record for the memory map. The program's image is
// the last of the downloaded image, which the runtime comes before.
func (o *object) mapRecord(b *built, code, downloaded []byte, vars int, pasm bool) layout.Input {
	return layout.Input{
		Pasm:     pasm,
		Image:    code,
		VarBytes: vars,
		HubBase:  len(downloaded) - len(code),
		Top: &layout.Node{
			Source:   o.name,
			Position: -1,
			Elements: 1,
			Variant:  b.variant,
			Children: b.kids,
		},
	}
}

// Compile compiles the top object, whose tokens are toks, and the objects
// its OBJ blocks name, which the session's Objects supply. The result is the
// program as the session's options make it: a DEBUG build has the debugger
// and its records in its image, and a build asked for a flash image has one.
//
// A compile error is returned as an *Error. A compile given Options.Errors
// goes on past an error, and returns the errors it found as an *errlist.List,
// with no result; an error that ends it and is not a compile error is the
// List's End, or, with no error before it, returned as it is.
func (s *Session) Compile(toks []token.Token) (*Result, error) {
	s.errs = errlist.New(s.opts.Errors)
	s.errs.Cascade(s.atBrokenTerm)
	res, err := s.compile(toks)
	if err = s.errs.Err(err); err != nil {
		return nil, err
	}
	return res, nil
}

// compile is Compile's run: it ends at the first error it cannot go on from.
func (s *Session) compile(toks []token.Token) (*Result, error) {
	b, removed, err := s.compileTree(toks)
	if err != nil {
		return nil, err
	}
	o := b.o
	var res *Result
	if o.pasmMode {
		res, err = o.result(b)
	} else {
		res, err = o.spinResult(b, removed)
	}
	if err != nil {
		return nil, err
	}
	res.BrkSites, res.Forms = b.brk, b.forms
	res.End = o.eofPos()
	if s.opts.Flash {
		if res.Flash, err = flash.Pack(res.Image, o.image.beyond(len(res.Image))); err != nil {
			return nil, o.cur.at(err)
		}
	}
	return res, nil
}

// spinResult is the program of a top object with methods: its object file
// run under the interpreter.
func (o *object) spinResult(b *built, removed int) (*Result, error) {
	prog := compose.Program{Object: b.file, Spin: true, Clock: o.clock, Debug: o.debugImage(), HubUnchecked: o.s.defersLimits()}
	img, err := compose.Build(prog)
	if err != nil {
		return nil, o.cur.at(err)
	}
	l := listing.Listing{
		Symbols:      o.listingSymbols(),
		XinFreq:      o.clock.XinFreq,
		Image:        b.file[8 : 8+b.program],
		RemovedBytes: removed,
		VarBytes:     o.varSize,
	}
	if prog.Debug != nil {
		n := o.s.debug.Count()
		l.Debug = &listing.DebugUse{
			Records: n, MaxRecords: debugdata.MaxRecords,
			Bytes: o.s.debug.Len() - debugdata.IndexBytes, MaxBytes: debugdata.MaxCollapsed - (n+1)*2,
		}
		l.DebugData = prog.Debug.Data
	}
	code := b.file[8 : 8+b.program]
	res := &Result{Program: prog, Image: img, Listing: l, Record: o.mapRecord(b, code, img, o.varSize, false),
		structSizes: o.structSizes(), version: o.sourceVersion(), activity: o.sourceActivity()}
	if o.image.lines != nil {
		program := []distill.Move{{From: objfile.HeaderSize, To: 0, Size: b.program}}
		res.Lines = &Lines{Records: linetable.Moved(b.lines, program), Sources: o.s.lineSources, Spin: true}
	}
	return res, nil
}

// debugImage is what a DEBUG build is composed with, from the top object's
// constants and the DEBUG records of the compile. It is nil for a build
// without DEBUG.
func (o *object) debugImage() *compose.Debug {
	if !o.s.opts.Debug {
		return nil
	}
	setting := func(name string) compose.Setting {
		c, ok := o.mainConstant(name)
		return compose.Setting{Defined: ok, Integer: c.Integer, Value: c.Value}
	}
	return &compose.Debug{
		Data:  o.s.debugData,
		TxPin: o.debug.pinTx, RxPin: o.debug.pinRx, Baud: o.debug.baud,
		Cogs: setting("DEBUG_COGS"), CogInit: setting("DEBUG_COGINIT"), Main: setting("DEBUG_MAIN"),
		Delay: setting("DEBUG_DELAY"), Timestamp: setting("DEBUG_TIMESTAMP"),
	}
}

// CompileCon compiles the top object, whose tokens are toks, as far as its
// CON blocks: the constants, the clock setting, and the download and DEBUG
// settings. It is the compile --pass con-block asks for, which makes no
// image, and reports only the errors of that far.
func (s *Session) CompileCon(toks []token.Token) error {
	o, err := newObject(s, toks)
	if err != nil {
		return err
	}
	o.determinePasmMode()
	if err := o.conFirst(); err != nil {
		return o.cur.at(err)
	}
	return o.conLast()
}

// conLast runs the object's compile from the clock setting on through its
// CON blocks: the clock setting, the last CON passes, and the download and
// DEBUG settings.
func (o *object) conLast() error {
	cfg, err := o.clockSetting(o.s.opts.Debug)
	if err != nil {
		return err
	}
	o.clock = cfg
	if err := o.conSecond(); err != nil {
		return o.cur.at(err)
	}
	if err := o.settleClock(); err != nil {
		return err
	}
	if err := o.bauds(); err != nil {
		return err
	}
	return o.debugEnables()
}

// result is the program a PASM-only object is: its object file is its
// image, and it runs on its own, with the clock setter before it when the
// program sets a clock.
func (o *object) result(b *built) (*Result, error) {
	prog := compose.Program{Object: o.image.bytes(), Clock: o.clock, Debug: o.debugImage(), HubUnchecked: o.s.defersLimits()}
	// A DEBUG build has no clock setter, so does not ask for one.
	if o.clock.Mode != 0 && prog.Debug == nil {
		var err error
		if prog.ClockSetter, err = o.autoClock(); err != nil {
			return nil, err
		}
	}
	img, err := compose.Build(prog)
	if err != nil {
		return nil, o.cur.at(err)
	}
	l := listing.Listing{
		Symbols:  o.listingSymbols(),
		XinFreq:  o.clock.XinFreq,
		PasmMode: true,
		Image:    prog.Object,
	}
	if prog.Debug != nil {
		l.DebugData = prog.Debug.Data
	}
	res := &Result{Program: prog, Image: img, Listing: l, Record: o.mapRecord(b, prog.Object, img, 0, true),
		structSizes: o.structSizes(), version: o.sourceVersion(), activity: o.sourceActivity()}
	if o.image.lines != nil {
		res.Lines = &Lines{Records: o.image.lines.Records(), Sources: o.s.lineSources}
	}
	return res, nil
}

// compileCon runs the CON passes. The child objects and the clock setting,
// which come between the second and third passes, are not compiled yet,
// so the passes run one after another.
func (o *object) compileCon() error {
	if err := o.conFirst(); err != nil {
		return o.cur.at(err)
	}
	if err := o.conSecond(); err != nil {
		return o.cur.at(err)
	}
	return nil
}

// listingSymbols returns the object's own symbols and its children's, as
// the listing shows them: in the order they were defined.
func (o *object) listingSymbols() []listing.Symbol {
	all := slices.Clone(o.listingLocal)
	for sym := range o.main.All() {
		all = append(all, listedSymbol{seq: sym.Seq, sym: listing.Symbol{
			Type:     sym.Value.Type,
			Value:    sym.Value.Value,
			Name:     sym.Name,
			Instance: sym.Object + 1,
		}})
	}
	slices.SortStableFunc(all, func(a, b listedSymbol) int { return cmp.Compare(a.seq, b.seq) })
	out := make([]listing.Symbol, len(all))
	for i, s := range all {
		out[i] = s.sym
	}
	return out
}
