package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// coveredColour is the one colour of every executed block in the annotated
// source; go tool cover shades a block by its execution count, from grey to
// green, and the counts differ from run to run.
const coveredColour = "rgb(20, 236, 155)"

// legendHTML replaces go tool cover's legend, which shows the ten shades.
const legendHTML = `<div id="legend">
					<span>not tracked</span>
					<span class="cov0">not covered</span>
					<span class="cov1">covered</span>
				</div>`

var (
	// A block's span carries its class and its execution count.
	spanCount   = regexp.MustCompile(`(<span class="cov\d+") title="\d+"`)
	spanCovered = regexp.MustCompile(`<span class="cov[1-9]\d*"`)
	cssRule     = regexp.MustCompile(`\.cov(\d+) \{[^}]*\}[ \t]*\n?`)
	legendDiv   = regexp.MustCompile(`(?s)<div id="legend">.*?</div>`)
)

// normalizeCoverHTML turns the page go tool cover -html writes into a function
// of the set of executed blocks alone: no block shows its count, every executed
// block has the one class cov1, and cov0 stays the class of a block that never
// ran.
func normalizeCoverHTML(page string) string {
	page = spanCount.ReplaceAllString(page, "$1")
	page = spanCovered.ReplaceAllLiteralString(page, `<span class="cov1"`)
	page = cssRule.ReplaceAllStringFunc(page, func(s string) string {
		n, _ := strconv.Atoi(cssRule.FindStringSubmatch(s)[1])
		switch n {
		case 0:
			return s
		case 1:
			return ".cov1 { color: " + coveredColour + " }\n"
		}
		return ""
	})
	return legendDiv.ReplaceAllLiteralString(page, legendHTML)
}

// coverHTML runs go tool cover -html over the profile, in the module at root,
// and returns the normalized page. It writes nothing but a temporary file.
func coverHTML(root, profile string) ([]byte, error) {
	tmp, err := os.MkdirTemp("", "covercheck-html-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	raw := filepath.Join(tmp, "coverage.html")
	cmd := exec.Command("go", "tool", "cover", "-html="+profile, "-o", raw)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("go tool cover -html: %w: %s", err, strings.TrimSpace(string(out)))
	}
	page, err := os.ReadFile(raw)
	if err != nil {
		return nil, err
	}
	return []byte(normalizeCoverHTML(string(page))), nil
}
