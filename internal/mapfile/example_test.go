package mapfile_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// expectedMap is the map kept beside the sources of a worked example, in the
// folder rel of the test data.
func expectedMap(t testing.TB, rel, top string) string {
	t.Helper()
	return readMap(t, testkit.Corpus(t, rel), top)
}

// The sources of the worked example, built with -m, make the map kept beside
// them, byte for byte, apart from the Generated: line.
func TestWorkedExampleMap(t *testing.T) {
	dir := stageSpec(t)
	build(t, dir, specTop, "-m")
	got := stripGenerated(readMap(t, dir, specTop))
	want := stripGenerated(expectedMap(t, specRel, specTop))
	if got != want {
		t.Errorf("the map differs from the expected map\n%s", firstDifference(got, want))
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
