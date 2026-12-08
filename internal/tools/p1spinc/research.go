package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/regress/spinc"
)

// The outcome names the research uses for one leg of one top.
const (
	identical       = "identical"
	bothFail        = "both-fail"
	sameSizeDiffers = "same-size-differs"
	sizeDiffers     = "size-differs"
	spincFails      = "spinc-fails"
	osFails         = "os-fails"
)

// group is a research case: a top and the other tops whose read sets are the
// same as its, which therefore compile alike.
type group struct {
	rep     string   // the top, as a path under All/
	members []string // every top of the group, rep among them
}

// resultRow is one line of the research's spinc run over the plain tree.
type resultRow struct {
	n                  string
	def, unused        string // outcomes of the default and the unused leg
	osDef, spincDef    int    // image sizes of the default leg
	osUnused, spincUsd int    // image sizes of the unused leg
	path               string
}

// tag is a class of the research's member lists a top belongs to.
type tag struct {
	class  string
	unused bool // a class of the unused leg only
}

// classFiles are the research's member lists, by file name, with the class
// each stands for. A list whose class starts with "?" is no class of the
// baseline: a member of it is reported, never given a class it does not have.
var classFiles = map[string]tag{
	"PI.txt":                               {"PI", false},
	"FLOATPREC.txt":                        {"FLOATPREC", false},
	"LABEL.txt":                            {"LABEL", false},
	"CHARSET-same-size.txt":                {"CHARSET", false},
	"CHARSET-size-differs.txt":             {"CHARSET", false},
	"CHARSET-reject.txt":                   {"CHARSET", false},
	"NEGCONST.txt":                         {"NEGCONST", false},
	"COMPACTVAR.txt":                       {"COMPACTVAR", false},
	"BITINC.txt":                           {"?BITINC", false},
	"REJ-DOCCOMMENT.txt":                   {"REJ-DOCCOMMENT", false},
	"REJ-ASSIGNSPACE.txt":                  {"REJ-ASSIGNSPACE", false},
	"REJ-ATAT.txt":                         {"REJ-ATAT", false},
	"REJ-BOM.txt":                          {"REJ-BOM", false},
	"REJ-BYTEBYTE.txt":                     {"REJ-BYTEBYTE", false},
	"REJ-CONSTLABEL.txt":                   {"REJ-CONSTLABEL", false},
	"REJ-DOTSPACE.txt":                     {"REJ-DOTSPACE", false},
	"REJ-BRACEDOT.txt":                     {"REJ-BRACEDOT", false},
	"U-F21b-suffix.txt":                    {"U-SUFFIX", true},
	"U-stub.txt":                           {"U-STUB", true},
	"U-dangling.txt":                       {"U-DANGLING", true},
	"U-spinc-removes-more-nondangling.txt": {"U-SPINC-MORE", true},
	"U-openspin-removes-more.txt":          {"U-OPENSPIN-MORE", true},
	"U-untagged.txt":                       {"?U-untagged", true},
}

// sensirion is the one top added to the research's cases by hand, when its
// float library was replaced by an MIT-licensed copy.
const sensirion = "Sensirion Demo/SensirionDemo.spin"

// research is the P1 corpus research's record of spinc against OpenSpin, read
// from its scratch folder.
type research struct {
	groups []group
	// notRun are the groups' tops outside the first spinc run, which was over
	// the plain tree: their results are in other, and their classes in the
	// reviewed table.
	notRun map[string]bool
	rows   map[string]resultRow // by path under All/
	tags   map[string][]tag     // by the row's n
	other  map[string]otherRow  // by top
}

// otherRow is the outcome of a top outside the first run.
type otherRow struct{ def, unused string }

// loadResearch reads the research files of the folder dir, the P1 research's
// scratch folder.
func loadResearch(dir string) (*research, error) {
	r := &research{notRun: map[string]bool{}, rows: map[string]resultRow{}, tags: map[string][]tag{}, other: map[string]otherRow{}}
	corpus := filepath.Join(dir, "corpus")

	var s11 struct {
		Kept [][2]json.RawMessage `json:"kept"`
	}
	if err := readJSON(filepath.Join(corpus, "s11-result.json"), &s11); err != nil {
		return nil, err
	}
	for _, k := range s11.Kept {
		var g group
		if err := json.Unmarshal(k[0], &g.rep); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(k[1], &g.members); err != nil {
			return nil, err
		}
		r.groups = append(r.groups, g)
	}
	r.groups = append(r.groups, group{rep: sensirion, members: []string{sensirion}})

	var notRun []string
	if err := readJSON(filepath.Join(corpus, "s14-not-run.json"), &notRun); err != nil {
		return nil, err
	}
	for _, top := range append(notRun, sensirion) {
		r.notRun[top] = true
	}

	var s15 [][3]json.RawMessage
	if err := readJSON(filepath.Join(corpus, "s15-result.json"), &s15); err != nil {
		return nil, err
	}
	for _, row := range s15 {
		var top string
		var legs map[string]json.RawMessage
		if err := json.Unmarshal(row[0], &top); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(row[2], &legs); err != nil {
			return nil, err
		}
		var o otherRow
		if err := json.Unmarshal(legs["d"], &o.def); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(legs["u"], &o.unused); err != nil {
			return nil, err
		}
		r.other[top] = o
	}

	if err := r.readResults(filepath.Join(dir, "spinc", "results.txt")); err != nil {
		return nil, err
	}
	// In the order of the file names, so a case's tags, and every list made of
	// them, come out the same on every run.
	for _, name := range slices.Sorted(maps.Keys(classFiles)) {
		if err := r.readClassList(filepath.Join(dir, "spinc", "classes", name), classFiles[name]); err != nil {
			return nil, err
		}
	}
	return r, nil
}

func readJSON(name string, v any) error {
	data, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// readLines calls fn for each non-blank line of the file name, split on "|".
func readLines(name string, fields int, fn func(f []string) error) error {
	file, err := os.Open(name)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	sc := bufio.NewScanner(file)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for line := 1; sc.Scan(); line++ {
		text := strings.TrimRight(sc.Text(), "\r\n")
		if strings.TrimSpace(text) == "" {
			continue
		}
		f := strings.Split(text, "|")
		if fields > 0 && len(f) != fields {
			return fmt.Errorf("%s:%d: want %d fields, got %d", name, line, fields, len(f))
		}
		if err := fn(f); err != nil {
			return fmt.Errorf("%s:%d: %w", name, line, err)
		}
	}
	return sc.Err()
}

// readResults reads results.txt: n|default|-u|ndiff_d|ndiff_u|osd|std|osu|stu|top.
func (r *research) readResults(name string) error {
	return readLines(name, 10, func(f []string) error {
		sizes := make([]int, 4)
		for i := range sizes {
			n, err := strconv.Atoi(f[5+i])
			if err != nil {
				return err
			}
			sizes[i] = n
		}
		row := resultRow{n: f[0], def: f[1], unused: f[2], osDef: sizes[0], spincDef: sizes[1], osUnused: sizes[2], spincUsd: sizes[3],
			path: strings.TrimPrefix(f[9], "./")}
		r.rows[row.path] = row
		return nil
	})
}

// readClassList reads one member list, n|top, and gives each n the tag t.
func (r *research) readClassList(name string, t tag) error {
	return readLines(name, 0, func(f []string) error {
		r.tags[f[0]] = append(r.tags[f[0]], t)
		return nil
	})
}

// kindOf is the kind of disagreement an outcome of the research is, or ""
// where the two compilers agreed. Where both compiled to images of different
// size, the sizes say which is the larger.
func kindOf(outcome string, osSize, spincSize int) (spinc.Kind, error) {
	switch outcome {
	case identical, bothFail:
		return "", nil
	case sameSizeDiffers:
		return spinc.ImageSameSize, nil
	case spincFails:
		return spinc.SpincRejects, nil
	case osFails:
		return spinc.OpenSpinRejects, nil
	case sizeDiffers:
		switch {
		case spincSize > osSize:
			return spinc.SpincLarger, nil
		case spincSize < osSize:
			return spinc.SpincSmaller, nil
		}
		return "", fmt.Errorf("sizes %d and %d are not different", osSize, spincSize)
	}
	return "", fmt.Errorf("unknown outcome %q", outcome)
}
