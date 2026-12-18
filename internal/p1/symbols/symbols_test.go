package symbols_test

import (
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
)

// Every operation has a name of its own, and a number that is no operation is
// named by its number.
func TestOperatorNames(t *testing.T) {
	seen := map[string]symbols.Operator{}
	for op := symbols.OpRor; op <= symbols.OpLogNot; op++ {
		name := op.String()
		if other, ok := seen[name]; name == "" || ok {
			t.Errorf("operation %d is named %q, as operation %d is", uint8(op), name, uint8(other))
		}
		seen[name] = op
	}
	if got, want := (symbols.OpLogNot + 1).String(), "operator(32)"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
