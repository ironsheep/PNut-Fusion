package regress

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// script writes an executable shell script with body to a fresh folder and
// returns its path.
func script(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "compiler")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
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
		name string
		body string
	}{
		{"compiler hangs", "exec sleep 60"},
		{"its child holds the output open", "echo started\nsleep 60\necho never"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			start := time.Now()
			r := External{Path: script(t, tc.body), Limit: limit}.Run(t.TempDir(), nil)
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
		r := External{Path: script(t, "echo out\necho err >&2\nexit 3")}.Run(t.TempDir(), nil)
		if r.ExitCode != 3 || string(r.Stdout) != "out\n" || string(r.Stderr) != "err\n" {
			t.Errorf("got exit %d, stdout %q, stderr %q; want 3, \"out\\n\", \"err\\n\"", r.ExitCode, r.Stdout, r.Stderr)
		}
	})
}
