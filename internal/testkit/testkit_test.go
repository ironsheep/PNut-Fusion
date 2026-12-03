package testkit

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDirWritesNestedFiles(t *testing.T) {
	files := Files{
		"top.spin2":        "PUB go()\n",
		"inc/data.bin":     "\x00\xff\r\n",
		"lib/deep/x.spin2": "CON\n",
	}
	dir := Dir(t, files)
	for name, want := range files {
		got, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("%s: content %q, want %q", name, got, want)
		}
	}
}

// fatalRecorder captures a Fatalf and ends the calling goroutine, as
// testing.T does, without failing the enclosing test.
type fatalRecorder struct {
	testing.TB
	msg string
}

func (r *fatalRecorder) Helper() {}

func (r *fatalRecorder) Fatalf(format string, args ...any) {
	r.msg = fmt.Sprintf(format, args...)
	runtime.Goexit()
}

func TestWriteRefusesPathsOutsideDir(t *testing.T) {
	for _, name := range []string{"../escape.spin2", "/abs.spin2", "a/../../b"} {
		dir := t.TempDir()
		rec := &fatalRecorder{TB: t}
		done := make(chan struct{})
		go func() {
			defer close(done)
			Write(rec, dir, Files{name: "x"})
		}()
		<-done
		if !strings.Contains(rec.msg, "not a path inside") {
			t.Errorf("%q: Write did not refuse it (fatal %q)", name, rec.msg)
		}
	}
}

func TestStageCorpusCopiesIntoTempDir(t *testing.T) {
	const rel = "p2/INCLUDE-tests"
	dir := StageCorpus(t, rel)
	if !strings.HasSuffix(filepath.ToSlash(dir), "/"+rel) {
		t.Errorf("staged path %s does not end in %s", dir, rel)
	}
	if !strings.HasPrefix(dir, os.TempDir()) {
		t.Errorf("staged path %s is not under the temp directory", dir)
	}
	if _, err := os.Stat(filepath.Join(dir, "inc_with_pub.spin2")); err != nil {
		t.Errorf("staged copy lacks a corpus file: %v", err)
	}
}
