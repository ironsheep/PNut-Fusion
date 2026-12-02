package cli

import (
	"bytes"
	"testing"
)

func TestVersion(t *testing.T) {
	for _, flag := range []string{"-V", "--version"} {
		var out, errOut bytes.Buffer
		code := Run([]string{flag}, Env{Stdout: &out, Stderr: &errOut, Version: "1.2.3"})
		if code != 0 {
			t.Errorf("%s: exit code %d, want 0", flag, code)
		}
		if got, want := out.String(), "v1.2.3\n"; got != want {
			t.Errorf("%s: stdout %q, want %q", flag, got, want)
		}
	}
}
