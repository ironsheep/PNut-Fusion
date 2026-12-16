package regress

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// rootedGraph is a graph that notes whether a root was named, which a
// program without methods never has, and counts the unclassed pins.
type rootedGraph struct {
	*dce.Graph
	rooted    bool
	unclassed int
}

func (g *rootedGraph) SetRoot(n dce.Node) { g.rooted = true; g.Graph.SetRoot(n) }

func (g *rootedGraph) AddPin(p dce.Pin) {
	if p.Reason == dce.Unclassed {
		g.unclassed++
	}
	g.Graph.AddPin(p)
}

// analysisSuites are the image-producing P2 cases no suite of P2Suites
// selects: the flattened INCLUDE programs, and the LOADER program the jest
// selection leaves out.
var analysisSuites = []Suite{
	{Name: "INCLUDE-flattened", Dir: "INCLUDE-tests/flattened", Args: fixed("-l", "-O")},
	{Name: "LOADER-unselected", Dir: "LOADER-tests", Args: fixed(listOpts...),
		Select: func(b string) bool { return strings.HasPrefix(b, "isp_dummy_flash") }},
}

// TestP2Analysis compiles every P2 corpus program with a .bin golden with
// the dead-code analysis recording, and marks what it recorded: the image
// must be the golden one, and the records must hold no internal error. A
// program with no methods has no root, and is counted apart. A program two
// suites select is compiled once.
//
//	PNUT_FUSION_REGRESS=1 go -C internal/regress test -run '^TestP2Analysis$'
func TestP2Analysis(t *testing.T) {
	if os.Getenv("PNUT_FUSION_REGRESS") == "" {
		t.Skip("regression suite is opt-in: set PNUT_FUSION_REGRESS=1 (see make regress)")
	}
	if os.Getenv("PNUT_FUSION_COMPILER") != "" {
		t.Skip("the analysis records in-process only")
	}
	var marked, noRoot, unclassed atomic.Int64
	t.Cleanup(func() {
		fmt.Printf("%s analysis: %d programs marked, %d without methods, %d unclassed pins\n",
			TargetP2.Name, marked.Load(), noRoot.Load(), unclassed.Load())
	})
	seen := make(map[string]bool)
	for _, suite := range append(slices.Clone(P2Suites), analysisSuites...) {
		var cases []string
		src := filepath.Join(corpusRoot, suite.Dir)
		for _, file := range suiteFiles(t, suite, src) {
			gold := strings.TrimSuffix(file, ".spin2") + ".bin.GOLD"
			if exists(gold) && !seen[gold] {
				seen[gold] = true
				cases = append(cases, caseName(src, file))
			}
		}
		if len(cases) == 0 {
			continue
		}
		t.Run(suite.Name, func(t *testing.T) {
			t.Parallel()
			dir := stageCorpus(t, suite.Dir)
			for _, file := range suiteFiles(t, suite, dir) {
				if !slices.Contains(cases, caseName(dir, file)) {
					continue
				}
				stem := strings.TrimSuffix(file, ".spin2")
				gold, err := os.ReadFile(stem + ".bin.GOLD")
				if err != nil {
					t.Fatal(err)
				}
				t.Run(caseName(dir, file), func(t *testing.T) {
					t.Parallel()
					g := &rootedGraph{Graph: &dce.Graph{}}
					inv := testkit.Invocation{Dir: dir, Version: "regress", Analysis: &compile.Analysis{Graph: g}}
					if r := inv.Run(suite.CommandLine(file)...); r.Code != 0 {
						t.Fatalf("exit %d: %s", r.Code, r.Stderr)
					}
					if bin, err := os.ReadFile(stem + ".bin"); err != nil || !bytes.Equal(bin, gold) {
						t.Errorf("the image is not the golden one (%v)", err)
					}
					unclassed.Add(int64(g.unclassed))
					if !g.rooted {
						noRoot.Add(1)
						return
					}
					if _, err := g.Mark(); err != nil {
						var internal *dce.InternalError
						if errors.As(err, &internal) {
							t.Fatalf("internal error: %v", err)
						}
						t.Fatalf("mark: %v", err)
					}
					marked.Add(1)
				})
			}
		})
	}
}
