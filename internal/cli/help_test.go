package cli_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// helpVersion is the version testdata/help.txt shows. The test stamps it into
// the run, so it does not follow the release.
const helpVersion = "0.4.0"

// TestHelp checks that --help writes exactly testdata/help.txt, whatever the
// terminal: the layout is fixed at 80 columns.
func TestHelp(t *testing.T) {
	want, err := os.ReadFile(filepath.Join("testdata", "help.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"-h", "--help"} {
		r := testkit.Invocation{Dir: t.TempDir(), Version: helpVersion}.Run(flag)
		if r.Code != 0 {
			t.Errorf("%s: exit code %d, want 0", flag, r.Code)
		}
		if r.Stdout != string(want) {
			t.Errorf("%s: stdout differs from testdata/help.txt\n got: %q\nwant: %q", flag, r.Stdout, want)
		}
		if r.Stderr != "" {
			t.Errorf("%s: stderr %q, want none", flag, r.Stderr)
		}
	}
}
