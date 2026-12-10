package regress

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The same-information check holds the unified reports of a P1 run to
// OpenSpin's. The unified listing (-l) and the unified -u report are not
// OpenSpin's text: they are shaped as the P2 listing is. What they must give
// is what OpenSpin's -v and -u give, so for each golden of a report mode the
// check reads OpenSpin's report from the golden and requires each of its facts
// in the unified report:
//
//   - -v: every symbol with its type, value and name, the clock mode and
//     frequency, the bytes distilling removed, the size of the object and each
//     byte of its dump, in the listing the unified run wrote;
//   - -u: every method and object left out, and the bytes saved, in the
//     unified run's stdout.
//
// -d has no unified form, and -s is not carried out on the unified command
// line. -t is checked against --tree by the tree leg (tree.go): each file name
// of OpenSpin's tree is a file of a row of the tree --tree prints.

// openSpinTypes are OpenSpin's symbol type codes as the unified listing names
// them (OpenSpin d1991aa SymbolEngine.h:18-105: the codes count from 0 in the
// order of the enumeration).
var openSpinTypes = map[string]string{
	"43": "CON_INT", "44": "CON_FLOAT",
	"45": "VAR_BYTE", "46": "VAR_WORD", "47": "VAR_LONG",
	"48": "DAT_BYTE", "49": "DAT_WORD", "4A": "DAT_LONG", "4B": "DAT_LONG_RES",
	"4C": "LOC_BYTE", "4D": "LOC_WORD", "4E": "LOC_LONG",
	"4F": "OBJ", "50": "OBJ_PUB", "51": "OBJ_CON_INT", "52": "OBJ_CON_FLOAT",
	"53": "METHOD",
}

// listedSymbol is a symbol line of a listing: the name of its type, its value
// as eight hexadecimal digits, and its name.
type listedSymbol struct{ typ, value, name string }

func (s listedSymbol) String() string { return fmt.Sprintf("%s %s %q", s.typ, s.value, s.name) }

var (
	openSpinSymbol    = regexp.MustCompile(`^TYPE: ([0-9A-F]{2})   VALUE: ([0-9A-F]{8}) \([0-9a-f]{8}\)   NAME: (.*)$`)
	openSpinDistilled = regexp.MustCompile(`^Distilled longs: (\d+)$`)
	openSpinObjBytes  = regexp.MustCompile(`^OBJ bytes: (\d+)$`)
	openSpinClkMode   = regexp.MustCompile(`^_CLKMODE: ([0-9A-F]{2})$`)
	openSpinClkFreq   = regexp.MustCompile(`^_CLKFREQ: ([0-9A-F]{8})$`)

	unifiedSymbol   = regexp.MustCompile(`^TYPE: (\S+) +VALUE: ([0-9A-F]{8}) +NAME: (.*)$`)
	unifiedRemoved  = regexp.MustCompile(`^Redundant OBJ bytes removed: +([0-9_]+)$`)
	unifiedObjBytes = regexp.MustCompile(`^OBJ bytes: +([0-9_]+)$`)
	unifiedClkMode  = regexp.MustCompile(`^CLKMODE: +\$([0-9A-F]{8})$`)
	unifiedClkFreq  = regexp.MustCompile(`^CLKFREQ: +([0-9_]+)$`)
	unifiedDumpRow  = regexp.MustCompile(`^[0-9A-F]{5,}- ((?:[0-9A-F]{2} )*)`)
)

// openSpinListing is what OpenSpin's -v prints of a program, as facts.
type openSpinListing struct {
	symbols  []listedSymbol
	distil   int // longs; 0 when none are said
	objBytes int // -1 when the golden gives none
	clkMode  string
	clkFreq  string
	dump     []byte
}

// readOpenSpinListing reads the listing from the stdout of an OpenSpin run.
// found is false when the stdout has none, as for a run that is quiet or
// compiles DAT blocks alone.
func readOpenSpinListing(stdout []byte) (l openSpinListing, found bool) {
	l.objBytes = -1
	for _, line := range strings.Split(string(stdout), "\n") {
		if m := openSpinSymbol.FindStringSubmatch(line); m != nil {
			typ, ok := openSpinTypes[m[1]]
			if !ok {
				typ = "?? " + m[1] + " ??"
			}
			l.symbols = append(l.symbols, listedSymbol{typ, m[2], m[3]})
			found = true
		} else if m := openSpinDistilled.FindStringSubmatch(line); m != nil {
			l.distil, _ = strconv.Atoi(m[1])
		} else if m := openSpinObjBytes.FindStringSubmatch(line); m != nil {
			l.objBytes, _ = strconv.Atoi(m[1])
			found = true
		} else if m := openSpinClkMode.FindStringSubmatch(line); m != nil {
			l.clkMode = m[1]
		} else if m := openSpinClkFreq.FindStringSubmatch(line); m != nil {
			l.clkFreq = m[1]
		} else if row, ok := openSpinDumpBytes(line); ok {
			l.dump = append(l.dump, row...)
		}
	}
	return l, found
}

// openSpinDumpBytes reads the bytes of a row of OpenSpin's dump: the offset in
// hexadecimal, a hyphen, and seventeen columns of three characters, each a
// space and a byte in hexadecimal, or blank.
func openSpinDumpBytes(line string) ([]byte, bool) {
	offset, rest, ok := strings.Cut(line, "-")
	if !ok || len(offset) < 4 || len(rest) < 3*17 {
		return nil, false
	}
	if _, err := strconv.ParseUint(offset, 16, 32); err != nil {
		return nil, false
	}
	var row []byte
	for i := range 17 {
		cell := rest[3*i : 3*i+3]
		if cell == "   " {
			break
		}
		b, err := strconv.ParseUint(cell[1:], 16, 8)
		if cell[0] != ' ' || err != nil {
			return nil, false
		}
		row = append(row, byte(b))
	}
	return row, len(row) > 0
}

// sameListing returns what the unified listing lst lacks of the listing in
// the stdout of an OpenSpin -v run. A stdout with no listing needs nothing of
// lst.
func sameListing(stdout, lst []byte) []string {
	want, found := readOpenSpinListing(stdout)
	if !found {
		return nil
	}
	var problems []string
	var got []listedSymbol
	var gotObj, gotMode, gotFreq, gotRemoved string
	var dump []byte
	for _, line := range strings.Split(string(lst), "\n") {
		if m := unifiedSymbol.FindStringSubmatch(line); m != nil {
			got = append(got, listedSymbol{m[1], m[2], m[3]})
		} else if m := unifiedObjBytes.FindStringSubmatch(line); m != nil {
			gotObj = m[1]
		} else if m := unifiedClkMode.FindStringSubmatch(line); m != nil {
			gotMode = m[1]
		} else if m := unifiedClkFreq.FindStringSubmatch(line); m != nil {
			gotFreq = m[1]
		} else if m := unifiedRemoved.FindStringSubmatch(line); m != nil {
			gotRemoved = m[1]
		} else if m := unifiedDumpRow.FindStringSubmatch(line); m != nil {
			for _, hex := range strings.Fields(m[1]) {
				b, _ := strconv.ParseUint(hex, 16, 8)
				dump = append(dump, byte(b))
			}
		}
	}

	if !slices.Equal(got, want.symbols) {
		problems = append(problems, "the symbols differ: "+symbolDifference(got, want.symbols))
	}
	number := func(text string) (int, bool) {
		n, err := strconv.Atoi(strings.ReplaceAll(text, "_", ""))
		return n, err == nil
	}
	if n, ok := number(gotObj); want.objBytes >= 0 && (!ok || n != want.objBytes) {
		problems = append(problems, fmt.Sprintf("OBJ bytes: want %d, the listing says %q", want.objBytes, gotObj))
	}
	if want.clkMode != "" && !strings.HasSuffix(gotMode, want.clkMode) {
		problems = append(problems, fmt.Sprintf("the clock mode: want %s, the listing says %q", want.clkMode, gotMode))
	}
	if want.clkFreq != "" {
		hz, _ := strconv.ParseUint(want.clkFreq, 16, 32)
		if n, ok := number(gotFreq); !ok || uint32(n) != uint32(hz) {
			problems = append(problems, fmt.Sprintf("the clock frequency: want %d, the listing says %q", hz, gotFreq))
		}
	}
	// OpenSpin counts the distilled bytes in longs; the unified listing counts
	// bytes, and says nothing when there are none.
	if n, ok := number(gotRemoved); want.distil > 0 && (!ok || n != 4*want.distil) {
		problems = append(problems, fmt.Sprintf("distilled longs: want %d bytes removed, the listing says %q", 4*want.distil, gotRemoved))
	} else if want.distil == 0 && gotRemoved != "" {
		problems = append(problems, fmt.Sprintf("no longs were distilled, but the listing says %q bytes removed", gotRemoved))
	}
	if !bytes.Equal(dump, want.dump) {
		problems = append(problems, fmt.Sprintf("the dump of the object differs: want %d bytes, the listing dumps %d", len(want.dump), len(dump)))
	}
	return problems
}

// symbolDifference describes the first symbols where got and want differ.
func symbolDifference(got, want []listedSymbol) string {
	for i := 0; i < min(len(got), len(want)); i++ {
		if got[i] != want[i] {
			return fmt.Sprintf("symbol %d is %s, want %s (%d symbols listed, want %d)", i+1, got[i], want[i], len(got), len(want))
		}
	}
	return fmt.Sprintf("%d symbols listed, want %d", len(got), len(want))
}

// sameRemoval returns what the stdout of a unified run lacks of an OpenSpin
// removal block: each line of the block that is not its header or a line of
// dashes (a name of an object or method left out, or a count) as a line of
// stdout, as many times as the block has it.
func sameRemoval(block, stdout []byte) []string {
	have := map[string]int{}
	for _, line := range strings.Split(string(stdout), "\n") {
		have[strings.TrimSuffix(line, "\r")]++
	}
	var problems []string
	for _, line := range strings.Split(string(block), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" || line == "Unused Method Elimination:" || strings.Trim(line, "-") == "" {
			continue
		}
		if have[line] == 0 {
			problems = append(problems, fmt.Sprintf("the removal report lacks the line %q", line))
			continue
		}
		have[line]--
	}
	return problems
}
