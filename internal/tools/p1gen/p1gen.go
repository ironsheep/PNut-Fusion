// Package p1gen makes the P1 corpus inputs that are too large to commit.
//
// A manifest names such an input with a gen line: the file's path in its case,
// the sha256 it must have, a generator and the generator's arguments
// (p1corpus.Generated). The manifest is the only list of them; this package
// holds the generators and nothing else about any case. The harness and the
// golden capture tool call Write to make a case's inputs in a staging folder
// before a compile, and Verify holds every generator to its manifest digests.
//
// Generators are deterministic functions of their arguments: they stream bytes
// to a writer and read no clock, environment or map order, so a file is the
// same on every host.
package p1gen

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// generator writes one input from its arguments.
type generator struct {
	args int // the number of arguments it takes
	emit func(w io.Writer, n []int) error
}

// generators maps each manifest generator name to its implementation.
var generators = map[string]generator{
	"doc-fill":            {1, docFill},
	"list-fill":           {2, listFill},
	"var-list":            {1, varList},
	"dat-labels":          {1, datLabels},
	"dat-label-lines":     {1, datLabelLines},
	"dat-label-lines-dup": {1, datLabelLinesDup},
	"zero-bytes":          {1, zeroBytes},
}

// Generate writes the input g describes to w.
func Generate(w io.Writer, g p1corpus.Generated) error {
	return generate(generators, w, g)
}

func generate(gens map[string]generator, w io.Writer, g p1corpus.Generated) error {
	gen, ok := gens[g.Generator]
	if !ok {
		return fmt.Errorf("unknown generator %q", g.Generator)
	}
	if len(g.Args) != gen.args {
		return fmt.Errorf("generator %s takes %d argument(s), the manifest gives %d", g.Generator, gen.args, len(g.Args))
	}
	n := make([]int, len(g.Args))
	for i, a := range g.Args {
		v, err := strconv.Atoi(a)
		if err != nil || v < 0 {
			return fmt.Errorf("generator %s: argument %q is not a non-negative integer", g.Generator, a)
		}
		n[i] = v
	}
	bw := bufio.NewWriterSize(w, 1<<16)
	if err := gen.emit(bw, n); err != nil {
		return fmt.Errorf("generator %s: %w", g.Generator, err)
	}
	return bw.Flush()
}

// Write makes the input g describes under caseDir, a case folder in a staging
// copy, creating the folder and any folder on the input's path. It never
// replaces an existing file.
func Write(caseDir string, g p1corpus.Generated) (err error) {
	dst := filepath.Join(caseDir, filepath.FromSlash(g.Path))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	return Generate(f, g)
}

// WriteCase makes every generated input of c under caseDir.
func WriteCase(caseDir string, c p1corpus.Case) error {
	for _, g := range c.Generated {
		if err := Write(caseDir, g); err != nil {
			return fmt.Errorf("%s/%s: %w", c.Name, g.Path, err)
		}
	}
	return nil
}

// Digest returns the lower-case hex sha256 of the input g describes.
func Digest(g p1corpus.Generated) (string, error) {
	return digest(generators, g)
}

func digest(gens map[string]generator, g p1corpus.Generated) (string, error) {
	h := sha256.New()
	if err := generate(gens, h, g); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Verify regenerates every generated input of the manifest m and compares its
// sha256 with the manifest's. area labels the messages. It reports every input
// that differs or cannot be made, each naming area, case and path, and returns
// the number of inputs it checked.
func Verify(area string, m *p1corpus.Manifest) (int, error) {
	return verify(generators, area, m)
}

func verify(gens map[string]generator, area string, m *p1corpus.Manifest) (int, error) {
	var errs []error
	checked := 0
	for _, c := range m.Cases {
		for _, g := range c.Generated {
			checked++
			label := path.Join(area, c.Name, g.Path)
			got, err := digest(gens, g)
			switch {
			case err != nil:
				errs = append(errs, fmt.Errorf("%s (manifest line %d): %w", label, g.Line, err))
			case got != g.SHA256:
				errs = append(errs, fmt.Errorf("%s (manifest line %d): generated sha256 %s, manifest has %s", label, g.Line, got, g.SHA256))
			}
		}
	}
	return checked, errors.Join(errs...)
}

// name36 is the label "l" followed by i as four base-36 digits, low digit last.
func name36(dst []byte, i int) []byte {
	const digits = "0123456789abcdefghijklmnopqrstuvwxyz"
	dst = append(dst, 'l', 0, 0, 0, 0)
	for k := 4; k >= 1; k-- {
		dst[len(dst)-5+k] = digits[i%36]
		i /= 36
	}
	return dst
}

// datLabels is a method and a DAT section of n labels, one per line.
func datLabels(w io.Writer, a []int) error {
	if _, err := io.WriteString(w, "PUB main\n  return 0\n\nDAT\n"); err != nil {
		return err
	}
	return writeLabels(w, a[0])
}

func writeLabels(w io.Writer, n int) error {
	var line []byte
	for i := 0; i < n; i++ {
		line = append(name36(line[:0], i), '\n')
		if _, err := w.Write(line); err != nil {
			return err
		}
	}
	return nil
}

// listFill is a DAT section of n labels followed by a last label of the given
// length (arguments n, length). The last label is z followed by q.
func listFill(w io.Writer, a []int) error {
	n, last := a[0], a[1]
	if last < 1 {
		return errors.New("the last label needs a length of at least 1")
	}
	if _, err := io.WriteString(w, "PUB main\n  return 0\n\nDAT\n  long 1, 2, 3, 4\n"); err != nil {
		return err
	}
	if err := writeLabels(w, n); err != nil {
		return err
	}
	_, err := io.WriteString(w, "z"+strings.Repeat("q", last-1)+"\n")
	return err
}

// docFill is a run of documentation comment lines that is 2,000,000 bytes less
// drop long, then a method header. No line is left a single byte long.
func docFill(w io.Writer, a []int) error {
	const (
		total   = 2_000_000
		width   = 998 // x's per full line
		fullLen = width + 2
	)
	t := total - a[0]
	if t < 0 {
		return errors.New("drop exceeds the 2,000,000 byte total")
	}
	q, r := t/fullLen, t%fullLen
	if r == 1 {
		q--
		r += fullLen
	}
	full := "'' " + strings.Repeat("x", width) + "\n"
	for i := 0; i < q; i++ {
		if _, err := io.WriteString(w, full); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(w, "'' "+strings.Repeat("x", max(r-2, 0))+"\n"); err != nil {
		return err
	}
	_, err := io.WriteString(w, "PUB first(a, b) : r\n")
	return err
}

// varList is a VAR section of count long declarations, each name 256
// characters: V, the index as five digits, then A's.
func varList(w io.Writer, a []int) error {
	if _, err := io.WriteString(w, "VAR\n"); err != nil {
		return err
	}
	for i := 0; i < a[0]; i++ {
		head := fmt.Sprintf("V%05d", i)
		if len(head) > 256 {
			return fmt.Errorf("index %d does not fit a 256 character name", i)
		}
		if _, err := io.WriteString(w, "  long "+head+strings.Repeat("A", 256-len(head))+"\n"); err != nil {
			return err
		}
	}
	_, err := io.WriteString(w, "\nPUB main\n  return 0\n")
	return err
}

// datLabelLines is n lines "DAT L<i>", i from 1, then a method.
func datLabelLines(w io.Writer, a []int) error {
	if err := writeDatLines(w, a[0]); err != nil {
		return err
	}
	_, err := io.WriteString(w, "PUB main\n  return\n")
	return err
}

// datLabelLinesDup is datLabelLines with a second "DAT L1" before the method.
func datLabelLinesDup(w io.Writer, a []int) error {
	if err := writeDatLines(w, a[0]); err != nil {
		return err
	}
	_, err := io.WriteString(w, "DAT L1\nPUB main\n  return\n")
	return err
}

func writeDatLines(w io.Writer, n int) error {
	var line []byte
	for i := 1; i <= n; i++ {
		line = strconv.AppendInt(append(line[:0], "DAT L"...), int64(i), 10)
		line = append(line, '\n')
		if _, err := w.Write(line); err != nil {
			return err
		}
	}
	return nil
}

// zeroBytes is n zero bytes.
func zeroBytes(w io.Writer, a []int) error {
	var block [1 << 12]byte
	for n := a[0]; n > 0; {
		k := min(n, len(block))
		if _, err := w.Write(block[:k]); err != nil {
			return err
		}
		n -= k
	}
	return nil
}
