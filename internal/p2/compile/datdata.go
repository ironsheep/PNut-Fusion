package compile

import (
	"errors"
	"path"
	"path/filepath"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// datData assembles a line of data: a size (BYTE, WORD, LONG, or one of
// their FIT forms), or the FVAR and FVARS forms, and a list of values, each
// of which may start with a size of its own and be followed by a repeat
// count in brackets. The label of the line is defined as where the data
// starts.
func (o *object) datData(d *datAssembler, fit bool) error {
	c := o.cur
	keyword := c.cur.Name
	d.wordSize = wordSize(c.cur.Value)
	if err := o.enterDatSymbol(d); err != nil {
		return err
	}
	for {
		size, name, form := d.wordSize, keyword, symbols.DataValue
		if _, err := o.getObj(); err != nil {
			return err
		}
		switch c.cur.Type {
		case spin2.TypeEnd:
			o.noteForm(langform.Keyword, keyword, symbols.DataNone)
			return nil
		case spin2.TypeSize:
			size, name, form = wordSize(c.cur.Value), c.cur.Name, symbols.DataOverride
		case spin2.TypeFvar:
			if err := o.fvar(d, c.cur.Value == 1); err != nil {
				return err
			}
			if more, err := o.commaOrEnd(); err != nil || !more {
				return err
			}
			continue
		default:
			c.back()
		}
		o.noteForm(langform.Keyword, name, form)
		if err := o.datValue(d, name, size, fit); err != nil {
			return err
		}
		if more, err := o.commaOrEnd(); err != nil || !more {
			return err
		}
	}
}

// datValue enters one value of a data line, repeated as many times as its
// bracketed count says. A long may be a float, which is its bits; a byte or
// a word is an integer, so a float in one is an error, and so is a float in a
// byte or word override inside long data. keyword is the name of the value's
// size.
func (o *object) datValue(d *datAssembler, keyword string, size wordSize, fit bool) error {
	var (
		v   value
		err error
	)
	if isStringCharacter(o.cur.peekToken()) {
		o.noteForm(langform.Keyword, keyword, symbols.DataString)
	}
	if size == sizeLong {
		v, err = o.getValue(exprOperandIntOrFloat, d.resolve)
	} else {
		v, err = o.getInteger(exprOperandInt, d.resolve)
	}
	if err != nil {
		return err
	}
	if v.float {
		o.noteForm(langform.Keyword, keyword, symbols.DataFloat)
	}
	if fit {
		o.noteFitLimit(keyword, int32(v.v))
	}
	count := uint32(1)
	if o.cur.accept(spin2.TypeLeftb) {
		o.noteForm(langform.Keyword, keyword, symbols.DataCount)
		n, err := o.getValue(exprInt, resolveMust)
		if err != nil {
			return err
		}
		if !n.resolved {
			// How many bytes the line takes is not known.
			return unknownValue
		}
		count = n.v
		if err := o.cur.expect(spin2.TypeRightb, errtext.ExpectedRightBrack); err != nil {
			return err
		}
	}
	return o.enterData(d, v.v, size, count, fit)
}

// isStringCharacter reports whether a token is a character of a string: of the
// numbers, only these have no text of their own.
func isStringCharacter(t token.Token) bool { return t.Type == spin2.TypeConInt && t.Name == "" }

// fitLimits are the lowest and the highest value of each keyword that checks its
// values.
var fitLimits = map[string]struct{ lowest, highest int32 }{
	"BYTEFIT": {-0x80, 0xFF},
	"WORDFIT": {-0x8000, 0xFFFF},
}

// noteFitLimit notes that v is the lowest or the highest value of keyword, which
// is the size of one value of a line that checks its values, or the line's own.
func (o *object) noteFitLimit(keyword string, v int32) {
	limits, ok := fitLimits[keyword]
	if !ok {
		return
	}
	switch v {
	case limits.lowest:
		o.noteForm(langform.Keyword, keyword, symbols.DataLowest)
	case limits.highest:
		o.noteForm(langform.Keyword, keyword, symbols.DataHighest)
	}
}

// fvar enters a variable-length number: the bytes of its shortest form.
func (o *object) fvar(d *datAssembler, signed bool) error {
	v, err := o.getValue(exprOperandInt, resolveMust)
	if err != nil {
		return err
	}
	if !v.resolved {
		// The number of bytes depends on the value.
		return unknownValue
	}
	name := "FVAR"
	var bytes []byte
	if signed {
		name = "FVARS"
		if top := v.v >> 28 & 0xF; top != 0 && top != 0xF {
			return errtext.FvarTooBigSigned
		}
		bytes = encodeRfvars(v.v)
	} else {
		if v.v&0xE0000000 != 0 {
			return errtext.FvarTooBig
		}
		bytes = encodeRfvar(v.v)
	}
	o.noteForm(langform.Keyword, name, symbols.FvarForm(len(bytes)))
	for _, b := range bytes {
		if err := o.enterData(d, uint32(b), sizeByte, 1, false); err != nil {
			return err
		}
	}
	return nil
}

// encodeRfvar returns the bytes of an unsigned variable-length number: the
// value reduced to 29 bits, in the shortest of 1 to 4 bytes whose field,
// 7, 14, 21 or 29 bits, holds it.
func encodeRfvar(v uint32) []byte {
	v &= 0x1FFFFFFF
	n := 4
	switch {
	case v < 0x80:
		n = 1
	case v < 0x4000:
		n = 2
	case v < 0x200000:
		n = 3
	}
	return rfvarBytes(v, n)
}

// encodeRfvars returns the bytes of a signed variable-length number: the
// value reduced to 29 bits and sign-extended, in the shortest of 1 to 4
// bytes whose field holds it as a signed value.
func encodeRfvars(v uint32) []byte {
	w := v
	if v&0x10000000 != 0 {
		w |= 0xF0000000
	} else {
		w &= 0x0FFFFFFF
	}
	n := 4
	switch s := int32(w); {
	case s >= -0x40 && s <= 0x3F:
		n = 1
	case s >= -0x2000 && s <= 0x1FFF:
		n = 2
	case s >= -0x100000 && s <= 0xFFFFF:
		n = 3
	}
	return rfvarBytes(w&0x1FFFFFFF, n)
}

// rfvarBytes writes v least significant first, 7 bits to a byte with the
// top bit set on every byte but the last, whose fourth place takes 8 bits.
func rfvarBytes(v uint32, n int) []byte {
	b := make([]byte, 0, n)
	for i := 0; i < n-1; i++ {
		b = append(b, byte(v>>(7*i)&0x7F|0x80))
	}
	if n == 4 {
		return append(b, byte(v>>21))
	}
	return append(b, byte(v>>(7*(n-1))&0x7F))
}

// enterData writes count copies of a value, size bytes each, least
// significant first, to the image. The location counter moves with each byte
// and a byte that crosses the hub or cog limit is an error. A FIT size
// refuses a value that is not a byte or a word, signed or unsigned.
func (o *object) enterData(d *datAssembler, v uint32, size wordSize, count uint32, fit bool) error {
	if count == 0 {
		return nil
	}
	if fit {
		neg := v&0x80000000 != 0
		switch size {
		case sizeByte:
			if neg && v < 0xFFFFFF80 || !neg && v > 0xFF {
				return errtext.ByteFit
			}
		case sizeWord:
			if neg && v < 0xFFFF8000 || !neg && v > 0xFFFF {
				return errtext.WordFit
			}
		}
	}
	n := 1 << size
	for range count {
		for i := range n {
			o.image.put(byte(v >> (8 * i)))
			if err := d.advance(1); err != nil {
				return err
			}
		}
	}
	return nil
}

// advance moves the location counter past n bytes, and refuses to pass the
// limit of the hub or the cog code.
func (d *datAssembler) advance(n uint32) error {
	if d.loc.hubMode {
		if d.loc.hubOrg += n; d.loc.hubOrg > d.hubOrgLimit {
			return errtext.HubLimitData
		}
		return nil
	}
	if d.loc.cogOrg += n; d.loc.cogOrg > d.cogOrgLimit {
		return errtext.CogLimitData
	}
	return nil
}

// datFile is a data file a FILE statement names.
type datFile struct {
	name   string // the name the statement gave, without a folder
	stored string // the name of the file found, as written, which its data is kept under
	path   string // where the file was found, as the folders spell it
	data   []byte
	found  bool
	loaded bool
}

// fileName reads the quoted name after FILE. Its characters are read as
// string characters, joined by commas.
func (o *object) fileName() (string, error) {
	c := o.cur
	var b strings.Builder
	for {
		t := c.get()
		if t.Type != spin2.TypeConInt {
			if t.Name != "" && o.s.defined(t.Name) {
				return "", errtext.InvalidFilenameDefined(t.Name)
			}
			return "", errtext.InvalidFilename
		}
		ch := t.Value
		if ch < 0x20 || ch > 0x7E || strings.ContainsRune(`/:*?"<>|`, rune(ch)) {
			return "", errtext.InvalidFilenameCharacter
		}
		b.WriteByte(byte(ch))
		if b.Len() > 253 {
			return "", errtext.FilenameTooLong
		}
		if !c.accept(spin2.TypeComma) {
			return b.String(), nil
		}
	}
}

// findFile returns the entry of the object's data files that name asks
// for, without regard to case.
func (o *object) findFile(name string) (*datFile, bool) {
	for i := range o.files {
		if strings.EqualFold(o.files[i].name, name) {
			return &o.files[i], true
		}
	}
	return nil, false
}

// addFile looks for the data file name and, if it is there, reads it, and
// adds it to the object's data files. It returns nil when the file is there,
// and otherwise the error the search ended with, which wraps
// source.ErrNotFound when no folder holds the file.
func (o *object) addFile(name string) error {
	f := datFile{name: path.Base(name)}
	err := source.ErrNotFound
	if find := o.s.opts.DataFile; find != nil {
		var df DataFile
		if df, err = find(name); err == nil {
			f.found, f.loaded, f.data = true, df.Readable, df.Data
			f.stored, f.path = df.Name, df.Path
			if o.s.opts.Cache != nil {
				o.s.reads = append(o.s.reads, source.Reading{Kind: source.Data, Path: df.Path, Rel: df.Rel})
			}
			if f.stored == "" {
				f.stored = filepath.Base(df.Path)
			}
		}
	}
	o.files = append(o.files, f)
	return err
}

// needFile makes sure the object's data files hold the file name, looking
// for it if they do not. A file no folder holds is the error notFound gives.
func (o *object) needFile(name string, notFound error) error {
	if _, ok := o.findFile(name); ok {
		return nil
	}
	err := o.addFile(name)
	if errors.Is(err, source.ErrNotFound) {
		return notFound
	}
	return err
}

// loadFiles takes the object's data files into the buffer PNut loads them
// into, back to back from its start. A file that was found but cannot be read
// stops the compile.
func (o *object) loadFiles() error {
	offset := 0
	for _, f := range o.files {
		if !f.loaded {
			return errtext.DatFileUnreadable(f.stored)
		}
		if err := o.s.dataFiles.ensureFits("datFileData", offset, len(f.data)); err != nil {
			return err
		}
		offset += len(f.data)
	}
	return nil
}

// preloadFiles finds the data file of each FILE statement of the DAT
// blocks, before the first pass of the compile, so that one that is not
// there is an error at its statement and not at an assembler's pass.
func (o *object) preloadFiles() error {
	c := o.cur
	o.files = nil
	c.reset(0)
	for {
		found, err := o.nextBlock(spin2.BlockDat)
		if err != nil {
			return c.at(err)
		}
		if !found {
			return nil
		}
		for {
			t := c.get()
			if t.Type == spin2.TypeEndFile {
				return nil
			}
			if t.Type == spin2.TypeBlock {
				c.back()
				break
			}
			if t.Type != spin2.TypeFile {
				continue
			}
			name, err := o.fileName()
			if err != nil {
				return c.at(err)
			}
			if err := o.needFile(name, errtext.DatFileNotFound(name, true)); err != nil {
				return c.at(err)
			}
		}
	}
}

// datFile assembles a FILE line: the bytes of a data file, placed in the
// image at the line's place.
//
// A file is found by the name the statement gives, which is a file name of
// a folder searched. Its bytes are kept under the name of the file found,
// and are placed only when that is the name the statement gave, so a name
// with a folder in it finds the file and places nothing.
func (o *object) datFile(d *datAssembler) error {
	d.wordSize = sizeByte
	if err := o.enterDatSymbol(d); err != nil {
		return err
	}
	name, err := o.fileName()
	if err != nil {
		return err
	}
	if err := o.needFile(name, errtext.DatFileNotFound(name, false)); err != nil {
		return err
	}
	f, ok := o.findFile(name)
	if !ok {
		return errtext.DatFileMissing(name)
	}
	if n := uint32(len(f.data)); f.loaded && f.stored == name && n > 0 {
		if d.loc.hubMode {
			if d.loc.hubOrg += n; d.loc.hubOrg > d.hubOrgLimit {
				return errtext.HubLimitFile
			}
		} else if d.loc.cogOrg += n; d.loc.cogOrg > d.cogOrgLimit {
			return errtext.CogLimitFile
		}
		o.image.putAll(f.data)
	}
	return o.endOfLine()
}
