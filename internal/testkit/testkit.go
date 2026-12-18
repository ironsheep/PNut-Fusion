// Package testkit is the scaffolding shared by the tests that drive the
// whole command in-process: it writes source trees into temporary
// directories, stages corpus directories, and runs cli.Run with captured
// output and a fixed clock.
//
// Every path a test writes lies under t.TempDir(), so nothing lands in the
// source tree and every test starts clean.
package testkit

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/cli"
	p1compile "github.com/ironsheep/PNut-Fusion/internal/p1/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/program"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
)

// Files maps a slash-separated path, relative to the directory it is
// written into, to that file's content. Content is raw bytes held in a
// string, so binary inputs (a DAT FILE blob) are written unchanged.
type Files map[string]string

// Write writes files under dir, creating parent directories as needed. A
// path that is absolute or climbs out of dir fails the test.
func Write(t testing.TB, dir string, files Files) {
	t.Helper()
	for name, content := range files {
		rel := filepath.FromSlash(name)
		if !filepath.IsLocal(rel) {
			t.Fatalf("testkit: %q is not a path inside the directory", name)
		}
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("testkit: %v", err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("testkit: %v", err)
		}
	}
}

// Dir returns a fresh t.TempDir() holding files.
func Dir(t testing.TB, files Files) string {
	t.Helper()
	dir := t.TempDir()
	Write(t, dir, files)
	return dir
}

// StageCorpus copies the corpus directory testdata/<rel> (rel is
// slash-separated) into a fresh t.TempDir() and returns the copy's path,
// which ends in rel. Outputs of compiling a staged file stay in the copy.
func StageCorpus(t testing.TB, rel string) string {
	t.Helper()
	root, err := moduleRoot()
	if err != nil {
		t.Fatalf("testkit: %v", err)
	}
	src := filepath.Join(root, "testdata", filepath.FromSlash(rel))
	dst := filepath.Join(t.TempDir(), filepath.FromSlash(rel))
	if err := os.CopyFS(dst, os.DirFS(src)); err != nil {
		t.Fatalf("testkit: staging %s: %v", rel, err)
	}
	return dst
}

// Root returns the repository root, the folder that holds go.mod. A test reads
// the documents and corpora under it and never writes there.
func Root(t testing.TB) string {
	t.Helper()
	root, err := moduleRoot()
	if err != nil {
		t.Fatalf("testkit: %v", err)
	}
	return root
}

// Corpus returns the path of the corpus directory testdata/<rel> (rel is
// slash-separated). A test reads it and never writes it: it stages what it
// compiles.
func Corpus(t testing.TB, rel string) string {
	t.Helper()
	return filepath.Join(Root(t), "testdata", filepath.FromSlash(rel))
}

// StageFiles copies the named files of the corpus directory testdata/<rel>
// into a fresh t.TempDir() and returns it. The copy holds those files and no
// others, so a compile there finds only what the program names.
func StageFiles(t testing.TB, rel string, names ...string) string {
	t.Helper()
	src := Corpus(t, rel)
	dst := t.TempDir()
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(src, name))
		if err != nil {
			t.Fatalf("testkit: staging %s: %v", name, err)
		}
		if err := os.WriteFile(filepath.Join(dst, name), data, 0o644); err != nil {
			t.Fatalf("testkit: %v", err)
		}
	}
	return dst
}

// moduleRoot is the nearest directory at or above the working directory
// that holds go.mod. go test runs each package in its own directory, so
// this is the repository root for every package in the module.
var moduleRoot = sync.OnceValues(func() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no go.mod at or above the working directory")
		}
		dir = parent
	}
})

// DefaultVersion is the version an Invocation reports when it names none.
const DefaultVersion = "test"

// FixedTime is the instant an Invocation's clock reports when it names
// none. Every field differs and several are single digits, so a swapped
// or unpadded field in a formatted date or time shows.
var FixedTime = time.Date(2026, time.March, 4, 5, 6, 7, 0, time.UTC)

// Result is what one invocation produced, apart from files.
type Result struct {
	Code   int // exit code Run returned
	Stdout string
	Stderr string
}

// Invocation is the host environment for in-process runs of the command.
// The zero value runs in the process working directory with
// DefaultVersion and FixedTime; a test that compiles anything sets Dir.
type Invocation struct {
	Dir     string    // working directory (cli.Env.WorkDir)
	Version string    // version the command reports; "" means DefaultVersion
	Program string    // name the command was invoked as (cli.Env.Program); "" means the default
	Now     time.Time // instant the clock reports; zero means FixedTime
	// VerifyReplays, when set, is the cli.Env.VerifyReplays of the run.
	VerifyReplays *compile.ReplayCheck
	// Inspect, when set, is the cli.Env.Inspect of the run.
	Inspect func(*compile.Result)
	// InspectP1, when set, is the cli.Env.InspectP1 of the run.
	InspectP1 func(*program.Result)
	// Forms is the cli.Env.Forms of the run.
	Forms bool
	// Analysis, when set, is the cli.Env.Analysis of the run.
	Analysis *compile.Analysis
	// AnalysisP1, when set, is the cli.Env.AnalysisP1 of the run.
	AnalysisP1 *p1compile.Analysis
}

// Run calls cli.Run with args (excluding the program name) and returns its
// exit code and everything it wrote to stdout and stderr.
func (inv Invocation) Run(args ...string) Result {
	version := inv.Version
	if version == "" {
		version = DefaultVersion
	}
	now := inv.Now
	if now.IsZero() {
		now = FixedTime
	}
	var stdout, stderr bytes.Buffer
	code := cli.Run(args, cli.Env{
		Stdout:  &stdout,
		Stderr:  &stderr,
		Version: version,
		Program: inv.Program,
		WorkDir: inv.Dir,
		Clock:   func() time.Time { return now },

		VerifyReplays: inv.VerifyReplays,
		Inspect:       inv.Inspect,
		InspectP1:     inv.InspectP1,
		Forms:         inv.Forms,
		Analysis:      inv.Analysis,
		AnalysisP1:    inv.AnalysisP1,
	})
	return Result{Code: code, Stdout: stdout.String(), Stderr: stderr.String()}
}

// Run runs the command in dir with the default version and clock.
func Run(dir string, args ...string) Result {
	return Invocation{Dir: dir}.Run(args...)
}
