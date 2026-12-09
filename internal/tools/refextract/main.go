// Command refextract copies the parts of PNut's p2com.asm that the pfloat
// transcription audits compare against into a small committed file, so the
// audits run in every checkout without the reference tree.
//
// It is run by `make ref-extract`, on the p2com.asm of PNut v55
// (https://github.com/parallaxinc/P2_PNut_Public) placed in the git-ignored
// REF-NO-COMMIT folder:
//
//	refextract -asm REF-NO-COMMIT/PNut-v55/p2com.asm -out internal/p2/pfloat/testdata/p2com_extract.txt
//
// When a new PNut release arrives, running it again replaces the file; the
// diff is the review of what changed. It exits non-zero, and leaves the output
// file untouched, when the source is missing or any marker is not found.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func main() {
	asm := flag.String("asm", "", "path of PNut's p2com.asm")
	out := flag.String("out", "", "path of the extract file to write")
	flag.Parse()
	if *asm == "" || *out == "" || flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: refextract -asm p2com.asm -out extract.txt")
		os.Exit(2)
	}
	if err := run(*asm, *out); err != nil {
		fmt.Fprintf(os.Stderr, "refextract: %v\n", err)
		os.Exit(1)
	}
}

// run reads the reference source and, only if the whole extract was built,
// replaces the output file with it.
func run(asmPath, outPath string) error {
	src, err := os.ReadFile(asmPath)
	if err != nil {
		return err
	}
	extract, err := build(string(src))
	if err != nil {
		return fmt.Errorf("%s: %w", asmPath, err)
	}
	return writeFile(outPath, extract)
}

// writeFile replaces path with content through a temporary file in the same
// directory, so a failure never leaves a partial or empty file behind.
func writeFile(path, content string) error {
	if content == "" {
		return errors.New("refusing to write an empty extract")
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".refextract-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }() // a no-op once renamed
	if _, err := tmp.WriteString(content); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// A section is one run of source lines. It starts at the first line, at or
// after the end of section after, that matches start. With neither until nor
// while it is that one line; with until it runs up to, not including, the
// next line matching until; with while it runs as long as lines match.
type section struct {
	name  string
	start *regexp.Regexp
	after string
	until *regexp.Regexp
	while *regexp.Regexp
}

// sections are the extracts, in the order they appear in the file written.
var sections = []section{
	{name: "cordic_qlog", start: re(`^cordic_qlog:`), until: re(`^dbx\s+@@exp\b`)},
	{name: "cordic_end", start: re(`^dbx\s+@@exp\b`), after: "cordic_qlog"},
	{name: "get_float", start: re(`^get_float:`)},
	{name: "tens", start: re(`^@@tens\s+dd\s+0\.0`), after: "get_float", while: re(`^(?:@@tens)?\s+dd\s+[0-9.]+(?:\s|;|$)`)},
	{name: "scale_log10", start: re(`^fp_log10:\s+mov\s+ebx,`)},
	{name: "scale_log", start: re(`^fp_log:\s+mov\s+ebx,`)},
	{name: "scale_exp10", start: re(`^fp_exp10:\s+mov\s+ebx,`)},
	{name: "scale_exp", start: re(`^fp_exp:\s+mov\s+ebx,`)},
}

func re(pattern string) *regexp.Regexp { return regexp.MustCompile(pattern) }

var (
	versionRE = re(`Spin2 Compiler (v\S+)`)
	updatedRE = re(`Last Updated:\s*(\S+)`)
	noticeRE  = re(`\(C\)\s+([^\t*]*[^\t* ])`)
)

// build returns the extract file's text for the source text of p2com.asm.
func build(src string) (string, error) {
	lines := strings.Split(src, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSuffix(line, "\r")
	}

	banner := strings.Join(lines[:min(len(lines), 12)], "\n")
	version := versionRE.FindStringSubmatch(banner)
	updated := updatedRE.FindStringSubmatch(banner)
	notice := noticeRE.FindStringSubmatch(banner)
	if version == nil || updated == nil || notice == nil {
		return "", errors.New("marker not found: the Spin2 Compiler version, Last Updated or (C) lines in the banner")
	}

	var body strings.Builder
	ends := map[string]int{} // section name -> index of the line after it
	for _, s := range sections {
		from := 0
		if s.after != "" {
			end, ok := ends[s.after]
			if !ok {
				return "", fmt.Errorf("section %s follows %s, which has not been found", s.name, s.after)
			}
			from = end
		}
		first := -1
		for i := from; i < len(lines); i++ {
			if s.start.MatchString(lines[i]) {
				first = i
				break
			}
		}
		if first < 0 {
			return "", fmt.Errorf("marker not found for section %s: %s", s.name, s.start)
		}
		last := first + 1 // one past the section
		switch {
		case s.until != nil:
			last = -1
			for i := first + 1; i < len(lines); i++ {
				if s.until.MatchString(lines[i]) {
					last = i
					break
				}
			}
			if last < 0 {
				return "", fmt.Errorf("end marker not found for section %s: %s", s.name, s.until)
			}
		case s.while != nil:
			for last < len(lines) && s.while.MatchString(lines[last]) {
				last++
			}
		}
		ends[s.name] = last
		fmt.Fprintf(&body, "#section %s %d-%d\n", s.name, first+1, last)
		for _, line := range lines[first:last] {
			body.WriteString(line)
			body.WriteByte('\n')
		}
		body.WriteString("#end\n")
	}

	var out strings.Builder
	fmt.Fprintf(&out, "# Spin2 Compiler %s, Last Updated %s\n", version[1], updated[1])
	fmt.Fprintf(&out, "# (C) %s\n", notice[1])
	out.WriteString("# Verbatim extracts of PNut's p2com.asm (line ends normalised to LF), kept so the\n")
	out.WriteString("# transcription audits of internal/p2/pfloat run without the reference tree.\n")
	out.WriteString("# Generated by `make ref-extract`; replace it by running that again, do not edit.\n")
	out.WriteString("# A section is \"#section NAME FIRST-LAST\" (source line numbers), its lines, \"#end\".\n")
	out.WriteString(body.String())
	return out.String(), nil
}
