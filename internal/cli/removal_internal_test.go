package cli

import (
	"errors"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/prune"
)

// A build removal made larger is an internal error of the removal, and no
// report is made of it: the report never says a build freed less than nothing.
func TestRemovalRefusesANegativeFigure(t *testing.T) {
	before := prune.Bytes{Program: 100, Variables: 40}
	cases := []struct {
		name  string
		after prune.Bytes
		ok    bool
	}{
		{"smaller", prune.Bytes{Program: 90, Variables: 36}, true},
		{"equal", before, true},
		{"larger program", prune.Bytes{Program: 140, Variables: 40}, false},
		{"larger variables", prune.Bytes{Program: 100, Variables: 41}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out := prune.Outcome[int]{Off: prune.Applied, Bytes: before}
			rem, err := newRemoval(out, tc.after)
			if tc.ok {
				if err != nil || rem == nil {
					t.Fatalf("newRemoval = %v, %v; want a removal", rem, err)
				}
				return
			}
			var internal *prune.InternalError
			if !errors.As(err, &internal) || rem != nil || !strings.Contains(err.Error(), "larger") {
				t.Errorf("newRemoval = %v, %v; want an *prune.InternalError saying the program is larger", rem, err)
			}
		})
	}
}

// A build removal was not applied to is the default one, and its sizes are not
// compared.
func TestRemovalNotAppliedHasNoFigure(t *testing.T) {
	out := prune.Outcome[int]{Off: prune.NoRoot, Bytes: prune.Bytes{Program: 10}}
	if rem, err := newRemoval(out, prune.Bytes{Program: 20}); err != nil || rem == nil {
		t.Errorf("newRemoval = %v, %v; want a removal", rem, err)
	}
}
