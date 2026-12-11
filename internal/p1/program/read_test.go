package program

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/source"
)

type read struct {
	path, name string
	kind       source.Kind
}

// A Recorder on the compile's Files is told each file the compile finds and
// reads, by absolute path, with the name it was found by and the kind of the
// search: the top file and what it includes, then each object, in the order
// they are read; the data files of an object come after its children. A file
// the compile looks for and does not find is not told, and neither is an
// include that is not there.
func TestRecorderSeesEachFileTheCompileReads(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"top.spin":  "' x\n#include \"defs.spin\"\n#include \"missing.spin\"\nOBJ\n  a : \"kid\"\nPUB main\n  a.go\n  return byte[@blob][0] + WIDTH\nDAT\nblob  file \"blob.dat\"\n",
		"defs.spin": "CON\n  WIDTH = 8\n",
		"kid.spin":  "PUB go\n  return\n",
		"blob.dat":  "bytes",
	})
	rec := source.NewRecorder(filepath.Join(dir, "top.spin"))
	cfg := Config{Top: "top.spin", Files: source.Tree{Root: dir, Record: rec}, EepromSize: DefaultEepromSize}
	if _, err := Compile(cfg); err != nil {
		t.Fatal(err)
	}
	var got []read
	for _, r := range rec.Reads() {
		if r.Beside != -1 || len(r.Data) == 0 || r.Modified.IsZero() {
			t.Errorf("%s: beside %d, %d bytes, modified %v", r.Path, r.Beside, len(r.Data), r.Modified)
		}
		got = append(got, read{r.Path, r.Rel, r.Kind})
	}
	// An object with children is read again after them, which is told again.
	want := []read{
		{filepath.Join(dir, "top.spin"), "top.spin", source.Include},
		{filepath.Join(dir, "defs.spin"), "defs.spin", source.Include},
		{filepath.Join(dir, "kid.spin"), "kid.spin", source.Object},
		{filepath.Join(dir, "top.spin"), "top.spin", source.Include},
		{filepath.Join(dir, "defs.spin"), "defs.spin", source.Include},
		{filepath.Join(dir, "blob.dat"), "blob.dat", source.Data},
	}
	if !slices.Equal(got, want) {
		t.Errorf("read %v\nwant %v", got, want)
	}
}
