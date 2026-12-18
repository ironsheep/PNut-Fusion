package token_test

import (
	"slices"
	"testing"
)

// A list item ends at the comma after it, outside parentheses and brackets, or at
// the end of its line; a failed item also ends past the element the failure was
// found at, and takes the names that may have been definitions of their own.
func TestFailedItemEnds(t *testing.T) {
	cases := []struct {
		name, src string
		from, at  int
		end       int
		hidden    []string
	}{
		{"comma", "CON\n  A = 5 5, B = 3\n", 2, 5, 6, nil},
		{"end of line", "CON\n  A = 5 5\n  B = 3\n", 2, 5, 6, nil},
		{"comma in parentheses", "CON\n  A = (5, B = 3\n  C = 4\n", 2, 5, 10, []string{"B"}},
		{"run on", "CON\n  A = 5 +\n  B = A * 2\n  C = 1\n", 2, 7, 12, []string{"B"}},
		{"a use after a comma in parentheses", "CON\n  A = f(1, X) 5\n", 2, 9, 11, nil},
	}
	for _, c := range cases {
		f := lex(c.src)
		if f.Err != nil {
			t.Fatalf("%s: %v", c.name, f.Err)
		}
		end, hidden := f.FailedItem(c.from, c.at)
		if end != c.end || !slices.Equal(hidden, c.hidden) {
			t.Errorf("%s: item ends at %d with hidden %q, want %d with %q", c.name, end, hidden, c.end, c.hidden)
		}
	}
}
