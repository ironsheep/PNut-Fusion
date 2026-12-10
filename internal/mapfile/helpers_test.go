package mapfile_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
	"github.com/ironsheep/PNut-Fusion/internal/testkit/mapcheck"
)

// The sources the map tests build are the corpus testdata/p2/MAP-tests. Each
// build is staged in a folder of its own, so nothing is written to the corpus.
const (
	corpus    = "p2/MAP-tests"
	shapesRel = corpus + "/shapes"
	specRel   = corpus + "/spec-example"
	specTop   = "map_demo.spin2"
	quiet     = "-q"
)

var specFiles = []string{"map_demo.spin2", "demo_led.spin2", "demo_motor.spin2", "demo_buf.spin2"}

// build runs the command in dir with the flags and the source, quietly, and
// fails the test unless it succeeds.
func build(t testing.TB, dir, top string, flags ...string) {
	t.Helper()
	r := testkit.Run(dir, append(append([]string{quiet}, flags...), top)...)
	if r.Code != 0 {
		t.Fatalf("build of %s %v: exit %d\nstdout: %s\nstderr: %s", top, flags, r.Code, r.Stdout, r.Stderr)
	}
}

func baseName(top string) string { return strings.TrimSuffix(top, filepath.Ext(top)) }

func readText(t testing.TB, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// readMap reads the map a build of top wrote in dir.
func readMap(t testing.TB, dir, top string) string {
	t.Helper()
	return readText(t, dir, baseName(top)+".map")
}

// listingImage reads the object image from the listing a build of top wrote.
func listingImage(t testing.TB, dir, top string) mapcheck.RawImage {
	t.Helper()
	raw, err := mapcheck.ParseListingImage(readText(t, dir, baseName(top)+".lst"))
	if err != nil {
		t.Fatalf("%s: %v", top, err)
	}
	return raw
}

func parseMap(t testing.TB, text string) *mapcheck.Map {
	t.Helper()
	m, err := mapcheck.ParseMap(text)
	if err != nil {
		t.Fatalf("parsing the map: %v", err)
	}
	return m
}

// stripGenerated removes the one line two builds of a source may differ on.
func stripGenerated(text string) string {
	var kept []string
	for _, line := range strings.Split(text, "\n") {
		if !strings.HasPrefix(line, "Generated:") {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

// loadShapes reads the shape matrix.
func loadShapes(t testing.TB) []*mapcheck.Shape {
	t.Helper()
	shapes, err := mapcheck.LoadShapes(testkit.Corpus(t, shapesRel))
	if err != nil {
		t.Fatal(err)
	}
	return shapes
}

// shapesWhere returns the shapes that keep.
func shapesWhere(t testing.TB, keep func(*mapcheck.Shape) bool) []*mapcheck.Shape {
	t.Helper()
	var out []*mapcheck.Shape
	for _, s := range loadShapes(t) {
		if keep(s) {
			out = append(out, s)
		}
	}
	return out
}

func compiles(s *mapcheck.Shape) bool { return s.CompileError == nil }

func spin(s *mapcheck.Shape) bool { return compiles(s) && s.Kind == "spin" }

func pasm(s *mapcheck.Shape) bool { return compiles(s) && s.Kind == "pasm" }

// findShape returns the shape with the name.
func findShape(t testing.TB, name string) *mapcheck.Shape {
	t.Helper()
	for _, s := range loadShapes(t) {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("no shape %s", name)
	return nil
}

// stageShape stages a shape's sources in a folder of their own.
func stageShape(t testing.TB, s *mapcheck.Shape) string {
	t.Helper()
	return testkit.StageFiles(t, shapesRel, s.Files...)
}

func stageSpec(t testing.TB) string {
	t.Helper()
	return testkit.StageFiles(t, specRel, specFiles...)
}

// section returns the part of a map from the start of one section to the start
// of the next, by their headings.
func section(text, from, to string) string {
	start := strings.Index(text, "=== "+from+" ===")
	if start < 0 {
		return ""
	}
	if to == "" {
		return text[start:]
	}
	return text[start:strings.Index(text, "=== "+to+" ===")]
}
