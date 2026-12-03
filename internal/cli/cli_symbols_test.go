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

// A file name written straight after -D or -U, with no --, is the source
// file, not a symbol.
func TestFileNameAfterDefineIsTheSource(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"app.spin2": guardedSource})
	src := filepath.Join(dir, "app.spin2")
	for _, flags := range [][]string{{"-D", "SYM"}, {"-D", "SYM", "-U", "OTHER"}} {
		r := testkit.Run(dir, append(flags, src)...)
		if r.Code != 0 || strings.Contains(r.Stderr, "not a valid preprocessor symbol name") {
			t.Errorf("%q: exit %d, stderr:\n%s", flags, r.Code, r.Stderr)
		}
	}
}

// -D SYM, bare and presence-only, defines the symbol, so the guarded call
// compiles; without it, or with only -U SYM, the call is undefined and the
// compile fails.
func TestBareDefineGuardsTheCompile(t *testing.T) {
	for _, tc := range []struct {
		flags []string
		code  int
	}{
		{[]string{"-D", "SYM"}, 0},
		{nil, 1},
		{[]string{"-U", "SYM"}, 1},
	} {
		if r := compileGuarded(t, tc.flags...); r.Code != tc.code {
			t.Errorf("%q: exit %d, want %d\n%s", tc.flags, r.Code, tc.code, output(r))
		}
	}
}

// -D SYM_2, of letters, digits and an underscore, is accepted.
func TestDefineOfLettersDigitsAndUnderscore(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"app2.spin2": "PUB main()\n" +
		"  onlyDefinedWhenSymIsSet()\n" +
		"  repeat\n" +
		"\n" +
		"#ifdef SYM_2\n" +
		"PRI onlyDefinedWhenSymIsSet()\n" +
		"  repeat\n" +
		"#endif\n"})
	if r := testkit.Run(dir, "-D", "SYM_2", "--", filepath.Join(dir, "app2.spin2")); r.Code != 0 {
		t.Errorf("exit %d\n%s", r.Code, output(r))
	}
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
