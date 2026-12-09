package cli_test

import (
	"os"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// commandLineDoc is the user page that holds the one copy of the help text.
const commandLineDoc = "../../CommandLine.md"

// docVersion is the version whose help CommandLine.md shows.
const docVersion = "0.2.0"

// usageBlock returns the first ```text block after the "## Usage" heading
// of CommandLine.md, with the LF that ends its last line.
func usageBlock(t *testing.T) string {
	t.Helper()
	doc, err := os.ReadFile(commandLineDoc)
	if err != nil {
		t.Fatal(err)
	}
	_, after, ok := strings.Cut(string(doc), "\n## Usage\n")
	if !ok {
		t.Fatalf("%s has no ## Usage section", commandLineDoc)
	}
	_, block, ok := strings.Cut(after, "```text\n")
	if !ok {
		t.Fatalf("%s: no ```text block under ## Usage", commandLineDoc)
	}
	block, _, ok = strings.Cut(block, "\n```\n")
	if !ok {
		t.Fatalf("%s: the usage block is not closed", commandLineDoc)
	}
	return block + "\n"
}

// TestHelpMatchesCommandLineDoc checks that --help writes exactly the usage
// block of CommandLine.md, whatever the terminal: the layout is fixed at
// 80 columns.
func TestHelpMatchesCommandLineDoc(t *testing.T) {
	want := usageBlock(t)
	for _, flag := range []string{"-h", "--help"} {
		r := testkit.Invocation{Dir: t.TempDir(), Version: docVersion}.Run(flag)
		if r.Code != 0 {
			t.Errorf("%s: exit code %d, want 0", flag, r.Code)
		}
		if r.Stdout != want {
			t.Errorf("%s: stdout differs from the usage block in %s\n got: %q\nwant: %q", flag, commandLineDoc, r.Stdout, want)
		}
		if r.Stderr != "" {
			t.Errorf("%s: stderr %q, want none", flag, r.Stderr)
		}
	}
}
