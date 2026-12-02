package regress

import (
	"path/filepath"
	"regexp"
	"strings"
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
	// FlowLarge is FlowExcept without the absence check; a file is a
	// case only if its .lst.GOLD exists.
	FlowLarge
	// FlowPreproc is PREPROC-tests (.pre required, .lst/.bin when gold exists).
	FlowPreproc
	// FlowFullPreproc is FULL/preprocessTESTs (.pre only, '#' and "'" excluded).
	FlowFullPreproc
	// FlowResolver is SHORT/resolverTESTs (.resolv, CompareResolver).
	FlowResolver
)

// Suite describes one ported jest suite.
type Suite struct {
	Name string // subtest name, matches the jest suite directory
	Dir  string // corpus directory under testdata/p2
	// Glob is the file pattern within Dir (default "*.spin2").
	Glob string
	// Select reports whether a basename (no extension) is a case.
	// Nil selects every file the glob matched.
	Select func(base string) bool
	// Args returns the options placed before "-- <file>".
	Args func(base, dir string) []string
	Flow Flow
	// Compare lists the artifact extensions FlowGolden checks.
	Compare []string
	// CheckAbsent enables FlowExcept's "no GOLD means no artifact" rule.
	CheckAbsent bool
}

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
	elementOpts     = []string{"-v", "-l", "-O", "--regression", "element"}
	elementDbgOpts  = []string{"-d", "-v", "-l", "-O", "--regression", "element"}
	exceptDbgPrefix = []string{"debug_", "isp_", "coverage_debug_"}
)

// P2Suites is the P2 regression corpus as PNut-TS runs it. Option strings,
// selections and compared artifacts are copied from src/tests/*/*.test.ts.
var P2Suites = []Suite{
	{Name: "CON", Dir: "CON-tests", Select: notPre, Flow: FlowGolden,
		Args: fixed("-v", "-l", "--regression", "element"), Compare: []string{".lst"}},
	{Name: "SPIN", Dir: "SPIN-tests", Flow: FlowGolden, Args: fixed(elementOpts...), Compare: lstObjBin},
	{Name: "ENCODING", Dir: "ENCODING-tests", Flow: FlowGolden, Args: fixed(elementOpts...), Compare: lstObjBin},
	{Name: "VAR", Dir: "VAR-tests", Flow: FlowGolden, Args: fixed(elementOpts...), Compare: lstObjBin},
	{Name: "DAT-PASM", Dir: "DAT-PASM-tests", Flow: FlowGolden, Args: fixed(elementOpts...), Compare: lstObjBin},
	{Name: "OBJ", Dir: "OBJ-tests", Flow: FlowGolden, Args: fixed(elementOpts...), Compare: lstObjBin,
		Select: func(b string) bool { return !reGenChild.MatchString(b) }},
	{Name: "EXT", Dir: "EXT-tests", Flow: FlowGolden, Args: fixed(elementOpts...), Compare: []string{".lst", ".obj"},
		Select: func(b string) bool { return notPre(b) && !strings.Contains(b, "v44") }},
	{Name: "DBG", Dir: "DBG-tests", Select: notPre, Flow: FlowGolden, Args: fixed(elementDbgOpts...), Compare: lstObjBin},
	{Name: "DBG-CROP", Dir: "DBG-CROP-tests", Select: notPre, Flow: FlowGolden, Args: fixed(elementDbgOpts...), Compare: lstObjBin},
	{Name: "COL", Dir: "COL-tests", Select: notPre, Flow: FlowGolden, Args: fixed(elementDbgOpts...), Compare: lstObjBin},
	{Name: "FLASH", Dir: "FLASH-tests", Select: notPre, Flow: FlowGolden,
		Args: fixed("-v", "-l", "-O", "-F", "--regression", "element"), Compare: []string{".lst", ".obj", ".bin", ".flash"}},
	{Name: "LOADER", Dir: "LOADER-tests", Flow: FlowGolden, Args: fixed(elementOpts...), Compare: lstObjBin,
		// jest drops isp_dummy_flash* only when the glob matched more than one file.
		Select: func(b string) bool { return !strings.HasPrefix(b, "isp_dummy_flash") }},
	{Name: "LANG-FEAT", Dir: "LANG-FEAT-tests", Flow: FlowGolden, Args: fixed(elementOpts...), Compare: lstObjBin,
		Select: func(b string) bool {
			return notPre(b) && (strings.HasPrefix(b, "field_") || strings.HasPrefix(b, "struct_") ||
				(reLangFeatGen.MatchString(b) && !strings.Contains(b, "__")))
		}},
	{Name: "LANG-VER", Dir: "LANG-VER-tests", Select: notPre, Flow: FlowGolden, Compare: lstObjBin,
		Args: func(b, _ string) []string {
			if b == "spin_builtin_math_v51" {
				return elementOpts
			}
			return elementDbgOpts
		}},
	{Name: "V52A", Dir: "V52A-tests", Select: notPre, Flow: FlowGolden, Compare: lstObjBin,
		Args: func(b, _ string) []string {
			if strings.Contains(strings.ToLower(b), "debug") {
				return elementDbgOpts
			}
			return elementOpts
		}},
	{Name: "COV", Dir: "COV-tests", Select: notPre, Flow: FlowGolden, Compare: lstObjBin,
		Args: func(b, _ string) []string {
			if hasAnyPrefixOf(b, exceptDbgPrefix...) || b == "coverage_clock_003" {
				return []string{"-v", "-l", "-d", "-O", "--regression", "element"}
			}
			return []string{"-v", "-l", "-O", "--regression", "element"}
		}},
	{Name: "EXCEPT-debug", Dir: "EXCEPT-tests", Flow: FlowExcept,
		Select: func(b string) bool { return hasAnyPrefixOf(b, exceptDbgPrefix...) && !reExceptChild.MatchString(b) },
		Args:   fixed("-d", "--regression", "element")},
	{Name: "EXCEPT", Dir: "EXCEPT-tests", Flow: FlowExcept, CheckAbsent: true,
		Select: func(b string) bool { return !hasAnyPrefixOf(b, exceptDbgPrefix...) && !reExceptChild.MatchString(b) },
		Args:   fixed("--regression", "element")},
	{Name: "LARGE", Dir: "LARGE-tests", Glob: "*/*.spin2", Flow: FlowLarge,
		Args: func(b, _ string) []string {
			if hasAnyPrefixOf(b, "flash_fs_demo", "demo_octo", "demo_p2gw", "demo_180", "demo_quad") {
				return []string{"-d", "-O", "-l", "--regression", "element"}
			}
			return []string{"-O", "-l", "--regression", "element"}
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
