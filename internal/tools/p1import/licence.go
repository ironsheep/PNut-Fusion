package main

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Licence decisions. A file is imported only
// verbatim, under its author's licence. Packages whose terms forbid
// redistribution are left out whole, and so is any case whose read set holds a
// file, judged by its content, that reserves all rights and grants none.

// licenceTerm is a package left out for its terms, with the phrase that
// carries the terms; the import quotes the line that holds it.
type licenceTerm struct {
	pkg, phrase, why string
}

// gplPackages place code a compile reads under the GPL. MCP2515 is not among
// them: its author relicenses this repository's copy (mcpPackage).
var gplPackages = []licenceTerm{
	{"ADC0820", "General Public License", "GPL"},
	{"Another GoogleEarth Logger", "GPL v3", "GPL v3, share alike"},
	{"Kalman Filtered IMU via 5DOF Accelerometer & Gyro", "General Public License", "GPL v2 or later"},
	{"Settings", "General Public License", "GPL v3 or later"},
	{"StepperBotDriver2", "General Public License", "GPL v2"},
	{"Tiny pop3 client", "General Public License", "GPL v3 or later"},
	{"pixelmusic 3000 for Demoboard", "General Public License", "GPL v3 or later"},
}

// termsPackages forbid redistribution in other words.
var termsPackages = []licenceTerm{
	{"Quickstart_LEDs_Counting_in_Binary_Sequence", "May not be redistributed", "no redistribution without the owner's consent"},
	{"MMS7455L All Spin", "All Rights Reserved", "all rights reserved, no grant"},
	{"4D Systems uOLED-128-GMD1", "non-commercial", "non-commercial use only"},
	{"4D Systems uOLED-160-GMD1", "non-commercial", "non-commercial use only"},
}

// mcpPackage is relicensed to MIT by its author for this repository:
// in each of mcpFiles the GPL paragraph of the header becomes the MIT text,
// and COPYING is replaced by an MIT LICENSE.
const mcpPackage = "MCP2515 Engine (custom SPI)"

var mcpFiles = []string{"MCP2515-Example.spin", "MCP2515-SPI Engine.spin", "Queue.spin"}

const mcpCopyright = "(C)2007 Stephen Moraco, KZ0Q"

// excludedPackage returns why pkg is left out for its terms, or "".
func excludedPackage(pkg string) (class string, term licenceTerm) {
	for _, t := range gplPackages {
		if t.pkg == pkg {
			return "GPL", t
		}
	}
	for _, t := range termsPackages {
		if t.pkg == pkg {
			return "terms", t
		}
	}
	return "", licenceTerm{}
}

func isExcludedPackage(pkg string) bool {
	c, _ := excludedPackage(pkg)
	return c != ""
}

// decodeText returns the text of a source file: UTF-16 when it starts with a
// byte-order mark, UTF-8 when the bytes are valid UTF-8, and Latin-1
// otherwise, which reads every byte.
func decodeText(data []byte) string {
	switch {
	case len(data) >= 2 && data[0] == 0xFF && data[1] == 0xFE:
		return decodeUTF16(data[2:], false)
	case len(data) >= 2 && data[0] == 0xFE && data[1] == 0xFF:
		return decodeUTF16(data[2:], true)
	case utf8.Valid(data):
		return string(data)
	}
	runes := make([]rune, len(data))
	for i, b := range data {
		runes[i] = rune(b)
	}
	return string(runes)
}

func decodeUTF16(data []byte, bigEndian bool) string {
	units := make([]uint16, len(data)/2)
	for i := range units {
		if bigEndian {
			units[i] = uint16(data[2*i])<<8 | uint16(data[2*i+1])
		} else {
			units[i] = uint16(data[2*i]) | uint16(data[2*i+1])<<8
		}
	}
	return string(utf16.Decode(units))
}

// textLines splits decoded text into lines on CR LF, LF or a lone CR.
func textLines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	return strings.Split(text, "\n")
}

// quote is a line of a file that carries licence terms.
type quote struct {
	file string // slash path in All/
	line int
	text string
}

func (q quote) String() string {
	return fmt.Sprintf("`%s` line %d: \"%s\"", q.file, q.line, q.text)
}

// cleanLine strips comment marks, box drawing and blanks from both ends of a
// source line, for quoting.
func cleanLine(s string) string {
	return strings.TrimFunc(s, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\'' || r == '{' || r == '}' || r == '*' || r == '/' || r == '|' ||
			(r >= 0x2500 && r <= 0x257F) || r == 0xFEFF
	})
}

// findPhrase returns the first line, over the files of pkg in path order,
// whose text holds phrase, letter case ignored.
func findPhrase(t *tree, pkg, phrase string, read func(rel string) ([]byte, error)) (quote, error) {
	want := strings.ToLower(phrase)
	for _, rel := range t.packages[pkg] {
		data, err := read(rel)
		if err != nil {
			return quote{}, err
		}
		for i, line := range textLines(decodeText(data)) {
			if strings.Contains(strings.ToLower(line), want) {
				return quote{file: rel, line: i + 1, text: cleanLine(line)}, nil
			}
		}
	}
	return quote{}, fmt.Errorf("package %s: no file holds %q", pkg, phrase)
}

var (
	reAllRightsReserved = regexp.MustCompile(`(?i)all rights reserved`)
	reGrant             = regexp.MustCompile(`(?i)permission is hereby granted|redistribution of unmodified|distribute freely|` +
		`permission is given to use|licensed under the apache|creative commons|bsd license`)
	reGPL = regexp.MustCompile(`(?i)\bGPL\b|General Public Licen[cs]e`)
)

// grantless reports whether a source file reserves all rights and grants
// nothing: its text says "All rights reserved" and names no grant of any kind.
func grantless(data []byte) bool {
	text := decodeText(data)
	return reAllRightsReserved.MatchString(text) && !reGrant.MatchString(text)
}

// licenceClass is one kind of licence text a file can carry.
type licenceClass struct {
	name string
	re   *regexp.Regexp
}

// licenceClasses are the licence texts the import records per file, most
// specific first. A file that carries none is covered by the repository's MIT
// grant ("All source code in the libraries folder is MIT Licensed").
var licenceClasses = []licenceClass{
	{"Apache License 2.0", regexp.MustCompile(`(?i)licensed under the apache license`)},
	{"Creative Commons Attribution 3.0 United States", regexp.MustCompile(`(?i)creative commons attribution`)},
	{"BSD", regexp.MustCompile(`(?i)\bBSD license`)},
	{"redistribution of unmodified code only (4D Systems)", regexp.MustCompile(`(?i)redistribution of unmodified code is permitted`)},
	{"\"Distribute Freely Unmodified\"", regexp.MustCompile(`(?i)distribute freely unmodified`)},
	{"Propeller-only permission", regexp.MustCompile(`(?i)permission is given to use this in any program for the parallax`)},
	{"\"NAVCOM license\" (names no terms)", regexp.MustCompile(`(?i)NAVCOM license`)},
	{"MIT", regexp.MustCompile(`(?i)permission is hereby granted, free of charge`)},
	{"GPL", reGPL},
}

// repositoryGrant names the licence of a file that carries none of its own.
const repositoryGrant = "MIT (the repository's grant)"

// fileLicence is the licence text one file carries: each class it matches,
// with the first line that matches.
type fileLicence struct {
	classes []string
	quotes  []quote
}

func (f fileLicence) summary() string {
	if len(f.classes) == 0 {
		return repositoryGrant
	}
	return strings.Join(f.classes, " + ")
}

// licenceOf classifies the text of the file rel.
func licenceOf(rel string, data []byte) fileLicence {
	lines := textLines(decodeText(data))
	var f fileLicence
	for _, c := range licenceClasses {
		for i, line := range lines {
			if c.re.MatchString(line) {
				f.classes = append(f.classes, c.name)
				f.quotes = append(f.quotes, quote{file: rel, line: i + 1, text: cleanLine(line)})
				break
			}
		}
	}
	return f
}

// reLicenceFile names a package's own licence file.
var reLicenceFile = regexp.MustCompile(`(?i)^(licen[cs]e|copying)(\.[a-z]+)?$`)

// licenceFiles returns the licence files pkg ships, in path order.
func licenceFiles(t *tree, pkg string) []string {
	var out []string
	for _, rel := range t.packages[pkg] {
		if reLicenceFile.MatchString(path.Base(rel)) {
			out = append(out, rel)
		}
	}
	return out
}

// The GPL paragraph of the three MCP2515 headers, as the text between the box
// rules, and the MIT text that replaces it.
var mcpGPLParagraph = []string{
	"This program is free software; you can redistribute it and/or",
	"modify it under the terms of the GNU General Public License as published",
	"by the Free Software Foundation; either version 2 of the License, or",
	"(at your option) any later version.",
	"",
	"This program is distributed in the hope that it will be useful,",
	"but WITHOUT ANY WARRANTY; without even the implied warranty of",
	"MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the",
	"GNU General Public License for more details.",
	"",
	"You should have received a copy of the GNU General Public License",
	"along with this program; if not, write to the Free Software",
	"Foundation, Inc., 59 Temple Place, Suite 330, Boston, MA  02111-1307  USA",
}

var mitParagraphs = []string{
	"TERMS OF USE: MIT License",
	"Permission is hereby granted, free of charge, to any person obtaining a copy of this software and " +
		"associated documentation files (the \"Software\"), to deal in the Software without restriction, " +
		"including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, " +
		"and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, " +
		"subject to the following conditions:",
	"The above copyright notice and this permission notice shall be included in all copies or substantial " +
		"portions of the Software.",
	"THE SOFTWARE IS PROVIDED \"AS IS\", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT " +
		"LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO " +
		"EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER " +
		"IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR " +
		"THE USE OR OTHER DEALINGS IN THE SOFTWARE.",
}

// mcpLicense is the LICENSE file that replaces COPYING in the MCP2515 case
// folders.
const mcpLicense = `MIT License

Copyright (c) 2007 Stephen Moraco, KZ0Q

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
`

// relicense returns an MCP2515 source with the GPL paragraph of its header
// replaced by the MIT text. The file is UTF-16LE with a byte-order mark; the
// paragraph is found by its text, each of its lines must be exactly the GPL
// line framed by the header's box, and only the paragraph's bytes change: the
// replacement keeps the box, its width and the paragraph's line ending, and
// every byte before and after it is copied as it is.
func relicense(data []byte) ([]byte, error) {
	if len(data) < 2 || data[0] != 0xFF || data[1] != 0xFE {
		return nil, errors.New("not UTF-16LE with a byte-order mark")
	}
	units := make([]uint16, (len(data)-2)/2)
	for i := range units {
		units[i] = uint16(data[2+2*i]) | uint16(data[3+2*i])<<8
	}
	text := string(utf16.Decode(units))
	if !strings.Contains(text, mcpCopyright) {
		return nil, fmt.Errorf("no %q line", mcpCopyright)
	}
	first := strings.Index(text, "│  "+mcpGPLParagraph[0])
	if first < 0 {
		return nil, errors.New("no GPL paragraph")
	}
	eol := "\n"
	if i := strings.Index(text[first:], "\n"); i > 0 && text[first+i-1] == '\r' {
		eol = "\r\n"
	}
	lines := strings.SplitAfter(text[first:], eol)
	if len(lines) < len(mcpGPLParagraph) {
		return nil, errors.New("GPL paragraph cut short")
	}
	width := utf8.RuneCountInString(strings.TrimSuffix(lines[0], eol))
	end := first
	for i, want := range mcpGPLParagraph {
		line := strings.TrimSuffix(lines[i], eol)
		if utf8.RuneCountInString(line) != width || !strings.HasPrefix(line, "│") || !strings.HasSuffix(line, "│") {
			return nil, fmt.Errorf("GPL paragraph line %d is not framed by the box: %q", i+1, line)
		}
		inner := strings.TrimSuffix(strings.TrimPrefix(line, "│"), "│")
		if strings.TrimSpace(inner) != want {
			return nil, fmt.Errorf("GPL paragraph line %d reads %q, want %q", i+1, strings.TrimSpace(inner), want)
		}
		end += len(lines[i])
	}
	if strings.Contains(text[:first]+text[end:], "General Public License") {
		return nil, errors.New("GPL text outside the paragraph")
	}
	replacement := boxed(mitParagraphs, width, eol)
	prefix := utf16.Encode([]rune(text[:first]))
	para := utf16.Encode([]rune(text[first:end]))
	start := 2 + 2*len(prefix)
	stop := start + 2*len(para)
	var out bytes.Buffer
	out.Write(data[:start])
	for _, u := range utf16.Encode([]rune(replacement)) {
		out.WriteByte(byte(u))
		out.WriteByte(byte(u >> 8))
	}
	out.Write(data[stop:])
	return out.Bytes(), nil
}

// boxed lays paragraphs out as lines of the header box: each line is the
// vertical rule, two blanks, text padded to fill, and the rule again, width
// runes in all, with a blank box line between paragraphs.
func boxed(paragraphs []string, width int, eol string) string {
	inner := width - 2   // between the rules
	measure := inner - 3 // two blanks before the text, at least one after
	var b strings.Builder
	line := func(s string) {
		b.WriteString("│  " + s + strings.Repeat(" ", inner-2-utf8.RuneCountInString(s)) + "│" + eol)
	}
	for i, p := range paragraphs {
		if i > 0 {
			line("")
		}
		cur := ""
		for _, w := range strings.Fields(p) {
			switch {
			case cur == "":
				cur = w
			case utf8.RuneCountInString(cur)+1+utf8.RuneCountInString(w) <= measure:
				cur += " " + w
			default:
				line(cur)
				cur = w
			}
		}
		line(cur)
	}
	return b.String()
}

// grantlessSet returns, by digest, every .spin file of the tree that reserves
// all rights and grants nothing, with its copies.
func grantlessSet(t *tree, read func(string) ([]byte, error)) (map[string][]string, error) {
	out := map[string][]string{}
	for _, rel := range t.tops {
		data, err := read(rel)
		if err != nil {
			return nil, err
		}
		if grantless(data) {
			out[t.digest[rel]] = append(out[t.digest[rel]], rel)
		}
	}
	return out, nil
}

// excludedOnlyContent returns the digests of files that occur only in
// excluded packages, with their paths: content the import may not take from
// anywhere.
func excludedOnlyContent(t *tree) map[string][]string {
	inExcluded := map[string][]string{}
	elsewhere := map[string]bool{}
	for _, rel := range t.files {
		h := t.digest[rel]
		if isExcludedPackage(packageOf(rel)) {
			inExcluded[h] = append(inExcluded[h], rel)
		} else {
			elsewhere[h] = true
		}
	}
	for h := range inExcluded {
		if elsewhere[h] {
			delete(inExcluded, h)
		}
	}
	return inExcluded
}

// sortedKeys returns the keys of m in byte order.
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
