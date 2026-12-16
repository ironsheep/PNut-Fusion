package regress

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"
)

// helperMarker separates the test binary's own flags from the behaviour a
// fake compiler is asked for.
const helperMarker = "--fake-compiler"

// fakeCompiler is the test binary itself, run as a compiler that behaves as
// named: nothing is written to disk, so no file is open for writing while a
// run starts another process.
func fakeCompiler(behaviour string) (path string, args []string) {
	return os.Args[0], []string{"-test.run=^TestFakeCompilerProcess$", "--", helperMarker, behaviour}
}

// TestFakeCompilerProcess is the body of the fake compilers; under go test
// proper it does nothing.
func TestFakeCompilerProcess(*testing.T) {
	i := slices.Index(os.Args, helperMarker)
	if i < 0 || i+1 >= len(os.Args) {
		return
	}
	switch os.Args[i+1] {
	case "hangs":
		time.Sleep(time.Minute)
	case "holds":
		_, _ = os.Stdout.WriteString("started\n")
		child := exec.Command("sleep", "60")
		child.Stdout, child.Stderr = os.Stdout, os.Stderr
		if err := child.Start(); err != nil {
			os.Exit(99)
		}
		_ = child.Wait()
	case "ends":
		_, _ = os.Stdout.WriteString("out\n")
		_, _ = os.Stderr.WriteString("err\n")
		os.Exit(3)
	}
	os.Exit(0)
}

// TestExternalRunLimit holds External.Run to its limit: a compiler that
// hangs is killed and its run fails with the reason, even when a process it
// started keeps its output open, and a compiler that ends in time is
// reported as it ended.
func TestExternalRunLimit(t *testing.T) {
	const limit = 200 * time.Millisecond
	// The bound a stuck run must return within: the limit, the grace for
	// pipes held open, and slack for a loaded host.
	const bound = limit + killGrace + 5*time.Second
	for _, tc := range []struct {
		name      string
		behaviour string
	}{
		{"compiler hangs", "hangs"},
		{"its child holds the output open", "holds"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			start := time.Now()
			path, args := fakeCompiler(tc.behaviour)
			r := External{Path: path, Limit: limit}.Run(t.TempDir(), args)
			if took := time.Since(start); took > bound {
				t.Errorf("returned after %v, want within %v", took, bound)
			}
			if r.ExitCode != -1 {
				t.Errorf("exit code %d, want -1", r.ExitCode)
			}
			if !strings.Contains(string(r.Stderr), "killed: still running after the 200ms limit") {
				t.Errorf("stderr %q does not give the reason", r.Stderr)
			}
		})
	}
	t.Run("compiler ends in time", func(t *testing.T) {
		t.Parallel()
		path, args := fakeCompiler("ends")
		r := External{Path: path}.Run(t.TempDir(), args)
		if r.ExitCode != 3 || string(r.Stdout) != "out\n" || string(r.Stderr) != "err\n" {
			t.Errorf("got exit %d, stdout %q, stderr %q; want 3, \"out\\n\", \"err\\n\"", r.ExitCode, r.Stdout, r.Stderr)
		}
	})
}
