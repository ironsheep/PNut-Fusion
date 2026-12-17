package compile

import (
	"strconv"

	"github.com/ironsheep/PNut-Fusion/internal/p1/clock"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/listing"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// PrintObject writes the object's file, as the listing shows it, after the
// lines of its symbols, with the clock its constants settle (OpenSpin d1991aa
// PropellerCompiler.cpp:223). An error is the listing being full, which blames
// the first CON designator of the text, or its end when it has no CON block.
// A compile of DAT blocks alone writes no listing.
func (o *Object) PrintObject() *token.Error {
	if o.Options.DatOnly {
		return nil
	}
	if !o.Symbols.List().Object(o.File.Encode(), o.Clock.ClkMode, o.Clock.ClkFreq) {
		start, end := clock.Where(o.Text)
		return &token.Error{Msg: errtext.ListTooLarge, Start: start, End: end, Pos: o.Text.Position(start)}
	}
	return nil
}

// Document builds the object's documentation into Documentation, when
// Options.Doc is set: the doc comments at the top of the text, the object's
// title and the interface of each PUB method, the size of its program and its
// variables, and, when the text has any doc comment after its first block, each
// method's interface again with the doc comments that come before it (OpenSpin
// d1991aa PropellerCompiler.cpp:1864-2108). The documentation has a buffer of
// its own, of listing.Limit bytes, which holds the object's text and nothing
// else: OpenSpin writes each object's text over the last one's in one array,
// and prints the tail of a longer one after a text that does not end its last
// line (ledger entry 46). An error is that buffer being full, and it blames
// the element the documentation was reading when it noticed.
func (o *Object) Document() *token.Error {
	if !o.Options.Doc || o.Options.DatOnly {
		return nil
	}
	d := &docPass{f: o.Text, out: listing.NewBuffer(listing.Limit), mode: true}
	if o.Used != nil {
		d.dropped = func(name string) bool {
			drop, _ := o.dropsMethod(symbols.Fold(name))
			return drop
		}
	}

	// The doc comments at the top of the text print as the first elements are
	// read, up to the first that is not the end of a line.
	var first token.Token
	for {
		first = d.next()
		if first.EOF || first.Type != symbols.End {
			break
		}
	}
	start := d.at - 1
	if d.flag && !d.out.Put('\r') {
		return d.fail()
	}

	d.mode = false
	if !d.out.PutString("Object \""+o.Options.Title) || !d.out.PutString("\" Interface:\r\r") {
		return d.fail()
	}
	if err := d.printAll(start); err != nil {
		return err
	}
	// The sizes are counts of longs, taken from the file itself. OpenSpin reads
	// them from the file's 16-bit words as signed, so a program of 32 KiB or
	// more prints a negative size (ledger entry 14).
	program, variables := len(o.File.Program)>>2, o.File.VarSize>>2
	sizes := "\rProgram:  " + strconv.Itoa(program) + " Longs\rVariable: " + strconv.Itoa(variables) + " Longs\r"
	if !d.out.PutString(sizes) {
		return d.fail()
	}
	// Doc comments seen while the interfaces printed bare ask for them again,
	// each with the comments before it.
	if d.flag {
		d.mode = true
		if err := d.printAll(start); err != nil {
			return err
		}
	}
	o.Documentation = d.out
	return nil
}

// docPass reads an object's tokens again to write its documentation, as
// OpenSpin's compiler reads its text again: a doc comment prints itself each
// time the read passes it, while the pass is printing them.
type docPass struct {
	f   *token.File
	out *listing.Buffer
	// at is the index of the next token to read. Past the last, which is the
	// end of the file, the last is read again.
	at int
	// quiet is set when the next token read is read again from a place after
	// the doc comments before it.
	quiet bool
	// mode is set while doc comments print themselves, and flag once the pass
	// has read one, printed or not.
	mode, flag bool
	// last is the token read last, which an error blames.
	last token.Token
	// dropped reports whether the program leaves out the method of that name;
	// nil when no method is left out. While the pass is in a method it leaves
	// out, from its PUB designator to the next, skipping is set: the method's
	// interface and doc comments are neither written nor counted.
	dropped  func(name string) bool
	skipping bool
}

// next reads the next token. A doc comment read with it sets flag, and prints
// itself when mode is set.
func (d *docPass) next() token.Token {
	last := len(d.f.Tokens) - 1
	i := min(d.at, last)
	again := d.at > last
	d.at++
	d.last = d.f.Tokens[i]
	if d.dropped != nil && !again && d.last.Type == symbols.Block && d.last.Value == symbols.BlockPub {
		d.skipping = i < last && d.dropped(d.nameAt(i+1))
	}
	if d.f.HasDoc(i) && !d.quiet && !again && !d.skipping {
		d.flag = true
		if d.mode {
			d.out.PutString(d.f.Doc(i))
		}
	}
	d.quiet = false
	return d.last
}

// nameAt is the text of token i.
func (d *docPass) nameAt(i int) string {
	t := d.f.Tokens[i]
	return string(d.f.Src[t.Start:t.End])
}

// seek makes token i the next to read. The doc comments read with it are read
// again, unless the place read from is the start of the token itself.
func (d *docPass) seek(i int, again bool) {
	d.at, d.quiet = i, !again
}

// fail is the error of a full buffer, blaming the token read last.
func (d *docPass) fail() *token.Error {
	t := d.last
	return &token.Error{Msg: errtext.ListTooLarge, Start: t.Start, End: t.End, Pos: t.Pos}
}

// printAll prints the interface of each PUB method from token start on. With
// mode set, each is first printed under a line of underscores as wide as it,
// and with a blank line before and after.
func (d *docPass) printAll(start int) *token.Error {
	d.seek(start, false)
	d.skipping = false
	for d.nextPub() {
		if d.skipping {
			continue
		}
		if d.mode {
			// An extra CR and the underline.
			if !d.out.Put('\r') {
				return d.fail()
			}
			width, ok := d.declaration(false)
			if !ok {
				return d.fail()
			}
			for range width {
				if !d.out.Put('_') {
					return d.fail()
				}
			}
			if !d.out.Put('\r') {
				return d.fail()
			}
		}
		if !d.out.PutString("PUB  ") {
			return d.fail()
		}
		if _, ok := d.declaration(true); !ok {
			return d.fail()
		}
		if d.mode && !d.out.Put('\r') {
			return d.fail()
		}
	}
	return nil
}

// nextPub reads on to the next PUB designator, and reports false at the end of
// the text.
func (d *docPass) nextPub() bool {
	for {
		t := d.next()
		if t.EOF {
			return false
		}
		if t.Type == symbols.Block && t.Value == symbols.BlockPub {
			return true
		}
	}
}

// declaration reads the declaration of the method whose PUB designator was read
// last, and, when write is set, writes its interface: its name, as spelled;
// its parameters, as spelled between "(" and ")", with a blank after each comma
// in place of the blanks the source has; and, when it has a result, " : " and
// the result's name, as spelled. It returns the width the interface takes with
// "PUB  " before it and a CR after it, and false when the buffer is full. The
// next token to read is the one after the designator again.
//
// The parameters and the result are read from the text, character by
// character, not from the tokens (OpenSpin d1991aa
// PropellerCompiler.cpp:1864-1970). OpenSpin's scan of the result never moves
// past the colon, so it writes no name and counts none in the width (ledger
// entry 15).
func (d *docPass) declaration(write bool) (width int, ok bool) {
	saved := d.at
	name := d.next()
	src := d.f.Src
	width = name.End - name.Start
	if write && !d.out.PutBytes(src[name.Start:name.End]) {
		return 0, false
	}
	scan := name.End
	if skipBlanks(src, &scan) == '(' {
		for scan < len(src) {
			c := src[scan]
			scan++
			width++
			if write && !d.out.Put(c) {
				return 0, false
			}
			if c == ')' {
				break
			}
			if c == ',' {
				width++
				if write && !d.out.Put(' ') {
					return 0, false
				}
				skipBlanks(src, &scan)
			}
		}
	}
	if skipBlanks(src, &scan) == ':' {
		width += 3
		if write && !d.out.PutString(" : ") {
			return 0, false
		}
		scan++
		skipBlanks(src, &scan)
		result := scan
		for scan < len(src) && nameChar(src[scan]) {
			scan++
		}
		width += scan - result
		if write && !d.out.PutBytes(src[result:scan]) {
			return 0, false
		}
	}
	d.seek(saved, true)
	width += 5
	if write && !d.out.Put('\r') {
		return 0, false
	}
	return width, true
}

// nameChar reports whether c is a character of a name: a letter, a digit or
// "_".
func nameChar(c byte) bool {
	return 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '_'
}

// skipBlanks moves *at past the blanks and tabs of src from it, and returns the
// character it stops at, which is 0 at the end of the text.
func skipBlanks(src []byte, at *int) byte {
	for *at < len(src) && (src[*at] == ' ' || src[*at] == '\t') {
		*at++
	}
	if *at < len(src) {
		return src[*at]
	}
	return 0
}
