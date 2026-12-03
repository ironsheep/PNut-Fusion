package cli_test

import (
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

func TestVersion(t *testing.T) {
	for _, flag := range []string{"-V", "--version"} {
		r := testkit.Invocation{Dir: t.TempDir(), Version: "1.2.3"}.Run(flag)
		if r.Code != 0 {
			t.Errorf("%s: exit code %d, want 0", flag, r.Code)
		}
		if got, want := r.Stdout, "pnut-fusion v1.2.3 (Spin2 v41–v55)\n"; got != want {
			t.Errorf("%s: stdout %q, want %q", flag, got, want)
		}
		if r.Stderr != "" {
			t.Errorf("%s: stderr %q, want none", flag, r.Stderr)
		}
	}
}
