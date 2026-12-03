package cli_test

import (
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// childUsesFeature is a child object that calls a method which exists only
// when USE_FEATURE is defined for it.
const childUsesFeature = "PUB dummy()\n  onlyDefinedWhenFeatureIsSet()\n\n#ifdef USE_FEATURE\nPRI onlyDefinedWhenFeatureIsSet()\n  repeat\n#endif\n"

// A symbol the top file exports reaches the #ifdef of the child object it
// names, and the compile succeeds only because it does.
func TestExportdefReachesAChildIfdef(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin2":   "#pragma exportdef USE_FEATURE\n#define USE_FEATURE\n\nOBJ\n  child : \"child.spin2\"\n\nPUB main()\n  child.dummy()\n",
		"child.spin2": childUsesFeature,
	})
	if r := testkit.Run(dir, "-q", "--", "top.spin2"); r.Code != 0 {
		t.Errorf("exit %d, stderr %q", r.Code, r.Stderr)
	}
}

// Without the export the child does not see the symbol: the same program
// fails. Measured on pnut-ts 1.55.12 the error is
// "child.spin2:2:error:Expected an instruction or variable".
func TestWithoutExportdefAChildDoesNotSeeTheSymbol(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin2":   "#define USE_FEATURE\n\nOBJ\n  child : \"child.spin2\"\n\nPUB main()\n  child.dummy()\n",
		"child.spin2": childUsesFeature,
	})
	r := testkit.Run(dir, "-q", "--", "top.spin2")
	if want := "child.spin2:2:error:Expected an instruction or variable\r\n"; r.Code != 1 || r.Stderr != want {
		t.Errorf("exit %d, stderr %q, want %q", r.Code, r.Stderr, want)
	}
}

// A child that uses an exported symbol as the value of an OBJ file name is
// told the symbol carries presence only. Measured on pnut-ts 1.55.12, the one
// error line, naming the child.
func TestAChildUsingAnExportedSymbolAsAFileNameIsRefused(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin2":     "#define MEMDRIVER \"driver2.spin2\"\n#pragma exportdef MEMDRIVER\n\nOBJ\n  child : \"child.spin2\"\n\nPUB main()\n  child.dummy()\n",
		"child.spin2":   "OBJ\n  driver : MEMDRIVER\n\nPUB dummy()\n  driver.hello()\n",
		"driver2.spin2": "PUB hello()\n",
	})
	r := testkit.Run(dir, "-q", "--", "top.spin2")
	if r.Code != 1 || !strings.HasPrefix(r.Stderr, "child.spin2:2:error:") ||
		!strings.Contains(r.Stderr, `"MEMDRIVER" is a preprocessor symbol`) || !strings.Contains(r.Stderr, "presence only") {
		t.Errorf("exit %d, stderr %q", r.Code, r.Stderr)
	}
}
