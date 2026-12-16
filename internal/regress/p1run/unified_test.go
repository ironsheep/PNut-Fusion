package p1run

import (
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// TestUnifiedArgs checks the translation of a run to the unified command
// line: -v to -l, -d dropped, -c to --dat-only, -e to -F, -t to --tree, -u to
// -u, -p to --no-preprocess, -L and -I to -I, -M, -o, -D and -q unchanged, -b
// dropped; the top first.
func TestUnifiedArgs(t *testing.T) {
	opt := func(term p1corpus.Term, value string) p1corpus.Option {
		return p1corpus.Option{Term: term, Value: value}
	}
	for _, tc := range []struct {
		name string
		run  p1corpus.Run
		want []string
	}{
		{"every term", p1corpus.Run{Top: "top.spin", Options: []p1corpus.Option{
			opt(p1corpus.Listing, ""), opt(p1corpus.Doc, ""), opt(p1corpus.DatOnly, ""), opt(p1corpus.Eeprom, ""),
			opt(p1corpus.Tree, ""), opt(p1corpus.Unused, ""), opt(p1corpus.NoPreprocessor, ""), opt(p1corpus.Binary, ""),
			opt(p1corpus.Include, "../lib"), opt(p1corpus.EepromSize, "65536"), opt(p1corpus.Define, "X"), opt(p1corpus.Quiet, ""),
		}}, []string{"top.spin", "-l", "--dat-only", "-F", "--tree", "-u", "--no-preprocess", "-I", "../lib", "-M", "65536", "-D", "X", "-q"}},
		{"raw: -I attached and -L", p1corpus.Run{Raw: true, RawArgs: []string{"-Ilib1", "-L", "lib2", "-o", p1corpus.OutPlaceholder, "top.spin"}},
			[]string{"top.spin", "-I", "lib1", "-I", "lib2", "-o", OutName}},
		{"raw: -o attached", p1corpus.Run{Raw: true, RawArgs: []string{"-q", "-o" + p1corpus.OutPlaceholder, "top.spin"}},
			[]string{"top.spin", "-q", "-o", OutName}},
		{"raw: -M attached, -e", p1corpus.Run{Raw: true, RawArgs: []string{"-M65536", "-e", "-q", "-o", p1corpus.OutPlaceholder, "top.spin"}},
			[]string{"top.spin", "-M", "65536", "-F", "-q", "-o", OutName}},
		{"raw: an unknown letter is kept", p1corpus.Run{Raw: true, RawArgs: []string{"-z", "top.spin"}}, []string{"top.spin", "-z"}},
		{"raw: a value missing at the end stays missing", p1corpus.Run{Raw: true, RawArgs: []string{"top.spin", "-M"}}, []string{"top.spin", "-M"}},
		{"raw: -o takes -D as OpenSpin does", p1corpus.Run{Raw: true, RawArgs: []string{"top.spin", "-o", "-D"}}, []string{"top.spin", "-o", "-D"}},
		{"raw: two files", p1corpus.Run{Raw: true, RawArgs: []string{"top.spin", "child.spin"}}, []string{"top.spin", "child.spin"}},
		{"raw: nothing", p1corpus.Run{Raw: true}, nil},
	} {
		got, err := UnifiedArgs(tc.run)
		if err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("%s: UnifiedArgs = %q, %v; want %q", tc.name, got, err, tc.want)
		}
	}
	for _, term := range []p1corpus.Term{p1corpus.Symbols, p1corpus.Files, p1corpus.AltPreprocessor} {
		if _, err := UnifiedArgs(p1corpus.Run{Top: "top.spin", Options: []p1corpus.Option{{Term: term}}}); err == nil {
			t.Errorf("%s has no unified form, but UnifiedArgs translated it", term)
		}
	}
}

// TestUnifiedOutputs checks where a unified P1 run writes its image and its
// EEPROM image.
func TestUnifiedOutputs(t *testing.T) {
	for _, tc := range []struct {
		top           string
		datOnly       bool
		output        string
		image, eeprom string
	}{
		{"top.spin", false, "", "top.binary", "top.eeprom"},
		{"sub/top.spin", true, "", "sub/top.dat", "sub/top.eeprom"},
		{"top.spin", false, OutName, OutName, "top.eeprom"},
		{"sub/top.spin", false, "x.bin", "sub/x.bin", "sub/top.eeprom"},
	} {
		image, eeprom := UnifiedOutputs(tc.top, tc.datOnly, tc.output)
		if image != tc.image || eeprom != tc.eeprom {
			t.Errorf("UnifiedOutputs(%q, %v, %q) = %q, %q; want %q, %q", tc.top, tc.datOnly, tc.output, image, eeprom, tc.image, tc.eeprom)
		}
	}
}

// TestOwnStderr checks that PNut-Fusion's usage text under --openspin reads
// as OpenSpin's once the program name is set aside, and that nothing else
// changes.
func TestOwnStderr(t *testing.T) {
	for _, program := range []string{"pnuts", "pnut-fusion"} {
		own := "usage: " + program + " --openspin\n         [ -h ]                 display this help\n"
		if got := string(OwnStderr([]byte(own))); got != "usage: openspin\n         [ -h ]                 display this help\n" {
			t.Errorf("%s: OwnStderr = %q", program, got)
		}
	}
	for _, s := range []string{"", "top.spin:2: warning: x\n", "x usage: pnuts --openspin\n"} {
		if got := string(OwnStderr([]byte(s))); got != s {
			t.Errorf("OwnStderr(%q) = %q, want it unchanged", s, got)
		}
	}
}
