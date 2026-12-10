package mapfile_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// Map output for sources the shape matrix does not reach: a PASM image with
// no named symbols, a source file whose name has a space, and overrides that
// are floats.

func TestPasmImageWithNoLabels(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"nolabels.spin2": "{Spin2_v55}\nDAT\n  org\n  nop\n"})
	build(t, dir, "nolabels.spin2", "-m")
	text := readMap(t, dir, "nolabels.spin2")
	if !strings.Contains(text, "=== SYMBOL INDEX ===\n\n  (none)\n") {
		t.Error("the SYMBOL INDEX is not (none)")
	}
	if !strings.Contains(text, "=== ADDRESS INDEX ===") {
		t.Error("no ADDRESS INDEX")
	}
	if !regexp.MustCompile(`\$00000 {3}IMAGE {2}#1 {5}\(start\)`).MatchString(text) {
		t.Errorf("the ADDRESS INDEX has no one-row IMAGE (start):\n%s", section(text, "ADDRESS INDEX", "SYMBOL INDEX"))
	}
}

func TestSourceNameWithASpaceAndFloatOverrides(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"my child.spin2": "CON\n  SCALE = 1.0\n  TINY = 1.0\nPUB compute() : v\n  v := round(SCALE * TINY)\n",
		"top.spin2": "{Spin2_v55}\nCON\n  _CLKFREQ = 160_000_000\nOBJ\n" +
			"  c1 : \"my child\" | SCALE = 1.0e10, TINY = 1.0e-7\n  c2 : \"my child\" | SCALE = 12345.5\n" +
			"PUB main() | i\n  i := c1.compute() + c2.compute()\n",
	})
	build(t, dir, "top.spin2", "-m")
	text := readMap(t, dir, "top.spin2")
	if !strings.Contains(text, "my%20child.spin2") {
		t.Error("the file name is not written with %20")
	}
	if strings.Contains(text, "my child.spin2") {
		t.Error("the file name is written with its space")
	}
	for _, want := range []string{"SCALE=10000000000.0,TINY=0.0000001", "SCALE=12345.5"} {
		if !strings.Contains(text, want) {
			t.Errorf("no %s in the map", want)
		}
	}
}
