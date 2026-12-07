package spinc

import (
	"slices"
	"strings"
	"testing"
)

func TestEveryClassIsComplete(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range Classes {
		if seen[c.Name] {
			t.Errorf("class %s is listed twice", c.Name)
		}
		seen[c.Name] = true
		if c.Symptom == "" || c.Adjudication == "" || c.Authority == "" || len(c.Kinds) == 0 {
			t.Errorf("class %s lacks its symptom, adjudication, authority or kinds: %+v", c.Name, c)
		}
		if got, ok := ClassNamed(c.Name); !ok || got.Name != c.Name {
			t.Errorf("ClassNamed(%s) = %v, %v", c.Name, got, ok)
		}
	}
	if _, ok := ClassNamed("NO-SUCH"); ok {
		t.Error("ClassNamed found a class that does not exist")
	}
}

func TestParseBaseline(t *testing.T) {
	text := "# comment\n\nPROGRAMS/a/Top.spin\tdefault\tPI\nPROGRAMS/a/Top.spin\tdefault\tLABEL\nPROGRAMS/a/Top.spin\tunused\tPI\n"
	entries, err := ParseBaseline("t", strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	want := []Entry{
		{"PROGRAMS/a/Top.spin", "default", "PI"},
		{"PROGRAMS/a/Top.spin", "default", "LABEL"},
		{"PROGRAMS/a/Top.spin", "unused", "PI"},
	}
	if !slices.Equal(entries, want) {
		t.Errorf("got %v, want %v", entries, want)
	}
	if got := FormatEntries(entries); got != "PROGRAMS/a/Top.spin\tdefault\tPI\nPROGRAMS/a/Top.spin\tdefault\tLABEL\nPROGRAMS/a/Top.spin\tunused\tPI\n" {
		t.Errorf("FormatEntries: %q", got)
	}
	for _, tc := range []struct{ name, text, want string }{
		{"two fields", "a\tdefault\n", "want case, leg and class"},
		{"four fields", "a\tdefault\tPI\tx\n", "want case, leg and class"},
		{"empty case", "\tdefault\tPI\n", "want case, leg and class"},
		{"spaces for tabs", "a default PI\n", "want case, leg and class"},
		{"unknown class", "a\tdefault\tNOPE\n", `"NOPE" is not a class`},
		{"duplicate", "a\tdefault\tPI\na\tdefault\tPI\n", "already given on line 1"},
	} {
		if _, err := ParseBaseline("t", strings.NewReader(tc.text)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want one holding %q", tc.name, err, tc.want)
		}
	}
}

func TestCompare(t *testing.T) {
	baseline := []Entry{
		{"c/a.spin", "default", "PI"},
		{"c/a.spin", "default", "LABEL"},
		{"c/b.spin", "default", "REJ-BOM"},
		{"c/c.spin", "unused", "U-STUB"},
		{"c/gone.spin", "default", "PI"},
	}
	observed := []Observation{
		{"c/a.spin", "default", ImageSameSize, "bytes"},
		{"c/b.spin", "default", SpincRejects, "bad"},
		{"c/c.spin", "unused", SpincLarger, "bigger"},
		{"c/d.spin", "default", "", ""},
	}
	if problems := Compare(baseline[:4], observed); len(problems) != 0 {
		t.Errorf("a matching baseline has problems %q", problems)
	}
	tests := []struct {
		name     string
		baseline []Entry
		observed []Observation
		want     []string
	}{
		{"a leg not judged", baseline, observed, []string{"c/gone.spin [default]: in the baseline as PI but not judged in this run"}},
		{"a new disagreement", baseline[:4], append(slices.Clone(observed), Observation{"c/new.spin", "default", SpincRejects, "no PUB"}),
			[]string{"c/new.spin [default]: new disagreement, spinc-rejects: no PUB"}},
		{"a vanished disagreement", baseline[:4], []Observation{{"c/a.spin", "default", "", ""}, observed[1], observed[2]},
			[]string{"c/a.spin [default]: in the baseline as PI, LABEL but now agrees with OpenSpin"}},
		{"a case that now agrees", append(slices.Clone(baseline[:4]), Entry{"c/d.spin", "default", "PI"}), observed,
			[]string{"c/d.spin [default]: in the baseline as PI but now agrees with OpenSpin"}},
		{"a moved case", []Entry{{"c/b.spin", "default", "PI"}}, observed[1:2],
			[]string{"c/b.spin [default]: in the baseline as PI, which does not admit spinc-rejects"}},
		{"a moved case with two classes", []Entry{{"c/a.spin", "default", "PI"}, {"c/a.spin", "default", "REJ-ATAT"}}, observed[:1],
			[]string{"c/a.spin [default]: in the baseline as REJ-ATAT, which does not admit image-differs-same-size"}},
		{"a leg observed twice", baseline[:1], []Observation{observed[0], observed[0]},
			[]string{"c/a.spin [default]: judged twice"}},
	}
	for _, tc := range tests {
		problems := Compare(tc.baseline, tc.observed)
		if len(problems) != len(tc.want) {
			t.Errorf("%s: problems %q, want %q", tc.name, problems, tc.want)
			continue
		}
		for i, want := range tc.want {
			if !strings.HasPrefix(problems[i], want) {
				t.Errorf("%s: problem %q does not start %q", tc.name, problems[i], want)
			}
		}
	}
}

func TestFormatObservedIsComplete(t *testing.T) {
	var observed []Observation
	for i := 0; i < 500; i++ {
		kind := Kind("")
		if i%2 == 0 {
			kind = SpincRejects
		}
		observed = append(observed, Observation{Case: "c/" + string(rune('a'+i%26)) + strings.Repeat("x", i), Leg: "default", Kind: kind, Detail: "d"})
	}
	out := FormatObserved(observed, []string{"a note"}, []string{"left out one", "left out two"})
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if lines[0] != "# legs judged: 500" || lines[1] != "# legs where spinc agrees with OpenSpin: 250" || lines[2] != "# legs where it disagrees: 250" || lines[3] != "# a note" {
		t.Errorf("header %q", lines[:4])
	}
	if got := len(lines) - 6; got != 250 {
		t.Errorf("%d disagreement lines, want all 250", got)
	}
	if tail := lines[len(lines)-2:]; tail[0] != "# left out one" || tail[1] != "# left out two" {
		t.Errorf("appendix %q", tail)
	}
}
