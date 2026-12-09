package cli_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/cli/cmdline"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// Texts every run without -q starts with, for an invocation with version
// 1.2.3 and no build date.
const (
	bannerOut = "pnut-fusion: * Propeller Spin2/PASM2 Compiler 'pnut-fusion' (c) 2026 Iron Sheep Productions, LLC, Parallax Inc.\r\n" +
		"pnut-fusion: * Version 1.2.3, Build date: unknown\r\n"
	versionOut = "pnut-fusion v1.2.3 (Spin2 v41–v55)\n"
	helpStart  = "\npnut-fusion: Usage: pnut-fusion [options] filename\n"
)

// outcome is what one run of the command must produce.
type outcome struct {
	code   int
	stdout string // exact, unless prefix is set
	prefix bool   // stdout need only start with the stdout above
	stderr string // exact
}

var (
	versionShown = outcome{code: 0, stdout: versionOut}
	helpShown    = outcome{code: 0, stdout: helpStart, prefix: true}
	silent       = outcome{code: 0}
)

// rejected is the report of a command line the option table refuses.
func rejected(msg, suggestion string) outcome {
	stderr := "pnut-fusion: error: " + msg + "\n"
	if suggestion != "" {
		stderr = "pnut-fusion: error: " + msg + "\n" + suggestion + "\n"
	}
	return outcome{code: 1, stdout: usageHint, stderr: stderr}
}

// check runs args in a directory holding ok.spin2 and compares the result
// with want.
func (want outcome) check(t *testing.T, args []string) {
	t.Helper()
	dir := testkit.Dir(t, testkit.Files{"ok.spin2": "PUB main()\n  repeat\n"})
	r := testkit.Invocation{Dir: dir, Version: "1.2.3"}.Run(args...)
	if r.Code != want.code {
		t.Errorf("Run(%q): exit code %d, want %d", args, r.Code, want.code)
	}
	if want.prefix && !strings.HasPrefix(r.Stdout, want.stdout) || !want.prefix && r.Stdout != want.stdout {
		t.Errorf("Run(%q): stdout\n %q\nwant\n %q (prefix only: %v)", args, r.Stdout, want.stdout, want.prefix)
	}
	if r.Stderr != want.stderr {
		t.Errorf("Run(%q): stderr\n %q\nwant\n %q", args, r.Stderr, want.stderr)
	}
}

// TestCommandLineRules checks commander's rules row by row: how Parse reads
// each command line, and what Run then writes. Each row's observed field is
// what pnut-ts 1.55.13 did with the same arguments (its PNut-TS: and
// pnut-ts: prefixes are pnut-fusion: here).
func TestCommandLineRules(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		parseErr error            // ErrHelp or ErrVersion, when Parse ends with one
		usage    string           // Parse's UsageError message, when it rejects the line
		opts     *cmdline.Options // what Parse returns, when the row checks it
		run      outcome
		observed string
	}{
		// Help and version.
		{name: "-hV is one unknown option", args: []string{"-hV"}, usage: "unknown option '-hV'",
			run: rejected("unknown option '-hV'", ""), observed: "error: unknown option '-hV', exit 1"},
		{name: "-Vh prints the version", args: []string{"-Vh"}, parseErr: cmdline.ErrVersion,
			run: versionShown, observed: "PNut-TS: v1.55.13, exit 0"},
		{name: "help after the file", args: []string{"ok.spin2", "-h"}, parseErr: cmdline.ErrHelp,
			run: helpShown, observed: "the help, exit 0"},
		{name: "help after an unknown option", args: []string{"--bogus", "-h"}, parseErr: cmdline.ErrHelp,
			run: helpShown, observed: "the help, exit 0"},
		{name: "-h after -- is an operand", args: []string{"--", "-h"},
			opts: &cmdline.Options{Operands: []string{"-h"}},
			run: outcome{code: 1, stdout: bannerOut,
				stderr: "pnut-fusion: ERROR- File [-h] does not exist or is not a .spin2 file!\r\n"},
			observed: "the banner, no echo, ERROR- File [-h] does not exist..., no Aborted!, exit 1"},
		{name: "version after an unknown option", args: []string{"--bogus", "-V"}, parseErr: cmdline.ErrVersion,
			run: versionShown, observed: "PNut-TS: v1.55.13, exit 0"},
		{name: "version before an unknown option", args: []string{"-V", "--bogus"}, parseErr: cmdline.ErrVersion,
			run: versionShown, observed: "PNut-TS: v1.55.13, exit 0"},
		{name: "a dead numeric flag is unknown", args: []string{"-44"}, usage: "unknown option '-44'",
			run: rejected("unknown option '-44'", ""), observed: "error: unknown option '-44', exit 1"},
		{name: "a lone dash is an operand", args: []string{"-"},
			opts: &cmdline.Options{Operands: []string{"-"}},
			run: outcome{code: 1, stdout: bannerOut + "pnut-fusion: * pnut-fusion -\r\npnut-fusion: Aborted!\r\n",
				stderr: "pnut-fusion: ERROR- File [-] does not exist or is not a .spin2 file!\r\n"},
			observed: "ERROR- File [-] does not exist or is not a .spin2 file!, Aborted!, exit 1"},
		{name: "no arguments ask for a file", args: []string{},
			opts: &cmdline.Options{},
			run: outcome{code: 1, stdout: bannerOut + "pnut-fusion: * pnut-fusion \r\npnut-fusion: Aborted!\r\n",
				stderr: "pnut-fusion: ERROR- Missing filename argument\r\n"},
			observed: "the banner, the echo, ERROR- Missing filename argument, Aborted!, exit 1"},
		{name: "an extension of neither chip is a P2 file that does not exist", args: []string{"top.txt"},
			opts: &cmdline.Options{Operands: []string{"top.txt"}},
			run: outcome{code: 1, stdout: bannerOut + "pnut-fusion: * pnut-fusion top.txt\r\npnut-fusion: Aborted!\r\n",
				stderr: "pnut-fusion: ERROR- File [top.txt] does not exist or is not a .spin2 file!\r\n"},
			observed: "ERROR- File [top.txt] does not exist or is not a .spin2 file!, Aborted!, exit 1"},
		{name: "-V as an option's value still ends the run", args: []string{"-o", "-V", "ok.spin2"},
			opts: &cmdline.Options{Output: "-V", Operands: []string{"ok.spin2"}},
			run:  silent, observed: "no output at all, exit 0"},
		{name: "-V after -- still ends the run", args: []string{"--", "-V"},
			opts: &cmdline.Options{Operands: []string{"-V"}},
			run:  silent, observed: "no output at all, exit 0"},

		// Clusters of short options.
		{name: "help inside a cluster", args: []string{"-lh"}, parseErr: cmdline.ErrHelp,
			run: helpShown, observed: "the help, exit 0"},
		{name: "version inside a cluster", args: []string{"-lV"}, parseErr: cmdline.ErrVersion,
			run: versionShown, observed: "PNut-TS: v1.55.13, exit 0"},
		{name: "unknown letter inside a cluster", args: []string{"-lx"}, usage: "unknown option '-x'",
			run: rejected("unknown option '-x'", ""), observed: "error: unknown option '-x', exit 1"},
		{name: "a cluster ending in a dash leaves the terminator", args: []string{"-l-"},
			opts: &cmdline.Options{List: true},
			run: outcome{code: 1, stdout: bannerOut + "pnut-fusion: * pnut-fusion -l-\r\npnut-fusion: Aborted!\r\n",
				stderr: "pnut-fusion: ERROR- Missing filename argument\r\n"},
			observed: "ERROR- Missing filename argument, Aborted!, exit 1"},
		{name: "a cluster ending in -h leaves --h", args: []string{"-l-h"}, usage: "unknown option '--h'",
			run: rejected("unknown option '--h'", ""), observed: "error: unknown option '--h', exit 1"},
		{name: "a cluster starting with an unknown letter is reported whole", args: []string{"-xl"},
			usage: "unknown option '-xl'", run: rejected("unknown option '-xl'", ""),
			observed: "error: unknown option '-xl', exit 1"},
		{name: "a cluster starting with -h is reported whole", args: []string{"-hq"},
			usage: "unknown option '-hq'", run: rejected("unknown option '-hq'", ""),
			observed: "error: unknown option '-hq', exit 1"},

		// Errors and empty values.
		{name: "a flag given a value is unknown", args: []string{"--list=1"}, usage: "unknown option '--list=1'",
			run:      rejected("unknown option '--list=1'", "(Did you mean --list?)"),
			observed: "error: unknown option '--list=1' then (Did you mean --list?), exit 1"},
		{name: "help after an unknown option and an operand", args: []string{"--bogus", "x", "-h"},
			parseErr: cmdline.ErrHelp, run: helpShown, observed: "the help, exit 0"},
		{name: "help after an unknown option and --", args: []string{"--bogus", "--", "-h"},
			parseErr: cmdline.ErrHelp, run: helpShown, observed: "the help, exit 0"},
		{name: "an empty choice is invalid", args: []string{"--log="},
			usage:    "option '--log <objectName...>' argument '' is invalid. Allowed choices are all, outline, compiler, elementizer, parser, distiller, preproc, resolver.",
			run:      rejected("option '--log <objectName...>' argument '' is invalid. Allowed choices are all, outline, compiler, elementizer, parser, distiller, preproc, resolver.", ""),
			observed: "error: option '--log <objectName...>' argument '' is invalid..., exit 1"},
		{name: "-D takes an empty value", args: []string{"-D", ""},
			opts: &cmdline.Options{Define: []string{""}},
			run: outcome{code: 1, stdout: bannerOut + "pnut-fusion: * pnut-fusion -D \r\npnut-fusion: Aborted!\r\n",
				stderr: "pnut-fusion: ERROR- -D \"\" is not a valid preprocessor symbol name\r\n" +
					"pnut-fusion: ERROR- Missing filename argument\r\n"},
			observed: `ERROR- -D "" is not a valid preprocessor symbol name, ERROR- Missing filename argument`},
		{name: "-o takes an empty value", args: []string{"-o", ""},
			opts: &cmdline.Options{},
			run: outcome{code: 1, stdout: bannerOut + "pnut-fusion: * pnut-fusion -o \r\npnut-fusion: Aborted!\r\n",
				stderr: "pnut-fusion: ERROR- Missing filename argument\r\n"},
			observed: "options { output: '' }, ERROR- Missing filename argument"},
		{name: "--cache-dir= takes an empty value", args: []string{"--cache-dir="},
			opts: &cmdline.Options{}, run: outcome{code: 1,
				stdout: bannerOut + "pnut-fusion: * pnut-fusion --cache-dir=\r\npnut-fusion: Aborted!\r\n",
				stderr: "pnut-fusion: ERROR- Missing filename argument\r\n"},
			observed: "options { cacheDir: '' }, ERROR- Missing filename argument"},
		{name: "-I= takes the equals sign", args: []string{"-I="},
			opts: &cmdline.Options{Include: []string{"="}}, run: outcome{code: 1,
				stdout: bannerOut + "pnut-fusion: * pnut-fusion -I=\r\npnut-fusion: Aborted!\r\n",
				stderr: "pnut-fusion: ERROR- Missing filename argument\r\n"},
			observed: "options { Include: [ '=' ] }, ERROR- Missing filename argument"},
		{name: "-D takes the terminator", args: []string{"-D", "--"},
			opts: &cmdline.Options{Define: []string{"--"}}, run: outcome{code: 1,
				stdout: bannerOut + "pnut-fusion: * pnut-fusion -D --\r\npnut-fusion: Aborted!\r\n",
				stderr: "pnut-fusion: ERROR- -D -- is not a valid preprocessor symbol name\r\n" +
					"pnut-fusion: ERROR- Missing filename argument\r\n"},
			observed: "ERROR- -D -- is not a valid preprocessor symbol name, ERROR- Missing filename argument"},
		{name: "a list option keeps taking values", args: []string{"--pass", "con-block", "elementize", "-q"},
			opts:     &cmdline.Options{Pass: []string{"con-block", "elementize"}, Quiet: true},
			run:      outcome{code: 1, stderr: "pnut-fusion: ERROR- Missing filename argument\r\n"},
			observed: "pass: [ 'con-block', 'elementize' ], ERROR- Missing filename argument"},
		{name: "repeats of a list option accumulate across forms", args: []string{"--pass", "con-block", "--pass=elementize"},
			opts: &cmdline.Options{Pass: []string{"con-block", "elementize"}},
			run: outcome{code: 1,
				stdout: bannerOut + "pnut-fusion: * pnut-fusion --pass con-block --pass=elementize\r\npnut-fusion: Aborted!\r\n",
				stderr: "pnut-fusion: ERROR- Missing filename argument\r\n"},
			observed: "pass: [ 'con-block', 'elementize' ]"},
		{name: "repeated --log accumulates", args: []string{"--log=all", "--log", "preproc"},
			opts: &cmdline.Options{Log: []string{"all", "preproc"}},
			run: outcome{code: 1,
				stdout: bannerOut + "pnut-fusion: * pnut-fusion --log=all --log preproc\r\npnut-fusion: Aborted!\r\n",
				stderr: "pnut-fusion: ERROR- Missing filename argument\r\n"},
			observed: "log: [ 'all', 'preproc' ]"},
		{name: "every repeat is checked against the choices", args: []string{"--log=all", "--log=x"},
			usage:    "option '--log <objectName...>' argument 'x' is invalid. Allowed choices are all, outline, compiler, elementizer, parser, distiller, preproc, resolver.",
			run:      rejected("option '--log <objectName...>' argument 'x' is invalid. Allowed choices are all, outline, compiler, elementizer, parser, distiller, preproc, resolver.", ""),
			observed: "error: option '--log <objectName...>' argument 'x' is invalid..."},
		{name: "--regression offers only preproc and resolver", args: []string{"--regression", "element"},
			usage:    "option '--regression <testName...>' argument 'element' is invalid. Allowed choices are resolver, preproc.",
			run:      rejected("option '--regression <testName...>' argument 'element' is invalid. Allowed choices are resolver, preproc.", ""),
			observed: "pnut-ts also allows element; pnut-fusion has no element report"},

		// Suggestions, through the whole report.
		{name: "one suggestion", args: []string{"--define"}, usage: "unknown option '--define'",
			run:      rejected("unknown option '--define'", "(Did you mean --Define?)"),
			observed: "error: unknown option '--define' then (Did you mean --Define?)"},
		{name: "two suggestions", args: []string{"--cache-dlar"}, usage: "unknown option '--cache-dlar'",
			run:      rejected("unknown option '--cache-dlar'", "(Did you mean one of --cache-clear, --cache-dir?)"),
			observed: "error: unknown option '--cache-dlar' then (Did you mean one of --cache-clear, --cache-dir?)"},
		{name: "no suggestion", args: []string{"--de"}, usage: "unknown option '--de'",
			run: rejected("unknown option '--de'", ""), observed: "error: unknown option '--de', no suggestion line"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := cmdline.Parse(tc.args)
			var usage *cmdline.UsageError
			switch {
			case tc.parseErr != nil:
				if !errors.Is(err, tc.parseErr) {
					t.Errorf("Parse(%q): %v, want %v (pnut-ts: %s)", tc.args, err, tc.parseErr, tc.observed)
				}
			case tc.usage != "":
				if !errors.As(err, &usage) || usage.Msg != tc.usage {
					t.Errorf("Parse(%q): %v, want %q (pnut-ts: %s)", tc.args, err, tc.usage, tc.observed)
				}
			case err != nil:
				t.Errorf("Parse(%q): %v, want no error (pnut-ts: %s)", tc.args, err, tc.observed)
			case tc.opts != nil && !reflect.DeepEqual(got, *tc.opts):
				t.Errorf("Parse(%q) =\n %+v\nwant\n %+v (pnut-ts: %s)", tc.args, got, *tc.opts, tc.observed)
			}
			tc.run.check(t, tc.args)
		})
	}
}
