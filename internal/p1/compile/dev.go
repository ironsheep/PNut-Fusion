package compile

import (
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// devFileLimit is the most unique files the PRECOMPILE lines of an object may
// name, and the most its ARCHIVE lines may.
const devFileLimit = 32

// DevBlocks reads the object's DEV blocks, the first stage of the object's
// first pass (OpenSpin d1991aa PropellerCompiler.cpp:269-348). A DEV block
// holds PRECOMPILE and ARCHIVE lines, each naming a file, which the compile
// checks and does nothing with. The scan reads every element of the text, so a
// lexical error anywhere in it is the first error of the object, unless an
// error in a DEV block comes before it. A lexical error met after a file name,
// where the line must end, is replaced by that error's text.
func (o *Object) DevBlocks() *token.Error {
	r := newReader(o.Text, o.Symbols)
	r.unnamed = o.unnamed()
	var pre, arc []string
	for {
		found, err := nextBlockOf(r, symbols.BlockDev)
		if err != nil || !found {
			return err
		}
		if err := o.devBlock(r, &pre, &arc); err != nil {
			return err
		}
	}
}

// devBlock reads the lines of one DEV block, up to the next block, collecting
// the unique file names its lines give in pre and arc.
func (o *Object) devBlock(r *reader, pre, arc *[]string) *token.Error {
	for {
		from := r.cur.Mark()
		tok, err := r.next()
		switch {
		case err != nil:
			return err
		case tok.EOF:
			return nil
		case tok.Type == symbols.End:
			continue
		case tok.Type == symbols.Block:
			r.backup()
			return nil
		case tok.Type == symbols.Precompile:
			if err := devLine(r, pre, errtext.TooManyPrecompileFiles); err != nil {
				return err
			}
		case tok.Type == symbols.Archive:
			if err := devLine(r, arc, errtext.TooManyArchiveFiles); err != nil {
				return err
			}
		default:
			return r.fail(errtext.ExpectedPrecompileOrArchive)
		}
		o.declareNames(from, r.cur.Mark())
	}
}

// devLine reads the rest of a PRECOMPILE or ARCHIVE line, its file name and
// the end of the line, adding the name to names unless it is there, and fails
// with full when the list already holds devFileLimit others.
func devLine(r *reader, names *[]string, full errtext.Error) *token.Error {
	name, err := fileName(r)
	if err != nil {
		return err
	}
	if !slices.Contains(*names, name) {
		if len(*names) == devFileLimit {
			return r.fail(full)
		}
		*names = append(*names, name)
	}
	return r.expect(symbols.End, errtext.ExpectedEnd)
}
