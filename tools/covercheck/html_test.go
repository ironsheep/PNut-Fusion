package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleCoverHTML = `<style>
			.cov0 { color: rgb(192, 0, 0) }
.cov1 { color: rgb(128, 128, 128) }
.cov2 { color: rgb(116, 140, 131) }
.cov10 { color: rgb(20, 236, 155) }
</style>
<div id="legend">
	<span>not tracked</span>

	<span class="cov0">no coverage</span>
	<span class="cov1">low coverage</span>
	<span class="cov2">*</span>
	<span class="cov10">high coverage</span>
</div>
<pre class="file">
<span class="cov0" title="0">a()</span>
<span class="cov1" title="1">b()</span>
<span class="cov2" title="2">c()</span>
<span class="cov10" title="46010">d()</span>
</pre>`

func TestNormalizeCoverHTML(t *testing.T) {
	got := normalizeCoverHTML(sampleCoverHTML)
	if strings.Contains(got, "title=") {
		t.Errorf("a count survived:\n%s", got)
	}
	for _, want := range []string{
		`<span class="cov0">a()</span>`,
		`<span class="cov1">b()</span>`,
		`<span class="cov1">c()</span>`,
		`<span class="cov1">d()</span>`,
		".cov0 { color: rgb(192, 0, 0) }",
		".cov1 { color: " + coveredColour + " }",
		`<span>not tracked</span>`,
		`<span class="cov0">not covered</span>`,
		`<span class="cov1">covered</span>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("lacks %q:\n%s", want, got)
		}
	}
	for _, gone := range []string{"cov2", "cov10", "low coverage", "high coverage", "no coverage", "rgb(116"} {
		if strings.Contains(got, gone) {
			t.Errorf("still has %q:\n%s", gone, got)
		}
	}
	// Two runs of one covered set that differ only in their counts give one page.
	other := strings.NewReplacer(`class="cov10" title="46010"`, `class="cov3" title="9"`, `class="cov2" title="2"`, `class="cov7" title="800"`).Replace(sampleCoverHTML)
	if normalizeCoverHTML(other) != got {
		t.Error("the page still depends on the counts")
	}
}

func TestReportWritesNormalizedSource(t *testing.T) {
	f := newFixture(t)
	if code, _, errw := f.run(); code != 0 {
		t.Fatalf("check: exit %d: %s", code, errw)
	}
	if code, _, errw := f.run("-report", "docs/coverage", "-version", "0.1.0"); code != 0 {
		t.Fatalf("report: exit %d: %s", code, errw)
	}
	first := f.read("docs/coverage/0.1.0/coverage.html")
	if strings.Contains(first, "title=") || !strings.Contains(first, `class="cov0"`) || !strings.Contains(first, `class="cov1"`) {
		t.Errorf("coverage.html is not the normalized page:\n%s", first)
	}
	if code, _, errw := f.run("-report", "docs/coverage", "-version", "0.1.0"); code != 0 {
		t.Fatalf("second report: exit %d: %s", code, errw)
	}
	if f.read("docs/coverage/0.1.0/coverage.html") != first {
		t.Error("a second run changed coverage.html")
	}
}

func TestReportWithoutProfileWritesNoHTML(t *testing.T) {
	f := newFixture(t)
	if code, _, errw := f.run(); code != 0 {
		t.Fatalf("check: exit %d: %s", code, errw)
	}
	if err := os.Remove(filepath.Join(f.root, "dist/coverage/coverage.out")); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := f.run("-report", "docs/coverage", "-version", "0.1.0"); code == 0 {
		t.Error("a missing profile: exit 0")
	}
	if _, err := os.Stat(filepath.Join(f.root, "docs/coverage")); err == nil {
		t.Error("a report directory was written")
	}
}
