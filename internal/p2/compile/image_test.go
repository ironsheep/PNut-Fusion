package compile_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/p2/clock"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compose"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
	"github.com/ironsheep/PNut-Fusion/internal/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/regress"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// corpusRoot is the golden corpus, read only.
const corpusRoot = "../../../testdata/p2"

// corpusCase is a golden case: a source in a suite's folder, built with
// the options its suite gives it.
type corpusCase struct {
	suite string
	dir   string // the suite's folder, absolute or relative to the working directory
	base  string // the source's name without .spin2
	args  []string
}

func (c corpusCase) path(ext string) string { return filepath.Join(c.dir, c.base+ext) }

// name is the name the case runs under.
func (c corpusCase) name() string { return c.suite + "/" + c.base }

var (
	rePub = regexp.MustCompile(`(?im)^\s*(pub|pri)\b`)
	reObj = regexp.MustCompile(`(?im)^\s*obj\b`)
	reDat = regexp.MustCompile(`(?im)^\s*dat\b`)
)

// imageStage is the stage of the compiler a case's .bin needs: 7 for a PASM
// image, 8 for a program with methods. A DEBUG or flash build, a program
// with an OBJ block, and a program with no DAT and no method are no stage
// of the plain composition, and give 0.
func (c corpusCase) imageStage() (int, error) {
	if slices.Contains(c.args, "-d") || slices.Contains(c.args, "-F") || slices.Contains(c.args, "--pass") {
		return 0, nil
	}
	data, err := os.ReadFile(c.path(".spin2"))
	if err != nil {
		return 0, err
	}
	text := source.Decode(data)
	switch {
	case reObj.MatchString(text):
		return 0, nil
	case rePub.MatchString(text):
		return 8, nil
	case reDat.MatchString(text):
		return 7, nil
	}
	return 0, nil
}

// imageCases returns the cases of the corpus that have an object file and
// an image to reproduce, and no DEBUG, flash or child objects: the cases of
// stages 7 and 8.
func imageCases(t testing.TB) []corpusCase {
	t.Helper()
	var out []corpusCase
	for _, s := range regress.P2Suites {
		if s.Flow != regress.FlowGolden && s.Flow != regress.FlowPreproc {
			continue
		}
		dir := filepath.Join(corpusRoot, s.Dir)
		files, err := filepath.Glob(filepath.Join(dir, "*.spin2"))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			base := strings.TrimSuffix(filepath.Base(f), ".spin2")
			if s.Select != nil && !s.Select(base) {
				continue
			}
			c := corpusCase{suite: s.Name, dir: dir, base: base}
			if s.Args != nil {
				c.args = s.Args(base, dir)
			}
			if !exists(c.path(".obj.GOLD")) || !exists(c.path(".bin.GOLD")) {
				continue
			}
			if stage, err := c.imageStage(); err != nil {
				t.Fatal(err)
			} else if stage != 0 {
				out = append(out, c)
			}
		}
	}
	return out
}

// debugCases returns the cases of the corpus built with DEBUG that have an
// object file to reproduce, and no child objects.
func debugCases(t testing.TB) []corpusCase {
	t.Helper()
	var out []corpusCase
	for _, s := range regress.P2Suites {
		if s.Flow != regress.FlowGolden || s.Args == nil {
			continue
		}
		dir := filepath.Join(corpusRoot, s.Dir)
		files, err := filepath.Glob(filepath.Join(dir, "*.spin2"))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			base := strings.TrimSuffix(filepath.Base(f), ".spin2")
			if s.Select != nil && !s.Select(base) {
				continue
			}
			c := corpusCase{suite: s.Name, dir: dir, base: base, args: s.Args(base, dir)}
			if !slices.Contains(c.args, "-d") || !exists(c.path(".obj.GOLD")) {
				continue
			}
			data, err := os.ReadFile(c.path(".spin2"))
			if err != nil {
				t.Fatal(err)
			}
			if !reObj.MatchString(source.Decode(data)) {
				out = append(out, c)
			}
		}
	}
	return out
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// option returns the values the case's arguments give the option flag.
func (c corpusCase) option(flag string) []string {
	var out []string
	for i, a := range c.args {
		if a == flag && i+1 < len(c.args) {
			out = append(out, c.args[i+1])
		}
	}
	return out
}

// tokens preprocesses and lexes the case's source as a build of it does.
func (c corpusCase) tokens() ([]token.Token, error) {
	toks, _, err := c.lex()
	return toks, err
}

// lex is tokens, and returns the preprocessed source the tokens are of.
func (c corpusCase) lex() ([]token.Token, *source.Document, error) {
	name := c.base + ".spin2"
	tree := source.Tree{Root: c.dir}
	lines, err := tree.Load(name)
	if err != nil {
		return nil, nil, err
	}
	reg := &source.Registry{}
	res := preproc.Run(lines, preproc.Env{
		File:        name,
		Tree:        tree,
		Registry:    reg,
		Version:     "test",
		Clock:       func() time.Time { return time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC) },
		Defines:     upper(c.option("-D")),
		Undefines:   upper(c.option("-U")),
		IncludeDirs: c.option("-I"),
	})
	if res.Err != nil {
		return nil, nil, res.Err
	}
	toks, err := token.Lex(res.Doc)
	return toks, res.Doc, err
}

func upper(ss []string) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = strings.ToUpper(s)
	}
	return out
}

// composeCase composes the image of the case from its golden object file and
// the clock its CON blocks give, and returns it with the program it came
// from.
func composeCase(c corpusCase) ([]byte, compose.Program, error) {
	toks, err := c.tokens()
	if err != nil {
		return nil, compose.Program{}, err
	}
	obj, err := os.ReadFile(c.path(".obj.GOLD"))
	if err != nil {
		return nil, compose.Program{}, err
	}
	prog, err := compile.ProgramOf(toks, obj, false)
	if err != nil {
		return nil, compose.Program{}, err
	}
	img, err := compose.Build(prog)
	return img, prog, err
}

// reListingClock matches the two symbol lines of a listing that give the
// clock setting.
//
// A listing's lines end with a CR, an LF or both, and a listing whose
// lines end with a CR alone has no line break between one symbol and the
// next, so the name ends at one of those, at the next TYPE, or at the end.
var reListingClock = regexp.MustCompile(`TYPE: CON_INT\s+VALUE: ([0-9A-F]{8})\s+NAME: (CLKMODE_|CLKFREQ_)(?:[\r\n]|TYPE:|$)`)

// checkListingClock requires the clock the case's constants give to be the
// one its golden listing records.
func checkListingClock(c corpusCase, cfg clock.Config) error {
	lst, err := os.ReadFile(c.path(".lst.GOLD"))
	if err != nil {
		return nil // a case without a listing has no clock to compare
	}
	found := 0
	for _, m := range reListingClock.FindAllStringSubmatch(string(lst), -1) {
		var v uint32
		if _, err := fmt.Sscanf(m[1], "%X", &v); err != nil {
			return err
		}
		want := cfg.Mode
		if m[2] == "CLKFREQ_" {
			want = cfg.Freq
		}
		if v != want {
			return fmt.Errorf("%s is %#x, the golden listing has %#x", m[2], want, v)
		}
		found++
	}
	if found != 2 {
		return fmt.Errorf("the golden listing has %d clock symbols, want 2", found)
	}
	return nil
}

// checkCase composes the case's image and compares it with its golden
// image, and its clock with the golden listing's. It returns the first
// difference.
func checkCase(c corpusCase) error {
	got, prog, err := composeCase(c)
	if err != nil {
		return err
	}
	if err := checkListingClock(c, prog.Clock); err != nil {
		return err
	}
	want, err := os.ReadFile(c.path(".bin.GOLD"))
	if err != nil {
		return err
	}
	if bytes.Equal(got, want) {
		return nil
	}
	at := 0
	for at < len(got) && at < len(want) && got[at] == want[at] {
		at++
	}
	return fmt.Errorf("image differs from .bin.GOLD at byte %#x (%d bytes, want %d)", at, len(got), len(want))
}

// TestImagesReproduceTheGoldenBins composes every stage 7 and 8 case from
// its golden object file and requires its golden .bin, byte for byte.
func TestImagesReproduceTheGoldenBins(t *testing.T) {
	cases := imageCases(t)
	var pasm, spin int
	for _, c := range cases {
		if stage, _ := c.imageStage(); stage == 7 {
			pasm++
		} else {
			spin++
		}
	}
	// The corpus has dozens of each; far fewer means cases were dropped.
	if pasm < 40 || spin < 100 {
		t.Fatalf("%d PASM and %d Spin cases found", pasm, spin)
	}
	t.Logf("composed %d PASM cases (stage 7) and %d Spin cases (stage 8)", pasm, spin)
	for _, c := range cases {
		t.Run(c.name(), func(t *testing.T) {
			if err := checkCase(c); err != nil {
				t.Error(err)
			}
		})
	}
}

// TestFlippedObjectByteFailsTheComparison checks the check: with one byte of
// a golden object flipped in a scratch copy of a case, the image differs from
// its golden image.
func TestFlippedObjectByteFailsTheComparison(t *testing.T) {
	first := map[string]corpusCase{}
	for _, c := range imageCases(t) {
		if _, ok := first[c.suite]; !ok {
			first[c.suite] = c
		}
	}
	for _, suite := range []string{"SPIN", "DAT-PASM"} {
		c, ok := first[suite]
		if !ok {
			t.Fatalf("no %s case", suite)
		}
		scratch := corpusCase{suite: c.suite, dir: t.TempDir(), base: c.base, args: c.args}
		for _, ext := range []string{".spin2", ".obj.GOLD", ".bin.GOLD"} {
			data, err := os.ReadFile(c.path(ext))
			if err != nil {
				t.Fatal(err)
			}
			if ext == ".obj.GOLD" {
				data[len(data)/2] ^= 0x01 // inside the code, which the image copies
			}
			if err := os.WriteFile(scratch.path(ext), data, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := checkCase(c); err != nil {
			t.Fatalf("%s: the unchanged case fails: %v", c.name(), err)
		}
		if err := checkCase(scratch); err == nil {
			t.Errorf("%s: a flipped object byte left the image equal to the golden image", c.name())
		}
	}
}

// TestClockSettingsOfTheCorpus names, for each way of setting the clock, a
// case that does, and requires the clock the golden image holds to be the
// clock the constants give. No case of the corpus defines _RCFAST; the
// default, which is it, stands in. A Spin program's interpreter holds the
// clock mode and frequency; a PASM program is preceded by a clock setter
// holding the mode, unless the mode is 0.
func TestClockSettingsOfTheCorpus(t *testing.T) {
	byName := map[string]corpusCase{}
	for _, c := range imageCases(t) {
		byName[c.name()] = c
	}
	for _, w := range []struct {
		how    string
		name   string
		define string // the definition the source must hold, or "" for none of them
	}{
		{"_CLKFREQ, in a PASM program", "CON/const_clock", `_clkfreq\s*=`},
		{"_XTLFREQ, with _CLKFREQ", "COV/coverage_clock_001", `_xtlfreq\s*=`},
		{"_XINFREQ", "CON/gen_acc_con_xinfreq_max", `_xinfreq\s*=`},
		{"_RCFAST, by default", "SPIN/gen_acc_spin_bwl_data_255", ""},
		{"_RCSLOW", "DAT-PASM/gen_cor_dat_rcslow_autoclk", `_rcslow\s*=`},
	} {
		c, ok := byName[w.name]
		if !ok {
			t.Errorf("%s: %s is not an image case", w.how, w.name)
			continue
		}
		src, err := os.ReadFile(c.path(".spin2"))
		if err != nil {
			t.Fatal(err)
		}
		defines := func(pattern string) bool {
			return regexp.MustCompile(`(?im)^[^']*\b` + pattern).Match(src)
		}
		switch {
		case w.define == "" && defines(`_(clkfreq|xtlfreq|xinfreq|rcfast|rcslow)\s*=`):
			t.Errorf("%s: %s defines a clock constant", w.how, w.name)
			continue
		case w.define != "" && !defines(w.define):
			t.Errorf("%s: %s does not define it", w.how, w.name)
			continue
		}
		gold, err := os.ReadFile(c.path(".bin.GOLD"))
		if err != nil {
			t.Fatal(err)
		}
		long := func(off int) uint32 { return binary.LittleEndian.Uint32(gold[off:]) }
		_, prog, err := composeCase(c)
		if err != nil {
			t.Errorf("%s: %v", w.how, err)
			continue
		}
		t.Logf("%s (%s): mode %#x, %d Hz", w.how, w.name, prog.Clock.Mode, prog.Clock.Freq)
		switch {
		case prog.Spin:
			if long(0x40) != prog.Clock.Mode || long(0x44) != prog.Clock.Freq {
				t.Errorf("%s: golden interpreter clock %#x, %d; the constants give %#x, %d",
					w.how, long(0x40), long(0x44), prog.Clock.Mode, prog.Clock.Freq)
			}
		case prog.Clock.Mode != 0:
			if long(0x38) != prog.Clock.Mode || long(0x34) != prog.Clock.Mode&^3 {
				t.Errorf("%s: golden clock setter mode %#x, %#x; the constants give %#x",
					w.how, long(0x34), long(0x38), prog.Clock.Mode)
			}
		}
		if w.define != "" && prog.Clock.Mode == 0 {
			t.Errorf("%s: the clock is the default", w.how)
		}
		if err := checkCase(c); err != nil {
			t.Errorf("%s: %v", w.how, err)
		}
	}
}
