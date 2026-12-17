package compile

import (
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// A compile error is placed by its document's number, its line and the column
// of its token, so that two errors on one line are told apart; a lexer's error
// has no column.
func TestErrorsArePlacedToTheColumn(t *testing.T) {
	for _, tc := range []struct {
		err          errlist.Placed
		file         string
		line, column int
	}{
		{&Error{Msg: "Undefined symbol", Pos: token.Pos{File: 2, Line: 7, Offset: 11, Col: 13}}, "2", 7, 13},
		{&token.Error{File: 3, Line: 9, Msg: "Unterminated comment"}, "3", 9, 0},
	} {
		if file, line, column := tc.err.Place(); file != tc.file || line != tc.line || column != tc.column {
			t.Errorf("%T placed at %s:%d:%d, want %s:%d:%d", tc.err, file, line, column, tc.file, tc.line, tc.column)
		}
	}
}
