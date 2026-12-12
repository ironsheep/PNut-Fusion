package source_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// A Recorder joins each read to the search that found the file: the name it was
// found by, the file whose folder was searched, and the kind of search; the
// top source, read with no search, is named by its base name. A Tree with no
// Recorder records nothing and reads the same.
func TestRecorderJoinsEachReadToItsSearch(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{"top.spin2": "top", "inc/a.spin2": "a", "libs/b.spin2": "b", "blob.dat": "blob"} {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	top, a := filepath.Join(dir, "top.spin2"), filepath.Join(dir, "inc", "a.spin2")
	rec := source.NewRecorder(top)
	tree := source.Tree{Root: dir, Record: rec}
	if _, err := tree.LoadBinary(top); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		kind  source.Kind
		roots source.Roots
		name  string
	}{
		{source.Include, source.Roots{Folder: dir, Beside: top}, "inc/a.spin2"},
		{source.Include, source.Roots{Folder: filepath.Dir(a), Beside: a, Includes: []string{filepath.Join(dir, "libs")}}, "b.spin2"},
		{source.Data, source.Roots{Folder: dir}, "blob.dat"},
	} {
		found, err := source.Locate(c.kind, c.roots, c.name, tree)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tree.LoadBinary(found.Path); err != nil {
			t.Fatal(err)
		}
	}
	want := []struct {
		path, rel string
		beside    int
		kind      source.Kind
		data      string
	}{
		{top, "top.spin2", -1, source.Include, "top"},
		{a, "inc/a.spin2", 0, source.Include, "a"},
		{filepath.Join(dir, "libs", "b.spin2"), "b.spin2", 1, source.Include, "b"},
		{filepath.Join(dir, "blob.dat"), "blob.dat", -1, source.Data, "blob"},
	}
	got := rec.Reads()
	if len(got) != len(want) {
		t.Fatalf("%d reads, want %d: %v", len(got), len(want), got)
	}
	for i, w := range want {
		r := got[i]
		if r.Path != w.path || r.Rel != w.rel || r.Beside != w.beside || r.Kind != w.kind || string(r.Data) != w.data || r.Modified.IsZero() {
			t.Errorf("read %d is %+v, want %+v", i, r, w)
		}
	}

	plain := source.Tree{Root: dir}
	if data, err := plain.LoadBinary(top); err != nil || string(data) != "top" {
		t.Errorf("a Tree with no Recorder reads %q, %v", data, err)
	}
}

// A replay records a read as the search and the read would have, from the file
// as it is now, and fails where the file is gone, leaving the reads after it
// unreplayed. A Tree with no Recorder replays nothing.
func TestReplayReadsTheFilesAgain(t *testing.T) {
	dir := t.TempDir()
	here, gone, later := filepath.Join(dir, "here.spin"), filepath.Join(dir, "gone.spin"), filepath.Join(dir, "later.spin")
	for _, path := range []string{here, later} {
		if err := os.WriteFile(path, []byte("now"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	reads := []source.Reading{
		{Kind: source.Object, Path: here, Rel: "here.spin"},
		{Kind: source.Object, Path: gone, Rel: "gone.spin"},
		{Kind: source.Object, Path: later, Rel: "later.spin"},
	}
	rec := source.NewRecorder(filepath.Join(dir, "top.spin"))
	err := source.Tree{Root: dir, Record: rec}.ReplayAll(reads)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("ReplayAll = %v, want the error of the file that is gone", err)
	}
	got := rec.Reads()
	if len(got) != 1 || got[0].Path != here || got[0].Rel != "here.spin" || got[0].Kind != source.Object || string(got[0].Data) != "now" {
		t.Errorf("reads %+v, want the one of here.spin", got)
	}
	if err := (source.Tree{Root: dir}).ReplayAll(reads); err != nil {
		t.Errorf("a Tree with no Recorder replays: %v", err)
	}
}
