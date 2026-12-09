package compile

import (
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// Limits of the names of the files FILE lines include.
const (
	// fileNameLimit is the most characters a name may have.
	fileNameLimit = 253
	// datFileLimit is the most names an object's FILE lines may have.
	datFileLimit = 32
)

// DatFileNames returns the names of the files the FILE lines of f's DAT
// blocks include, each once, in the order they first appear: the files the
// object's compile reads before its DAT blocks are assembled (OpenSpin d1991aa
// PropellerCompiler.cpp:853-911). The names are compared as written, letter
// case included. syms are the object's symbols so far, whose constants may
// stand for characters of a name.
//
// It reads every DAT block, and its errors are those of the names and of the
// DAT designators, which come before any the assembler finds.
func DatFileNames(f *token.File, syms *symbols.Table) ([]string, *token.Error) {
	r := newReader(f, syms)
	var names []string
	for {
		found, err := nextBlockOf(r, symbols.BlockDat)
		if err != nil || !found {
			return names, err
		}
		for {
			tok, err := r.next()
			switch {
			case err != nil:
				return names, err
			case tok.EOF:
				return names, nil
			case tok.Type == symbols.File:
				name, err := fileName(r)
				if err != nil {
					return names, err
				}
				if !slices.Contains(names, name) {
					if len(names) == datFileLimit {
						return names, r.fail(errtext.TooManyDatFiles)
					}
					names = append(names, name)
				}
				if err := r.expect(symbols.End, errtext.ExpectedEnd); err != nil {
					return names, err
				}
				continue
			case tok.Type != symbols.Block:
				continue
			}
			r.backup()
			break
		}
	}
}

// fileName reads the name of a FILE line: a list of characters, joined by
// commas, as a string is, each a constant whose low byte is the character.
// After it the bytes an error blames are those of the whole name (OpenSpin
// d1991aa Utilities.cpp:474-526).
func fileName(r *reader) (string, *token.Error) {
	if _, err := r.next(); err != nil {
		return "", err
	}
	start := r.start
	r.backup()
	var name []byte
	for {
		tok, err := r.next()
		if err != nil || tok.Type != symbols.Con {
			return "", r.fail(errtext.FilenameNotQuoted)
		}
		c := byte(tok.Value)
		if !fileNameChar(c) {
			return "", r.fail(errtext.BadFilenameChar)
		}
		name = append(name, c)
		end := r.end
		if len(name) > fileNameLimit {
			return "", r.fail(errtext.FilenameTooLong)
		}
		if !r.check(symbols.Comma) {
			r.start, r.end = start, end
			return string(name), nil
		}
	}
}

// fileNameChar reports whether c may be in the name of a file: a printable
// ASCII character that no common file system keeps out of a name.
func fileNameChar(c byte) bool {
	switch c {
	case '\\', '/', ':', '*', '?', '"', '<', '>', '|':
		return false
	}
	return ' ' <= c && c <= 127
}
