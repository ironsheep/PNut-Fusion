package cli_test

import (
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/cli"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// The program names itself by the base name of argv[0], less a trailing .exe
// in any letter case.
func TestInvokedName(t *testing.T) {
	for arg0, want := range map[string]string{
		"pnuts":                "pnuts",
		"/usr/local/bin/pnuts": "pnuts",
		"./dist/pnut-fusion":   "pnut-fusion",
		"pnuts.exe":            "pnuts",
		"dist/pnut-fusion.exe": "pnut-fusion",
		"PNUTS.EXE":            "PNUTS",
		"pnuts.exe.exe":        "pnuts.exe",
		".exe":                 ".exe",
		"":                     "pnuts",
		".":                    "pnuts",
		"/":                    "pnuts",
	} {
		if got := cli.InvokedName(arg0); got != want {
			t.Errorf("InvokedName(%q) = %q, want %q", arg0, got, want)
		}
	}
}

// Every place the program names itself uses the name it was invoked as: -V,
// the help, a line about the run and a rejected command line.
func TestProgramNameIsTheInvokedName(t *testing.T) {
	for _, arg0 := range []string{"pnuts", "pnut-fusion", "bin/pnuts.exe", "bin/pnut-fusion.exe"} {
		name := cli.InvokedName(arg0)
		run := func(args ...string) testkit.Result {
			return testkit.Invocation{Dir: t.TempDir(), Version: "1.2.3", Program: name}.Run(args...)
		}
		if got, want := run("-V").Stdout, name+" v1.2.3 (Spin2 v41–v55)\n"; got != want {
			t.Errorf("%s: -V printed %q, want %q", arg0, got, want)
		}
		if got, want := run("-h").Stdout, "\n"+name+": Usage: "+name+" [options] filename\n"; !strings.HasPrefix(got, want) {
			t.Errorf("%s: -h begins %q, want %q", arg0, got[:min(len(got), len(want))], want)
		}
		r := run("--bogus")
		if want := name + ": error: unknown option '--bogus'\n"; r.Stderr != want {
			t.Errorf("%s: a rejected option printed %q, want %q", arg0, r.Stderr, want)
		}
		r = run("nothere.spin2")
		if want := name + ": ERROR- File [nothere.spin2] does not exist or is not a .spin2 file!\r\n"; r.Stderr != want {
			t.Errorf("%s: a missing file printed %q, want %q", arg0, r.Stderr, want)
		}
		if want := "* Propeller Spin2/PASM2 Compiler '" + name + "' "; !strings.Contains(r.Stdout, want) {
			t.Errorf("%s: the sign-on does not carry the name: %q", arg0, r.Stdout)
		}
	}
}

func TestVersion(t *testing.T) {
	for _, flag := range []string{"-V", "--version"} {
		r := testkit.Invocation{Dir: t.TempDir(), Version: "1.2.3"}.Run(flag)
		if r.Code != 0 {
			t.Errorf("%s: exit code %d, want 0", flag, r.Code)
		}
		if got, want := r.Stdout, "pnuts v1.2.3 (Spin2 v41–v55)\n"; got != want {
			t.Errorf("%s: stdout %q, want %q", flag, got, want)
		}
		if r.Stderr != "" {
			t.Errorf("%s: stderr %q, want none", flag, r.Stderr)
		}
	}
}
