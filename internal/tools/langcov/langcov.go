// Package langcov holds which elements of the two languages have been judged:
// for each name and form, how many cases of the regression suites compiled it
// to output that equalled an expected file. The suites collect it, and the
// coverage reports read it.
package langcov

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
)

// Basis is the kind of file a case's output was judged on.
type Basis string

const (
	// Golden is a file the reference compiler made.
	Golden Basis = "golden"
	// Reviewed is an expected file that corrects the reference's, held to a
	// reviewed entry of the corpus's ledger.
	Reviewed Basis = "reviewed"
)

// Item is one judged element.
type Item struct {
	Key langform.Key
	// Cases is how many cases compiled it, on either basis.
	Cases int
	// Case is the first of them in name order, of those judged on Basis.
	Case string
	// Basis is Golden when any of the cases was judged on a golden.
	Basis Basis
}

// Collector gathers the elements of judged cases. Its zero value is empty and
// ready to use, by many goroutines at once.
type Collector struct {
	mu    sync.Mutex
	cases map[langform.Key]map[string]Basis
}

// Add records that the case with the given name compiled keys, judged on basis.
// A case may be added more than once, as one that is compiled several ways is.
func (c *Collector) Add(name string, basis Basis, keys []langform.Key) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cases == nil {
		c.cases = make(map[langform.Key]map[string]Basis)
	}
	for _, k := range keys {
		if c.cases[k] == nil {
			c.cases[k] = make(map[string]Basis)
		}
		if c.cases[k][name] != Golden {
			c.cases[k][name] = basis
		}
	}
}

// Items returns what was added, in the order of the keys. It does not depend on
// the order of the calls.
func (c *Collector) Items() []Item {
	c.mu.Lock()
	defer c.mu.Unlock()
	items := make([]Item, 0, len(c.cases))
	for _, k := range slices.SortedFunc(maps.Keys(c.cases), langform.Compare) {
		it := Item{Key: k, Cases: len(c.cases[k])}
		for _, name := range slices.Sorted(maps.Keys(c.cases[k])) {
			if basis := c.cases[k][name]; it.Case == "" || it.Basis == Reviewed && basis == Golden {
				it.Case, it.Basis = name, basis
			}
		}
		items = append(items, it)
	}
	return items
}

// header is the first line of the file, its columns.
const header = "element\tcases\tfirst case\tbasis"

// Write writes items to the file path, which is either all there or not there.
func Write(path string, items []Item) error {
	var b strings.Builder
	fmt.Fprintln(&b, header)
	for _, it := range items {
		fmt.Fprintf(&b, "%s\t%d\t%s\t%s\n", it.Key, it.Cases, it.Case, it.Basis)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	part := path + ".part"
	if err := os.WriteFile(part, []byte(b.String()), 0o644); err != nil {
		return err
	}
	return os.Rename(part, path)
}

// Read reads a file Write wrote.
func Read(path string) ([]Item, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(path, data)
}

// Parse reads the text of a file Write wrote. Its errors call the file name.
func Parse(name string, data []byte) ([]Item, error) {
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if lines[0] != header {
		return nil, fmt.Errorf("%s: its first line is not the columns of a language record", name)
	}
	items := make([]Item, 0, len(lines)-1)
	for i, line := range lines[1:] {
		it, err := parseItem(line)
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", name, i+2, err)
		}
		items = append(items, it)
	}
	return items, nil
}

func parseItem(line string) (Item, error) {
	cols := strings.Split(line, "\t")
	if len(cols) != 4 {
		return Item{}, fmt.Errorf("%d columns, want 4", len(cols))
	}
	key, keyErr := langform.Parse(cols[0])
	cases, casesErr := strconv.Atoi(cols[1])
	if err := cmp.Or(keyErr, casesErr); err != nil {
		return Item{}, err
	}
	it := Item{Key: key, Cases: cases, Case: cols[2], Basis: Basis(cols[3])}
	if it.Cases < 1 || it.Case == "" || it.Basis != Golden && it.Basis != Reviewed {
		return Item{}, fmt.Errorf("%q names no judged case", line)
	}
	return it, nil
}
