// Package regress is the golden-file regression harness: the PNut-TS
// regression suites ported to Go, run against the in-process compiler or
// an external one.
package regress

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
)

// The comparison rules below are ports of PNut-TS src/tests/testUtils.ts and
// src/tests/FULL/pnut-ts-resolver.test.ts. Each returns nil on a match, or an
// error that describes the first difference. Text is trimmed and split with
// JavaScript's semantics (package jsstr), so a verdict here matches the one
// the TypeScript suite gives for the same files.
//
// One deliberate difference: Node decodes files as UTF-8, turning malformed
// bytes into U+FFFD before comparing. These rules compare the raw bytes,
// which is stricter: two different malformed sequences never compare equal.

// DefaultListingExclusions are the line prefixes compareListingFiles drops
// when the caller passes no exclusion list (testUtils.ts:230-240).
var DefaultListingExclusions = []string{
	"Redundant OBJ bytes removed",
	"Early deduplication bytes saved",
	"Distiller optimization bytes saved",
	"Total redundant OBJ bytes removed",
	"DEBUG records:",
	"DEBUG data:",
}

func readPair(out, gold string) (outData, goldData []byte, err error) {
	outData, err = os.ReadFile(out)
	if err != nil {
		return nil, nil, fmt.Errorf("missing compile output [%s]", filepath.Base(out))
	}
	goldData, err = os.ReadFile(gold)
	if err != nil {
		return nil, nil, fmt.Errorf("missing GOLDEN output [%s]", filepath.Base(gold))
	}
	return outData, goldData, nil
}

// CompareBinary is compareObjOrBinFiles: byte-exact (.obj, .bin, .flash).
func CompareBinary(out, gold string) error {
	o, g, err := readPair(out, gold)
	if err != nil {
		return err
	}
	if bytes.Equal(o, g) {
		return nil
	}
	first := min(len(o), len(g))
	for i := range first {
		if o[i] != g[i] {
			first = i
			break
		}
	}
	at := func(b []byte) string {
		if first < len(b) {
			return fmt.Sprintf("$%02X", b[first])
		}
		return "EOF"
	}
	return fmt.Errorf("[%s](%d) <=> [%s](%d) first difference at byte %d: %s <=> %s",
		filepath.Base(out), len(o), filepath.Base(gold), len(g), first, at(o), at(g))
}

// CompareListing is compareListingFiles. Lines are split on any EOL,
// trimmed, blank lines dropped, and lines starting with an exclusion prefix
// dropped; what remains must match line for line. A nil exclusions slice
// means DefaultListingExclusions; a non-nil one replaces it.
func CompareListing(out, gold string, exclusions []string) error {
	o, g, err := readPair(out, gold)
	if err != nil {
		return err
	}
	if exclusions == nil {
		exclusions = DefaultListingExclusions
	}
	load := func(data []byte) []string {
		var kept []string
		for _, line := range jsstr.SplitLines(string(data)) {
			line = jsstr.Trim(line)
			if line == "" || hasAnyPrefix(line, exclusions) {
				continue
			}
			kept = append(kept, line)
		}
		return kept
	}
	ol, gl := load(o), load(g)
	for i := range max(len(ol), len(gl)) {
		ov, gv := lineAt(ol, i), lineAt(gl, i)
		if ov != gv {
			return fmt.Errorf("[%s](%d) <=> [%s](%d) first difference at line %d:\n    Report: [%s]\n    Golden: [%s]",
				filepath.Base(out), len(ol), filepath.Base(gold), len(gl), i, ov, gv)
		}
	}
	return nil
}

func lineAt(lines []string, i int) string {
	if i < len(lines) {
		return lines[i]
	}
	return "<EOF>"
}

func hasAnyPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

var (
	errorCodeSuffix = regexp.MustCompile(jsstr.SpaceClass + `*\(m\d+\)` + jsstr.SpaceClass + `*$`)
	errorWithPath   = regexp.MustCompile(`^` + jsstr.DotClass + `*[/\\]([^/\\]+\.spin2:\d+:(?:error|warning):` + jsstr.DotClass + `*)$`)
	emptyErrorGold  = regexp.MustCompile(`\.spin2:\d+:error:$`)
	anyErrorLine    = regexp.MustCompile(`:error:`)
)

// normalizeErrorLine strips a trailing "(mNNN)" message code, removes the
// directory part from "path/file.spin2:N:error|warning:..." and trims.
func normalizeErrorLine(line string) string {
	line = errorCodeSuffix.ReplaceAllString(line, "")
	if m := errorWithPath.FindStringSubmatch(line); m != nil {
		line = m[1]
	}
	return jsstr.Trim(line)
}

func dropTrailingBlank(lines []string) []string {
	for len(lines) > 0 && jsstr.Trim(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// CompareException is compareExceptionFiles, used for .errout (captured
// stderr) against .errout.GOLD. The report splits on /\s*\r?\n/ but the GOLD
// (written on Windows) splits on /\s*\r\n|\s*\r/; both collapse blank runs.
// A GOLD that is only "serial_error" or an empty-message error asserts just
// that the source was rejected.
func CompareException(out, gold string) error {
	o, g, err := readPair(out, gold)
	if err != nil {
		return err
	}
	report := dropTrailingBlank(jsstr.SplitSpaceLF(string(o)))
	golden := dropTrailingBlank(jsstr.SplitSpaceCR(string(g)))

	goldNorm := make([]string, len(golden))
	for i, line := range golden {
		goldNorm[i] = normalizeErrorLine(line)
	}
	if len(goldNorm) == 1 && (goldNorm[0] == "serial_error" || emptyErrorGold.MatchString(goldNorm[0])) {
		for _, line := range report {
			if anyErrorLine.MatchString(line) {
				return nil
			}
		}
		return fmt.Errorf("PNut rejected this source (GOLD [%s]); the report shows no error", goldNorm[0])
	}

	if len(report) != len(golden) {
		return fmt.Errorf("line count mismatch: report=%d, golden=%d\n%s", len(report), len(golden), showLines(report))
	}
	for i := range report {
		if r := normalizeErrorLine(report[i]); r != goldNorm[i] {
			return fmt.Errorf("mismatch at line %d:\n  Report: [%s]\n  Golden: [%s]", i, r, goldNorm[i])
		}
	}
	return nil
}

func showLines(lines []string) string {
	var b strings.Builder
	for _, l := range lines {
		fmt.Fprintf(&b, "  | %s\n", l)
	}
	return b.String()
}

// resolverExclusions are the raw-line prefixes the resolver suite drops.
var resolverExclusions = []string{"#", ";", "'", "type_end_file", "unused"}

// CompareResolver is the FULL/pnut-ts-resolver.test.ts comparison: split on
// "\n" only (a \r stays on its line), drop lines starting with an excluded
// prefix (no trimming), and compare what is left exactly.
func CompareResolver(out, gold string) error {
	o, g, err := readPair(out, gold)
	if err != nil {
		return err
	}
	filter := func(data []byte) []string {
		var kept []string
		for _, line := range strings.Split(string(data), "\n") {
			if !hasAnyPrefix(line, resolverExclusions) {
				kept = append(kept, line)
			}
		}
		return kept
	}
	ol, gl := filter(o), filter(g)
	if strings.Join(ol, "\n") == strings.Join(gl, "\n") {
		return nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "resolver report differs (%d vs %d lines)", len(ol), len(gl))
	shown := 0
	for i := 0; i < max(len(ol), len(gl)) && shown < 4; i++ {
		if lineAt(ol, i) != lineAt(gl, i) {
			fmt.Fprintf(&b, "\n(%d): [%s] vs [%s]", i+1, lineAt(ol, i), lineAt(gl, i))
			shown++
		}
	}
	return errors.New(b.String())
}

// byteDifference describes the first byte at which got differs from want,
// or returns "" when they are equal.
func byteDifference(got, want []byte) string {
	if bytes.Equal(got, want) {
		return ""
	}
	first := min(len(got), len(want))
	for i := range first {
		if got[i] != want[i] {
			first = i
			break
		}
	}
	at := func(b []byte) string {
		if first < len(b) {
			return fmt.Sprintf("$%02X", b[first])
		}
		return "EOF"
	}
	return fmt.Sprintf("%d bytes against %d, first difference at byte %d: %s <=> %s", len(got), len(want), first, at(got), at(want))
}
