package mapfile_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// docPath is the page that specifies the map.
const docPath = "docs/internals/MAP-File-Format.md"

// exampleMarker introduces the map the page prints for its worked example, and
// p1ExampleMarker the map it prints for the P1 worked example.
const (
	exampleMarker   = "`map_demo.map` (the `Generated:` value varies"
	p1ExampleMarker = "`map_demo.map` as the P1 compile writes it (the `Generated:` value varies"
)

// specExample is the map the page prints for its worked example. The example
// lives in the page alone: the test reads it there, so the page and the test
// cannot drift apart.
func specExample(t testing.TB) string { return pageExample(t, exampleMarker) }

// pageExample is the fenced block that follows marker on the page.
func pageExample(t testing.TB, marker string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(testkit.Root(t), docPath))
	if err != nil {
		t.Fatal(err)
	}
	doc := string(data)
	at := strings.Index(doc, marker)
	if at < 0 {
		t.Fatalf("%s: worked-example marker %q not found", docPath, marker)
	}
	rest := doc[at:]
	open := strings.Index(rest, "```\n")
	if open < 0 {
		t.Fatalf("%s: the worked example's fenced block is not found", docPath)
	}
	body := rest[open+4:]
	end := strings.Index(body, "\n```")
	if end < 0 {
		t.Fatalf("%s: the worked example's fenced block does not end", docPath)
	}
	return body[:end+1]
}

// The sources of the worked example, built with -m, make the map the page
// prints, byte for byte, apart from the Generated: line.
func TestWorkedExampleMatchesThePage(t *testing.T) {
	dir := stageSpec(t)
	build(t, dir, specTop, "-m")
	got := stripGenerated(readMap(t, dir, specTop))
	want := stripGenerated(specExample(t))
	if got != want {
		t.Errorf("the map differs from the page's example\n%s", firstDifference(got, want))
	}
}

// The comparison can fail: an altered example does not match the map.
func TestWorkedExampleComparisonCanFail(t *testing.T) {
	dir := stageSpec(t)
	build(t, dir, specTop, "-m")
	got := stripGenerated(readMap(t, dir, specTop))
	altered := strings.Replace(stripGenerated(specExample(t)), "TOGGLE", "TOGGLE_WRONG", 1)
	if altered == stripGenerated(specExample(t)) {
		t.Fatal("the alteration changed nothing")
	}
	if got == altered {
		t.Error("an altered example still matches the map")
	}
}

// The page's example is written with the program's own name in its header.
func TestWorkedExampleHeaderNamesPNutFusion(t *testing.T) {
	if got := strings.SplitN(specExample(t), "\n", 3)[1]; got != "PNut-Fusion Memory Map: map_demo.spin2" {
		t.Errorf("header line %q", got)
	}
}

// firstDifference describes where two texts first differ.
func firstDifference(got, want string) string {
	g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := range min(len(g), len(w)) {
		if g[i] != w[i] {
			return "line " + strconv.Itoa(i+1) + "\n got:  " + g[i] + "\n want: " + w[i]
		}
	}
	return "lengths differ: " + strconv.Itoa(len(g)) + " lines, want " + strconv.Itoa(len(w))
}
