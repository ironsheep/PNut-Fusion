package pfloat

import (
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The transcription audits compare the tables and sequences of this package
// with PNut's own source. They read testdata/p2com_extract.txt, a verbatim
// extract of p2com.asm kept in the repository (see the extract's header and
// `make ref-extract`), so they run everywhere with no reference tree.

const (
	extractPath   = "testdata/p2com_extract.txt"
	extractBanner = "# Spin2 Compiler v55, Last Updated 2026/05/07"
	extractNotice = "(C) 2006-2026 by Parallax, Inc."
)

// extractSection is one "#section" of the extract: its source lines and where
// they start and end in p2com.asm.
type extractSection struct {
	first, last int
	lines       []string
}

type extract struct {
	header   []string
	sections map[string]extractSection
}

func loadExtract(t *testing.T) extract {
	t.Helper()
	data, err := os.ReadFile(extractPath)
	if err != nil {
		t.Fatal(err)
	}
	ex := extract{sections: map[string]extractSection{}}
	var name string
	var cur extractSection
	for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		switch {
		case strings.HasPrefix(line, "#section "):
			if name != "" {
				t.Fatalf("section %s is not closed", name)
			}
			var first, last int
			if _, err := fmt.Sscanf(line, "#section %s %d-%d", &name, &first, &last); err != nil {
				t.Fatalf("bad section line %q: %v", line, err)
			}
			cur = extractSection{first: first, last: last}
		case line == "#end":
			if want := cur.last - cur.first + 1; len(cur.lines) != want {
				t.Fatalf("section %s holds %d lines, its range says %d", name, len(cur.lines), want)
			}
			ex.sections[name] = cur
			name = ""
		case name != "":
			cur.lines = append(cur.lines, line)
		case strings.HasPrefix(line, "#"):
			ex.header = append(ex.header, line)
		default:
			t.Fatalf("line %q is outside every section", line)
		}
	}
	if name != "" {
		t.Fatalf("section %s is not closed", name)
	}
	return ex
}

func (ex extract) section(t *testing.T, name string) extractSection {
	t.Helper()
	s, ok := ex.sections[name]
	if !ok || len(s.lines) == 0 {
		t.Fatalf("the extract has no section %s", name)
	}
	return s
}

// hexOf parses an assembler hex number such as 0B17217F8h.
func hexOf(t *testing.T, digits string) uint64 {
	t.Helper()
	v, err := strconv.ParseUint(digits, 16, 64)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// TestExtractIdentity pins the extract to the PNut release the tables were
// transcribed from. A new release changes these on purpose.
func TestExtractIdentity(t *testing.T) {
	ex := loadExtract(t)
	if len(ex.header) < 2 || ex.header[0] != extractBanner || !strings.Contains(ex.header[1], extractNotice) {
		t.Fatalf("extract header = %q, want %q and a line holding %q", ex.header, extractBanner, extractNotice)
	}
	ranges := map[string][2]int{
		"cordic_qlog": {10222, 10502},
		"cordic_end":  {10503, 10503},
		"get_float":   {8954, 8954},
		"tens":        {9090, 9165},
		"scale_log10": {10762, 10762},
		"scale_log":   {10765, 10765},
		"scale_exp10": {10826, 10826},
		"scale_exp":   {10829, 10829},
	}
	if len(ex.sections) != len(ranges) {
		t.Errorf("extract has %d sections, want %d", len(ex.sections), len(ranges))
	}
	for name, want := range ranges {
		if s := ex.section(t, name); s.first != want[0] || s.last != want[1] {
			t.Errorf("section %s is lines %d-%d, want %d-%d", name, s.first, s.last, want[0], want[1])
		}
	}
}

var (
	dbxExpRE     = regexp.MustCompile(`^dbx\s+@@exp\b`)
	dqRE         = regexp.MustCompile(`\bdq\s+([0-9A-Fa-f]+)h`)
	callRE       = regexp.MustCompile(`^\s+call\s+@@(sec|sec_next|adj_next)\b`)
	xLowRE       = regexp.MustCompile(`mov\s+\[@@x\+0\],([0-9A-Fa-f]+)h\s+;init x`)
	xHighRE      = regexp.MustCompile(`mov\s+\[@@x\+4\],([0-9A-Fa-f]+)h`)
	tensFirstRE  = regexp.MustCompile(`^@@tens\s+dd\s+0\.0`)
	tensTextRE   = regexp.MustCompile(`^(?:@@tens)?\s+dd\s+([0-9.]+)`)
	scaleRE      = regexp.MustCompile(`^(\w+):\s+mov\s+ebx,0?([0-9A-Fa-f]+)h`)
	stepOfSource = map[string]step{"sec": stepSec, "sec_next": stepSecNext, "adj_next": stepAdjNext}
)

func TestTranscriptionAudit(t *testing.T) {
	ex := loadExtract(t)
	routine := ex.section(t, "cordic_qlog")

	// indexOf finds the first line of the routine with a prefix.
	indexOf := func(prefix string) int {
		for i, line := range routine.lines {
			if strings.HasPrefix(line, prefix) {
				return i
			}
		}
		t.Fatalf("no line of cordic_qlog starts with %q", prefix)
		return -1
	}

	t.Run("1 cordic_qlog located before dbx @@exp", func(t *testing.T) {
		if !strings.HasPrefix(routine.lines[0], "cordic_qlog:") {
			t.Errorf("the routine starts %q", routine.lines[0])
		}
		for _, line := range routine.lines {
			if dbxExpRE.MatchString(line) {
				t.Errorf("the routine contains its terminator %q", line)
			}
		}
		end := ex.section(t, "cordic_end")
		if end.first != routine.last+1 || !dbxExpRE.MatchString(end.lines[0]) {
			t.Errorf("the routine ends at line %d, the terminator %q is at line %d", routine.last, end.lines[0], end.first)
		}
	})

	t.Run("2 @@zdeltas against zdeltas", func(t *testing.T) {
		start := indexOf("@@zdeltas:")
		var got []uint64
		for _, line := range routine.lines[start:] {
			m := dqRE.FindStringSubmatch(line)
			if m == nil {
				break
			}
			got = append(got, hexOf(t, m[1]))
		}
		if first, last := routine.first+start, routine.first+start+len(got)-1; len(got) != 31 || first != 10470 || last != 10500 {
			t.Fatalf("found %d dq entries at lines %d-%d, want 31 at 10470-10500", len(got), first, last)
		}
		for i, want := range zdeltas {
			if got[i] != want {
				t.Errorf("zdeltas[%d] = %#x, source has %#x", i, want, got[i])
			}
		}
	})

	t.Run("3 @@iterations against iterations", func(t *testing.T) {
		start := indexOf("@@iterations:")
		var got []step
		first, last := 0, 0
		for i := start + 1; i < len(routine.lines); i++ {
			m := callRE.FindStringSubmatch(routine.lines[i])
			if m == nil {
				if len(got) > 0 && strings.TrimSpace(routine.lines[i]) != "" {
					break
				}
				continue
			}
			if len(got) == 0 {
				first = routine.first + i
			}
			last = routine.first + i
			got = append(got, stepOfSource[m[1]])
		}
		if first != 10283 || last != 10331 {
			t.Errorf("the call sequence is lines %d-%d, want 10283-10331", first, last)
		}
		if len(got) != len(iterations) {
			t.Fatalf("source has %d calls, iterations has %d", len(got), len(iterations))
		}
		for i, want := range iterations {
			if got[i] != want {
				t.Errorf("iterations[%d] = %d, source has %d", i, want, got[i])
			}
		}
	})

	t.Run("4 @@exp_pre x initialiser against qexpXInit", func(t *testing.T) {
		pre := indexOf("@@exp_pre:")
		var low, high uint64
		var foundLow, foundHigh bool
		for i, line := range routine.lines[pre:] {
			lineNo := routine.first + pre + i
			if m := xLowRE.FindStringSubmatch(line); m != nil {
				low, foundLow = hexOf(t, m[1]), lineNo == 10267
			}
			if m := xHighRE.FindStringSubmatch(line); m != nil {
				high, foundHigh = hexOf(t, m[1]), lineNo == 10268
			}
		}
		if !foundLow || !foundHigh {
			t.Fatal("the x initialiser is not at lines 10267-10268")
		}
		if got := high<<32 | low; got != qexpXInit {
			t.Errorf("qexpXInit = %#x, source has %#x", qexpXInit, got)
		}
	})

	t.Run("5 get_float and its @@tens located", func(t *testing.T) {
		gf := ex.section(t, "get_float")
		tn := ex.section(t, "tens")
		if !strings.HasPrefix(gf.lines[0], "get_float:") {
			t.Errorf("get_float section starts %q", gf.lines[0])
		}
		// The @@tens at line 3347 is a different table (dd 1,10,100,...).
		if tn.first <= gf.first || !tensFirstRE.MatchString(tn.lines[0]) || strings.Contains(tn.lines[0], ",") {
			t.Errorf("the table at line %d is not the one following get_float: %q", tn.first, tn.lines[0])
		}
	})

	tn := ex.section(t, "tens")
	var texts []string
	for _, line := range tn.lines {
		m := tensTextRE.FindStringSubmatch(line)
		if m == nil {
			t.Fatalf("table line %q is not a dd entry", line)
		}
		texts = append(texts, m[1])
	}

	t.Run("6 all @@tens texts against tens", func(t *testing.T) {
		if len(texts) != len(tens) {
			t.Fatalf("source has %d entries, tens has %d", len(texts), len(tens))
		}
		for i, want := range tens {
			if texts[i] != want.text {
				t.Errorf("tens[%d] text = %q, source has %q", i, want.text, texts[i])
			}
		}
	})

	t.Run("7 each tens entry is its text as an IEEE single", func(t *testing.T) {
		for i, e := range tens {
			single, err := strconv.ParseFloat(e.text, 32)
			if err != nil {
				t.Fatal(err)
			}
			if got := math.Float32bits(float32(single)); e.bits != got {
				t.Errorf("tens[%d] (%s) = %s, the IEEE single is %s", i, e.text, hex(e.bits), hex(got))
			}
			exact, _ := strconv.ParseFloat(e.text, 64)
			if want, _ := strconv.ParseFloat("1e"+strconv.Itoa(i-37), 64); exact != want {
				t.Errorf("tens[%d] text %s is not 1e%d", i, e.text, i-37)
			}
		}
	})

	t.Run("8 scale constants", func(t *testing.T) {
		for _, c := range []struct {
			section, label string
			line           int
			want           uint32
		}{
			{"scale_log10", "fp_log10", 10762, log10Scale},
			{"scale_log", "fp_log", 10765, logScale},
			{"scale_exp10", "fp_exp10", 10826, exp10Scale},
			{"scale_exp", "fp_exp", 10829, expScale},
		} {
			s := ex.section(t, c.section)
			m := scaleRE.FindStringSubmatch(s.lines[0])
			if m == nil || m[1] != c.label || s.first != c.line {
				t.Errorf("section %s: line %d is %q, want %s at line %d", c.section, s.first, s.lines[0], c.label, c.line)
				continue
			}
			if got := hexOf(t, m[2]); got != uint64(c.want) {
				t.Errorf("%s scale = %#x, source has %#x", c.label, c.want, got)
			}
		}
	})
}
