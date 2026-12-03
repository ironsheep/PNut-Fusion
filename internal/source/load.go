// Package source finds, reads and decodes the files of a compile, and keeps
// the documents made from them.
//
// A source file is read as PNut reads it: one character per byte, because a
// byte of a string literal must reach the object image unchanged, unless the
// file holds a NUL byte, which marks UTF-16. A Document is a file's text
// after preprocessing, each line still knowing the file and line number it
// came from.
package source

import (
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
)

// Decode returns the text of a source file's bytes.
//
// Every byte is the character of the same value (Latin-1), and so is every
// ASCII byte, which is nearly all of any source. A file holding any NUL byte
// is decoded again as UTF-16 little-endian, with or without a byte order
// mark: a leading U+FEFF is dropped, and so is an odd last byte. The test is
// that and no more, so a UTF-8 byte order mark is kept as the three
// characters it is read as in Latin-1, and big-endian UTF-16 is decoded as
// if it were little-endian, which makes nonsense of it.
func Decode(data []byte) string {
	for _, b := range data {
		if b == 0 {
			return decodeUTF16LE(data)
		}
	}
	runes := make([]rune, len(data))
	for i, b := range data {
		runes[i] = rune(b)
	}
	return string(runes)
}

func decodeUTF16LE(data []byte) string {
	units := make([]uint16, len(data)/2)
	for i := range units {
		units[i] = uint16(data[2*i]) | uint16(data[2*i+1])<<8
	}
	if len(units) > 0 && units[0] == 0xFEFF {
		units = units[1:]
	}
	return string(utf16.Decode(units))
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

// Load reads the source file at path and returns its lines.
func Load(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return SplitLines(Decode(data)), nil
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

// Load is Load of the file name.
func (t Tree) Load(name string) ([]string, error) { return Load(t.Resolve(name)) }

// LoadBinary is LoadBinary of the file name.
func (t Tree) LoadBinary(name string) ([]byte, error) { return LoadBinary(t.Resolve(name)) }
