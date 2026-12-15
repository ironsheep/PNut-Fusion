package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// -o with an absolute name writes the image there, on both targets, when the
// command runs in a folder that is neither the source's nor the output's: the
// image is not written beside the source under its default name.
func TestOutputAbsoluteName(t *testing.T) {
	cases := []struct {
		name   string
		src    string
		text   string
		target string // the target option, if the source's extension does not choose it
		image  string // the image written when -o is not given
	}{
		{"P2", "src/a.spin2", "PUB main() | x\n  x := 1\n", "", "a.bin"},
		{"P1", "src/a.spin", "PUB main | x\n  x := 1\n", "", "a.binary"},
		{"P1 named", "src/a.spin", "PUB main | x\n  x := 1\n", "-p1", "a.binary"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			work := testkit.Dir(t, testkit.Files{c.src: c.text})
			out := filepath.Join(t.TempDir(), "made", "image")
			if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
				t.Fatal(err)
			}
			args := []string{"-q", "-o", out}
			if c.target != "" {
				args = append(args, c.target)
			}
			r := testkit.Run(work, append(args, "--", c.src)...)
			if r.Code != 0 {
				t.Fatalf("exit %d, stderr %q", r.Code, r.Stderr)
			}
			if !strings.Contains(r.Stdout+r.Stderr, "Wrote "+out+" (") {
				t.Errorf("output %q does not name %s", r.Stdout+r.Stderr, out)
			}
			if info, err := os.Stat(out); err != nil || info.Size() == 0 {
				t.Errorf("no image at %s: %v", out, err)
			}
			beside := filepath.Join(work, filepath.Dir(c.src), c.image)
			if _, err := os.Stat(beside); err == nil {
				t.Errorf("an image was also written beside the source, %s", beside)
			}
		})
	}
}
