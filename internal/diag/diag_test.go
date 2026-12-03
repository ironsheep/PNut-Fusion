package diag_test

import (
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/diag"
)

func TestString(t *testing.T) {
	for _, c := range []struct {
		d    diag.Diagnostic
		want string
	}{
		{diag.Diagnostic{File: "a.spin2", Line: 3, Msg: "Divide by zero (m145)"}, "a.spin2:3:error:Divide by zero (m145)"},
		{diag.Diagnostic{File: "sub/b.spin2", Line: 12, Severity: diag.Warning, Msg: "w"}, "sub/b.spin2:12:warning:w"},
	} {
		if got := c.d.String(); got != c.want {
			t.Errorf("String() = %q, want %q", got, c.want)
		}
	}
}
