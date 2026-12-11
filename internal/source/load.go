// Package source finds, reads and decodes the files of a compile, and keeps
// the documents made from them.
//
// A source file is read as PNut reads it: one character per byte, because a
// byte of a string literal must reach the object image unchanged, unless a
// byte order mark or the look of the text says it is UTF-16. A Document is a file's text
// after preprocessing, each line still knowing the file and line number it
// came from.
package source

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
)

// utf16ProbeBytes is how many bytes at the start of a file the test for
// UTF-16 without a byte order mark looks at. UTF-16LE of ASCII letters has a
// NUL in every odd byte, so 256 characters are plenty of evidence, while one
// stray NUL in an 8-bit file cannot pass for it.
const utf16ProbeBytes = 512

// Decode returns the text of a source file's bytes.
//
// The encoding is decided by the byte order mark, which is dropped:
//   - EF BB BF is UTF-8, and the rest is read as Latin-1 below;
//   - FF FE is UTF-16 little-endian, and FE FF is UTF-16 big-endian. An odd
//     last byte is dropped.
//
// With no mark, the file is UTF-16 little-endian only when its start looks
// like it, and otherwise every byte is the character of the same value
// (Latin-1), and so is every ASCII byte, which is nearly all of any source.
// A byte of a string must reach the object image unchanged, which is why a
// UTF-8 file is not decoded as UTF-8.
func Decode(data []byte) string { return decodeMarked(data, decodeLatin1) }

// DecodeUnicode returns the text of a file's bytes as a Unicode text editor
// reads them, for output that quotes the source to a reader rather than
// compiling it. The byte order mark decides, and is dropped, as for Decode,
// but the bytes after EF BB BF, and those of a file with no mark that does
// not look like UTF-16, are UTF-8: each ill-formed sequence is read as one
// U+FFFD, as the WHATWG decoder of a browser or Node.js reads it.
func DecodeUnicode(data []byte) string { return decodeMarked(data, decodeUTF8) }

// decodeMarked returns the text of data, decided by its byte order mark,
// which is dropped: FF FE is UTF-16 little-endian and FE FF UTF-16
// big-endian. With no mark, a start that looks like UTF-16 little-endian is
// read as that. The rest, after the UTF-8 mark EF BB BF or with no mark at
// all, is read by eightBit.
func decodeMarked(data []byte, eightBit func([]byte) string) string {
	switch {
	case len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF:
		return eightBit(data[3:])
	case len(data) >= 2 && data[0] == 0xFF && data[1] == 0xFE:
		return decodeUTF16(data[2:], false)
	case len(data) >= 2 && data[0] == 0xFE && data[1] == 0xFF:
		return decodeUTF16(data[2:], true)
	case looksLikeUTF16LE(data):
		return decodeUTF16(data, false)
	}
	return eightBit(data)
}

// decodeUTF8 is the WHATWG UTF-8 decoder with replacement: a sequence that
// stops being well formed gives one U+FFFD for the bytes read so far, and the
// byte that broke it starts afresh.
func decodeUTF8(data []byte) string {
	if utf8.Valid(data) {
		return string(data)
	}
	var out strings.Builder
	for len(data) > 0 {
		r, size := utf8.DecodeRune(data)
		if r != utf8.RuneError || size > 1 {
			out.WriteRune(r)
			data = data[size:]
			continue
		}
		out.WriteRune(utf8.RuneError)
		data = data[maximalSubpart(data):]
	}
	return out.String()
}

// maximalSubpart is how many bytes at the start of data, which does not
// start with a well-formed sequence, the decoder replaces with one U+FFFD:
// a lead byte and the continuation bytes that may follow it, up to the first
// byte that may not.
func maximalSubpart(data []byte) int {
	lead := data[0]
	var need int
	lo, hi := byte(0x80), byte(0xBF)
	switch {
	case lead >= 0xC2 && lead <= 0xDF:
		need = 1
	case lead == 0xE0:
		need, lo = 2, 0xA0
	case lead == 0xED:
		need, hi = 2, 0x9F
	case lead >= 0xE1 && lead <= 0xEF:
		need = 2
	case lead == 0xF0:
		need, lo = 3, 0x90
	case lead == 0xF4:
		need, hi = 3, 0x8F
	case lead >= 0xF1 && lead <= 0xF3:
		need = 3
	default:
		return 1
	}
	n := 1
	for ; n <= need && n < len(data); n++ {
		if data[n] < lo || data[n] > hi {
			break
		}
		lo, hi = 0x80, 0xBF
	}
	return n
}

// Encoding is how OpenSpin's reader takes the bytes of a source file.
type Encoding uint8

const (
	// Latin1 is a file read a byte at a time, each byte a character.
	Latin1 Encoding = iota
	// UTF8 is a file that starts with the UTF-8 mark EF BB BF.
	UTF8
	// UTF16 is UTF-16 little-endian after the mark FF FE.
	UTF16
	// UTF16NoMark is UTF-16 little-endian with no mark, known by a NUL as the
	// second byte.
	UTF16NoMark
)

// SniffOpenSpin returns the encoding OpenSpin's reader takes data to be,
// from its first bytes alone: FF FE, or a NUL second byte, is UTF-16; EF BB
// BF is UTF-8; anything else is read a byte at a time. FE FF, the mark of
// UTF-16 big-endian, is not one OpenSpin knows, so such a file is read a byte
// at a time. It only classifies: what the reader does with the bytes of each
// encoding is the reader's.
func SniffOpenSpin(data []byte) Encoding {
	switch {
	case len(data) >= 2 && data[0] == 0xFF && data[1] == 0xFE:
		return UTF16
	case len(data) >= 2 && data[1] == 0:
		return UTF16NoMark
	case len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF:
		return UTF8
	}
	return Latin1
}

func decodeLatin1(data []byte) string {
	runes := make([]rune, len(data))
	for i, b := range data {
		runes[i] = rune(b)
	}
	return string(runes)
}

func decodeUTF16(data []byte, bigEndian bool) string {
	units := make([]uint16, len(data)/2)
	for i := range units {
		lo, hi := data[2*i], data[2*i+1]
		if bigEndian {
			lo, hi = hi, lo
		}
		units[i] = uint16(lo) | uint16(hi)<<8
	}
	return string(utf16.Decode(units))
}

// looksLikeUTF16LE reports whether the start of data is UTF-16
// little-endian text without a byte order mark: within the first
// utf16ProbeBytes bytes no NUL is at an even offset, and at least three of
// every four odd offsets are NUL.
func looksLikeUTF16LE(data []byte) bool {
	pairs := min(len(data), utf16ProbeBytes) / 2
	if pairs == 0 {
		return false
	}
	oddNULs := 0
	for p := range pairs {
		if data[2*p] == 0 {
			return false
		}
		if data[2*p+1] == 0 {
			oddNULs++
		}
	}
	return oddNULs*4 >= pairs*3
}

// SplitLines cuts text into lines with the first line ending that occurs in
// it, tried in this order: CRLF, then LF, then CR. A file that mixes endings
// keeps the others inside its lines. Text ending in a line ending gives a
// last, empty line, and empty text gives one empty line.
func SplitLines(text string) []string {
	switch {
	case strings.Contains(text, "\r\n"):
		return strings.Split(text, "\r\n")
	case strings.Contains(text, "\n"):
		return strings.Split(text, "\n")
	}
	return strings.Split(text, "\r")
}

// NulError says a source file holds a NUL byte that neither a byte order mark
// nor UTF-16 text explains, so it is not source. Line is where the first is.
type NulError struct {
	Line int
}

func (e *NulError) Error() string { return fmt.Sprintf("File contains NUL bytes at line %d", e.Line) }

// ReadError is a source file that could not be read. Its text is the reason
// as a Node.js program reports it, which is how the compiler shows it: a
// folder is "EISDIR: illegal operation on a directory, read", and a file that
// may not be opened is "EACCES: permission denied, open 'path'".
type ReadError struct {
	Path string
	Err  error
}

func (e *ReadError) Error() string {
	switch {
	case errors.Is(e.Err, syscall.EISDIR):
		return "EISDIR: illegal operation on a directory, read"
	case errors.Is(e.Err, syscall.EACCES):
		return "EACCES: permission denied, open '" + e.Path + "'"
	}
	return e.Err.Error()
}

func (e *ReadError) Unwrap() error { return e.Err }

// Load reads the source file at path and returns its lines. A file that
// cannot be read gives a *ReadError, and one with a NUL in its text is
// returned with a *NulError.
func Load(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	return linesOf(path, data, err)
}

// linesOf returns the lines of the file at path, whose bytes are data, or the
// error that reading them gave.
func linesOf(path string, data []byte, err error) ([]string, error) {
	if err != nil {
		return nil, &ReadError{Path: path, Err: err}
	}
	text := Decode(data)
	lines := SplitLines(text)
	if strings.ContainsRune(text, 0) {
		at := slices.IndexFunc(lines, func(l string) bool { return strings.ContainsRune(l, 0) })
		return lines, &NulError{Line: at + 1}
	}
	return lines, nil
}

// LoadBinary reads the data file at path unchanged. Failure is the error:
// no content stands for it, so a file that happens to start with any
// particular bytes is read like any other.
func LoadBinary(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// SpecFromURI is a file name as the compiler names the file: a leading
// "file://" (in any case) is removed and each "%20" becomes a space.
func SpecFromURI(spec string) string {
	const scheme = "file://"
	if jsstr.HasPrefixFold(spec, scheme) {
		spec = spec[len(scheme):]
	}
	return strings.ReplaceAll(spec, "%20", " ")
}

// Tree is the file system a compile reads, in which a name that is not
// absolute is relative to Root, as it would be to a working directory. Using
// Root rather than the process's own working directory is what lets compiles
// run side by side.
type Tree struct {
	Root string
	// Record, when set, is told of every search that finds a file and every
	// file read through the Tree. The zero value records nothing.
	Record *Recorder
}

// found tells the Recorder, if there is one, of a search that found file, made
// with roots.
func (t Tree) found(kind Kind, roots Roots, file Located) {
	if t.Record != nil {
		t.Record.found(kind, t.Resolve(file.Path), file.Rel, roots.Beside)
	}
}

// Replay tells the Recorder, if there is one, of the read r describes, as the
// search that found the file and the read of it would have told it. The file is
// read again. With no Recorder it does nothing.
func (t Tree) Replay(r Reading) error {
	if t.Record == nil {
		return nil
	}
	return t.Record.replay(r)
}

// ReplayAll tells the Recorder, if there is one, of each of the reads, in
// order, as Replay does, and stops at the first that fails.
func (t Tree) ReplayAll(reads []Reading) error {
	for _, r := range reads {
		if err := t.Replay(r); err != nil {
			return err
		}
	}
	return nil
}

// read returns the bytes of the file at the absolute path.
func (t Tree) read(path string) ([]byte, error) {
	if t.Record != nil {
		return t.Record.read(path)
	}
	return os.ReadFile(path)
}

// Resolve returns the absolute path of name.
func (t Tree) Resolve(name string) string {
	if filepath.IsAbs(name) {
		return filepath.Clean(name)
	}
	if t.Root == "" {
		if abs, err := filepath.Abs(name); err == nil {
			return abs
		}
	}
	return filepath.Join(t.Root, name)
}

// Exists reports whether name is a file or a folder.
func (t Tree) Exists(name string) bool {
	if name == "" {
		return false
	}
	_, err := os.Stat(t.Resolve(name))
	return err == nil
}

// Names returns the names of the entries of the folder dir, sorted.
func (t Tree) Names(dir string) ([]string, error) {
	entries, err := os.ReadDir(t.Resolve(dir))
	if err != nil {
		return nil, err
	}
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.Name()
	}
	return names, nil
}

// Load is Load of the file name.
func (t Tree) Load(name string) ([]string, error) {
	path := t.Resolve(name)
	data, err := t.read(path)
	return linesOf(path, data, err)
}

// LoadBinary is LoadBinary of the file name.
func (t Tree) LoadBinary(name string) ([]byte, error) { return t.read(t.Resolve(name)) }
