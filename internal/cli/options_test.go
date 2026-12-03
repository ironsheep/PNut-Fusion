package cli_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/cli/cmdline"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// usageHint is what a rejected command line writes on stdout.
const usageHint = "\r\n  (See --help for available options)\n\r\n"

// TestValuesAndOperands checks how option values and operands are read.
// Each row's observed field is what pnut-ts 1.55.12 does with the same
// arguments: its -v line, its options dump or its error. Where pnut-ts
// goes on to act on the values (symbol validation, choosing the source
// file), the row checks the values those steps start from.
func TestValuesAndOperands(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		want     cmdline.Options // when err is empty
		err      string          // the rejection, as printed after "error: "
		observed string
	}{
		{
			name:     "value option takes an option-like value",
			args:     []string{"-o", "-q"},
			want:     cmdline.Options{Output: "-q"},
			observed: "Override output filename, now [-q]; options { output: '-q' }, quiet not set",
		},
		{
			name:     "value option takes the terminator as its value",
			args:     []string{"--output", "--"},
			want:     cmdline.Options{Output: "--"},
			observed: "Override output filename, now [--]; options { output: '--' }",
		},
		{
			name:     "list option takes -h as a value, not as help",
			args:     []string{"-D", "-h"},
			want:     cmdline.Options{Define: []string{"-h"}},
			observed: "Def [-h], then ERROR- -D -h is not a valid preprocessor symbol name",
		},
		{
			name:     "list option with choices swallows the file name",
			args:     []string{"--pass", "preprocess", "ok.spin2"},
			err:      "option '--pass <passName...>' argument 'ok.spin2' is invalid. Allowed choices are preprocess, elementize, con-block.",
			observed: "error: option '--pass <passName...>' argument 'ok.spin2' is invalid. Allowed choices are preprocess, elementize, con-block.",
		},
		{
			name:     "list option swallows the file name",
			args:     []string{"-D", "A", "ok.spin2"},
			want:     cmdline.Options{Define: []string{"A", "ok.spin2"}},
			observed: "Def [A,ok.spin2], Working with file [ok.spin2], Wrote ok.bin, Done",
		},
		{
			name:     "repeated list option accumulates",
			args:     []string{"-D", "A", "-D", "B"},
			want:     cmdline.Options{Define: []string{"A", "B"}},
			observed: "Def [A,B]; options { Define: [ 'A', 'B' ] }",
		},
		{
			name:     "attached value does not start a list",
			args:     []string{"-DA", "B", "ok.spin2"},
			want:     cmdline.Options{Define: []string{"A"}, Operands: []string{"B", "ok.spin2"}},
			observed: "ERROR- Compiling more than one .spin2 files at a time, not supported!",
		},
		{
			name:     "repeated value option keeps the last",
			args:     []string{"-o", "x1", "-o", "x2"},
			want:     cmdline.Options{Output: "x2"},
			observed: "Override output filename, now [x2]",
		},
		{
			name:     "cluster of flags sets each",
			args:     []string{"-lmFO"},
			want:     cmdline.Options{List: true, Map: true, FlashFile: true, Obj: true},
			observed: "options { list: true, map: true, flashfile: true, obj: true }",
		},
		{
			name:     "value attached to a short option",
			args:     []string{"-oFOO"},
			want:     cmdline.Options{Output: "FOO"},
			observed: "Override output filename, now [FOO]",
		},
		{
			name:     "equals sign after a short option is part of the value",
			args:     []string{"-o=BAZ"},
			want:     cmdline.Options{Output: "=BAZ"},
			observed: "Override output filename, now [=BAZ]",
		},
		{
			name:     "value option inside a cluster takes the rest of it",
			args:     []string{"-lout"},
			want:     cmdline.Options{List: true, Output: "ut"},
			observed: "Override output filename, now [ut]; options { list: true, output: 'ut' }",
		},
		{
			name:     "value option ending a cluster takes the next argument",
			args:     []string{"-lo", "out"},
			want:     cmdline.Options{List: true, Output: "out"},
			observed: "Override output filename, now [out]; options { list: true, output: 'out' }",
		},
		{
			name:     "long option with an attached value",
			args:     []string{"--output=BAR"},
			want:     cmdline.Options{Output: "BAR"},
			observed: "Override output filename, now [BAR]",
		},
		{
			name:     "help takes no attached value",
			args:     []string{"--help=foo"},
			err:      "unknown option '--help=foo'",
			observed: "error: unknown option '--help=foo' (no suggestion line)",
		},
		{
			name:     "version takes no attached value",
			args:     []string{"--version=1"},
			err:      "unknown option '--version=1'",
			observed: "error: unknown option '--version=1', then the line (Did you mean --version?)",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := cmdline.Parse(tc.args)
			if tc.err == "" {
				if err != nil {
					t.Fatalf("Parse(%q): %v, want no error (pnut-ts: %s)", tc.args, err, tc.observed)
				}
				if !reflect.DeepEqual(got, tc.want) {
					t.Errorf("Parse(%q) =\n %+v\nwant\n %+v\n(pnut-ts: %s)", tc.args, got, tc.want, tc.observed)
				}
				return
			}

			var usage *cmdline.UsageError
			if !errors.As(err, &usage) || usage.Msg != tc.err {
				t.Fatalf("Parse(%q): error %v, want %q (pnut-ts: %s)", tc.args, err, tc.err, tc.observed)
			}
			r := testkit.Invocation{Dir: t.TempDir()}.Run(tc.args...)
			if r.Code != 1 {
				t.Errorf("exit code %d, want 1", r.Code)
			}
			if r.Stdout != usageHint {
				t.Errorf("stdout %q, want %q", r.Stdout, usageHint)
			}
			// The report's first line is the error, ended by LF. A
			// suggestion, when there is one, follows on its own line.
			first, _, ended := strings.Cut(r.Stderr, "\n")
			if want := "pnut-fusion: error: " + tc.err; first != want || !ended {
				t.Errorf("stderr %q, want a first line %q ended by LF", r.Stderr, want)
			}
		})
	}
}
