package cli

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// TestWriteErrorText holds the text of a failed write to Node's wording for
// each failure it knows, and to the operating system's for any other.
func TestWriteErrorText(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{syscall.EACCES, "EACCES: permission denied, open 'out.lst'"},
		{syscall.ENOENT, "ENOENT: no such file or directory, open 'out.lst'"},
		{syscall.EISDIR, "EISDIR: illegal operation on a directory, open 'out.lst'"},
		{syscall.ENOTDIR, "ENOTDIR: not a directory, open 'out.lst'"},
		{syscall.EROFS, "EROFS: read-only file system, open 'out.lst'"},
		{syscall.ENOSPC, "ENOSPC: no space left on device, open 'out.lst'"},
		{errors.New("something else"), "something else"},
	} {
		if got := (&writeError{Name: "out.lst", Err: tc.err}).Error(); got != tc.want {
			t.Errorf("%v: %q, want %q", tc.err, got, tc.want)
		}
	}
}

// TestWriteErrorFromTheSystem requires the error of writing into a folder
// that is not there, as os.WriteFile gives it, to be recognised.
func TestWriteErrorFromTheSystem(t *testing.T) {
	err := os.WriteFile(filepath.Join(t.TempDir(), "nodir", "x"), nil, 0o644)
	if err == nil {
		t.Fatal("writing into a missing folder succeeded")
	}
	want := "ENOENT: no such file or directory, open 'x.bin'"
	if got := (&writeError{Name: "x.bin", Err: err}).Error(); got != want {
		t.Errorf("%q, want %q", got, want)
	}
}
