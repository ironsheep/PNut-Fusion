package cli_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// An -I folder written in another letter case than the disk's is found for an
// #include and an OBJ, on both targets, on every host.
func TestIncludeFolderInAnotherLetterCase(t *testing.T) {
	probe := t.TempDir()
	if err := os.WriteFile(filepath.Join(probe, "case-probe"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(probe, "CASE-PROBE")); err == nil {
		t.Skip("the temporary folder ignores letter case")
	}
	cases := []struct {
		name  string
		files testkit.Files
		src   string
		dir   string
	}{
		{"P2 include", testkit.Files{
			"lib/libinc.spin2": "CON LIBC = 3\n",
			"b.spin2":          "#include \"libinc\"\nPUB main() | x\n  x := LIBC\n",
		}, "b.spin2", "LIB"},
		{"P2 OBJ", testkit.Files{
			"objs/child.spin2": "PUB f() : r\n  r := 1\n",
			"d.spin2":          "OBJ c : \"child\"\nPUB main() | x\n  x := c.f()\n",
		}, "d.spin2", "OBJS"},
		{"P1 include", testkit.Files{
			"lib/libinc.spin": "CON\n  LIBC = 3\n",
			"b.spin":          "#include \"libinc.spin\"\nPUB main | x\n  x := LIBC\n",
		}, "b.spin", "LIB"},
		{"P1 OBJ", testkit.Files{
			"objs/child.spin": "PUB f\n  return 1\n",
			"d.spin":          "OBJ\n  c : \"child\"\nPUB main | x\n  x := c.f\n",
		}, "d.spin", "OBJS"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := testkit.Dir(t, c.files)
			if r := testkit.Run(dir, "-q", "-I", c.dir, "--", c.src); r.Code != 0 {
				t.Errorf("-I %s: exit %d, stderr %q", c.dir, r.Code, r.Stderr)
			}
			if r := testkit.Run(dir, "-q", "-I", filepath.Join(dir, c.dir), "--", c.src); r.Code != 0 {
				t.Errorf("-I %s: exit %d, stderr %q", filepath.Join(dir, c.dir), r.Code, r.Stderr)
			}
		})
	}
}
