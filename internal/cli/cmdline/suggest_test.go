package cmdline

import (
	"errors"
	"slices"
	"testing"
)

// TestSuggestions checks the "Did you mean" suggestions for unknown long
// options. Each row's observed field is the line pnut-ts 1.55.13 printed
// for the same argument (the names it suggests are the same here except
// for --regression's choices, which do not affect them).
func TestSuggestions(t *testing.T) {
	for _, tc := range []struct {
		arg      string
		want     []string
		observed string
	}{
		{"--define", []string{"--Define"}, "(Did you mean --Define?)"},
		{"--Defin", []string{"--Define"}, "(Did you mean --Define?)"},
		{"--cach", []string{"--cache"}, "(Did you mean --cache?)"},
		{"--hlp", []string{"--help"}, "(Did you mean --help?)"},
		{"--lst", []string{"--list"}, "(Did you mean --list?)"},
		{"--version=1", []string{"--version"}, "(Did you mean --version?)"},
		{"--list=1", []string{"--list"}, "(Did you mean --list?)"},
		{"--de", nil, "no suggestion line"},
		{"--bogus", nil, "no suggestion line"},
		{"--help=foo", nil, "no suggestion line"},
		{"--regressxyz", []string{"--regression"}, "(Did you mean --regression?), at distance 3"},
		{"--cache-dlar", []string{"--cache-clear", "--cache-dir"}, "(Did you mean one of --cache-clear, --cache-dir?)"},
		{"--cache-d", []string{"--cache", "--cache-dir"}, "(Did you mean one of --cache, --cache-dir?)"},
		{"-x", nil, "short options get no suggestion"},
	} {
		_, err := Parse([]string{tc.arg})
		var usage *UsageError
		if !errors.As(err, &usage) {
			t.Fatalf("Parse(%q): %v, want an unknown option", tc.arg, err)
		}
		if !slices.Equal(usage.Suggestions, tc.want) {
			t.Errorf("Parse(%q) suggests %q, want %q (pnut-ts: %s)", tc.arg, usage.Suggestions, tc.want, tc.observed)
		}
	}
}

func TestEditDistance(t *testing.T) {
	u := func(s string) []uint16 {
		var out []uint16
		for _, r := range s {
			out = append(out, uint16(r))
		}
		return out
	}
	for _, tc := range []struct {
		a, b string
		want int
	}{
		{"", "", 0},
		{"abc", "abc", 0},
		{"abc", "acb", 1},    // one transposition
		{"ca", "abc", 3},     // OSA does not edit a transposed pair again
		{"lst", "list", 1},   // one insertion
		{"cach", "cache", 1}, // one insertion
		{"regressxyz", "regression", 3},
		{"a", "abcdef", 6}, // lengths differ by more than 3
	} {
		if got := editDistance(u(tc.a), u(tc.b)); got != tc.want {
			t.Errorf("editDistance(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

// TestLocaleCompare checks the order of names that JavaScript's
// localeCompare gives: ['cache-dir', 'cachex', 'Define', 'debug', 'cache',
// 'define', 'cache-clear'].sort((a, b) => a.localeCompare(b)) in Node 24 is
// cache, cache-clear, cache-dir, cachex, debug, define, Define.
func TestLocaleCompare(t *testing.T) {
	names := []string{"cache-dir", "cachex", "Define", "debug", "cache", "define", "cache-clear"}
	slices.SortStableFunc(names, localeCompare)
	want := []string{"cache", "cache-clear", "cache-dir", "cachex", "debug", "define", "Define"}
	if !slices.Equal(names, want) {
		t.Errorf("sorted %q, want %q", names, want)
	}
}
