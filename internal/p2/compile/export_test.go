package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/p2/compose"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// VerifyReplays sets whether the sessions made after it check every replay
// of a kept block compile against a real compile, for the corpus tests in
// compile_test. It returns the setting it replaced.
func VerifyReplays(on bool) bool { return verifyReplays.Swap(on) }

// BlockCompiles is the number of flow-control blocks the session compiled,
// each until its size settled, replays not counted.
func (s *Session) BlockCompiles() int { return s.blockCompiles }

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
	if err := o.conSecond(); err != nil {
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
