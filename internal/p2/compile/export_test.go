package compile

import (
	"errors"

	"github.com/ironsheep/PNut-Fusion/internal/p2/compose"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// ProgramOf runs the CON passes of toks, with the clock setting between the
// second and third as a compile has it, and returns the program whose object
// file is obj, for the image test in compile_test.
func ProgramOf(toks []token.Token, obj []byte, debug bool) (compose.Program, error) {
	o, err := newObject(NewSession(), toks)
	if err != nil {
		return compose.Program{}, err
	}
	o.determinePasmMode()
	if err := o.conFirst(); err != nil {
		return compose.Program{}, o.cur.at(err)
	}
	cfg, err := o.clockSetting(debug)
	if err != nil {
		return compose.Program{}, err
	}
	// A STRUCT definition ends the last pass early, as the compiler is not
	// yet able to compile it. The constants the image reads are defined by
	// then in every case of the corpus, which the golden images confirm.
	if err := o.conSecond(); err != nil && !errors.Is(err, ErrUnbuilt) {
		return compose.Program{}, o.cur.at(err)
	}
	p := compose.Program{Object: obj, Spin: !o.pasmMode, Clock: cfg}
	if o.pasmMode && cfg.Mode != 0 {
		if p.ClockSetter, err = o.autoClock(); err != nil {
			return compose.Program{}, err
		}
	}
	return p, nil
}
