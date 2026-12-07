package p1run

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

func TestOpenSpinArgs(t *testing.T) {
	for _, tc := range []struct {
		run   string
		files []string
		want  []string
	}{
		{"top.spin quiet unused", nil, []string{"-q", "-u", "top.spin"}},
		{"top.spin unused quiet", nil, []string{"-u", "-q", "top.spin"}},
		{"top.spin", nil, []string{"top.spin"}},
		{"top.spin eeprom-size=65536 binary quiet", nil, []string{"-M", "65536", "-b", "-q", "top.spin"}},
		{"top.spin include=lib2 quiet", []string{"top.spin", "lib2/x.spin"}, []string{"-I", "lib2", "-q", "top.spin"}},
		{"top.spin alt-preprocessor quiet define=FOO define=BAR", nil,
			[]string{"-a", "-q", "-D", "FOO", "-D", "BAR", "top.spin"}},
		{"top.spin no-preprocessor define=X", nil, []string{"-p", "-D", "X", "top.spin"}},
		{"top.spin doc listing", nil, []string{"-d", "-v", "top.spin"}},
		{"top.spin quiet dat-only", nil, []string{"-q", "-c", "top.spin"}},
		{"top.spin eeprom binary", nil, []string{"-e", "-b", "top.spin"}},
		{"top.spin tree files symbols", nil, []string{"-t", "-f", "-s", "top.spin"}},
		{"dir=sub selfref.spin", []string{"sub/selfref.spin"}, []string{"selfref.spin"}},
		{"sub/top.spin tree", []string{"sub/top.spin"}, []string{"-t", "sub/top.spin"}},
		{"raw:", nil, []string{}},
		{"raw: -q -o{out} top.spin", nil, []string{"-q", "-o" + OutName, "top.spin"}},
		{"raw: -M65536 -e -q -o {out} top.spin", nil, []string{"-M65536", "-e", "-q", "-o", OutName, "top.spin"}},
		{"raw: -DFOO -D BAR -s top.spin", nil, []string{"-DFOO", "-D", "BAR", "-s", "top.spin"}},
	} {
		files := tc.files
		if files == nil {
			files = []string{"top.spin"}
		}
		got, err := OpenSpinArgs(parseRun(t, tc.run, files...))
		if err != nil {
			t.Errorf("%s: %v", tc.run, err)
			continue
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %q, want %q", tc.run, got, tc.want)
		}
	}
}

// TestEveryTermHasAnOpenSpinOption holds the table to the terms the manifest
// documents (p1corpus, the Term constants).
func TestEveryTermHasAnOpenSpinOption(t *testing.T) {
	terms := []p1corpus.Term{
		p1corpus.Quiet, p1corpus.Unused, p1corpus.Listing, p1corpus.Doc, p1corpus.Tree,
		p1corpus.Files, p1corpus.Symbols, p1corpus.DatOnly, p1corpus.Eeprom, p1corpus.Binary,
		p1corpus.NoPreprocessor, p1corpus.AltPreprocessor, p1corpus.EepromSize,
		p1corpus.Define, p1corpus.Include,
	}
	letters := map[string]p1corpus.Term{}
	for _, term := range terms {
		spec, ok := openSpinOptions[term]
		if !ok {
			t.Errorf("term %s has no OpenSpin option", term)
			continue
		}
		if other, dup := letters[spec.letter]; dup {
			t.Errorf("terms %s and %s share the letter %s", other, term, spec.letter)
		}
		letters[spec.letter] = term
	}
	if len(openSpinOptions) != len(terms) {
		t.Errorf("the table spells %d terms; the manifest documents %d", len(openSpinOptions), len(terms))
	}
}

// TestRawImage reads raw argument lists as OpenSpin's option loop does.
func TestRawImage(t *testing.T) {
	for _, tc := range []struct {
		args   string
		format Format
		size   int
		ok     bool
	}{
		{"-M65536 -e -q -o harness.out top.spin", FormatEeprom, 65536, true},
		{"-M 65536 -e top.spin", FormatEeprom, 65536, true},
		{"-e top.spin", FormatEeprom, DefaultEepromSize, true},
		{"-e -b top.spin", FormatBinary, 0, true},
		{"-b -e top.spin", FormatEeprom, DefaultEepromSize, true},
		{"-e -c top.spin", FormatDat, 0, true},
		{"-q -oharness.out top.spin", FormatBinary, 0, true},
		{"-I lib -Llib2 -D FOO -DBAR -e top.spin", FormatEeprom, DefaultEepromSize, true},
		{"-M16777216 -e top.spin", FormatEeprom, 16777216, true},
		{"-M 07x -e top.spin", FormatEeprom, 7, true},
		{"-M +4096 -e top.spin", FormatEeprom, 4096, true},
		{"-M0 -e top.spin", FormatEeprom, 0, true},
		{"-Mabc -e top.spin", FormatEeprom, DefaultEepromSize, true}, // sscanf reads nothing: the size stays
		{"-M65536 -M abc -e top.spin", FormatEeprom, 65536, true},    // the same, after a size
		{"-M16777217 -e top.spin", "", 0, false},                     // usage: over OpenSpin's limit
		{"-M-5 -e top.spin", "", 0, false},                           // usage: unsigned, so over the limit
		{"-M 9999999999 -e top.spin", "", 0, false},                  // beyond an int: sscanf undefined
		{"-M", "", 0, false},                    // usage: no value
		{"-p -D FOO -e top.spin", "", 0, false}, // usage: -D without the preprocessor
		{"-z top.spin", "", 0, false},           // usage: unknown letter
		{"-h top.spin", "", 0, false},
		{"- top.spin", "", 0, false},
		{"top.spin child.spin", "", 0, false}, // usage: two files
		{"-e", "", 0, false},                  // usage: no file
	} {
		format, size, ok := rawImage(strings.Fields(tc.args))
		if format != tc.format || size != tc.size || ok != tc.ok {
			t.Errorf("%q: got %q %d %v, want %q %d %v", tc.args, format, size, ok, tc.format, tc.size, tc.ok)
		}
	}
}

func TestOpenSpinArgsOfAnUnknownTermIsAnError(t *testing.T) {
	run := p1corpus.Run{Top: "top.spin", Options: []p1corpus.Option{{Term: "bogus"}}}
	if args, err := OpenSpinArgs(run); err == nil {
		t.Errorf("OpenSpinArgs of a run with an unknown term = %q, nil; want an error", args)
	}
}
