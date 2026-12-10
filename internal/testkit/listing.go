package testkit

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/listing"
)

// LineKind says what a line of an annotated listing is.
type LineKind int

const (
	// OtherLine is a line that is none of the others: a blank line, the column
	// heads, the DEBUG or symbols heading, or anything outside the sections.
	OtherLine LineKind = iota
	// SectionHeading is the heading that begins a section.
	SectionHeading
	// FileLine is a line within a section that names the file of the rows after
	// it.
	FileLine
	// RowLine is a row of a section.
	RowLine
)

// ListingLine is a line of an annotated listing.
type ListingLine struct {
	// Number is the line's index in the listing, from 0.
	Number int
	Text   string
	Kind   LineKind
}

// ClassifyListing returns the lines of the annotated listing text, each with
// its kind. A section runs from its heading to the DEBUG or symbols heading,
// or the end.
func ClassifyListing(text string) []ListingLine {
	var out []ListingLine
	inSection := false
	for i, line := range strings.Split(text, "\n") {
		kind := OtherLine
		switch {
		case strings.HasPrefix(line, "==== "):
			kind, inSection = SectionHeading, true
		case line == listing.DebugHeading || line == listing.SymbolsHeading:
			inSection = false
		case !inSection || line == "" || line == listing.ColumnHeads:
		case strings.HasPrefix(line, listing.FileHeading):
			kind = FileLine
		default:
			kind = RowLine
		}
		out = append(out, ListingLine{i, line, kind})
	}
	return out
}

// ListedRow is a row of an annotated listing as its text shows it: the line
// number, or 0 when the row has none, the hub address, the cog address as
// written, or "", the bytes and the text.
type ListedRow struct {
	Line, Hub int
	Cog       string
	Data      []byte
	Text      string
}

// ParseRow reads a row: a line number in five columns, or blanks, two blanks,
// the hub address in hexadecimal, two blanks, three columns of cog address
// (more where the address has more digits), three blanks, the bytes in their
// column, three blanks and the text.
func ParseRow(s string) (ListedRow, error) {
	var r ListedRow
	if len(s) < 8 || s[5:7] != "  " {
		return r, errors.New("not a row")
	}
	if num := strings.TrimSpace(s[:5]); num != "" {
		n, err := strconv.Atoi(num)
		if err != nil || n < 1 {
			return r, fmt.Errorf("line number %q", num)
		}
		r.Line = n
	}
	h := strings.IndexByte(s[7:], ' ')
	if h < 0 {
		h = len(s) - 7
	}
	hub, err := strconv.ParseUint(s[7:7+h], 16, 32)
	if err != nil || h < 5 {
		return r, fmt.Errorf("hub address %q", s[7:7+h])
	}
	r.Hub = int(hub)
	width := 3*listing.BytesPerRow - 1
	rest := s[7+h:] + strings.Repeat(" ", 8+width)
	if rest[:2] != "  " {
		return r, errors.New("the cog column is out of place")
	}
	r.Cog = strings.TrimSpace(rest[2:5])
	// A cog address of more than three digits widens its column on its row,
	// as a hub address of more than five widens the hub column.
	if c := strings.IndexByte(rest[2:], ' '); rest[2:5] != "   " && c > 3 {
		if _, err := strconv.ParseUint(rest[2:2+c], 16, 32); err != nil {
			return r, fmt.Errorf("cog address %q", rest[2:2+c])
		}
		r.Cog = rest[2 : 2+c]
		rest = rest[c-3:]
	}
	if rest[5:8] != "   " {
		return r, errors.New("the cog column is out of place")
	}
	for _, f := range strings.Fields(rest[8 : 8+width]) {
		c, err := strconv.ParseUint(f, 16, 8)
		if err != nil || len(f) != 2 {
			return r, fmt.Errorf("byte %q", f)
		}
		r.Data = append(r.Data, byte(c))
	}
	if len(r.Data) > listing.BytesPerRow {
		return r, fmt.Errorf("%d bytes in a row", len(r.Data))
	}
	if t := strings.TrimRight(rest[8+width:], " "); t != "" {
		if !strings.HasPrefix(t, "   ") {
			return r, errors.New("the text is out of place")
		}
		r.Text = t[3:]
	}
	return r, nil
}
