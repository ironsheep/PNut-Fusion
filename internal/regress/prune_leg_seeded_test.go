package regress

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/tools/dcrprune/prunetree"
)

// The pruned-program leg is shown able to fail: each of its rules is broken in a
// program of a few lines, by a tool or a compiler made to err, and the leg must
// name the program and the rule. The programs are written to a folder of the
// test, so none of this needs the corpus.

const (
	seedTop = `VAR
  long used
  byte flag

OBJ
  live : "live"

PUB main() | v
  v := live.twice(2)
  used := v
  flag := 1
`
	seedTopDead = seedTop + `
PRI neverCalled()
  used := 7
`
	seedLive = `PUB twice(n) : r
  r := n * 2
`
	seedLiveDead = seedLive + `
PUB unusedHere() : r
  r := 0
`
)

// seedProgram writes the files to a new folder and returns the program whose top
// is top.spin2 in it.
func seedProgram(t *testing.T, name string, files map[string]string) legAProgram {
	t.Helper()
	dir := t.TempDir()
	for file, text := range files {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return legAProgram{name: name, dir: dir, top: "top.spin2"}
}

// seedCheck is the leg on the in-process compiler with the real tool and no
// listed exception.
func seedCheck() legACheck {
	return legACheck{runner: InProcess{Bare: true}, prune: prunetree.Prune}
}

// problemWith fails t unless one of the failures the outcome gives for p holds
// text, and every failure names the program.
func problemWith(t *testing.T, p legAProgram, o legAOutcome, text string) {
	t.Helper()
	failures := o.failures(p.name)
	for _, f := range failures {
		if !strings.HasPrefix(f, p.name+": ") {
			t.Errorf("the failure does not name the program: %q", f)
		}
	}
	if !slices.ContainsFunc(failures, func(f string) bool { return strings.Contains(f, text) }) {
		t.Errorf("no failure holds %q: %q", text, failures)
	}
}

// tweakRunner is a compiler whose answers are changed after it gives them.
type tweakRunner struct {
	Runner
	tweak func(dir string, args []string, r Result) Result
}

func (w tweakRunner) Run(dir string, args []string) Result {
	return w.tweak(dir, args, w.Runner.Run(dir, args))
}

// outputOf is the file the command line writes its image to.
func outputOf(args []string) string {
	i := slices.Index(args, "-o")
	return args[i+1]
}

// Programs that make the leg's rules true pass it: one removal in a program that
// has some, and a program with nothing to remove, whose image is the default.
func TestLegAPassesRightPrograms(t *testing.T) {
	dead := seedProgram(t, "P2/seed/dead", map[string]string{"top.spin2": seedTopDead, "live.spin2": seedLiveDead})
	o := seedCheck().check(t, dead)
	if len(o.problems) != 0 || o.removed != 2 || o.identical {
		t.Errorf("a program with two removals: %+v", o)
	}
	plain := seedProgram(t, "P2/seed/plain", map[string]string{"top.spin2": seedTop, "live.spin2": seedLive})
	o = seedCheck().check(t, plain)
	if len(o.problems) != 0 || o.removed != 0 || !o.identical {
		t.Errorf("a program with nothing to remove: %+v", o)
	}
}

// A tree with one deletion more than the report lists makes an image that is not
// the -u one, and the leg says so. A report that lists one removal fewer than the
// tree deletes is a difference of its own.
func TestLegAFailsAWrongRemoval(t *testing.T) {
	files := map[string]string{"top.spin2": seedTopDead, "live.spin2": seedLiveDead}
	extra := seedProgram(t, "P2/seed/one-deletion-more", files)
	c := seedCheck()
	c.prune = func(cfg prunetree.Config) (*prunetree.Result, error) {
		res, err := prunetree.Prune(cfg)
		if err != nil {
			return nil, err
		}
		top := filepath.Join(cfg.Out, "top.spin2")
		text, err := os.ReadFile(top)
		if err != nil {
			return nil, err
		}
		cut := strings.Replace(string(text), "  flag := 1\n", "", 1)
		if cut == string(text) {
			t.Fatal("the seeded deletion found nothing to delete")
		}
		return res, os.WriteFile(top, []byte(cut), 0o644)
	}
	o := c.check(t, extra)
	problemWith(t, extra, o, "the pruned tree")
	problemWith(t, extra, o, "they differ")

	unlisted := seedProgram(t, "P2/seed/one-removal-unlisted", files)
	c.prune = func(cfg prunetree.Config) (*prunetree.Result, error) {
		res, err := prunetree.Prune(cfg)
		if err == nil {
			res.Removed = res.Removed[1:]
		}
		return res, err
	}
	o = c.check(t, unlisted)
	problemWith(t, unlisted, o, "the report itemises 2 removals and the tree deletes 1")
}

// A program with nothing removed makes the default image. The leg holds a
// program to that when the tool deletes nothing from it: one extra uncalled PRI,
// which -u removes, makes an image that is not the default one, and the tool that
// does not see the PRI is caught by the identity rule.
func TestLegAIdentityInvariantFails(t *testing.T) {
	plain := seedProgram(t, "P2/seed/plain", map[string]string{"top.spin2": seedTop, "live.spin2": seedLive})
	if o := seedCheck().check(t, plain); len(o.problems) != 0 || !o.identical {
		t.Fatalf("the program with nothing to remove: %+v", o)
	}
	extra := seedProgram(t, "P2/seed/one-uncalled-pri", map[string]string{"top.spin2": seedTopDead, "live.spin2": seedLive})
	if o := seedCheck().check(t, extra); len(o.problems) != 0 || o.removed != 1 || o.identical {
		t.Fatalf("with the real tool the extra PRI is one removal and the rule does not apply: %+v", o)
	}
	c := seedCheck()
	c.prune = func(cfg prunetree.Config) (*prunetree.Result, error) {
		res, err := prunetree.Prune(cfg)
		if err == nil {
			res.Removed = nil
		}
		return res, err
	}
	o := c.check(t, extra)
	problemWith(t, extra, o, "nothing was removed")
	if o.identical {
		t.Error("a program with an image that is not the default one is counted identical")
	}
}

// An image made with -u that is larger than the default one fails the leg, and so
// does a listed program whose image is not larger.
func TestLegAFailsAnImageLargerThanDefault(t *testing.T) {
	p := seedProgram(t, "P2/seed/larger", map[string]string{"top.spin2": seedTopDead, "live.spin2": seedLiveDead})
	c := seedCheck()
	c.runner = tweakRunner{Runner: c.runner, tweak: func(_ string, args []string, r Result) Result {
		if slices.Contains(args, "-u") {
			image, err := os.ReadFile(outputOf(args))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(outputOf(args), append(image, make([]byte, 1<<12)...), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return r
	}}
	o := c.check(t, p)
	problemWith(t, p, o, "larger than the default one")

	c.larger = map[string]string{p.name: "seeded"}
	o = c.check(t, p)
	if !o.larger || slices.ContainsFunc(o.problems, func(s string) bool { return strings.Contains(s, "larger than the default one") }) {
		t.Errorf("a listed program whose image is larger is counted, not failed on its size: %+v", o)
	}

	same := seedProgram(t, "P2/seed/listed-but-not-larger", map[string]string{"top.spin2": seedTop, "live.spin2": seedLive})
	listed := seedCheck()
	listed.larger = map[string]string{same.name: "seeded"}
	problemWith(t, same, listed.check(t, same), "is in the list of those whose -u image is larger")
}

// A variable whose removal would move a later long off its alignment is kept, so
// the -u image is the default one and not a larger one: nothing is removed, the
// report lists the variable as kept for the long, and no program needs to be in
// the list of larger images.
func TestLegAKeepsAVariableForAlignment(t *testing.T) {
	const top = `VAR
  byte one
  byte pad[7]
  long b

PUB main()
  one := 1
  b := one + 1
`
	p := seedProgram(t, "P2/seed/misaligned", map[string]string{"top.spin2": top})
	o := seedCheck().check(t, p)
	if len(o.problems) != 0 || o.removed != 0 || o.aligned != 1 || !o.identical || o.larger {
		t.Errorf("a variable kept for the alignment of a long: %+v", o)
	}
}

// A diagnostic the -u compile gives and the default one does not fails the leg.
func TestLegAFailsAnEmitDiagnostic(t *testing.T) {
	p := seedProgram(t, "P2/seed/diagnostic", map[string]string{"top.spin2": seedTop, "live.spin2": seedLive})
	c := seedCheck()
	c.runner = tweakRunner{Runner: c.runner, tweak: func(_ string, args []string, r Result) Result {
		if slices.Contains(args, "-u") {
			r.Stderr = append(r.Stderr, "top.spin2:1: error: seeded\r\n"...)
		}
		return r
	}}
	problemWith(t, p, c.check(t, p), "gives a diagnostic the default compile does not")
}

// A program the compiler does not compile at all fails the leg, by name, and one
// the compiler refuses by default and is listed is counted.
func TestLegAFailsAProgramThatDoesNotCompile(t *testing.T) {
	p := seedProgram(t, "P2/seed/broken", map[string]string{"top.spin2": "PUB main()\n  x := (\n"})
	problemWith(t, p, seedCheck().check(t, p), "does not compile by default")
	c := seedCheck()
	c.refused = map[string]string{p.name: "seeded"}
	if o := c.check(t, p); len(o.problems) != 0 || !o.refused {
		t.Errorf("a listed refusal: %+v", o)
	}
	ok := seedProgram(t, "P2/seed/compiles", map[string]string{"top.spin2": seedTop, "live.spin2": seedLive})
	c.refused = map[string]string{ok.name: "seeded"}
	problemWith(t, ok, c.check(t, ok), "refused by default, and it compiles")
}

// A program whose pruned tree cannot be written is reported by name with the
// construct, and fails the leg unless it is in the pinned list, in which case it
// is counted.
func TestLegAReportsAnUnwritableTree(t *testing.T) {
	p := seedProgram(t, "P2/seed/unwritable", map[string]string{
		"top.spin2": "VAR\n  long used, ...\n       spare\n\nPUB main()\n  used := 1\n",
	})
	o := seedCheck().check(t, p)
	problemWith(t, p, o, "the pruned tree cannot be written")
	problemWith(t, p, o, "SPARE")
	if !o.unwritable || o.pinned {
		t.Errorf("an unwritable tree: %+v", o)
	}
	c := seedCheck()
	c.pinned = map[string]string{p.name: "seeded"}
	o = c.check(t, p)
	if len(o.problems) != 0 || !o.unwritable || !o.pinned {
		t.Errorf("a pinned unwritable tree: %+v", o)
	}
	var totals legATotals
	totals.add(p.name, o)
	if got := totals.report("P2", 0); !strings.Contains(got, "1 trees unwritable (1 pinned)") || !strings.Contains(got, "unwritable: "+p.name) {
		t.Errorf("the summary does not name the unwritable program: %q", got)
	}
}

// The committed lists name programs of the corpus and give a reason for each.
func TestLegAListsHaveReasons(t *testing.T) {
	for name, list := range map[string]map[string]string{"pinned": legAPinned, "larger": legALarger, "refused": legARefused} {
		for program, reason := range list {
			if strings.TrimSpace(reason) == "" {
				t.Errorf("%s list: %s has no reason", name, program)
			}
		}
	}
}
