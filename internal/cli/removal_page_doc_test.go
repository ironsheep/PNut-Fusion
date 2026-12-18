package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// pageExample is one example of DeadCodeRemoval.md: the sources, the command,
// and what the command prints, each as the page quotes it.
type pageExample struct {
	name  string
	lang  string // the fence the page tags the sources with
	files testkit.Files
	args  []string
	// code is the exit code the command ends with. An example that fails shows
	// what was written to standard error, and the others what was written to
	// standard output after the banner.
	code int
}

var pageExamples = []pageExample{
	{"methods and an object", "spin2", testkit.Files{
		"top.spin2":  "OBJ\n  util : \"util\"\n  pins : \"pins\"\n\nPUB main()\n  repeat\n    util.flash(pins.LED)\n",
		"util.spin2": "VAR\n  long lastPin\n\nPUB flash(pin)\n  lastPin := pin\n  pinhigh(pin)\n  waitms(100)\n  pinlow(pin)\n\nPUB beep(pin)\n  pinhigh(pin)\n  waitms(10)\n  pinlow(pin)\n\nPRI settle()\n  waitms(1)\n",
		"pins.spin2": "CON\n  LED = 56\n\nPUB unused()\n  pinlow(LED)\n",
	}, []string{"-u", "-v", "top.spin2"}, 0},
	{"the same on P1", "spin", testkit.Files{
		"top.spin": "CON\n  _clkmode = xtal1 + pll16x\n  _xinfreq = 5_000_000\n\nVAR\n  long stack[20]\n\nPUB main\n  cognew(blink(16), @stack)\n  repeat\n\nPUB blink(pin)\n  dira[pin] := 1\n  repeat\n    !outa[pin]\n    waitcnt(cnt + clkfreq / 2)\n\nPUB twice(n)\n  return n * 2\n",
	}, []string{"-u", "-v", "top.spin"}, 0},
	{"a second PUB of the top object", "spin2", testkit.Files{
		"top.spin2": "PUB main()\n  pinlow(1)\n\nPUB second()\n  pinlow(2)\n",
	}, []string{"-u", "-v", "top.spin2"}, 0},
	{"two stacks in one VAR statement", "spin2", testkit.Files{
		"top.spin2": "VAR\n  long stackA[20], stackB[20]\n\nPUB main()\n  cogspin(16, blinker(56), @stackA)\n  repeat\n\nPRI blinker(pin)\n  repeat\n    pintoggle(pin)\n    waitms(100)\n",
	}, []string{"-u", "top.spin2"}, 0},
	{"a VAR statement for each stack", "spin2", testkit.Files{
		"top.spin2": "VAR\n  long stackA[20]\n\nVAR\n  long stackB[20]\n\nPUB main()\n  cogspin(16, blinker(56), @stackA)\n  repeat\n\nPRI blinker(pin)\n  repeat\n    pintoggle(pin)\n    waitms(100)\n",
	}, []string{"-u", "top.spin2"}, 0},
	{"markers on an object and a run of variables", "spin2", testkit.Files{
		"top.spin2":     "OBJ\n  {Spin2_Keep}\n  monitor : \"monitor\"\n\nVAR\n  {Spin2_Keep_Begin}\n  long hubSlot, scratch\n  {Spin2_Keep_End}\n  long spare\n\nPUB main()\n  pinlow(1)\n",
		"monitor.spin2": "VAR\n  long samples\n\nPUB sample()\n  samples++\n\nPUB reset()\n  samples := 0\n",
	}, []string{"-u", "-v", "top.spin2"}, 0},
	{"a begin marker with no end", "spin2", testkit.Files{
		"top.spin2": "VAR\n  {Spin2_Keep_Begin}\n  long hubSlot\n  long scratch\n\nPUB main()\n  pinlow(1)\n",
	}, []string{"-q", "-u", "top.spin2"}, 1},
	{"compile errors, then a begin marker with no end", "spin2", testkit.Files{
		"top.spin2": "VAR\n  {Spin2_Keep_Begin}\n  long hubSlot\n  long scratch\n\nPUB main()\n  pinlow(undefinedName)\n  pinhigh(otherName)\n",
	}, []string{"-q", "-u", "--max-errors", "0", "top.spin2"}, 1},
	{"a run-time exposure site", "spin2", testkit.Files{
		"top.spin2": "VAR\n  long buf[8]\n\nVAR\n  long spare\n\nPUB main() | i\n  i := getct()\n  buf[i] := 1\n  repeat\n",
	}, []string{"-u", "-v", "top.spin2"}, 0},
	{"a $ outside DAT", "spin2", testkit.Files{
		"top.spin2": "VAR\n  long counter\n\nPUB main() | long here[$ // 4 + 1]\n  here[0] := counter\n\nPRI spare()\n  pinlow(2)\n",
	}, []string{"-u", "top.spin2"}, 0},
	{"a variable kept for alignment", "spin2", testkit.Files{
		"top.spin2": "VAR\n  byte flag\n  byte pad[7]\n  long total\n\nPUB main()\n  flag := 1\n  total := flag + 1\n  repeat\n",
	}, []string{"-u", "top.spin2"}, 0},
	{"an error in a method nothing calls", "spin2", testkit.Files{
		"top.spin2": "PUB main()\n  pinlow(1)\n\nPRI neverCalled()\n  pinlow(undefinedName)\n",
	}, []string{"-q", "-u", "top.spin2"}, 1},
}

// unixLines is out with the line ends of a page.
func unixLines(out string) string { return strings.ReplaceAll(out, "\r\n", "\n") }

// TestDeadCodeRemovalPageQuotesTheBinary checks that each example of
// DeadCodeRemoval.md is what the binary prints: the sources it shows, the
// command, and the output from the report on.
func TestDeadCodeRemovalPageQuotesTheBinary(t *testing.T) {
	page, err := os.ReadFile(filepath.Join(testkit.Root(t), "DeadCodeRemoval.md"))
	if err != nil {
		t.Fatal(err)
	}
	doc := string(page)
	for _, ex := range pageExamples {
		t.Run(ex.name, func(t *testing.T) {
			dir := testkit.Dir(t, ex.files)
			r := testkit.Run(dir, ex.args...)
			if r.Code != ex.code {
				t.Fatalf("exit %d, want %d: %q", r.Code, ex.code, r.Stderr)
			}
			for name, text := range ex.files {
				if want := "`" + name + "`:\n\n```" + ex.lang + "\n" + text + "```\n"; !strings.Contains(doc, want) {
					t.Errorf("DeadCodeRemoval.md does not show %s as\n%s", name, want)
				}
			}
			out := afterBanner(r.Stdout)
			if ex.code != 0 {
				out = unixLines(r.Stderr)
			}
			want := "```text\n$ pnuts " + strings.Join(ex.args, " ") + "\n" + out + "```\n"
			if !strings.Contains(doc, want) {
				t.Errorf("DeadCodeRemoval.md does not quote the output as\n%s", want)
			}
		})
	}
}

// TestDeadCodeRemovalPageQuotesTheMap checks the REMOVED section the page shows
// for the first program of its examples, and for the one with a run-time site.
func TestDeadCodeRemovalPageQuotesTheMap(t *testing.T) {
	page, err := os.ReadFile(filepath.Join(testkit.Root(t), "DeadCodeRemoval.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, ex := range []pageExample{pageExamples[0], pageExamples[8]} {
		t.Run(ex.name, func(t *testing.T) {
			dir := testkit.Dir(t, ex.files)
			if r := testkit.Run(dir, "-q", "-u", "-m", "top.spin2"); r.Code != 0 {
				t.Fatalf("exit %d: %q", r.Code, r.Stderr)
			}
			m, err := os.ReadFile(filepath.Join(dir, "top.map"))
			if err != nil {
				t.Fatal(err)
			}
			_, section, ok := strings.Cut(unixLines(string(m)), "=== REMOVED ===")
			if !ok {
				t.Fatal("the map has no REMOVED section")
			}
			want := "```text\n=== REMOVED ===" + strings.TrimRight(section, "\n") + "\n```\n"
			if !strings.Contains(string(page), want) {
				t.Errorf("DeadCodeRemoval.md does not quote the map's section as\n%s", want)
			}
		})
	}
}
