package compile

import (
	"errors"

	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// Error is a compile error: its message and the position it is reported
// at, which is that of the token the compiler had read last when it found
// the error.
type Error struct {
	Msg string
	Pos token.Pos
}

func (e *Error) Error() string { return e.Msg }

// ErrUnbuilt is the end of a compile that reached a part of the language
// this compiler does not compile yet. No output is written for it.
var ErrUnbuilt = errors.New("compiler not implemented yet")

// ErrReported is the end of a compile because of an error whose diagnostics
// the object loader has already given. The caller says nothing more.
var ErrReported = errors.New("error reported")

// at gives err the position of the cursor's current token, unless it has a
// position already. A stage below the cursor (the folder, the float
// package) returns its text alone, and the position is added here, as the
// error leaves the step that met it.
func (c *cursor) at(err error) error {
	if err == nil || errors.Is(err, ErrUnbuilt) || errors.Is(err, ErrReported) || errors.Is(err, errNotConstant) {
		return err
	}
	if e, ok := errors.AsType[*Error](err); ok {
		return e
	}
	return &Error{Msg: err.Error(), Pos: c.cur.Pos}
}
