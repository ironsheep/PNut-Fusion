package cli_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// keepChip is one chip's way of writing the programs of the marker tests, which
// are written for P2 with "top" and "kid" for the files.
type keepChip struct {
	name, ext, binary string
}

var keepChips = []keepChip{{"P2", ".spin2", "top.bin"}, {"P1", ".spin", "top.binary"}}

// files are the files of a program of the tests for the chip: the extensions
// added, and for P1 the empty parentheses of a method left out.
func (c keepChip) files(in testkit.Files) testkit.Files {
	out := testkit.Files{}
	for name, text := range in {
		if c.ext == ".spin" {
			text = strings.ReplaceAll(text, "()", "")
		}
		out[name+c.ext] = text
	}
	return out
}

// keepMarkerText is every way a marker is written in the programs.
var keepMarkerText = regexp.MustCompile(`(?i)\{spin2_keep(_begin|_end)?\}|'' *spin2_keep`)

// unmarked is text with its markers taken out.
func unmarked(text string) string { return keepMarkerText.ReplaceAllString(text, "") }

// keptByMarker are the items the report says a marker kept, as "Kept method
// SPARE", in the order reported.
func keptByMarker(out string) []string {
	var kept []string
	for _, l := range lines(out) {
		if rest, ok := strings.CutPrefix(l, "pnuts: Kept "); ok && strings.Contains(rest, "out of caution: keep marker at ") {
			what, _, _ := strings.Cut(rest, " at ")
			kept = append(kept, "Kept "+what)
		}
	}
	return kept
}

// removedItems are the items -v says are removed, as "method GONE".
func removedItems(out string) []string {
	var removed []string
	for _, l := range verboseItems(out) {
		what, _, _ := strings.Cut(strings.TrimPrefix(l, "Removed "), " at ")
		removed = append(removed, what)
	}
	return removed
}

// The placements of a marker, each keeping exactly its item, on both chips:
// what a marker keeps, what is still removed, and the marker lines the report
// names.
func TestKeepMarkerPlacements(t *testing.T) {
	const main = "PUB main()\n  repeat\n\n"
	kid := "PUB go() : r\n  r := 1\n\nPUB extra() : r\n  r := 2\n"
	cases := []struct {
		name    string
		files   testkit.Files
		kept    []string
		removed []string
	}{
		{"method, on its PUB line", testkit.Files{"top": main +
			"PUB spare() : r  '' Spin2_Keep\n  r := 1\n\nPUB gone() : r\n  r := 2\n"},
			[]string{"Kept method SPARE"}, []string{"method GONE"}},
		{"method, below its PUB line, capitals and blank lines", testkit.Files{"top": main +
			"PUB spare() : r\n\n'' SPIN2_KEEP\n\n  r := 1\n\nPUB gone() : r\n  r := 2\n"},
			[]string{"Kept method SPARE"}, []string{"method GONE"}},
		{"variables of the line below", testkit.Files{"top": "VAR\n  long used\n  {Spin2_Keep}\n  long kept, alsokept\n  long gone\n\n" +
			"PUB main()\n  used := 1\n  repeat\n"},
			[]string{"Kept variable ALSOKEPT", "Kept variable KEPT"}, []string{"variable GONE"}},
		{"variables between Begin and End", testkit.Files{"top": "VAR\n  {Spin2_Keep_Begin}\n  long a\n  long b\n  {Spin2_Keep_End}\n  long gone\n\n" + main},
			[]string{"Kept VAR statement", "Kept variable A", "Kept variable B"}, []string{"variable GONE"}},
		{"DAT label below", testkit.Files{"top": "DAT\n  {Spin2_Keep}\nkept long 1\n\nDAT\ngone long 2\n\n" + main},
			[]string{"Kept DAT region"}, []string{"DAT region"}},
		{"DAT regions between Begin and End", testkit.Files{"top": "{Spin2_Keep_Begin}\nDAT\none long 1\n{Spin2_Keep_End}\nDAT\ngone long 2\n\n" + main},
			[]string{"Kept DAT region"}, []string{"DAT region"}},
		{"OBJ line below", testkit.Files{"top": "OBJ\n  {Spin2_Keep}\n  k : \"kid\"\n\n" + main, "kid": kid},
			[]string{"Kept method EXTRA", "Kept method GO", "Kept object K"}, nil},
		{"OBJ line of a child that is called", testkit.Files{"top": "OBJ\n  {Spin2_Keep}\n  k : \"kid\"\n\nPUB main() | x\n  x := k.go()\n  repeat\n", "kid": kid},
			[]string{"Kept method EXTRA"}, nil},
		{"a marker a conditional leaves out", testkit.Files{"top": "#ifdef NEVER\n{Spin2_Keep}\n#endif\n" + main +
			"PUB gone() : r\n  r := 2\n"},
			nil, []string{"method GONE"}},
	}
	for _, chip := range keepChips {
		for _, tc := range cases {
			t.Run(chip.name+" "+tc.name, func(t *testing.T) {
				dir := testkit.Dir(t, chip.files(tc.files))
				r := testkit.Run(dir, "-u", "-v", "top"+chip.ext)
				if r.Code != 0 || r.Stderr != "" {
					t.Fatalf("exit %d\n%s", r.Code, r.Stderr)
				}
				if got := slices.Sorted(slices.Values(keptByMarker(r.Stdout))); !slices.Equal(got, tc.kept) {
					t.Errorf("kept by a marker %q, want %q", got, tc.kept)
				}
				if got := slices.Sorted(slices.Values(removedItems(r.Stdout))); !slices.Equal(got, tc.removed) {
					t.Errorf("removed %q, want %q", got, tc.removed)
				}
			})
		}
	}
}

// A marker alone in the first column of an #include file, which the P2
// preprocessor leaves out of the text it passes on, keeps what it is placed
// on, and is named by the file and line it is written at.
func TestKeepMarkerInAnIncludeFile(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin2": "CON\n  _clkfreq = 10_000_000\n\n#include \"inc\"\n\nPUB main()\n  repeat\n",
		"inc.spin2": "VAR\n  long a\n{Spin2_Keep}\n  long kept\n  long gone\n",
	})
	r := testkit.Run(dir, "-u", "-v", "top.spin2")
	if r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, r.Stderr)
	}
	if got, want := keptByMarker(r.Stdout), []string{"Kept VAR statement", "Kept variable KEPT"}; !slices.Equal(got, want) {
		t.Errorf("kept by a marker %q, want %q", got, want)
	}
	if want := "pnuts: Kept variable KEPT at inc.spin2:4 out of caution: keep marker at inc.spin2:3\r\n"; !strings.Contains(r.Stdout, want) {
		t.Errorf("stdout does not hold %q", want)
	}
}

// A marker misplaced is an error under -u, naming the file and line, and writes
// nothing; without -u it is a comment: the build is the one of the same text
// with the markers taken out.
func TestKeepMarkerErrors(t *testing.T) {
	const main = "PUB main()\n  repeat\n\n"
	cases := []struct {
		name, text string
		line       int
		msg        string
	}{
		{"begin without end", main + "{Spin2_Keep_Begin}\nPUB gone() : r\n  r := 2\n", 4, "Spin2_Keep_Begin has no Spin2_Keep_End; "},
		{"end without begin", main + "VAR\n  long a\n  {Spin2_Keep_End}\n", 6, "Spin2_Keep_End has no Spin2_Keep_Begin; "},
		{"begin in a pair", "VAR\n{Spin2_Keep_Begin}\n  long a\n{Spin2_Keep_Begin}\n  long b\n{Spin2_Keep_End}\n" + main, 4,
			"Spin2_Keep_Begin is not allowed inside another keep pair; "},
		{"nothing between", "VAR\n  long a\n{Spin2_Keep_Begin}\n{Spin2_Keep_End}\n" + main, 3,
			"Spin2_Keep_Begin and Spin2_Keep_End have nothing to keep between them; "},
		{"nothing to keep, above a PUB line", main + "{Spin2_Keep}\nPUB gone() : r\n  r := 2\n", 4, "Spin2_Keep has nothing to keep; "},
		{"nothing to keep, at the end", main + "{Spin2_Keep}\n", 4, "Spin2_Keep has nothing to keep; "},
		{"'' form", main + "'' Spin2_Keep\nPUB gone() : r\n  r := 2\n", 4, "Spin2_Keep has nothing to keep; "},
	}
	for _, chip := range keepChips {
		for _, tc := range cases {
			t.Run(chip.name+" "+tc.name, func(t *testing.T) {
				dir := testkit.Dir(t, chip.files(testkit.Files{"top": tc.text, "plain": unmarked(tc.text)}))
				top := "top" + chip.ext
				r := testkit.Run(dir, "-u", "-q", top)
				if want := top + ":" + strconv.Itoa(tc.line) + ":error:" + tc.msg; r.Code != 1 || !strings.HasPrefix(r.Stderr, want) {
					t.Errorf("-u: exit %d, want 1 and %q\n%s", r.Code, want, output(r))
				}
				if _, err := os.Stat(filepath.Join(dir, chip.binary)); err == nil {
					t.Errorf("-u wrote %s for a misplaced marker", chip.binary)
				}
				if r := testkit.Run(dir, "-q", top); r.Code != 0 || r.Stderr != "" {
					t.Fatalf("without -u: exit %d\n%s", r.Code, output(r))
				}
				got := readFile(t, dir, chip.binary)
				if r := testkit.Run(dir, "-q", "plain"+chip.ext); r.Code != 0 {
					t.Fatalf("the text without its markers: exit %d\n%s", r.Code, output(r))
				}
				if want := readFile(t, dir, "plain"+strings.TrimPrefix(chip.binary, "top")); string(got) != string(want) {
					t.Error("a marker changed the bytes of a build without -u")
				}
			})
		}
	}
}

// --doc leaves a marker of two apostrophes out of the document, on both chips,
// and a { } marker is a comment it never shows.
func TestKeepMarkerLeftOutOfTheDocument(t *testing.T) {
	text := "' The object.\n\nPUB spare() : r  '' Spin2_Keep\n'' What it does.\n'' spin2_KEEP\n  r := 1\n{Spin2_Keep}\n\nPUB extra() : r\n  r := 2\n"
	for _, chip := range keepChips {
		t.Run(chip.name, func(t *testing.T) {
			dir := testkit.Dir(t, chip.files(testkit.Files{"top": text, "plain": unmarked(text)}))
			var docs [2]string
			for i, name := range []string{"top", "plain"} {
				if r := testkit.Run(dir, "-q", "--doc", name+chip.ext); r.Code != 0 {
					t.Fatalf("exit %d\n%s", r.Code, output(r))
				}
				docs[i] = string(readFile(t, dir, name+".txt"))
			}
			if strings.Contains(strings.ToLower(docs[0]), "spin2_keep") {
				t.Errorf("the document shows a marker:\n%s", docs[0])
			}
			if !strings.Contains(docs[0], "What it does.") {
				t.Errorf("the document lost a doc comment:\n%s", docs[0])
			}
			if docs[0] != strings.ReplaceAll(docs[1], `"plain"`, `"top"`) {
				t.Errorf("the document with markers\n%s\nis not the document without them\n%s", docs[0], docs[1])
			}
			if chip.ext != ".spin" {
				return
			}
			// OpenSpin's documentation mode prints a comment of two apostrophes.
			r := testkit.Run(dir, "--openspin", "-d", "-v", "top.spin")
			if r.Code != 0 || !strings.Contains(r.Stdout, " What it does.") || strings.Contains(strings.ToLower(r.Stdout), "spin2_keep") {
				t.Errorf("-d: exit %d, a marker in the documentation or a doc comment lost:\n%s", r.Code, r.Stdout)
			}
		})
	}
}
