package cmdline

import (
	"reflect"
	"testing"
)

// TestFields checks the option values a parsed command line reports, keyed
// as commander keys them (pnut-ts's -v dump shows cacheDir, Define, pass).
func TestFields(t *testing.T) {
	o, err := Parse([]string{"-v", "--cache-dir", "c", "-D", "A", "--pass", "con-block", "-o", "", "x"})
	if err != nil {
		t.Fatal(err)
	}
	want := []Field{
		{"verbose", true},
		{"Define", []string{"A"}},
		{"cacheDir", "c"},
		{"pass", []string{"con-block"}},
	}
	if got := o.Fields(); !reflect.DeepEqual(got, want) {
		t.Errorf("Fields() = %v, want %v", got, want)
	}
}

// TestTableIsWellFormed checks the invariants the parser and help rely on:
// no flag names two options, every option that takes a value names it, and
// there is exactly one version row and one help row.
func TestTableIsWellFormed(t *testing.T) {
	seen := map[string]string{}
	counts := map[kind]int{}
	for _, opt := range table {
		counts[opt.kind]++
		for _, name := range []string{opt.short, opt.long} {
			if name == "" {
				continue
			}
			if prev, dup := seen[name]; dup {
				t.Errorf("flag %s is used by both %q and %q", name, prev, opt.flags())
			}
			seen[name] = opt.flags()
		}
		if opt.long == "" {
			t.Errorf("option %q has no long form", opt.flags())
		}
		if opt.takesValue() != (opt.arg != "") {
			t.Errorf("option %q: takes a value %v, but value name %q", opt.flags(), opt.takesValue(), opt.arg)
		}
		if needsSet := opt.kind == flagKind || opt.takesValue(); needsSet != (opt.set != nil) || needsSet != (opt.get != nil) {
			t.Errorf("option %q: records a value %v, but has setter %v and getter %v",
				opt.flags(), needsSet, opt.set != nil, opt.get != nil)
		}
	}
	if counts[versionKind] != 1 || counts[helpKind] != 1 {
		t.Errorf("table has %d version rows and %d help rows, want 1 of each", counts[versionKind], counts[helpKind])
	}
}
