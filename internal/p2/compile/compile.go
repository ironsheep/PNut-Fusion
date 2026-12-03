package compile

import (
	"cmp"
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/p2/compose"
	"github.com/ironsheep/PNut-Fusion/internal/p2/listing"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// Result is what a compile makes of a program: the program to compose the
// image of, the object file, and what the listing reports.
type Result struct {
	Program compose.Program
	// Image is the program as it is downloaded: the file the .bin holds.
	Image   []byte
	Listing listing.Listing
}

// Object is the object file of the program as the compiler writes it.
func (r *Result) Object() []byte { return r.Program.Object }

// Compile compiles the top object, whose tokens are toks. A compile error
// is returned as an *Error; a compile that reaches a part of the language
// not yet compiled ends with ErrUnbuilt.
func (s *Session) Compile(toks []token.Token) (*Result, error) {
	o, err := s.compileConStage(toks, true)
	if err != nil {
		return nil, err
	}
	if !o.pasmMode {
		if err := o.varBlocks(); err != nil {
			return nil, o.cur.at(err)
		}
	}
	if s.opts.Debug || s.opts.Flash || o.hasObjBlock() {
		return nil, ErrUnbuilt
	}
	if o.pasmMode {
		if err := o.compileDat(); err != nil {
			return nil, err
		}
		return o.result()
	}
	return o.compileSpin()
}

// CompileCon compiles the top object, whose tokens are toks, as far as its
// CON blocks: the constants, the clock setting, and the download and DEBUG
// settings. It is the compile --pass con-block asks for, which makes no
// image, and reports only the errors of that far.
func (s *Session) CompileCon(toks []token.Token) error {
	_, err := s.compileConStage(toks, false)
	return err
}

// compileConStage starts the compile of the object whose tokens are toks
// and runs it through its CON blocks: the first CON pass, the reading of
// its data files when files is set, the clock setting, the last CON pass,
// and the download and DEBUG settings.
func (s *Session) compileConStage(toks []token.Token, files bool) (*object, error) {
	o, err := newObject(s, toks)
	if err != nil {
		return nil, err
	}
	o.determinePasmMode()
	if err := o.conFirst(); err != nil {
		return nil, o.cur.at(err)
	}
	if files {
		if err := o.preloadFiles(); err != nil {
			return nil, err
		}
	}
	cfg, err := o.clockSetting(s.opts.Debug)
	if err != nil {
		return nil, err
	}
	o.clock = cfg
	if err := o.conSecond(); err != nil {
		return nil, o.cur.at(err)
	}
	if err := o.bauds(); err != nil {
		return nil, err
	}
	if err := o.debugEnables(); err != nil {
		return nil, err
	}
	return o, nil
}

// compileSpin compiles an object with methods: the method table, the DAT
// blocks after it, the methods, and the image's header and interface.
func (o *object) compileSpin() (*Result, error) {
	o.memo.clear()
	if err := o.methodTable(); err != nil {
		return nil, o.cur.at(err)
	}
	if err := o.compileDat(); err != nil {
		return nil, err
	}
	if err := o.compileMethods(); err != nil {
		return nil, o.cur.at(err)
	}
	codeSize := o.compileFinal()
	prog := compose.Program{Object: o.image.bytes(), Spin: true, Clock: o.clock}
	img, err := compose.Build(prog)
	if err != nil {
		return nil, o.cur.at(err)
	}
	return &Result{
		Program: prog,
		Image:   img,
		Listing: listing.Listing{
			Symbols:  o.listingSymbols(),
			XinFreq:  o.clock.XinFreq,
			Image:    prog.Object[8 : 8+codeSize],
			VarBytes: o.varSize,
		},
	}, nil
}

// hasObjBlock reports whether the object has an OBJ block: child objects
// are not compiled yet.
func (o *object) hasObjBlock() bool {
	for _, t := range o.cur.toks {
		if t.Type == spin2.TypeBlock && spin2.Block(t.Value) == spin2.BlockObj {
			return true
		}
	}
	return false
}

// result is the program a PASM-only object is: its object file is its
// image, and it runs on its own, with the clock setter before it when the
// program sets a clock.
func (o *object) result() (*Result, error) {
	prog := compose.Program{Object: o.image.bytes(), Clock: o.clock}
	if o.clock.Mode != 0 {
		var err error
		if prog.ClockSetter, err = o.autoClock(); err != nil {
			return nil, err
		}
	}
	img, err := compose.Build(prog)
	if err != nil {
		return nil, o.cur.at(err)
	}
	return &Result{
		Program: prog,
		Image:   img,
		Listing: listing.Listing{
			Symbols:  o.listingSymbols(),
			XinFreq:  o.clock.XinFreq,
			PasmMode: true,
			Image:    prog.Object,
		},
	}, nil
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
