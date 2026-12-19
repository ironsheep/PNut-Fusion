package cache

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// FormatVersion is the version of the on-disk format: the layout of an entry
// and the shape of its files. It is part of every key, so entries of another
// version are unreachable, and --cache-clear removes them. Raise it when the
// layout changes, when a file's shape changes, or when a new input to a
// compile is added to the key.
const FormatVersion = 2

// Target names the chip an object is compiled for. It is part of every key, so
// an entry of one chip is never served to a compile for the other.
type Target string

// The targets.
const (
	P1 Target = "P1"
	P2 Target = "P2"
)

// Define is a preprocessor name in force when a P1 object's preprocess began,
// and the text it stands for.
type Define struct {
	Name, Value string
}

// Override is a constant an OBJ line sets in the object it declares.
type Override struct {
	Name string
	// Kind is the kind of the constant (integer or float) as the compiler
	// numbers its symbol types.
	Kind  int
	Value uint32
}

// KeyInputs is everything that decides what an object compiles to, apart from
// the files it and its children are made of, which an entry's manifest
// vouches for. An input that can change an object's bytes belongs here.
type KeyInputs struct {
	// Target is the chip the object is compiled for.
	Target Target
	// Name is the object's file name, which the memory map names the object by.
	Name string
	// Lines are the object's text after preprocessing, one string a line. The
	// text of the files it includes is part of it.
	Lines []string
	// Overrides are the constants the declaring OBJ line sets.
	Overrides []Override
	// Version is the compiler's version: a new compiler is a new key.
	Version string
	Debug   bool
	// NoPreprocess says the object and its children are compiled as written.
	// The text of an object with no directive is the same either way, and that
	// of its children may not be.
	NoPreprocess bool
	// Defines are the preprocessor symbols in force when the object is looked
	// up: those -D defined and those #pragma exportdef passed on. Undefines are
	// the -U symbols, which stop an exportdef anywhere in the subtree and so
	// change what the subtree hands to the objects after it, though the text of
	// the object and the symbols at its lookup are the same with and without.
	// Both are taken as a set, in any order and any case.
	Defines, Undefines []string
	// Root is the folder of the top source file and Includes the -I folders, in
	// the order given. A logical name, an OBJ's file or a FILE's, is resolved
	// from them and not from the object's own place, so one library object
	// compiles to different bytes for two programs, and each of them is part of
	// the key. The order of Includes decides which of two files of one name is
	// found, so it is hashed as given.
	Root     string
	Includes []string

	// The inputs of a P1 object that the fields above do not hold. Defs are
	// the names in force when the object's preprocess began, each with its
	// text, in the order given: OpenSpin's preprocessor tells names apart by
	// case, and substitutes their text. InComment is how many brace comments
	// were open where the text before the object ended, which the object's text
	// is read inside. Rules names the preprocessor's rules (OpenSpin's
	// alternate rules, and whether an error fails a compile). MemorySize is the
	// memory an object and its stack must fit, which decides whether a compile
	// succeeds.
	Defs       []Define
	InComment  int
	Rules      string
	MemorySize int
}

// Key returns the key of an object, 64 lower-case hexadecimal characters.
//
// A path in the key is written relative to the folder that holds the cache
// folder: the cache folder is the scope that shares entries, so a program
// built at two places, or on two machines, shares them, and two programs of
// one project do not. The key is Key's of the inputs with their paths so
// written.
func (s *Store) Key(in KeyInputs) string {
	in.Root = s.scoped(in.Root)
	if in.Includes != nil {
		scoped := make([]string, len(in.Includes))
		for i, dir := range in.Includes {
			scoped[i] = s.scoped(dir)
		}
		in.Includes = scoped
	}
	return Key(in)
}

// Key returns the key of an object, 64 lower-case hexadecimal characters,
// with no store: its paths are taken as given. Two objects of one compile
// with one key compile to the same bytes, which is what a compile that keeps
// no cache needs a key for.
func Key(in KeyInputs) string {
	h := sha256.New()
	field := func(tag byte, text string) {
		var size [8]byte
		binary.LittleEndian.PutUint64(size[:], uint64(len(text)))
		h.Write([]byte{tag})
		h.Write(size[:])
		h.Write([]byte(text))
	}
	field('f', strconv.Itoa(FormatVersion))
	field('t', string(in.Target))
	field('v', in.Version)
	field('n', in.Name)
	field('d', strconv.FormatBool(in.Debug))
	for _, line := range in.Lines {
		field('l', line)
	}
	overrides := slices.Clone(in.Overrides)
	slices.SortFunc(overrides, func(a, b Override) int { return strings.Compare(a.Name, b.Name) })
	for _, o := range overrides {
		field('o', o.Name+":"+strconv.Itoa(o.Kind)+":"+strconv.FormatUint(uint64(o.Value), 10))
	}
	for _, sym := range symbolSet(in.Defines) {
		field('D', sym)
	}
	for _, sym := range symbolSet(in.Undefines) {
		field('U', sym)
	}
	field('r', in.Root)
	for _, dir := range in.Includes {
		field('I', dir)
	}
	for _, d := range in.Defs {
		field('N', d.Name)
		field('=', d.Value)
	}
	field('c', strconv.Itoa(in.InComment))
	field('R', in.Rules)
	field('p', strconv.FormatBool(in.NoPreprocess))
	field('M', strconv.Itoa(in.MemorySize))
	return hex.EncodeToString(h.Sum(nil))
}

// symbolSet is the symbols upper-cased, once each, in order.
func symbolSet(symbols []string) []string {
	set := make([]string, len(symbols))
	for i, sym := range symbols {
		set[i] = strings.ToUpper(sym)
	}
	slices.Sort(set)
	return slices.Compact(set)
}

// scoped is the absolute path p relative to the folder that holds the cache
// folder, with / for the separator on every platform. A path that has no
// relative form, on another drive, stays as it is.
func (s *Store) scoped(p string) string {
	rel, err := filepath.Rel(filepath.Dir(s.dir), p)
	if err != nil {
		rel = p
	}
	return filepath.ToSlash(rel)
}

// A path a payload keeps is told by its first bytes. A NUL cannot be in the
// name of a file, so a path that begins with one has been through Scope: a
// scoped path is scopeMark and the path relative to the scope, and a path Scope
// leaves as it is, but for one that happens to begin with a NUL, which is
// kept behind plainMark, is the path itself.
const (
	scopeMark = "\x00s"
	plainMark = "\x00u"
)

// Scope is the path p as a payload keeps it. An absolute path is kept relative
// to the folder that holds the cache folder, as a key holds a folder, so that
// an entry's payloads are the same whichever copy of a project stored it; any
// other path is kept as it is. Unscope gives p back, whatever p is.
func (s *Store) Scope(p string) string {
	switch {
	case filepath.IsAbs(p):
		return scopeMark + s.scoped(p)
	case strings.HasPrefix(p, "\x00"):
		return plainMark + p
	}
	return p
}

// Unscope is the path that p, a path Scope gave, stands for: the absolute path
// of a scoped one, in the folder it is scoped to, and the path as it was kept
// for any other.
func (s *Store) Unscope(p string) string {
	switch {
	case strings.HasPrefix(p, scopeMark):
		p = filepath.FromSlash(p[len(scopeMark):])
		if filepath.IsAbs(p) {
			return p
		}
		return filepath.Join(filepath.Dir(s.dir), p)
	case strings.HasPrefix(p, plainMark):
		return p[len(plainMark):]
	}
	return p
}
