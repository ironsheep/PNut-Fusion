package regress

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// Flow names the check sequence a suite runs for each source file. Each
// flow ports one family of PNut-TS jest suites (see the comments on the
// flow functions in p2_test.go).
type Flow int

const (
	// FlowGolden requires exit 0, then each artifact in Compare must
	// match its .GOLD.
	FlowGolden Flow = iota
	// FlowExcept compares whichever artifacts have a .GOLD, including
	// stderr as .errout, and optionally asserts that artifacts with no
	// .GOLD were not produced.
	FlowExcept
	// FlowLarge is FlowExcept without the absence check. Its suite sets
	// CaseGold, so a file without a .lst.GOLD is not a case.
	FlowLarge
	// FlowPreproc is PREPROC-tests (.pre required, .lst/.bin when gold exists).
	FlowPreproc
	// FlowFullPreproc is FULL/preprocessTESTs (.pre only, '#' and "'" excluded).
	FlowFullPreproc
	// FlowResolver is SHORT/resolverTESTs (.resolv, CompareResolver).
	FlowResolver
)

// Target is one Propeller generation as the harness sees it: the name of its
// golden test and the corpus that test reads.
type Target struct {
	Name string // "P1" or "P2"
	Root string // the corpus directory, a slash path from the repository root
}

// The two targets. Each suite's directory lies under its target's root: a
// Suite's under TargetP2.Root, a P1Suite's under TargetP1.Root.
var (
	TargetP2 = Target{Name: "P2", Root: "testdata/p2"}
	TargetP1 = Target{Name: "P1", Root: "testdata/p1"}
)

// Suite describes one ported jest suite of the P2 corpus. Its cases are the
// source files its glob and selection pick out.
type Suite struct {
	Name string // subtest name, matches the jest suite directory
	Dir  string // corpus directory under TargetP2.Root
	// Glob is the file pattern within Dir (default "*.spin2").
	Glob string
	// Select reports whether a basename (no extension) is a case.
	// Nil selects every file the glob matched.
	Select func(base string) bool
	// CaseGold, when set, names the artifact (".lst") whose .GOLD must
	// exist beside a selected file for the file to be a case. Files
	// without it are left out before any case is named, as jest leaves
	// them out before defining its tests.
	CaseGold string
	// Args returns the options placed before "-- <file>".
	Args func(base, dir string) []string
	Flow Flow
	// Compare lists the artifact extensions FlowGolden checks.
	Compare []string
	// CheckAbsent enables FlowExcept's "no GOLD means no artifact" rule.
	CheckAbsent bool
}

// CommandLine returns the arguments that compile file, one of the suite's
// .spin2 cases: the options Args gives it, then "--" and the file. This is
// the P2 argument builder; pnut-ts and pnuts read the same command
// line.
func (s Suite) CommandLine(file string) []string {
	base := strings.TrimSuffix(filepath.Base(file), ".spin2")
	return append(append([]string{}, s.Args(base, filepath.Dir(file))...), "--", file)
}

// P1Suite is one area directory of the P1 corpus. Its cases and their runs
// are the entries of the MANIFEST the directory holds (package p1corpus), so
// a P1 suite has no selection of its own, and a run reaches a compiler's
// command line through the translator of that compiler (package p1run for
// OpenSpin).
type P1Suite struct {
	Name string     // subtest name: the area, as P2 names its suites
	Dir  string     // area directory under TargetP1.Root
	Kind p1run.Kind // the kind of corpus, which some golden names depend on
}

// P1Suites is the P1 corpus, one suite per area of p1run.Areas.
var P1Suites = func() []P1Suite {
	suites := make([]P1Suite, len(p1run.Areas))
	for i, a := range p1run.Areas {
		suites[i] = P1Suite{Name: a.Name, Dir: a.Dir, Kind: a.Kind}
	}
	return suites
}()

func fixed(opts ...string) func(string, string) []string {
	return func(string, string) []string { return opts }
}

func notPre(base string) bool {
	return !strings.HasSuffix(base, "__pre") && !strings.HasSuffix(base, "-pre")
}

func hasAnyPrefixOf(s string, prefixes ...string) bool {
	return hasAnyPrefix(s, prefixes)
}

var (
	reGenChild      = regexp.MustCompile(`^gen_.*__`)
	reExceptChild   = regexp.MustCompile(`^(debug_)?gen_.*__`)
	reLangFeatGen   = regexp.MustCompile(`^gen_`)
	lstObjBin       = []string{".lst", ".obj", ".bin"}
	listOpts        = []string{"-v", "-l", "-O"}
	debugListOpts   = []string{"-d", "-v", "-l", "-O"}
	exceptDbgPrefix = []string{"debug_", "isp_", "coverage_debug_"}
)

// debugFirst returns the options opts for a case, with -d before them when its
// name starts with debug_.
func debugFirst(opts ...string) func(string, string) []string {
	return func(base, _ string) []string {
		if strings.HasPrefix(base, "debug_") {
			return append([]string{"-d"}, opts...)
		}
		return opts
	}
}

// P2Suites is the P2 regression corpus. LANG and LANG-EXCEPT are this
// project's own cases, one for each family of names and forms that no other
// suite proves. Every other row is a PNut-TS suite, run as PNut-TS runs it:
// selections and compared artifacts are copied from src/tests/*/*.test.ts, and
// so are the options, less the element report the jest suites also request: no
// suite compares that report.
var P2Suites = []Suite{
	{Name: "CON", Dir: "CON-tests", Select: notPre, Flow: FlowGolden,
		Args: fixed("-v", "-l"), Compare: []string{".lst"}},
	{Name: "SPIN", Dir: "SPIN-tests", Flow: FlowGolden, Args: fixed(listOpts...), Compare: lstObjBin},
	{Name: "ENCODING", Dir: "ENCODING-tests", Flow: FlowGolden, Args: fixed(listOpts...), Compare: lstObjBin},
	{Name: "VAR", Dir: "VAR-tests", Flow: FlowGolden, Args: fixed(listOpts...), Compare: lstObjBin},
	{Name: "DAT-PASM", Dir: "DAT-PASM-tests", Flow: FlowGolden, Args: fixed(listOpts...), Compare: lstObjBin,
		Select: func(b string) bool { return !reGenChild.MatchString(b) }},
	{Name: "OBJ", Dir: "OBJ-tests", Flow: FlowGolden, Args: fixed(listOpts...), Compare: lstObjBin,
		Select: func(b string) bool { return !reGenChild.MatchString(b) }},
	{Name: "EXT", Dir: "EXT-tests", Flow: FlowGolden, Args: fixed(listOpts...), Compare: []string{".lst", ".obj"},
		Select: func(b string) bool { return notPre(b) && !strings.Contains(b, "v44") }},
	{Name: "DBG", Dir: "DBG-tests", Flow: FlowGolden, Args: fixed(debugListOpts...), Compare: lstObjBin,
		Select: func(b string) bool { return notPre(b) && !reGenChild.MatchString(b) }},
	{Name: "DBG-CROP", Dir: "DBG-CROP-tests", Select: notPre, Flow: FlowGolden, Args: fixed(debugListOpts...), Compare: lstObjBin},
	{Name: "COL", Dir: "COL-tests", Select: notPre, Flow: FlowGolden, Args: fixed(debugListOpts...), Compare: lstObjBin},
	{Name: "FLASH", Dir: "FLASH-tests", Select: notPre, Flow: FlowGolden,
		Args: fixed("-v", "-l", "-O", "-F"), Compare: []string{".lst", ".obj", ".bin", ".flash"}},
	{Name: "LOADER", Dir: "LOADER-tests", Flow: FlowGolden, Args: fixed(listOpts...), Compare: lstObjBin,
		// jest drops isp_dummy_flash* only when the glob matched more than one file.
		Select: func(b string) bool { return !strings.HasPrefix(b, "isp_dummy_flash") }},
	{Name: "LANG-FEAT", Dir: "LANG-FEAT-tests", Flow: FlowGolden, Args: fixed(listOpts...), Compare: lstObjBin,
		Select: func(b string) bool {
			return notPre(b) && (strings.HasPrefix(b, "field_") || strings.HasPrefix(b, "struct_") ||
				(reLangFeatGen.MatchString(b) && !strings.Contains(b, "__")))
		}},
	{Name: "LANG-VER", Dir: "LANG-VER-tests", Select: notPre, Flow: FlowGolden, Compare: lstObjBin,
		Args: func(b, _ string) []string {
			if b == "spin_builtin_math_v51" {
				return listOpts
			}
			return debugListOpts
		}},
	{Name: "V52A", Dir: "V52A-tests", Select: notPre, Flow: FlowGolden, Compare: lstObjBin,
		Args: func(b, _ string) []string {
			if strings.Contains(strings.ToLower(b), "debug") {
				return debugListOpts
			}
			return listOpts
		}},
	{Name: "COV", Dir: "COV-tests", Select: notPre, Flow: FlowGolden, Compare: lstObjBin,
		Args: func(b, _ string) []string {
			if hasAnyPrefixOf(b, exceptDbgPrefix...) || b == "coverage_clock_003" {
				return []string{"-v", "-l", "-d", "-O"}
			}
			return []string{"-v", "-l", "-O"}
		}},
	{Name: "EXCEPT-debug", Dir: "EXCEPT-tests", Flow: FlowExcept,
		Select: func(b string) bool { return hasAnyPrefixOf(b, exceptDbgPrefix...) && !reExceptChild.MatchString(b) },
		Args:   fixed("-d")},
	{Name: "EXCEPT", Dir: "EXCEPT-tests", Flow: FlowExcept, CheckAbsent: true,
		Select: func(b string) bool { return !hasAnyPrefixOf(b, exceptDbgPrefix...) && !reExceptChild.MatchString(b) },
		Args:   fixed()},
	{Name: "LANG", Dir: "LANG-tests", Flow: FlowGolden, Args: debugFirst(listOpts...), Compare: lstObjBin,
		// A child_ source is an object that a case uses.
		Select: func(b string) bool { return !strings.HasPrefix(b, "child_") }},
	{Name: "LANG-EXCEPT", Dir: "LANG-EXCEPT-tests", Flow: FlowExcept, CheckAbsent: true, Args: debugFirst()},
	{Name: "LARGE", Dir: "LARGE-tests", Glob: "*/*.spin2", Flow: FlowLarge, CaseGold: ".lst",
		Args: func(b, _ string) []string {
			if hasAnyPrefixOf(b, "flash_fs_demo", "demo_octo", "demo_p2gw", "demo_180", "demo_quad") {
				return []string{"-d", "-O", "-l"}
			}
			return []string{"-O", "-l"}
		}},
	{Name: "PREPROC", Dir: "PREPROC-tests", Flow: FlowPreproc,
		Select: func(b string) bool { return notPre(b) && !strings.HasSuffix(b, ".byHandPre") },
		Args: func(b, dir string) []string {
			var extra []string
			switch b {
			case "include":
				extra = []string{"-I", filepath.Join(dir, "inc"), "--pass", "preprocess"}
			case "condCodeElse":
				extra = []string{"-D", "CLOCK_300MHZ"}
			case "condNestCodeCmdLn":
				extra = []string{"-D", "USE_PSRAM8", "-U", "USE_PSRAM16"}
			}
			return append(extra, "-v", "-l", "-i", "--regression", "preproc")
		}},
	{Name: "FULL-preproc", Dir: "FULL/preprocessTESTs", Flow: FlowFullPreproc,
		Args: func(_, dir string) []string {
			return []string{"-I", filepath.Join(dir, "inc"), "--regression", "preproc"}
		}},
	{Name: "FULL-resolver", Dir: "SHORT/resolverTESTs", Flow: FlowResolver,
		Args: fixed("--regression", "resolver")},
}
