package openspinargs

import (
	"errors"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
)

// A number is read as sscanf's %d reads it, and saturates at the limits of an
// int64 on either side.
func TestScanDecimal(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want int64
		ok   bool
	}{
		{"  42kb", 42, true},
		{"+7", 7, true},
		{"-5", -5, true},
		{"x", 0, false},
		{"99999999999999999999", math.MaxInt64, true},
		{"9223372036854775808", math.MaxInt64, true},
		{"-9223372036854775809", math.MinInt64, true},
		{"-99999999999999999999", math.MinInt64, true},
	} {
		if got, ok := scanDecimal(tc.in); got != tc.want || ok != tc.ok {
			t.Errorf("scanDecimal(%q) = %d, %v; want %d, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

// TestParse reads command lines as OpenSpin's driver does. Each row's
// observed field is what OpenSpin d1991aa did with the same arguments.
func TestParse(t *testing.T) {
	base := Config{EepromSize: DefaultEepromSize, Binary: true, Preprocess: true, Input: "top.spin"}
	with := func(change func(*Config)) Config {
		c := base
		change(&c)
		return c
	}
	for _, tc := range []struct {
		name     string
		args     []string
		want     Config // compared when the line is accepted
		usage    bool   // the line ends in the usage text
		observed string
	}{
		{name: "a plain compile", args: []string{"top.spin"}, want: base, observed: "Compiling... top.spin, exit 0"},
		{name: "letters after the option letter are ignored", args: []string{"-quiet", "-verbose", "top.spin"},
			want: with(func(c *Config) { c.Quiet, c.Verbose = true, true }), observed: "-quiet is -q"},
		{name: "values attached or next", args: []string{"-Ilib1", "-L", "lib2", "-M65536", "-o", "out.bin", "top.spin"},
			want: with(func(c *Config) {
				c.Includes, c.EepromSize, c.Output, c.outputGiven = []string{"lib1", "lib2"}, 65536, "out.bin", true
			}), observed: "both forms read"},
		{name: "-o takes the next argument whatever it is", args: []string{"-o", "-DX", "top.spin"},
			want: with(func(c *Config) { c.Output, c.outputGiven = "-DX", true }), observed: "wrote a file named -DX"},
		{name: "-t, -f and -s imply quiet", args: []string{"-t", "-f", "-s", "top.spin"},
			want:     with(func(c *Config) { c.Tree, c.FileList, c.Symbols, c.Quiet = true, true, true, true }),
			observed: "no banner"},
		{name: "-e then -b is the binary", args: []string{"-e", "-b", "-c", "top.spin"},
			want: with(func(c *Config) { c.DatOnly = true }), observed: "-b after -e sets bBinary again"},
		{name: "-D before -p is accepted", args: []string{"-q", "-Mabc", "-e", "-DFOO", "-p", "top.spin"},
			want:     with(func(c *Config) { c.Quiet, c.Binary, c.Preprocess = true, false, false }),
			observed: "exit 0, top.eeprom of 32768 bytes: -Mabc leaves the size"},
		{name: "the cache words", args: []string{"-C", "--cache-dir", "c", "--cache-clear", "--cache-verify", "--cache-dir=d", "top.spin"},
			want:     with(func(c *Config) { c.Cache = Cache{On: true, Dir: "d", Clear: true, Verify: true} }),
			observed: "OpenSpin has no cache: accepted by pnuts only"},
		{name: "-M of 0", args: []string{"-M0", "top.spin"},
			want: with(func(c *Config) { c.EepromSize = 0 }), observed: "compiled at size 0: Object exceeds runtime memory limit"},
		{name: "-M of the largest size", args: []string{"-M16777216", "top.spin"},
			want: with(func(c *Config) { c.EepromSize = MaxEepromSize }), observed: "accepted"},
		{name: "a bare -p stays -p", args: []string{"-p", "top.spin"},
			want: with(func(c *Config) { c.Preprocess = false }), observed: "the preprocessor is off"},

		{name: "no arguments", args: nil, usage: true, observed: "usage, exit 1"},
		{name: "-h", args: []string{"-h", "top.spin"}, usage: true, observed: "usage, exit 1"},
		{name: "an unknown letter", args: []string{"-z", "top.spin"}, usage: true, observed: "usage, exit 1"},
		{name: "-i", args: []string{"-i", "top.spin"}, usage: true, observed: "usage, exit 1: the driver has no -i"},
		{name: "a lone dash", args: []string{"-", "top.spin"}, usage: true, observed: "usage, exit 1"},
		{name: "two files", args: []string{"top.spin", "child.spin"}, usage: true, observed: "usage, exit 1"},
		{name: "-M with no value", args: []string{"top.spin", "-M"}, usage: true, observed: "usage, exit 1"},
		{name: "-I with no value", args: []string{"top.spin", "-I"}, usage: true, observed: "usage, exit 1"},
		{name: "-o with no value", args: []string{"top.spin", "-o"}, usage: true, observed: "usage, exit 1"},
		{name: "-D with no value", args: []string{"top.spin", "-D"}, usage: true, observed: "usage, exit 1"},
		{name: "-D after -p", args: []string{"-p", "-DX", "top.spin"}, usage: true, observed: "usage, exit 1"},
		{name: "-M above the largest size", args: []string{"-M16777217", "top.spin"}, usage: true, observed: "usage, exit 1"},
		{name: "a negative -M", args: []string{"-quiet", "-M-5", "top.spin"}, usage: true, observed: "usage, exit 1"},
		{name: "a -M too long for a long", args: []string{"-M99999999999999999999", "top.spin"}, usage: true, observed: "usage, exit 1"},
		// OpenSpin keeps the low 32 bits of these, 0 and 5: a size past 32 bits
		// is the usage text here (ledger entry 33).
		{name: "-M of 2^32", args: []string{"-M4294967296", "top.spin"}, usage: true,
			observed: "compiled at size 0: Object exceeds runtime memory limit"},
		{name: "-M of 2^32 + 5", args: []string{"-M", "4294967301", "top.spin"}, usage: true,
			observed: "compiled at size 5"},
		{name: "--cache-dir at the end", args: []string{"top.spin", "--cache-dir"}, usage: true, observed: "pnuts only"},
		{name: "another double-dash word", args: []string{"--cache-dirx", "top.spin"}, usage: true, observed: "usage, exit 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Parse(tc.args)
			switch {
			case tc.usage:
				if !errors.Is(err, ErrUsage) {
					t.Errorf("Parse(%q) = %+v, %v; want the usage text (OpenSpin: %s)", tc.args, got, err, tc.observed)
				}
			case err != nil:
				t.Errorf("Parse(%q): %v (OpenSpin: %s)", tc.args, err, tc.observed)
			case !reflect.DeepEqual(got, tc.want):
				t.Errorf("Parse(%q) =\n %+v\nwant\n %+v (OpenSpin: %s)", tc.args, got, tc.want, tc.observed)
			}
		})
	}
}

// TestResolve names the input and the output. OpenSpin cuts the input after
// the dot of its first ".spin"; an extension-less name that does not exist is
// its .spin file when one exists, as on the unified command line.
func TestResolve(t *testing.T) {
	files := map[string]bool{"t.spin": true, "dir.x/u.spin": true}
	exists := func(name string) bool { return files[name] }
	for _, tc := range []struct {
		args          []string
		input, output string
		extensionErr  bool
	}{
		{args: []string{"top.spin"}, input: "top.spin", output: "top.binary"},
		{args: []string{"-e", "a.spin.spin"}, input: "a.spin.spin", output: "a.eeprom"},
		{args: []string{"-c", "-e", "x.spin2"}, input: "x.spin2", output: "x.dat"},
		{args: []string{"t"}, input: "t.spin", output: "t.binary"},
		{args: []string{"dir.x/u"}, input: "dir.x/u.spin", output: "dir.x/u.binary"},
		{args: []string{"top.txt"}, input: "top.txt", extensionErr: true},
		{args: []string{"-o", "out", "top.txt"}, input: "top.txt", output: "out"},
	} {
		cfg, err := Parse(tc.args)
		if err != nil {
			t.Fatalf("Parse(%q): %v", tc.args, err)
		}
		err = cfg.Resolve(exists)
		var ext *ExtensionError
		switch {
		case tc.extensionErr:
			if !errors.As(err, &ext) || ext.Error() != "ERROR: spinfile must have .spin extension. You passed in: "+tc.input {
				t.Errorf("%q: %v, want the .spin extension error", tc.args, err)
			}
		case err != nil:
			t.Errorf("%q: %v", tc.args, err)
		case cfg.Input != tc.input || cfg.Output != tc.output:
			t.Errorf("%q: input %q, output %q; want %q, %q", tc.args, cfg.Input, cfg.Output, tc.input, tc.output)
		}
	}
}

// TestDefines reads the defines as the driver's second pass does, passing
// over the value of each option that takes one, as Parse does: a word another
// option took as its value is that option's, and not a define.
func TestDefines(t *testing.T) {
	got, err := Defines([]string{
		"-o", "-DX", "-DFOO", "-D", "BAR", "-I", "-Dlib", "-L", "-DL", "-M", "-DM", "--cache-dir", "-DC", "-Dlast", "top.spin",
	}, false)
	want := []Define{{"FOO", "1"}, {"BAR", "1"}, {"last", "1"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Defines = %v, %v; want %v", got, err, want)
	}
	if got, _ := Defines([]string{"-DFOO", "top.spin"}, true); !reflect.DeepEqual(got, []Define{{"FOO", ""}}) {
		t.Errorf("under the alternative rules Defines = %v, want FOO with no value", got)
	}
	// "top.spin -o -D": both passes take -D as the output. OpenSpin's second
	// pass reads -D again, finds no value after it and prints the usage text
	// (ledger entry 36).
	if got, err := Defines([]string{"top.spin", "-o", "-D"}, false); err != nil || len(got) != 0 {
		t.Errorf("-o -D: %v, %v; want no define", got, err)
	}
	if _, err := Defines([]string{"top.spin", "-D"}, false); !errors.Is(err, ErrUsage) {
		t.Errorf("a -D with no value: %v, want the usage text", err)
	}
}

// usageGolden is OpenSpin's stderr for "openspin -h", as the P1 corpus
// captured it.
const usageGolden = "../../../testdata/p1/CLI-tests/basic/raw.-h.stderr.GOLD"

// TestUsage checks the usage text against OpenSpin's, whose first line names
// the program.
func TestUsage(t *testing.T) {
	want, err := os.ReadFile(usageGolden)
	if err != nil {
		t.Fatal(err)
	}
	if u := Usage("openspin"); u != string(want) {
		t.Errorf("Usage(openspin) =\n%s\nwant\n%s", u, want)
	}
	if !strings.HasPrefix(Usage("pnuts --openspin"), "usage: pnuts --openspin\n") {
		t.Error("the usage text does not name the program")
	}
}
