package cli_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// These cases follow PNut-TS's CLI-tests/pnut-ts-cli-symbols.test.ts: -D
// and -U take a presence-only symbol name, and any other form is refused
// with a diagnostic and a non-zero exit.

// guardedSource compiles only when SYM is defined: main calls a method
// that exists only under #ifdef SYM.
const guardedSource = "PUB main()\n" +
	"  onlyDefinedWhenSymIsSet()\n" +
	"  repeat\n" +
	"\n" +
	"#ifdef SYM\n" +
	"PRI onlyDefinedWhenSymIsSet()\n" +
	"  repeat\n" +
	"#endif\n"

// compileGuarded writes app.spin2 and runs flags, then "--" and its path.
func compileGuarded(t *testing.T, flags ...string) testkit.Result {
	t.Helper()
	dir := testkit.Dir(t, testkit.Files{"app.spin2": guardedSource})
	args := append(append(flags, "--"), filepath.Join(dir, "app.spin2"))
	return testkit.Run(dir, args...)
}

func TestSymbolWithValueIsRefusedForDefine(t *testing.T) {
	r := compileGuarded(t, "-D", "SYM=1")
	if r.Code != 1 {
		t.Errorf("exit code %d, want 1", r.Code)
	}
	for _, want := range []string{"-D SYM=1", "-D SYM"} {
		if !strings.Contains(r.Stderr, want) {
			t.Errorf("stderr lacks %q:\n%s", want, r.Stderr)
		}
	}
}

func TestSymbolWithValueIsRefusedForUndefine(t *testing.T) {
	r := compileGuarded(t, "-U", "SYM=1")
	if r.Code != 1 || !strings.Contains(r.Stderr, "-U SYM=1") {
		t.Errorf("exit %d, stderr:\n%s", r.Code, r.Stderr)
	}
}

func TestSymbolWithLeadingDigitIsRefused(t *testing.T) {
	r := compileGuarded(t, "-D", "1ABC")
	if r.Code != 1 || !strings.Contains(r.Stderr, "-D 1ABC") ||
		!strings.Contains(r.Stderr, "not a valid preprocessor symbol name") {
		t.Errorf("exit %d, stderr:\n%s", r.Code, r.Stderr)
	}
}

func TestSymbolWithHyphenIsRefused(t *testing.T) {
	r := compileGuarded(t, "-D", "FOO-BAR")
	if r.Code != 1 || !strings.Contains(r.Stderr, "-D FOO-BAR") ||
		!strings.Contains(r.Stderr, "not a valid preprocessor symbol name") {
		t.Errorf("exit %d, stderr:\n%s", r.Code, r.Stderr)
	}
}

func TestEmptySymbolIsRefused(t *testing.T) {
	r := compileGuarded(t, "-D", "")
	if r.Code != 1 || !strings.Contains(r.Stderr, "not a valid preprocessor symbol name") {
		t.Errorf("exit %d, stderr:\n%s", r.Code, r.Stderr)
	}
}
