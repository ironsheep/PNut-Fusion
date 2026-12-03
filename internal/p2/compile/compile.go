package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/p2/compose"
	"github.com/ironsheep/PNut-Fusion/internal/p2/listing"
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
	o, err := newObject(s, toks)
	if err != nil {
		return nil, err
	}
	o.determinePasmMode()
	if err := o.conFirst(); err != nil {
		return nil, o.cur.at(err)
	}
	if err := o.preloadFiles(); err != nil {
		return nil, err
	}
	cfg, err := o.clockSetting(s.opts.Debug)
	if err != nil {
		return nil, err
	}
	o.clock = cfg
	if err := o.conSecond(); err != nil {
		return nil, o.cur.at(err)
	}
	if !o.pasmMode {
		if err := o.varBlocks(); err != nil {
			return nil, o.cur.at(err)
		}
	}
	if !o.pasmMode || s.opts.Debug || s.opts.Flash {
		return nil, ErrUnbuilt
	}
	if err := o.compileDat(); err != nil {
		return nil, err
	}
	return o.result()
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
	var out []listing.Symbol
	for sym := range o.main.All() {
		out = append(out, listing.Symbol{
			Type:     sym.Value.Type,
			Value:    sym.Value.Value,
			Name:     sym.Name,
			Instance: sym.Object + 1,
		})
	}
	return out
}
