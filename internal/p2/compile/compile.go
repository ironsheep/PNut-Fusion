package compile

import (
	"cmp"
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/distill"
	model "github.com/ironsheep/PNut-Fusion/internal/layout"
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compose"
	"github.com/ironsheep/PNut-Fusion/internal/p2/debugdata"
	"github.com/ironsheep/PNut-Fusion/internal/p2/flash"
	"github.com/ironsheep/PNut-Fusion/internal/p2/layout"
	"github.com/ironsheep/PNut-Fusion/internal/p2/listing"
	"github.com/ironsheep/PNut-Fusion/internal/p2/objfile"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// Result is what a compile makes of a program: the program to compose the
// image of, the object file, and what the listing reports.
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
// its OBJ blocks name, which the session's Objects supply. A compile error is
// returned as an *Error. The result is the program as the session's options
// make it: a DEBUG build has the debugger and its records in its image, and
// a build asked for a flash image has one.
func (s *Session) Compile(toks []token.Token) (*Result, error) {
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
	res.BrkSites = b.brk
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
	prog := compose.Program{Object: b.file, Spin: true, Clock: o.clock, Debug: o.debugImage()}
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
	res := &Result{Program: prog, Image: img, Listing: l, Record: o.mapRecord(b, code, img, o.varSize, false)}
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
	if err := o.bauds(); err != nil {
		return err
	}
	return o.debugEnables()
}

// result is the program a PASM-only object is: its object file is its
// image, and it runs on its own, with the clock setter before it when the
// program sets a clock.
func (o *object) result(b *built) (*Result, error) {
	prog := compose.Program{Object: o.image.bytes(), Clock: o.clock, Debug: o.debugImage()}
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
	res := &Result{Program: prog, Image: img, Listing: l, Record: o.mapRecord(b, prog.Object, img, 0, true)}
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
