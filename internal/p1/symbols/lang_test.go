package symbols_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// langSources are the sources of the language-feature cases of the P1 corpus,
// one folder to a family.
const langSources = "../../../testdata/p1/*/lang_*/*.spin"

// tokensOf returns the built-in names that are tokens of src, a source file.
func tokensOf(t *testing.T, name string, src []byte) map[string]bool {
	t.Helper()
	text, ok := token.FromFile(src)
	if !ok {
		t.Fatalf("%s: not a source OpenSpin reads", name)
	}
	f := token.Lex(filepath.Base(name), text)
	if f.Err != nil {
		t.Fatalf("%s:%d:%d: %s", name, f.Err.Pos.Line, f.Err.Pos.Col, f.Err.Msg)
	}
	seen := make(map[string]bool)
	for _, tok := range f.Tokens {
		if _, ok := symbols.Builtin(tok.Name); ok {
			seen[tok.Name] = true
		}
	}
	return seen
}

// uncovered returns, in table order, the built-ins that are a token of none of
// the sources.
func uncovered(t *testing.T, sources map[string][]byte) []string {
	t.Helper()
	seen := make(map[string]bool)
	for name, src := range sources {
		for b := range tokensOf(t, name, src) {
			seen[b] = true
		}
	}
	var missing []string
	for _, e := range symbols.Builtins {
		if !seen[e.Name] {
			missing = append(missing, e.Name)
		}
	}
	return missing
}

// Every built-in is compiled at least once by the language-feature cases.
func TestEveryBuiltinIsCompiled(t *testing.T) {
	paths, err := filepath.Glob(langSources)
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatalf("no source matches %s", langSources)
	}
	sources := make(map[string][]byte, len(paths))
	for _, p := range paths {
		if sources[p], err = os.ReadFile(p); err != nil {
			t.Fatal(err)
		}
	}
	missing := uncovered(t, sources)
	if len(missing) > 0 {
		t.Errorf("%d built-ins are a token in none of the %d language-feature sources: %s",
			len(missing), len(paths), strings.Join(missing, " "))
	}
	t.Logf("%d of %d built-ins are a token of a language-feature source", len(symbols.Builtins)-len(missing), len(symbols.Builtins))
}

// A name left out of the sources is the one the check names, in every spelling
// the table has: a word, a punctuation mark and an operator.
func TestUncoveredNamesWhatIsMissing(t *testing.T) {
	var names []string
	for _, e := range symbols.Builtins {
		names = append(names, e.Name)
	}
	for _, left := range []string{"LOCKCLR", "--", ".", "#>", "if_always", "xtal3"} {
		var kept []string
		for _, n := range names {
			if !strings.EqualFold(n, left) {
				kept = append(kept, n)
			}
		}
		src := []byte(strings.Join(kept, "\n") + "\n")
		got := uncovered(t, map[string][]byte{"synthetic.spin": src})
		if want := []string{strings.ToUpper(left)}; !slices.Equal(got, want) {
			t.Errorf("without %q the check names %q, want %q", left, got, want)
		}
	}
	whole := []byte(strings.Join(names, "\n") + "\n")
	if got := uncovered(t, map[string][]byte{"synthetic.spin": whole}); len(got) != 0 {
		t.Errorf("with every name the check names %q", got)
	}
}
