package testkit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRootHoldsGoMod(t *testing.T) {
	if _, err := os.Stat(filepath.Join(Root(t), "go.mod")); err != nil {
		t.Error(err)
	}
}

func TestCorpusIsUnderTestdata(t *testing.T) {
	dir := Corpus(t, "p2/MAP-tests/spec-example")
	if _, err := os.Stat(filepath.Join(dir, "map_demo.spin2")); err != nil {
		t.Error(err)
	}
}

func TestStageFilesCopiesOnlyTheNamedFiles(t *testing.T) {
	dir := StageFiles(t, "p2/MAP-tests/spec-example", "map_demo.spin2", "demo_led.spin2")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Errorf("%d files staged, want 2", len(entries))
	}
	if !strings.HasPrefix(dir, os.TempDir()) {
		t.Errorf("%s is not under the temp directory", dir)
	}
}

func TestCompileReturnsTheProgramAndItsListing(t *testing.T) {
	dir := StageFiles(t, "p2/MAP-tests/spec-example", "map_demo.spin2", "demo_led.spin2", "demo_motor.spin2", "demo_buf.spin2")
	c := Compile(t, dir, "map_demo.spin2", false)
	if len(c.Result.Image) == 0 || c.Doc.Base != "map_demo.spin2" {
		t.Errorf("image %d bytes, document %q", len(c.Result.Image), c.Doc.Base)
	}
	if text := c.Listing(); !strings.Contains(text, "OBJ bytes:") {
		t.Errorf("the listing has no OBJ bytes line")
	}
	l, err := c.Result.Layout()
	if err != nil || len(l.Images) != 5 {
		t.Errorf("layout of %d images, error %v; want 5", len(l.Images), err)
	}
}
