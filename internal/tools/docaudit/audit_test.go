package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/regress"
)

var (
	repo       string // the repository root
	testBinary string // the compiler built for these tests
)

// TestMain builds the compiler once: the audit's truth is the built binary,
// so the end-to-end tests run against one.
func TestMain(m *testing.M) {
	os.Exit(func() int {
		out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
		if err != nil {
			fmt.Fprintln(os.Stderr, "git rev-parse:", err)
			return 1
		}
		repo = strings.TrimSpace(string(out))
		dir, err := os.MkdirTemp("", "docaudit-test-")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		defer func() { _ = os.RemoveAll(dir) }()
		testBinary = filepath.Join(dir, "pnut-fusion")
		build := exec.Command("go", "build", "-ldflags", "-X main.version=9.9.9", "-o", testBinary, "./cmd/pnut-fusion")
		build.Dir = repo
		if msg, err := build.CombinedOutput(); err != nil {
			fmt.Fprintf(os.Stderr, "go build: %v\n%s", err, msg)
			return 1
		}
		return m.Run()
	}())
}

func realConfig() Config {
	return Config{Root: repo, Binary: testBinary, Corpus: filepath.Join(repo, "testdata", "p2"), List: gitList}
}

func runAudit(cfg Config) (code int, stdout, stderr string) {
	var out, errw bytes.Buffer
	code = run(cfg, &out, &errw)
	return code, out.String(), errw.String()
}

// documentsPrinted returns the document paths in a report's scope list.
func documentsPrinted(t *testing.T, report string) []string {
	t.Helper()
	var docs []string
	for _, l := range strings.Split(report, "\n") {
		if strings.HasPrefix(l, "    ") {
			docs = append(docs, strings.TrimSpace(l))
		}
		if strings.HasPrefix(l, "truth") {
			break
		}
	}
	return docs
}

// TestScopeReconcilesWithGit requires the printed scope to be every markdown
// file git tracks or would track (not ignored) less the named working areas,
// measured here with git itself.
func TestScopeReconcilesWithGit(t *testing.T) {
	code, out, errw := runAudit(realConfig())
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errw)
	}
	tracked, err := exec.Command("git", "-C", repo, "ls-files", "--cached", "--others", "--exclude-standard", "*.md").Output()
	if err != nil {
		t.Fatal(err)
	}
	listed := strings.Fields(string(tracked))
	slices.Sort(listed)
	var want []string
	for _, p := range slices.Compact(listed) {
		if !strings.HasPrefix(p, "planning/") && !strings.HasPrefix(p, ".claude/") && !strings.HasPrefix(p, "testdata/") {
			want = append(want, p)
		}
	}
	got := documentsPrinted(t, out)
	if len(want) == 0 {
		t.Fatal("git lists no user-facing documents; the reconciliation is meaningless")
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("printed scope %v, git lists %v", got, want)
	}
	if header := fmt.Sprintf("documents: %d ", len(want)); !strings.Contains(out, header) {
		t.Errorf("report does not state %q:\n%s", header, out)
	}
}

// seeded copies every in-scope document into a temporary root, applies edit
// to the named ones, and returns a configuration that audits the copies.
func seeded(t *testing.T, edit map[string]func(string) string) Config {
	t.Helper()
	root := t.TempDir()
	tracked, err := gitList(repo)
	if err != nil {
		t.Fatal(err)
	}
	audited, _ := scope(tracked)
	for _, p := range audited {
		text, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(p)))
		if err != nil {
			t.Fatal(err)
		}
		if f := edit[p]; f != nil {
			text = []byte(f(string(text)))
		}
		dst := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, text, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cfg := realConfig()
	cfg.Root = root
	cfg.List = func(string) ([]string, error) { return tracked, nil }
	return cfg
}

func appendTo(text string) func(string) string {
	return func(s string) string { return s + "\n" + text + "\n" }
}

// findingsOf returns the report lines of one class that mention needle.
func findingsOf(report, class, needle string) []string {
	var out []string
	for _, l := range strings.Split(report, "\n") {
		if strings.HasPrefix(l, class+" ") && strings.Contains(l, needle) {
			out = append(out, l)
		}
	}
	return out
}

func mustRun(t *testing.T, cfg Config) string {
	t.Helper()
	code, out, errw := runAudit(cfg)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errw)
	}
	return out
}

func TestSeededStaleHelpLineIsAnOrphan(t *testing.T) {
	listLine := regexp.MustCompile(`(?m)^  -l, --list +.*$`)
	cfg := seeded(t, map[string]func(string) string{
		"CommandLine.md": func(s string) string {
			if !listLine.MatchString(s) {
				t.Fatal("CommandLine.md has no '-l, --list' help line to make stale")
			}
			return listLine.ReplaceAllString(s, "  -l, --list                  Write listing files next to the output")
		},
	})
	out := mustRun(t, cfg)
	got := findingsOf(out, classOrphan, "Write listing files next to the output")
	if len(got) != 1 || !strings.Contains(got[0], "CommandLine.md:") || !strings.Contains(got[0], "closest help line") {
		t.Errorf("want one ORPHAN naming the stale line, with its closest help line; got %q\n%s", got, out)
	}
}

func TestSeededTranscriptCopyIsADuplicate(t *testing.T) {
	cfg := seeded(t, map[string]func(string) string{
		"docs/architecture.md": appendTo("```text\nOutput of the compiler:\nline one of a transcript\nline two of a transcript\n```"),
		"hw-probes/README.md":  appendTo("```text\nOutput of the compiler:\nline one of a transcript\nline two of a transcript\n```"),
	})
	out := mustRun(t, cfg)
	got := findingsOf(out, classDuplicate, "Output of the compiler:")
	if len(got) != 1 || !strings.Contains(got[0], "docs/architecture.md:") || !strings.Contains(got[0], "hw-probes/README.md:") {
		t.Errorf("want one DUPLICATE naming both documents; got %q\n%s", got, out)
	}
}

func TestSeededWrongCaseCountIsACount(t *testing.T) {
	cases, err := regress.CaseCount(filepath.Join(repo, "testdata", "p2"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := seeded(t, map[string]func(string) string{
		"README.md": appendTo(fmt.Sprintf("The regression corpus has %d cases.\n\nThe golden corpus has %d cases.", cases-1, cases)),
	})
	out := mustRun(t, cfg)
	if got := findingsOf(out, classCount, fmt.Sprintf("%d cases", cases-1)); len(got) != 1 {
		t.Errorf("want one COUNT for the wrong number; got %q\n%s", got, out)
	}
	if got := findingsOf(out, classCount, fmt.Sprintf("%d cases\"", cases)); len(got) != 0 {
		t.Errorf("the right number was reported: %q", got)
	}
}

// TestEachCheckSeesItsSeed covers the other phrasings and the quoted commands,
// each beside a control that is right and must not be reported.
func TestEachCheckSeesItsSeed(t *testing.T) {
	cases, err := regress.CaseCount(filepath.Join(repo, "testdata", "p2"))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, class, seed, bad string
	}{
		{"option count", classCount, "The tool takes 3 options.", "3 options"},
		{"spin range", classCount, "It compiles Spin2 v41–v54 sources.", "Spin2 v41–v54"},
		{"pass tally", classCount, fmt.Sprintf("The golden run passes %d/%d pass.", cases, cases-1), fmt.Sprintf("%d/%d pass", cases, cases-1)},
		{"unknown long option", classOrphan, "```\npnut-fusion --frobnicate x.spin2\n```", "--frobnicate"},
		{"unknown short option", classOrphan, "```\n$ pnut-ts -vZ x.spin2\n```", "-Z"},
		{"option entry not in the table", classOrphan, "```\n  --nonesuch <n>      Does nothing\n```", "--nonesuch"},
		{"option entry with a stale description", classOrphan, "```\n  -d, --debug                 Compile with TRACE\n```", "Compile with TRACE"},
		{"quoted message the binary does not print", classOrphan, "It reports `Zorbled <name>.map` when done.", "Zorbled"},
		{"quoted version line", classOrphan, "```text\npnut-fusion v1.2.3 (Spin2 v41–v54)\n```", "v54"},
	}
	controls := "The corpus has the right number of cases. It reports `Wrote <name>.map`.\n```\npnut-fusion -vl -D FOO -o out -- x.spin2\n  -d, --debug                 Compile with DEBUG\n```"
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := seeded(t, map[string]func(string) string{"README.md": appendTo(controls + "\n" + tt.seed)})
			out := mustRun(t, cfg)
			if got := findingsOf(out, tt.class, tt.bad); len(got) != 1 {
				t.Errorf("want one %s mentioning %q; got %q\n%s", tt.class, tt.bad, got, out)
			}
			for _, ok := range []string{"-vl", "FOO", "Compile with DEBUG\"", "-D", "Wrote"} {
				if got := findingsOf(out, classOrphan, ok); len(got) != 0 {
					t.Errorf("the control %q was reported: %q", ok, got)
				}
			}
		})
	}
}

func TestEmptyScopeFails(t *testing.T) {
	for name, tracked := range map[string][]string{
		"nothing tracked":     nil,
		"only excluded areas": {"planning/plan.md", ".claude/notes.md", "testdata/p2/x/README.md"},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := realConfig()
			cfg.List = func(string) ([]string, error) { return tracked, nil }
			code, out, errw := runAudit(cfg)
			if code == 0 {
				t.Errorf("an empty scope exited 0:\n%s", out)
			}
			if !strings.Contains(errw, "no documents in scope") {
				t.Errorf("stderr does not say why: %q", errw)
			}
			if strings.Contains(out, "summary:") {
				t.Errorf("an empty scope printed a verdict:\n%s", out)
			}
		})
	}
}

func TestCouldNotRunFails(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent")
	tests := map[string]func(*Config){
		"missing binary":   func(c *Config) { c.Binary = missing },
		"missing corpus":   func(c *Config) { c.Corpus = missing },
		"git list failure": func(c *Config) { c.List = func(string) ([]string, error) { return nil, fmt.Errorf("no repository") } },
		"unreadable doc": func(c *Config) {
			c.List = func(string) ([]string, error) { return []string{"absent.md"}, nil }
			c.Root = t.TempDir()
		},
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := realConfig()
			mutate(&cfg)
			code, out, errw := runAudit(cfg)
			if code == 0 {
				t.Errorf("exit 0 though the audit could not run:\n%s", out)
			}
			if errw == "" {
				t.Error("no reason on stderr")
			}
			if strings.Contains(out, "summary:") {
				t.Errorf("a verdict was printed though the audit could not run:\n%s", out)
			}
		})
	}
}

func TestFindingsDoNotChangeTheExitStatus(t *testing.T) {
	cfg := seeded(t, map[string]func(string) string{"README.md": appendTo("```\npnut-fusion --frobnicate\n```")})
	code, out, _ := runAudit(cfg)
	if code != 0 || len(findingsOf(out, classOrphan, "--frobnicate")) != 1 {
		t.Errorf("exit %d with a finding, want 0 and the finding:\n%s", code, out)
	}
}

// TestStrictExitsOneOnAnyFinding runs the same seeded finding with and
// without -strict, and a clean tree under -strict.
func TestStrictExitsOneOnAnyFinding(t *testing.T) {
	cfg := seeded(t, map[string]func(string) string{"README.md": appendTo("```\npnut-fusion --frobnicate\n```")})
	cfg.Strict = true
	code, out, errw := runAudit(cfg)
	if code != 1 || len(findingsOf(out, classOrphan, "--frobnicate")) != 1 || !strings.Contains(errw, "findings under -strict") {
		t.Errorf("strict with a finding: exit %d, stderr %q, want 1 naming the findings:\n%s", code, errw, out)
	}
	clean := seeded(t, nil)
	clean.Strict = true
	if code, out, errw := runAudit(clean); code != 0 {
		t.Errorf("strict on unmodified documents: exit %d (%s):\n%s", code, errw, out)
	}
}

// TestRealDocumentsAreAuditedWithoutTrouble is the standing use: the tracked
// documents run, and the examined counts show that checks had something to
// look at.
func TestRealDocumentsAreAuditedWithoutTrouble(t *testing.T) {
	out := mustRun(t, realConfig())
	if !strings.Contains(out, "1 help, 1 version") {
		t.Errorf("CommandLine.md's help and version blocks were not recognised:\n%s", out)
	}
	if !strings.Contains(out, "summary:") {
		t.Errorf("no summary:\n%s", out)
	}
}

func TestSplitFindsFencedBlocks(t *testing.T) {
	text := "intro\n```text\na\n\nb\n```\nprose 893 cases\n  ```\n  c\n  ```\n"
	blocks, prose := split(Doc{Path: "x.md", Text: text})
	if len(blocks) != 2 || strings.Join(blocks[0].Lines, "|") != "a||b" || blocks[0].Line != 3 || blocks[1].Lines[0] != "  c" {
		t.Errorf("blocks = %+v", blocks)
	}
	for _, p := range prose {
		if p.Text == "a" || strings.TrimSpace(p.Text) == "c" {
			t.Errorf("fenced text came out as prose: %+v", p)
		}
	}
}

func TestUnknownOptionsReadsWordsAsCommanderDoes(t *testing.T) {
	known := optionSet([]string{"-d, --debug", "-l, --list", "-o, --output <name>", "-D, --Define <symbol...>"})
	tests := []struct {
		args string
		want int
	}{
		{"-dl x.spin2", 0},
		{"-Dfoo x.spin2", 0},
		{"-o out -- -x", 0},
		{"-lq x.spin2", 1},
		{"--output=a --nope x", 1},
		{"-d # -x is only a comment", 0},
	}
	for _, tt := range tests {
		if got := unknownOptions(tt.args, known); len(got) != tt.want {
			t.Errorf("unknownOptions(%q) = %q, want %d", tt.args, got, tt.want)
		}
	}
}
