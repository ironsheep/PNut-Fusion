package compile

import (
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
)

// DEV blocks hold PRECOMPILE and ARCHIVE lines, which are only checked.
func TestDevBlocks(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		want      errtext.Error // "" for a text with no error
		at        string        // the bytes the error blames
	}{
		{"both", "DEV\n  PRECOMPILE \"a\"\n  ARCHIVE \"b\"\n  PRECOMPILE \"a\"\n\nPUB main\n  return 0\n", "", ""},
		{"two blocks", "DEV\n  ARCHIVE \"a\"\nPUB main\n  return 0\nDEV\n  PRECOMPILE \"b\"\n", "", ""},
		{"other element", "DEV\n  PRECOMPILE \"a\"\n  FILE \"x\"\n", errtext.ExpectedPrecompileOrArchive, "FILE"},
		{"trailing", "DEV\n  PRECOMPILE \"a\" extra\n", errtext.ExpectedEnd, "extra"},
		{"bad name", "DEV\n  ARCHIVE 5\n", errtext.BadFilenameChar, "5"},
		{"indented", "PUB main\n  return 0\n\n  DEV\n  ARCHIVE \"a\"\n", errtext.BlockNotInFirstColumn, "DEV"},
		{"lexical error replaced", "DEV\n  PRECOMPILE \"a\" `\n", errtext.ExpectedEnd, "`"},
		{"lexical error in a block", "DEV\n  `\n", errtext.UnrecognizedChar, "`"},
		{"lexical error after", "CON\n  a = 1\n  b = `\n", errtext.UnrecognizedChar, "`"},
		{"block error first", "DEV\n  FILE\n\nCON\n  b = `\n", errtext.ExpectedPrecompileOrArchive, "FILE"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := lexText(tc.src)
			o := &Object{Text: f, Symbols: symbols.NewTable(), Image: NewImage(defaultLimit, nil)}
			err := o.DevBlocks()
			switch {
			case tc.want == "" && err != nil:
				t.Fatalf("error %s", report(f, err))
			case tc.want != "" && err == nil:
				t.Fatalf("no error, want %q", tc.want)
			case tc.want != "" && (err.Msg != tc.want || string(f.Src[err.Start:err.End]) != tc.at):
				t.Errorf("error %q at %q, want %q at %q", err.Msg, f.Src[err.Start:err.End], tc.want, tc.at)
			}
		})
	}
}

// Each of the PRECOMPILE and the ARCHIVE lists holds 32 unique files.
func TestDevBlocksFileLimit(t *testing.T) {
	for _, tc := range []struct {
		word string
		want errtext.Error
	}{
		{"PRECOMPILE", errtext.TooManyPrecompileFiles},
		{"ARCHIVE", errtext.TooManyArchiveFiles},
	} {
		var b strings.Builder
		b.WriteString("DEV\n")
		for i := range devFileLimit {
			b.WriteString("  " + tc.word + " \"f" + strconv.Itoa(i) + "\"\n")
		}
		b.WriteString("  " + tc.word + " \"f0\"\n")
		f := lexText(b.String())
		if err := (&Object{Text: f, Symbols: symbols.NewTable(), Image: NewImage(defaultLimit, nil)}).DevBlocks(); err != nil {
			t.Fatalf("%s: %d unique files and a repeat: %s", tc.word, devFileLimit, report(f, err))
		}
		b.WriteString("  " + tc.word + " \"g\"\n")
		f = lexText(b.String())
		err := (&Object{Text: f, Symbols: symbols.NewTable(), Image: NewImage(defaultLimit, nil)}).DevBlocks()
		if err == nil || err.Msg != tc.want || string(f.Src[err.Start:err.End]) != `"g"` {
			t.Errorf("%s: a 33rd unique file: %v, want %q at \"g\"", tc.word, err, tc.want)
		}
	}
}

// The list of PUB methods and constants takes a name and five bytes for each
// constant and a name and one for each PUB, and holds 0x2000 bytes.
func TestListRoom(t *testing.T) {
	o := &Object{}
	if !o.listRoom(pubConLimit) || o.listRoom(1) {
		t.Errorf("a list of %d bytes takes %d and no more", pubConLimit, pubConLimit)
	}
	o = &Object{}
	if !o.listRoom(pubConLimit-1) || !o.listRoom(1) || o.listRoom(1) {
		t.Error("the last byte of the list fits and the one after it does not")
	}
}
