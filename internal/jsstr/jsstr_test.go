package jsstr

import (
	"reflect"
	"regexp"
	"testing"
	"unicode"
)

// Expected values below were worked out from the JavaScript semantics of
// the expression named in each case.

func TestSplitLines(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want []string
	}{
		{"", []string{""}},
		{"a", []string{"a"}},
		{"a\r\nb\rc\nd", []string{"a", "b", "c", "d"}},
		{"a\n\rb", []string{"a", "", "b"}},
		{"a\r\n", []string{"a", ""}},
		{"a \t\n", []string{"a \t", ""}},
	} {
		if got := SplitLines(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("SplitLines(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestSplitSpaceLF(t *testing.T) {
	// "a  \r\n\n  b\nc".split(/\s*\r?\n/) -> ["a", "  b", "c"]
	if got, want := SplitSpaceLF("a  \r\n\n  b\nc"), []string{"a", "  b", "c"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	// a trailing newline leaves an empty last piece
	if got := SplitSpaceLF("x\n"); !reflect.DeepEqual(got, []string{"x", ""}) {
		t.Errorf("got %q", got)
	}
	// a lone CR is whitespace, not a separator
	if got := SplitSpaceLF("a\rb"); !reflect.DeepEqual(got, []string{"a\rb"}) {
		t.Errorf("lone CR: got %q", got)
	}
}

func TestSplitSpaceCR(t *testing.T) {
	// a bare \n never splits
	if got := SplitSpaceCR("a\nb"); !reflect.DeepEqual(got, []string{"a\nb"}) {
		t.Errorf("bare LF: got %q", got)
	}
	// "a \r\n\r\nb\rc".split(/\s*\r\n|\s*\r/) -> ["a", "b", "c"]
	if got := SplitSpaceCR("a \r\n\r\nb\rc"); !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Errorf("got %q", got)
	}
	// "a\r\n\rb": the \r\n alternative ends the match, the lone \r then
	// splits again -> ["a", "", "b"]
	if got := SplitSpaceCR("a\r\n\rb"); !reflect.DeepEqual(got, []string{"a", "", "b"}) {
		t.Errorf("got %q", got)
	}
}

func TestTrim(t *testing.T) {
	// U+FEFF, U+00A0 and U+3000 are JS whitespace
	if got := Trim(string([]rune{0xFEFF, 0x00A0, ' ', 'x', ' ', 0x3000})); got != "x" {
		t.Errorf("got %q", got)
	}
	// U+0085 (NEL) is not
	nel := string(rune(0x0085)) + "x"
	if got := Trim(nel); got != nel {
		t.Errorf("got %q", got)
	}
}

func TestLen(t *testing.T) {
	for s, want := range map[string]int{
		"": 0, "abc": 3,
		string([]rune{'d', 0x00E9, 0x20AC}): 3,
		string(rune(0x1F600)):               2, // a surrogate pair
		"a\xffb":                            3, // a byte that is not UTF-8 reads as U+FFFD
	} {
		if got := Len(s); got != want {
			t.Errorf("Len(%q) = %d, want %d", s, got, want)
		}
	}
}

// TestSpaceClassMatchesIsSpace holds the regexp class and the predicate to
// the same set over U+0000-U+00FF, U+1600-U+3100 and around U+FEFF, the
// ranges that hold every rune either accepts.
func TestSpaceClassMatchesIsSpace(t *testing.T) {
	class := regexp.MustCompile(`^` + SpaceClass + `$`)
	check := func(r rune) {
		if got, want := class.MatchString(string(r)), IsSpace(r); got != want {
			t.Errorf("U+%04X: SpaceClass %v, IsSpace %v", r, got, want)
		}
	}
	for r := rune(0); r <= 0x00FF; r++ {
		check(r)
	}
	for r := rune(0x1600); r <= 0x3100; r++ {
		check(r)
	}
	for _, r := range []rune{0xFEFE, 0xFEFF, 0xFF00} {
		check(r)
	}
	if !IsSpace(0xFEFF) || IsSpace(0x0085) || !unicode.IsSpace(0x0085) {
		t.Error("IsSpace must take U+FEFF and refuse U+0085, which Go counts as space")
	}
}

func TestDotClass(t *testing.T) {
	dot := regexp.MustCompile(`^` + DotClass + `$`)
	for _, r := range []rune{'\n', '\r', 0x2028, 0x2029} {
		if dot.MatchString(string(r)) {
			t.Errorf("U+%04X matched JS '.'", r)
		}
	}
	for _, r := range []rune{'a', ' ', '\t', '\v', 0x0085, 0xFEFF} {
		if !dot.MatchString(string(r)) {
			t.Errorf("U+%04X did not match JS '.'", r)
		}
	}
}
