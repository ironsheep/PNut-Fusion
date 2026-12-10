package listing

import (
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/linetable"
)

// blanks is n blanks.
func blanks(n int) string { return strings.Repeat(" ", n) }

// The annotated listing is the facts in one line, then each image's section,
// then the DEBUG data and the symbols. A line's bytes past a row's go on in
// rows with their own hub and cog addresses; tabs are expanded; a line of a
// file other than the one the section's heading names comes after a line
// naming it; a run of no line shows its kind; and a section's rows are those
// of the records that start in it, the fill after its own bytes among them.
func TestRenderAnnotatedShape(t *testing.T) {
	code := make([]byte, 24)
	for i := range code {
		code[i] = byte(i)
	}
	src := func(file, line, off, size, cog int) linetable.Record {
		return linetable.Record{Kind: linetable.Source, File: file, Line: line, Offset: off, Size: size, Cog: cog}
	}
	const no = linetable.NoCog
	texts := map[[2]int]string{{0, 1}: "PUB main()\t' x", {0, 2}: "\tnop", {9, 3}: "  byte 1   ", {1, 5}: "PUB go()"}
	names := map[int]string{0: "top.spin2", 1: "kid.spin2", 9: "inc.spin2"}
	got := string(RenderAnnotated(Listing{
		Symbols:   []Symbol{{Type: "CON_INT", Value: 0x2A, Name: "K"}},
		Heading:   "Spin2_v51",
		Settings:  []Setting{{"CLKMODE", Hex(0x010009FB)}, {"CLKFREQ", Decimal(200_000_000)}},
		Image:     make([]byte, 12),
		VarBytes:  4,
		DebugData: []byte{1, 2},
	}, Annotation{
		// Out of order: the listing orders the records by offset.
		Records: []linetable.Record{
			src(1, 5, 20, 4, no), src(0, 1, 0, 4, no), src(0, 2, 4, 10, 8), src(9, 3, 14, 4, no),
			{Kind: linetable.Fill, Offset: 18, Size: 2, Cog: no},
		},
		Code:    code,
		HubBase: 0x10,
		Sections: []Section{
			{Number: 2, Names: []string{"kid.spin2"}, Base: 20, Size: 4},
			{Number: 1, Names: []string{"top.spin2"}, Base: 0, Size: 18},
		},
		Text: func(file, line int) (string, bool) {
			t, ok := texts[[2]int{file, line}]
			return t, ok
		},
		FileName: func(file int) string { return names[file] },
	}))
	want := strings.Join([]string{
		"Spin2_v51   CLKMODE $010009FB   CLKFREQ 200_000_000   OBJ bytes 12   VAR bytes 4",
		"",
		"==== top.spin2  (image #1, hub $00010-$00021) ====",
		" line  hub    cog   bytes                     source",
		"    1  00010" + blanks(8) + "00 01 02 03" + blanks(15) + "PUB main()      ' x",
		"    2  00014  002   04 05 06 07 08 09 0A 0B" + blanks(11) + "nop",
		"       0001C  004   0C 0D",
		"---- file inc.spin2 ----",
		"    3  0001E" + blanks(8) + "0E 0F 10 11" + blanks(17) + "byte 1",
		"       00022" + blanks(8) + "12 13" + blanks(21) + "(fill)",
		"",
		"==== kid.spin2  (image #2, hub $00024-$00027) ====",
		" line  hub    cog   bytes                     source",
		"    5  00024" + blanks(8) + "14 15 16 17" + blanks(15) + "PUB go()",
		"",
		"---- DEBUG data ----",
		"00000- 01 02" + blanks(45) + "'..'",
		"",
		"---- symbols ----",
		"TYPE: CON_INT           VALUE: 0000002A          NAME: K",
		"",
	}, "\n")
	if got != want {
		t.Errorf("annotated listing\n%s\nwant\n%s", got, want)
	}
}

// The facts line is the plain listing's facts, each label with its value as
// the plain listing writes it, unpadded: the sizes of a PASM-only program as
// hub bytes, and the bytes removed and the DEBUG use when there are any.
func TestHeaderLine(t *testing.T) {
	for _, c := range []struct {
		name string
		l    Listing
		want string
	}{
		{"PASM only", Listing{Heading: "Spin2_v50", Settings: []Setting{{"XINFREQ", Decimal(0)}}, PasmMode: true, Image: make([]byte, 1234)},
			"Spin2_v50   XINFREQ 0   Hub bytes 1_234"},
		{"distilled, with DEBUG", Listing{Heading: "Spin2_v51", Image: make([]byte, 8), RemovedBytes: 4, VarBytes: 0,
			Debug: &DebugUse{Records: 1, MaxRecords: 255, Bytes: 10, MaxBytes: 16000}},
			"Spin2_v51   Redundant OBJ bytes removed 4   OBJ bytes 8   VAR bytes 0   DEBUG records 1 of 255 (0.4%)   DEBUG data 10 of 16000 bytes (0.1%)"},
		{"P1", Listing{Heading: "Spin1", Settings: []Setting{{"CLKMODE", Hex(0x6F)}, {"CLKFREQ", Decimal(80_000_000)}, {"XINFREQ", Decimal(5_000_000)}},
			Image: make([]byte, 40), VarBytes: 8},
			"Spin1   CLKMODE $0000006F   CLKFREQ 80_000_000   XINFREQ 5_000_000   OBJ bytes 40   VAR bytes 8"},
	} {
		if got := headerLine(c.l); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// A program with no layout is one section with no image number; a record past
// the code shows the bytes of it the code has; a line with no text, or with
// bytes that are not UTF-8, shows nothing, or a character for each byte; and a
// listing with no symbols still has the heading of their part.
func TestRenderAnnotatedCorners(t *testing.T) {
	got := string(RenderAnnotated(Listing{Heading: "Spin1"}, Annotation{
		Records: []linetable.Record{
			{Kind: linetable.Source, File: 0, Line: 1, Offset: 0, Size: 2, Cog: linetable.NoCog},
			{Kind: linetable.Source, File: 0, Line: 2, Offset: 2, Size: 4, Cog: 0},
		},
		Code:     []byte{0xAA, 0xBB, 0xCC},
		Sections: []Section{{Names: []string{"dat.spin"}, Size: 3}},
		Text: func(_, line int) (string, bool) {
			return "x\xB0", line == 2
		},
	}))
	want := strings.Join([]string{
		"Spin1   OBJ bytes 0   VAR bytes 0",
		"",
		"==== dat.spin  (hub $00000-$00002) ====",
		" line  hub    cog   bytes                     source",
		"---- file file 0 ----",
		"    1  00000" + blanks(8) + "AA BB",
		"    2  00002  000   CC" + blanks(24) + "x°",
		"",
		"---- symbols ----",
		"",
	}, "\n")
	if got != want {
		t.Errorf("annotated listing\n%q\nwant\n%q", got, want)
	}
}

// A line that put no byte in the code is one row of no bytes, at the line's
// offset.
func TestRenderAnnotatedRowWithNoBytes(t *testing.T) {
	got := string(RenderAnnotated(Listing{Heading: "Spin1"}, Annotation{
		Records:  []linetable.Record{{Kind: linetable.Source, Line: 3, Offset: 4, Cog: linetable.NoCog}},
		Code:     []byte{1, 2, 3, 4},
		Sections: []Section{{Names: []string{"dat.spin"}, Size: 4}},
		Text:     func(_, _ int) (string, bool) { return "x", true },
		FileName: func(int) string { return "dat.spin" },
	}))
	want := strings.Join([]string{
		"Spin1   OBJ bytes 0   VAR bytes 0",
		"",
		"==== dat.spin  (hub $00000-$00003) ====",
		" line  hub    cog   bytes                     source",
		"    3  00004" + blanks(34) + "x",
		"",
		"---- symbols ----",
		"",
	}, "\n")
	if got != want {
		t.Errorf("annotated listing\n%q\nwant\n%q", got, want)
	}
}

// An annotation with no way to read the source shows each row with its line
// number and its bytes and no source text.
func TestRenderAnnotatedWithNoSourceText(t *testing.T) {
	got := string(RenderAnnotated(Listing{Heading: "Spin1"}, Annotation{
		Records: []linetable.Record{
			{Kind: linetable.Source, Line: 7, Offset: 0, Size: 2, Cog: linetable.NoCog},
			{Kind: linetable.Source, Line: 8, Offset: 2, Size: 1, Cog: linetable.NoCog},
		},
		Code:     []byte{0xAA, 0xBB, 0xCC},
		Sections: []Section{{Names: []string{"dat.spin"}, Size: 3}},
		FileName: func(int) string { return "dat.spin" },
	}))
	want := strings.Join([]string{
		"Spin1   OBJ bytes 0   VAR bytes 0",
		"",
		"==== dat.spin  (hub $00000-$00002) ====",
		" line  hub    cog   bytes                     source",
		"    7  00000" + blanks(8) + "AA BB",
		"    8  00002" + blanks(8) + "CC",
		"",
		"---- symbols ----",
		"",
	}, "\n")
	if got != want {
		t.Errorf("annotated listing\n%q\nwant\n%q", got, want)
	}
}

// Tabs reach the next stop of eight columns, a character a column.
func TestExpandTabs(t *testing.T) {
	for in, want := range map[string]string{
		"":           "",
		"\tnop":      "        nop",
		"ab\tc":      "ab      c",
		"abcdefgh\t": "abcdefgh        ",
		"é\tx":       "é       x",
	} {
		if got := ExpandTabs(in); got != want {
			t.Errorf("ExpandTabs(%q) = %q, want %q", in, got, want)
		}
	}
}
