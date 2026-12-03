package cmdline

import (
	"slices"
	"strings"
	"unicode/utf16"
)

// Suggestions are offered for an unknown long option the way commander
// does: every long flag in the table is a candidate, compared without its
// leading "--" by optimal string alignment distance, counted in UTF-16 code
// units as JavaScript counts them.
const (
	maxSuggestDistance = 3   // a candidate further away is never offered
	minSimilarity      = 0.4 // (length - distance) / length must exceed this
)

// suggest returns the long flags closest to flag, an unknown option, sorted
// as JavaScript's localeCompare sorts them. Only a flag starting with "--"
// gets suggestions.
func suggest(flag string) []string {
	word, ok := strings.CutPrefix(flag, "--")
	if !ok {
		return nil
	}
	w := utf16.Encode([]rune(word))
	var similar []string
	best := maxSuggestDistance
	for i := range table {
		candidate := strings.TrimPrefix(table[i].long, "--")
		c := utf16.Encode([]rune(candidate))
		if len(c) <= 1 {
			continue
		}
		d := editDistance(w, c)
		length := max(len(w), len(c))
		if float64(length-d)/float64(length) <= minSimilarity {
			continue
		}
		switch {
		case d < best:
			best = d
			similar = []string{candidate}
		case d == best:
			similar = append(similar, candidate)
		}
	}
	slices.SortStableFunc(similar, localeCompare)
	for i := range similar {
		similar[i] = "--" + similar[i]
	}
	return similar
}

// editDistance is the optimal string alignment distance between a and b:
// insertions, deletions, substitutions and transpositions of adjacent
// units each cost one, and no substring is edited twice. Strings whose
// lengths differ by more than maxSuggestDistance are as far apart as the
// longer one is long.
func editDistance(a, b []uint16) int {
	if abs(len(a)-len(b)) > maxSuggestDistance {
		return max(len(a), len(b))
	}
	d := make([][]int, len(a)+1)
	for i := range d {
		d[i] = make([]int, len(b)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for j := 1; j <= len(b); j++ {
		for i := 1; i <= len(a); i++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[len(a)][len(b)]
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// localeCompare orders option names as JavaScript's default localeCompare
// (the ICU root collation) does for the characters option names use:
// letters compare without regard to case, digits come before letters and
// "-" before both, and only when two names are otherwise equal does a
// lower-case letter sort before its upper-case form.
func localeCompare(a, b string) int {
	if c := slices.Compare(collationKey(a, true), collationKey(b, true)); c != 0 {
		return c
	}
	return slices.Compare(collationKey(a, false), collationKey(b, false))
}

// collationKey maps s to weights that compare as the collation does: at
// the primary level case is ignored; at the tertiary level a lower-case
// letter weighs less than an upper-case one.
func collationKey(s string, primary bool) []int {
	key := make([]int, 0, len(s))
	for _, r := range s {
		lower := r
		if 'A' <= r && r <= 'Z' {
			lower = r - 'A' + 'a'
		}
		var w int
		switch {
		case primary && r == '-':
			w = 0
		case primary && '0' <= r && r <= '9':
			w = 1 + int(r-'0')
		case primary && 'a' <= lower && lower <= 'z':
			w = 11 + int(lower-'a')
		case primary:
			w = 100 + int(r)
		case 'A' <= r && r <= 'Z':
			w = 1
		}
		key = append(key, w)
	}
	return key
}
