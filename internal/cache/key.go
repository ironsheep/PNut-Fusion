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
const FormatVersion = 1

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
}

// Key returns the key of an object, 64 lower-case hexadecimal characters.
//
// A path in the key is written relative to the folder that holds the cache
// folder: the cache folder is the scope that shares entries, so a program
// built at two places, or on two machines, shares them, and two programs of
// one project do not.
func (s *Store) Key(in KeyInputs) string {
	h := sha256.New()
	field := func(tag byte, text string) {
		var size [8]byte
		binary.LittleEndian.PutUint64(size[:], uint64(len(text)))
		h.Write([]byte{tag})
		h.Write(size[:])
		h.Write([]byte(text))
	}
	field('f', strconv.Itoa(FormatVersion))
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
	field('r', s.scoped(in.Root))
	for _, dir := range in.Includes {
		field('I', s.scoped(dir))
	}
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
