package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// removalDocExamples are the examples of CommandLine.md's section on -u: the
// sources, the command, and what the command prints after its banner, each as
// the page quotes it.
var removalDocExamples = []struct {
	name  string
	files testkit.Files
	args  []string
}{
	{"a program that drops a method, an object, variables and DAT", testkit.Files{
		"top.spin2":   "OBJ\n  led   : \"led\"\n  spare : \"spare\"\n\nVAR\n  long ticks, unused\n\nPUB main()\n  led.blink(ticks++)\n\nPRI helper()\n  unused := 1\n\nDAT\ntable long 1, 2, 3\n",
		"led.spin2":   "PUB blink(n)\n  pinlow(n)\n",
		"spare.spin2": "PUB nothing()\n  pinlow(0)\n",
	}, []string{"-u", "-v", "top.spin2"}},
	{"an address taken", testkit.Files{
		"top.spin2": "VAR\n  long a, b\n\nPUB main()\n  pinlow(@a)\n",
	}, []string{"-u", "top.spin2"}},
	{"keep markers", testkit.Files{
		"top.spin2": "VAR\n  {Spin2_Keep}\n  long handle\n\nPUB main()\n  pinlow(1)\n\nPUB spare()   '' Spin2_Keep\n  pinlow(2)\n\nPUB unused()\n  pinlow(3)\n",
	}, []string{"-u", "-v", "top.spin2"}},
	{"a $ outside DAT", testkit.Files{
		"top.spin2": "PUB main() | long buf[$ + 1]\n  pinlow(1)\n\nPRI spare()\n  pinlow(2)\n",
	}, []string{"-u", "top.spin2"}},
}

// afterBanner is what a run printed after its banner and, under -v, its
// settings, with the line ends of a page.
func afterBanner(stdout string) string {
	var kept []string
	for _, l := range lines(stdout) {
		kept = append(kept, strings.TrimSuffix(l, "\r"))
	}
	for i, l := range kept {
		if strings.HasPrefix(l, "pnuts: Verbose- Compiling file ") {
			return strings.Join(kept[i+1:], "\n") + "\n"
		}
	}
	for i, l := range kept {
		if strings.HasPrefix(l, "pnuts: * pnuts ") {
			return strings.Join(kept[i+1:], "\n") + "\n"
		}
	}
	return ""
}

// TestCommandLineDocQuotesTheRemovalReport checks that each example of the
// section on -u in CommandLine.md is what the binary prints: the sources it
// shows, the command, and the output from the report on.
func TestCommandLineDocQuotesTheRemovalReport(t *testing.T) {
	page, err := os.ReadFile(filepath.Join(testkit.Root(t), "CommandLine.md"))
	if err != nil {
		t.Fatal(err)
	}
	doc := string(page)
	for _, ex := range removalDocExamples {
		t.Run(ex.name, func(t *testing.T) {
			dir := testkit.Dir(t, ex.files)
			r := testkit.Run(dir, ex.args...)
			if r.Code != 0 {
				t.Fatalf("exit %d: %q", r.Code, r.Stderr)
			}
			for name, text := range ex.files {
				if want := "`" + name + "`:\n\n```spin2\n" + text + "```\n"; !strings.Contains(doc, want) {
					t.Errorf("CommandLine.md does not show %s as\n%s", name, want)
				}
			}
			want := "```text\n$ pnuts " + strings.Join(ex.args, " ") + "\n" + afterBanner(r.Stdout) + "```\n"
			if !strings.Contains(doc, want) {
				t.Errorf("CommandLine.md does not quote the output as\n%s", want)
			}
		})
	}
}
