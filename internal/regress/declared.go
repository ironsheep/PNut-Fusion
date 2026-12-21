package regress

import (
	"fmt"
	"io"
	"sort"
)

// Declarations maps a case path to the reason PNut-Fusion's output for that
// case deliberately differs from its golden: one line that says what each
// compiler does, readable on its own, since it is printed with the case. A case
// path is "<suite>/<name>", the case's subtest name below TestP2 (for
// example "OBJ/spin_test10" or "LARGE/BLDC-Motor-drv/isp_hdmi_debug"), or
// "INCLUDE/<name>" for a case of TestP2Include.
//
// A declared case passes when it differs from its golden and fails when
// it matches, so an entry cannot outlive the difference it declares.
type Declarations map[string]string

// Declared is the list the golden suites apply to the in-process compiler.
var Declared = Declarations{}

// Verdict is the outcome of one case once the declarations are applied.
type Verdict int

const (
	// Match means the case matches its golden and is not declared.
	Match Verdict = iota
	// DeclaredDifference means the case differs and is declared; it is
	// reported on a declared line and passes.
	DeclaredDifference
	// StaleDeclaration means the case is declared but matches its golden.
	StaleDeclaration
	// UndeclaredDifference means the case differs and is not declared.
	UndeclaredDifference
)

// Fails reports whether the verdict fails the case.
func (v Verdict) Fails() bool {
	return v == StaleDeclaration || v == UndeclaredDifference
}

// Verdict judges casePath given whether its output differed from its golden.
func (d Declarations) Verdict(casePath string, differs bool) Verdict {
	_, declared := d[casePath]
	switch {
	case differs && declared:
		return DeclaredDifference
	case differs:
		return UndeclaredDifference
	case declared:
		return StaleDeclaration
	default:
		return Match
	}
}

// Unknown returns, sorted, the declared case paths that are not in cases.
// Such an entry would never be judged, so it could go stale unnoticed.
func (d Declarations) Unknown(cases []string) []string {
	known := make(map[string]bool, len(cases))
	for _, c := range cases {
		known[c] = true
	}
	var unknown []string
	for c := range d {
		if !known[c] {
			unknown = append(unknown, c)
		}
	}
	sort.Strings(unknown)
	return unknown
}

// declarationsFor is the list a run against runner applies. PNut-Fusion's
// compiler gets it, in-process or as a binary; a reference compiler gets none,
// since the reference pnut-ts must match every golden.
func declarationsFor(runner Runner) Declarations {
	if isOwn(runner) {
		return Declared
	}
	return nil
}

// reporter is the part of testing.TB a case's verdict is reported through.
type reporter interface {
	Helper()
	Errorf(format string, args ...any)
	Logf(format string, args ...any)
}

// settle reports one case: problems are its differences from its golden,
// empty when it matched. A declared difference is written to out as
// "declared: <case> (<id>)" and its problems are only logged; a stale
// declaration and an undeclared difference fail through r.
func (d Declarations) settle(r reporter, out io.Writer, casePath string, problems []string) {
	r.Helper()
	switch d.Verdict(casePath, len(problems) > 0) {
	case Match:
	case DeclaredDifference:
		_, _ = fmt.Fprintf(out, "declared: %s (%s)\n", casePath, d[casePath])
		for _, p := range problems {
			r.Logf("%s", p)
		}
	case StaleDeclaration:
		r.Errorf("declared as %s but matches its golden: remove it from the declared list", d[casePath])
	case UndeclaredDifference:
		for _, p := range problems {
			r.Errorf("%s", p)
		}
	}
}
