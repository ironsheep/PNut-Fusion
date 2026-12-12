package p1corpus

import (
	"reflect"
	"strings"
	"testing"
)

const goodManifest = `# a comment
case alpha
	file top.spin
	file "sub dir/child.spin"
	gen big.bin 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef fill-bytes 131073
	file sub/top2.spin
	run top.spin quiet
	run top.spin quiet unused
	run dir=sub top2.spin listing eeprom-size=65536 define=X=5 include=../_shared/kids include=lib
	run no-golden=9 top.spin
	run raw: -q -o{out} top.spin
	run raw:
	run raw: "" "a b"

case beta
	file top2.spin
	file sub/top2.spin
	file big2.bin
	run top2.spin eeprom binary

shared _shared/kids
	file kid.spin
`

func TestParseReadsEveryField(t *testing.T) {
	m, err := Parse("good", strings.NewReader(goodManifest))
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Cases) != 2 || m.RunCount() != 8 {
		t.Fatalf("got %d cases and %d runs, want 2 and 8", len(m.Cases), m.RunCount())
	}
	a, ok := m.Case("alpha")
	if !ok {
		t.Fatal("no case alpha")
	}
	if want := []string{"top.spin", "sub dir/child.spin", "sub/top2.spin"}; !reflect.DeepEqual(a.Files, want) {
		t.Errorf("files = %q, want %q", a.Files, want)
	}
	wantGen := []Generated{{Path: "big.bin", SHA256: strings.Repeat("0123456789abcdef", 4),
		Generator: "fill-bytes", Args: []string{"131073"}, Line: 5}}
	if !reflect.DeepEqual(a.Generated, wantGen) {
		t.Errorf("generated = %+v, want %+v", a.Generated, wantGen)
	}
	sub := a.Runs[2]
	if sub.Dir != "sub" || sub.Top != "top2.spin" {
		t.Errorf("run 3: dir %q top %q", sub.Dir, sub.Top)
	}
	wantOpts := []Option{{Listing, ""}, {EepromSize, "65536"}, {Define, "X=5"},
		{Include, "../_shared/kids"}, {Include, "lib"}}
	if !reflect.DeepEqual(sub.Options, wantOpts) {
		t.Errorf("options = %+v, want %+v", sub.Options, wantOpts)
	}
	if got := sub.Values(Include); !reflect.DeepEqual(got, []string{"../_shared/kids", "lib"}) {
		t.Errorf("include list = %q, want the written order", got)
	}
	if !a.Runs[1].Has(Unused) || a.Runs[0].Has(Unused) {
		t.Error("Has(Unused) does not tell the two quiet runs apart")
	}
	if a.Runs[3].NoGolden != 9 || a.Runs[0].NoGolden != 0 {
		t.Errorf("no-golden = %d and %d, want 9 and 0", a.Runs[3].NoGolden, a.Runs[0].NoGolden)
	}
	raw := a.Runs[4]
	if !raw.Raw || raw.Top != "" || raw.Options != nil {
		t.Errorf("raw run = %+v", raw)
	}
	if got, want := raw.Argv("/stage/out.bin"), []string{"-q", "-o/stage/out.bin", "top.spin"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Argv = %q, want %q", got, want)
	}
	if got := a.Runs[5]; !got.Raw || len(got.RawArgs) != 0 || got.Argv("x") == nil {
		t.Errorf("empty raw run = %+v, Argv %q", got, got.Argv("x"))
	}
	if got := a.Runs[6].RawArgs; !reflect.DeepEqual(got, []string{"", "a b"}) {
		t.Errorf("quoted raw arguments = %q", got)
	}
	if a.Runs[0].Argv("x") != nil {
		t.Error("Argv of a run that is not raw is not nil")
	}
	if len(m.Shared) != 1 || m.Shared[0].Dir != "_shared/kids" || m.Shared[0].Files[0] != "kid.spin" {
		t.Errorf("shared = %+v", m.Shared)
	}
}

// TestParseReadsCorrects reads corrects= in either order with the other
// attributes, keeps its entries in the order written, and leaves it out of the
// run's ID, so a correction never renames a golden.
func TestParseReadsCorrects(t *testing.T) {
	m, err := Parse("m", strings.NewReader("case a\n\tfile top.spin\n\tfile sub/top.spin\n"+
		"\trun corrects=27,2 top.spin listing\n\trun no-golden=27 corrects=27 dir=sub top.spin quiet\n\trun top.spin quiet\n"))
	if err != nil {
		t.Fatal(err)
	}
	runs := m.Cases[0].Runs
	if !reflect.DeepEqual(runs[0].Corrects, []int{27, 2}) || !runs[0].Corrected() || runs[0].ID() != "top.spin listing" {
		t.Errorf("run 1: corrects %v, ID %q", runs[0].Corrects, runs[0].ID())
	}
	if !reflect.DeepEqual(runs[1].Corrects, []int{27}) || runs[1].NoGolden != 27 || runs[1].ID() != "dir=sub top.spin quiet" {
		t.Errorf("run 2: %+v, ID %q", runs[1], runs[1].ID())
	}
	if runs[2].Corrected() || runs[2].Corrects != nil {
		t.Errorf("run 3 carries no corrects=, got %v", runs[2].Corrects)
	}
}

func TestRunIDReadsBackAsTheRun(t *testing.T) {
	m, err := Parse("good", strings.NewReader(goodManifest))
	if err != nil {
		t.Fatal(err)
	}
	a, _ := m.Case("alpha")
	want := []string{
		"top.spin quiet",
		"top.spin quiet unused",
		"dir=sub top2.spin listing eeprom-size=65536 define=X=5 include=../_shared/kids include=lib",
		"top.spin",
		"raw: -q -o{out} top.spin",
		"raw:",
		`raw: "" "a b"`,
	}
	for i, r := range a.Runs {
		if r.ID() != want[i] {
			t.Errorf("run %d ID = %q, want %q", i, r.ID(), want[i])
		}
	}
}

// TestParseRejects holds one manifest per rule the parser enforces; each must
// fail with a message holding the given text.
func TestParseRejects(t *testing.T) {
	const top = "case a\n\tfile top.spin\n"
	for _, tc := range []struct{ name, text, want string }{
		{"unknown keyword", top + "\trun top.spin\n\tcompile top.spin\n", `unknown keyword "compile"`},
		{"run outside a case", "run top.spin\n", "run outside a case entry"},
		{"file outside an entry", "file top.spin\n", "file outside a case or shared entry"},
		{"case without a run", top, "case a has no run"},
		{"case without an input", "case a\n\trun raw: -h\n", "case a names no input"},
		{"cases out of order", "case b\n\tfile t.spin\n\trun t.spin\ncase a\n\tfile t.spin\n\trun t.spin\n", `case "a" follows "b"`},
		{"case twice", top + "\trun top.spin\n" + top + "\trun top.spin\n", `case "a" follows "a"`},
		{"case name with a slash", "case a/b\n\tfile t.spin\n\trun t.spin\n", "no slash"},
		{"hidden case", "case .a\n\tfile t.spin\n\trun t.spin\n", "hidden component"},
		{"file climbing out", top + "\tfile ../x.spin\n\trun top.spin\n", "not a path inside its folder"},
		{"absolute file", top + "\tfile /tmp/x.spin\n\trun top.spin\n", "not a path inside its folder"},
		{"unclean file", top + "\tfile a//x.spin\n\trun top.spin\n", "not a path inside its folder"},
		{"backslash file", top + "\tfile a\\x.spin\n\trun top.spin\n", "slashes"},
		{"file twice", top + "\tfile top.spin\n\trun top.spin\n", "names top.spin twice"},
		{"top not named", top + "\trun other.spin\n", "top other.spin is not a file or gen"},
		{"top not named from its dir", top + "\trun dir=sub top.spin\n", "top sub/top.spin is not a file or gen"},
		{"unknown term", top + "\trun top.spin verbose\n", `"verbose": not a neutral term`},
		{"OpenSpin letter", top + "\trun top.spin -q\n", `"-q": not a neutral term`},
		{"flag with a value", top + "\trun top.spin quiet=1\n", "quiet takes no value"},
		{"value missing", top + "\trun top.spin define\n", "define takes a value"},
		{"empty value", top + "\trun top.spin include=\n", "include takes a value"},
		{"eeprom size not decimal", top + "\trun top.spin eeprom-size=64k\n", "decimal"},
		{"include host path", top + "\trun top.spin include=/usr/lib\n", "a host path"},
		{"ledger entry 0", top + "\trun no-golden=0 top.spin\n", "not a ledger entry number"},
		{"ledger entry negative", top + "\trun no-golden=-3 top.spin\n", "not a ledger entry number"},
		{"ledger entry not a number", top + "\trun no-golden=six top.spin\n", "not a ledger entry number"},
		{"no top", top + "\trun no-golden=4\n", "names no top and no raw:"},
		{"corrects entry 0", top + "\trun corrects=0 top.spin\n", `"0" is not a ledger entry number`},
		{"corrects entry with a sign", top + "\trun corrects=+3 top.spin\n", `"+3" is not a ledger entry number`},
		{"corrects empty", top + "\trun corrects= top.spin\n", `"" is not a ledger entry number`},
		{"corrects trailing comma", top + "\trun corrects=2, top.spin\n", `"" is not a ledger entry number`},
		{"corrects entry twice", top + "\trun corrects=2,27,2 top.spin\n", "entry 2 is named twice"},
		{"corrects twice", top + "\trun corrects=2 corrects=3 top.spin\n", "run names corrects= twice"},
		{"run twice", top + "\trun top.spin quiet\n\trun top.spin quiet\n", "repeats the run of line 3"},
		{"raw absolute output", top + "\trun raw: -q -o /tmp/claude-1000/out.bin top.spin\n", "a host path"},
		{"raw attached output", top + "\trun raw: -q -o/tmp/claude-1000/out.bin top.spin\n", "a host path"},
		{"raw windows path", top + "\trun raw: -IC:\\lib top.spin\n", "a host path"},
		{"raw home path", top + "\trun raw: -I ~/lib top.spin\n", "a host path"},
		{"raw unknown placeholder", top + "\trun raw: -o {output} top.spin\n", "the only placeholder"},
		{"bad sha256", top + "\tgen big.bin ABC gen1\n\trun top.spin\n", "not 64 lower-case hex digits"},
		{"gen without a generator", top + "\tgen big.bin " + strings.Repeat("a", 64) + "\n\trun top.spin\n", "gen takes a path, a sha256 and a generator"},
		{"bad quoted token", top + "\tfile \"top.spin\n\trun top.spin\n", "bad quoted token"},
		{"shared in a case folder", top + "\trun top.spin\nshared a/inc\n\tfile k.spin\n", "lies in the folder of case a"},
		{"shared without files", top + "\trun top.spin\nshared _shared/k\n", "shared _shared/k names no file"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse("m", strings.NewReader(tc.text))
			if err == nil {
				t.Fatalf("Parse accepted:\n%s", tc.text)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %q does not hold %q", err, tc.want)
			}
		})
	}
}

func TestParseReportsEveryProblemWithItsLine(t *testing.T) {
	text := "case a\n\tfile top.spin\n\trun top.spin verbose\n\trun no-golden=0 top.spin\n"
	_, err := Parse("UNUSED-tests/MANIFEST", strings.NewReader(text))
	if err == nil {
		t.Fatal("Parse accepted two bad runs")
	}
	for _, want := range []string{"UNUSED-tests/MANIFEST:3:", "UNUSED-tests/MANIFEST:4:"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %s", err, want)
		}
	}
}

func TestQuoteRoundTrips(t *testing.T) {
	for _, s := range []string{"top.spin", "", "a b", `say "hi"`, "tab\there", "é.spin"} {
		toks, err := tokenize(quote(s))
		if err != nil || len(toks) != 1 || toks[0] != s {
			t.Errorf("tokenize(quote(%q)) = %q, %v", s, toks, err)
		}
	}
}
