package cache

import (
	"errors"
	"syscall"
)

// DirError says the cache folder could not be created, cleared or written.
// Its text is complete as it stands: it names the folder and the system's
// reason, so a command reports it as it is, with no source position in front.
type DirError struct {
	// Action is what failed: "create", "clear" or "write".
	Action string
	// Dir is the cache folder, as an absolute path.
	Dir string
	Err error
}

func (e *DirError) Error() string {
	return "Unable to " + e.Action + " cache directory [" + e.Dir + "]: " + reason(e.Err)
}

func (e *DirError) Unwrap() error { return e.Err }

// CorruptError says an entry whose inputs are current holds a file that is not
// the one the entry's manifest declares: a damaged entry, or one spliced from
// another. It is never served and never silently rebuilt over.
type CorruptError struct {
	// File is the name of the file that does not match: ".bin", ".sym", ".dbg"
	// or ".dep".
	File string
}

func (e *CorruptError) Error() string {
	return "the " + e.File + " file of a cache entry does not match its manifest"
}

// errnoNames are the system errors a cache folder meets, by the names the
// command has always shown for them.
var errnoNames = map[syscall.Errno]string{
	syscall.EACCES:       "EACCES",
	syscall.ENOENT:       "ENOENT",
	syscall.EEXIST:       "EEXIST",
	syscall.ENOTDIR:      "ENOTDIR",
	syscall.EISDIR:       "EISDIR",
	syscall.EROFS:        "EROFS",
	syscall.ENOSPC:       "ENOSPC",
	syscall.EPERM:        "EPERM",
	syscall.ENAMETOOLONG: "ENAMETOOLONG",
	syscall.ELOOP:        "ELOOP",
	syscall.EMFILE:       "EMFILE",
	syscall.EBUSY:        "EBUSY",
	syscall.ENOTEMPTY:    "ENOTEMPTY",
}

// reason is the system's error code for err, or err's own text when it names
// none.
func reason(err error) string {
	if errno, ok := errors.AsType[syscall.Errno](err); ok {
		if name, known := errnoNames[errno]; known {
			return name
		}
	}
	return err.Error()
}
