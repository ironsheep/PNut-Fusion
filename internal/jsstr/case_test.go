package jsstr

import (
	"strings"
	"testing"
)

func TestToUpper(t *testing.T) {
	// Expected values are what "…".toUpperCase() gives in Node.
	for _, tc := range []struct{ in, want string }{
		{"", ""},
		{"abc_Def09", "ABC_DEF09"},
		{"stra\U000000DFe", "STRASSE"}, // sharp s becomes two letters
		{"\U000000FF\U000000B5", "\U00000178\U0000039C"}, // y diaeresis, micro sign: one letter each
		{"\U0000FB03", "FFI"},                            // ffi ligature becomes three
		{"\U00001FB3", "\U00000391\U00000399"},           // alpha with ypogegrammeni
		{"caf\U000000E9", "CAF\U000000C9"},               // a plain Latin-1 letter
		{"\U00000131", "I"},                              // dotless i
	} {
		if got := ToUpper(tc.in); got != tc.want {
			t.Errorf("ToUpper(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if got := strings.ToUpper("stra\U000000DFe"); got == "STRASSE" {
		t.Errorf("strings.ToUpper now folds sharp s: jsstr.ToUpper is no longer needed")
	}
}

func TestHasPrefixFold(t *testing.T) {
	for _, tc := range []struct {
		s, prefix string
		want      bool
	}{
		{"#DEFINE x", "#define", true},
		{"#define", "#define", true},
		{"#defin", "#define", false},
		{"", "a", false},
		{"anything", "", true},
		{"\U0000017Fome", "some", false}, // long s is not "s" here, though it is under Go's (?i)
		{"\U0000212Aa", "ka", false},     // Kelvin sign is not "k"
	} {
		if got := HasPrefixFold(tc.s, tc.prefix); got != tc.want {
			t.Errorf("HasPrefixFold(%q, %q) = %v, want %v", tc.s, tc.prefix, got, tc.want)
		}
	}
}

func TestLowerASCII(t *testing.T) {
	if got, want := LowerASCII("DeFine_\U000000C9"), "define_\U000000C9"; got != want {
		t.Errorf("LowerASCII = %q, want %q", got, want)
	}
}

func TestTrimEnd(t *testing.T) {
	// trimEnd removes U+FEFF and U+00A0 but not U+0085.
	if got, want := TrimEnd("a \U000000A0\U0000FEFF\t"), "a"; got != want {
		t.Errorf("TrimEnd = %q, want %q", got, want)
	}
	if got, want := TrimEnd("a\U00000085"), "a\U00000085"; got != want {
		t.Errorf("TrimEnd kept NEL: got %q, want %q", got, want)
	}
	if got, want := TrimEnd("  a"), "  a"; got != want {
		t.Errorf("TrimEnd must keep leading space: got %q", got)
	}
}
