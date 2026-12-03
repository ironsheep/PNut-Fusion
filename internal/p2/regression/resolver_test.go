package regression_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/p2/regression"
	"github.com/ironsheep/PNut-Fusion/internal/regress"
)

// resolverGold is the resolver report pnut-ts writes, from the regression
// corpus.
const resolverGold = "../../../testdata/p2/SHORT/resolverTESTs/dumpTables.resolv.GOLD"

// TestResolverReport compares the report with pnut-ts's, as the regression
// suite does: the header, which carries the date, is left out.
func TestResolverReport(t *testing.T) {
	out := filepath.Join(t.TempDir(), "dumpTables.resolv")
	if err := os.WriteFile(out, regression.ResolverReport(time.Now()), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := regress.CompareResolver(out, resolverGold); err != nil {
		t.Error(err)
	}
}

// TestResolverReportFolds pins that every operation of the report folds:
// none shows the result an error gives.
func TestResolverReportFolds(t *testing.T) {
	report := string(regression.ResolverReport(time.Now()))
	if n := strings.Count(report, "= 0x"); n != 185 {
		t.Errorf("report has %d operations, want 185", n)
	}
	if strings.Contains(report, "0xDEADF00D") {
		t.Errorf("an operation failed:\n%s", report)
	}
}

func TestResolverReportFrame(t *testing.T) {
	report := string(regression.ResolverReport(time.Date(2024, 2, 7, 0, 0, 0, 0, time.UTC)))
	const head = "' Report for resolver testing\n' Run: 02/07/2024\n#\n' ---------------------------------------\n[001] "
	if !strings.HasPrefix(report, head) {
		t.Errorf("report starts %q, want %q", report[:len(head)], head)
	}
	const tail = "[185] 0x00000000, 0x00000001, op_logor           = 0xFFFFFFFF\n' ---------------------------------------\n"
	if !strings.HasSuffix(report, tail) {
		t.Errorf("report ends %q, want %q", report[len(report)-len(tail):], tail)
	}
}

func TestResolverName(t *testing.T) {
	for _, tc := range []struct{ dir, base, want string }{
		{".", "dumpTables.spin2", "dumpTables.resolv"},
		{"sub", "top.spin2", "sub/top.resolv"},
		{".", "FOO.SPIN2", "FOO.SPIN2.resolv"},
	} {
		if got := regression.ResolverName(tc.dir, tc.base); got != tc.want {
			t.Errorf("ResolverName(%q, %q) = %q, want %q", tc.dir, tc.base, got, tc.want)
		}
	}
}
