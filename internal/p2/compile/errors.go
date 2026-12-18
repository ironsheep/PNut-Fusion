package compile

import (
	"errors"
	"strconv"

	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// Error is a compile error: its message and the position it is reported
// at, which is that of the token the compiler had read last when it found
// the error. It is an errlist.Placed, by its file, line and column, which is
// what a compile that reports more than its first error keeps it by: two
// errors with the same place and text are one report.
type Error struct {
	Msg string
	Pos token.Pos
}

var _ errlist.Placed = (*Error)(nil)

func (e *Error) Error() string { return e.Msg }

// Place is the file, by its document's number, the line and the column the
// error is reported at.
func (e *Error) Place() (file string, line, column int) {
	return strconv.Itoa(e.Pos.File), e.Pos.Line, e.Pos.Col
}

// ErrReported is the end of a compile because of an error whose diagnostics
// the object loader has already given. The caller says nothing more.
var ErrReported = errors.New("error reported")

// at gives err the position of the cursor's current token, unless it has a
// position already. A stage below the cursor (the folder, the float
// package) returns its text alone, and the position is added here, as the
// error leaves the step that met it. An error that is in the compile's list
// already has no position to add.
func (c *cursor) at(err error) error {
	if err == nil || errors.Is(err, ErrReported) || errors.Is(err, errNotConstant) || errors.Is(err, errlist.ErrRecorded) {
		return err
	}
	if e, ok := errors.AsType[*Error](err); ok {
		return e
	}
	return &Error{Msg: err.Error(), Pos: c.cur.Pos}
}
