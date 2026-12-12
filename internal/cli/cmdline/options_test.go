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

// An option is given when its field holds something other than its zero value,
// and one whose field is of a kind a command line never gives is never given.
func TestOptionGiven(t *testing.T) {
	o := &Options{Quiet: true, Output: "x"}
	of := func(get func(*Options) any) *option { return &option{get: get} }
	for _, tc := range []struct {
		name string
		opt  *option
		want bool
	}{
		{"a flag that is set", of(func(o *Options) any { return o.Quiet }), true},
		{"a flag that is not", of(func(o *Options) any { return o.Debug }), false},
		{"a value that is set", of(func(o *Options) any { return o.Output }), true},
		{"a value that is not", of(func(o *Options) any { return o.CacheDir }), false},
		{"a list that is empty", of(func(o *Options) any { return o.Define }), false},
		{"a field of another kind", of(func(*Options) any { return 3 }), false},
		{"no field", &option{}, false},
	} {
		if got := tc.opt.given(o); got != tc.want {
			t.Errorf("%s: given = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// TestOneTableForBothChips checks the table both chips read: thirty-one
// options, none of them a target word, and each refused on at most one chip,
// for a reason.
func TestOneTableForBothChips(t *testing.T) {
	if n := len(Terms()); n != 31 {
		t.Errorf("the table has %d options, want 31", n)
	}
	for _, word := range TargetWords() {
		if lookup(word) != nil {
			t.Errorf("the target word %s is an option of the table", word)
		}
	}
	refused := map[Target][]string{}
	for _, opt := range table {
		if r := opt.refused; r != nil {
			if r.why == "" {
				t.Errorf("option %q is refused on %s with no reason", opt.flags(), r.on)
			}
			refused[r.on] = append(refused[r.on], opt.long)
		}
	}
	want := map[Target][]string{
		P1: {"--debug", "--obj", "--Undefine", "--log", "--regression", "--pass"},
		P2: {"--eeprom-size", "--dat-only", "--unused"},
	}
	if !reflect.DeepEqual(refused, want) {
		t.Errorf("refused options %v, want %v", refused, want)
	}
}

// TestEepromSize checks the -M values a P1 compile takes.
func TestEepromSize(t *testing.T) {
	for _, tc := range []struct {
		value string
		size  int
		ok    bool
	}{
		{"65536", 65536, true}, {"0", 0, true}, {"16777216", 16777216, true},
		{"16777217", 0, false}, {"", 0, false}, {"-1", 0, false}, {"64k", 0, false}, {"000000000065536", 0, false},
	} {
		if size, ok := ParseEepromSize(tc.value); size != tc.size || ok != tc.ok {
			t.Errorf("ParseEepromSize(%q) = %d, %v; want %d, %v", tc.value, size, ok, tc.size, tc.ok)
		}
	}
	if got := (&Options{}).EepromBytes(); got != DefaultEepromSize {
		t.Errorf("no -M gives %d, want %d", got, DefaultEepromSize)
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
