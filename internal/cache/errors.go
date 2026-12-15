package cache

import (
	"errors"
	"runtime"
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
	return "Unable to " + e.Action + " cache directory [" + e.Dir + "]: " + reason(e.Action, e.Err)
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

// Windows error codes the names below single out.
const (
	errorInvalidName = 123 // ERROR_INVALID_NAME
	errorDirectory   = 267 // ERROR_DIRECTORY
)

// windowsErrorNames name the Windows error codes a cache folder meets by the
// POSIX names a Node.js program reports for them, so a command shows the same
// name on every system. Only the names errnoNames shows are kept.
var windowsErrorNames = map[uintptr]string{
	1:    "EISDIR",       // ERROR_INVALID_FUNCTION
	2:    "ENOENT",       // ERROR_FILE_NOT_FOUND
	3:    "ENOENT",       // ERROR_PATH_NOT_FOUND
	4:    "EMFILE",       // ERROR_TOO_MANY_OPEN_FILES
	5:    "EPERM",        // ERROR_ACCESS_DENIED
	15:   "ENOENT",       // ERROR_INVALID_DRIVE
	19:   "EROFS",        // ERROR_WRITE_PROTECT
	32:   "EBUSY",        // ERROR_SHARING_VIOLATION
	33:   "EBUSY",        // ERROR_LOCK_VIOLATION
	39:   "ENOSPC",       // ERROR_HANDLE_DISK_FULL
	80:   "EEXIST",       // ERROR_FILE_EXISTS
	82:   "ENOSPC",       // ERROR_CANNOT_MAKE
	111:  "ENAMETOOLONG", // ERROR_BUFFER_OVERFLOW
	112:  "ENOSPC",       // ERROR_DISK_FULL
	123:  "ENOENT",       // ERROR_INVALID_NAME
	126:  "ENOENT",       // ERROR_MOD_NOT_FOUND
	145:  "ENOTEMPTY",    // ERROR_DIR_NOT_EMPTY
	161:  "ENOENT",       // ERROR_BAD_PATHNAME
	183:  "EEXIST",       // ERROR_ALREADY_EXISTS
	203:  "ENOENT",       // ERROR_ENVVAR_NOT_FOUND
	206:  "ENAMETOOLONG", // ERROR_FILENAME_EXCED_RANGE
	231:  "EBUSY",        // ERROR_PIPE_BUSY
	267:  "ENOENT",       // ERROR_DIRECTORY
	277:  "ENOSPC",       // ERROR_EA_TABLE_FULL
	740:  "EACCES",       // ERROR_ELEVATION_REQUIRED
	1100: "ENOSPC",       // ERROR_END_OF_MEDIA
	1314: "EPERM",        // ERROR_PRIVILEGE_NOT_HELD
	1920: "EACCES",       // ERROR_CANT_ACCESS_FILE
	1921: "ELOOP",        // ERROR_CANT_RESOLVE_FILENAME
	4392: "ENOENT",       // ERROR_INVALID_REPARSE_DATA
}

// windowsName is the name of the Windows error code when action failed with
// it. Creating a folder reports a name the system refuses, or a path through
// a file, as EINVAL, as Node.js's mkdir does.
func windowsName(action string, code uintptr) (string, bool) {
	if action == "create" && (code == errorInvalidName || code == errorDirectory) {
		return "EINVAL", true
	}
	name, ok := windowsErrorNames[code]
	return name, ok
}

// reason is the name of the system error under err when action failed, or
// err's own text when it has none the command shows. On Windows an error
// carries the system's own code, which windowsName names; the codes Go gives
// for conditions Windows has no code of its own for are in errnoNames.
func reason(action string, err error) string {
	errno, ok := errors.AsType[syscall.Errno](err)
	if !ok {
		return err.Error()
	}
	if runtime.GOOS == "windows" {
		if name, known := windowsName(action, uintptr(errno)); known {
			return name
		}
	}
	if name, known := errnoNames[errno]; known {
		return name
	}
	return err.Error()
}
