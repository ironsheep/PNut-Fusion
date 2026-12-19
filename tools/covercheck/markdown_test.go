package main

import "testing"

// What comes from the compiler's source is shown as it is, whatever Markdown
// would make of it.
func TestMarkdownText(t *testing.T) {
	for _, tt := range []struct{ s, plain, code string }{
		{"", "", ""},
		{"ADD", "ADD", "`ADD`"},
		{"FDEC_ARRAY_", `FDEC\_ARRAY\_`, "`FDEC_ARRAY_`"},
		{"||", `\|\|`, "`\\|\\|`"},
		{`\`, `\\`, "`\\`"},
		{"a\nb", "a b", "`a b`"},
		{"`$(...)", "\\`&#36;(...)", "`` `$(...) ``"},
		{"a `` b", "a \\`\\` b", "```a `` b```"},
		{"x <= y", `x \<= y`, "`x <= y`"},
		{"file […] missing", `file \[…\] missing`, "`file […] missing`"},
		{"data[1] & 2", `data\[1\] \& 2`, "`data[1] & 2`"},
	} {
		if got := plain(tt.s); got != tt.plain {
			t.Errorf("plain(%q) = %q, want %q", tt.s, got, tt.plain)
		}
		if got := code(tt.s); got != tt.code {
			t.Errorf("code(%q) = %q, want %q", tt.s, got, tt.code)
		}
	}
}

// The name of a heading is the one GitHub gives it.
func TestAnchor(t *testing.T) {
	for title, want := range map[string]string{
		"DEBUG commands":      "debug-commands",
		"internal/p2/compile": "internalp2compile",
		"The P2 language":     "the-p2-language",
		"0.4.2":               "042",
	} {
		if got := anchor(title); got != want {
			t.Errorf("anchor(%q) = %q, want %q", title, got, want)
		}
	}
}

func TestPage(t *testing.T) {
	p := &page{}
	p.heading(1, "Title")
	p.table([]string{"Name", ">Cases"}, [][]string{{p.reference("a", "x/y"), "1"}, {p.reference("b", "z"), "2"}, {p.reference("c", "x/y"), "3"}})
	p.heading(2, "More")
	p.list([]string{"one", "two"})
	const want = "# Title\n\n| Name | Cases |\n| --- | ---: |\n| [a][1] | 1 |\n| [b][2] | 2 |\n| [c][1] | 3 |\n\n## More\n\n- one\n- two\n\n[1]: x/y\n[2]: z\n"
	if got := p.String(); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// The change of a figure is counted from a release that recorded it.
func TestMeasureSince(t *testing.T) {
	for _, tt := range []struct {
		now, was measure
		want     string
	}{
		{numberOf(335), numberOf(336), "−1"},
		{casesOf(964), casesOf(893), "+71"},
		{casesOf(678), casesOf(0), ""},
		{countOf(count{1070, 1070}), countOf(count{858, 1070}), "+212"},
		{countOf(count{5, 6}), countOf(count{5, 5}), ""}, // one more to cover
		{shareOf(count{9715, 10339}), shareOf(count{9713, 10339}), "+0.1"},
		{shareOf(count{97, 100}), shareOf(count{97, 100}), ""},
		{shareOf(count{}), shareOf(count{97, 100}), ""},
		{percentOf("94.9"), percentOf("95.0"), "−0.1"},
	} {
		if got := tt.now.since(tt.was); got != tt.want {
			t.Errorf("%q since %q: %q, want %q", tt.now.text, tt.was.text, got, tt.want)
		}
	}
}
