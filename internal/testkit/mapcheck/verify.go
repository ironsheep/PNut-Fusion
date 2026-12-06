package mapcheck

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Expected is an expected.json: the facts about a program a person can check
// against its source, such as names, VAR sizes and overrides. It never carries
// an address; every address comes from the map, and the image bases are checked
// against the decode.
type Expected struct {
	Description string `json:"description"`
	TopFile     string `json:"top_file"`
	// Version is the language version the map must give, when set.
	Version *int            `json:"language_version"`
	Images  []ExpectedImage `json:"images"`
	// Instances name their image by its position in Images.
	Instances []ExpectedInstance `json:"instances"`
	Totals    struct {
		Instances int `json:"instance_count"`
		Images    int `json:"image_count"`
	} `json:"totals"`
}

// ExpectedImage is an image of an expected.json.
type ExpectedImage struct {
	// Source is the file the image's instances came from: a comma list when
	// several files compiled to the same bytes.
	Source     string        `json:"source"`
	Methods    []string      `json:"methods"`
	Dat        []ExpectedDat `json:"dat"`
	PasmLabels []string      `json:"pasm_labels"`
}

// ExpectedDat is a DAT label and its type.
type ExpectedDat struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// ExpectedInstance is an instance of an expected.json.
type ExpectedInstance struct {
	// Path is the instance path exactly as the map prints it.
	Path string `json:"path"`
	// Image is an index into Images; the map's image is that plus 1.
	Image int `json:"image"`
	// Overrides is the raw Overrides cell, - when empty.
	Overrides *string `json:"overrides"`
	Vars      []struct {
		Name string `json:"name"`
		Type string `json:"type"`
		Size int    `json:"size"`
	} `json:"vars"`
}

// ParseExpected reads an expected.json.
func ParseExpected(data []byte) (*Expected, error) {
	var e Expected
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, err
	}
	return &e, nil
}

// Check is the outcome of one comparison.
type Check struct {
	Name     string
	Passed   bool
	Expected string
	Actual   string
}

func cmpCheck(name, expected, actual string) Check {
	return Check{Name: name, Passed: expected == actual, Expected: expected, Actual: actual}
}

func presence(name string, present bool) Check {
	actual := "missing"
	if present {
		actual = "present"
	}
	return Check{Name: name, Passed: present, Expected: "present", Actual: actual}
}

func hexAddr(v int) string { return fmt.Sprintf("$%X", v) }

// CheckMethodEntries checks that every row of every Methods table has its
// address equal to its image's base plus its offset, both read from the map
// text: the base from the Images table of MEMORY LAYOUT. A writer that is off
// by one long fails this, and the failure names the method.
func CheckMethodEntries(m *Map) []Check {
	var checks []Check
	for _, block := range m.Details {
		idx := imageRowIndex(m, block.Image)
		if idx < 0 {
			checks = append(checks, Check{Name: fmt.Sprintf("image #%d present in MEMORY LAYOUT", block.Image), Expected: "present", Actual: "missing"})
			continue
		}
		base := m.Images[idx].Start
		for _, r := range block.Methods {
			checks = append(checks, cmpCheck(fmt.Sprintf("Method '%s' (#%d) absolute == image base + relative", r.Name, block.Image),
				hexAddr(base+r.Offset), hexAddr(r.Address)))
		}
	}
	return checks
}

func imageRowIndex(m *Map, image int) int {
	for i := range m.Images {
		if m.Images[i].Image == image {
			return i
		}
	}
	return -1
}

// CheckOffsetRows checks the same identity for the DAT, PASM label and inline
// rows.
func CheckOffsetRows(m *Map) []Check {
	var checks []Check
	for _, block := range m.Details {
		idx := imageRowIndex(m, block.Image)
		if idx < 0 {
			continue
		}
		base := m.Images[idx].Start
		for _, r := range block.Dat {
			checks = append(checks, cmpCheck(fmt.Sprintf("DAT '%s' (#%d) absolute == image base + relative", r.Name, block.Image),
				hexAddr(base+r.Offset), hexAddr(r.Address)))
		}
		for _, r := range block.Pasm {
			checks = append(checks, cmpCheck(fmt.Sprintf("PASM label '%s' (#%d) absolute == image base + relative", r.Name, block.Image),
				hexAddr(base+r.Offset), hexAddr(r.Address)))
		}
		for _, r := range block.Inline {
			checks = append(checks, cmpCheck(fmt.Sprintf("Inline PASM '%s' (#%d) absolute == image base + relative", r.Name, block.Image),
				hexAddr(base+r.Offset), hexAddr(r.Address)))
		}
	}
	return checks
}

// CheckImageBases checks each image base of MEMORY LAYOUT against the decode of
// the listing's image.
func CheckImageBases(m *Map, raw RawImage) []Check {
	if raw.Kind != Spin {
		// A PASM program has one image, at 0.
		return nil
	}
	p := Decode(raw)
	images := sortedImages(m)
	checks := []Check{cmpCheck("image count (map vs decode)", fmt.Sprint(len(p.Images)), fmt.Sprint(len(images)))}
	for i := 0; i < min(len(p.Images), len(images)); i++ {
		checks = append(checks, cmpCheck(fmt.Sprintf("image #%d base (map vs decode)", images[i].Image),
			hexAddr(p.Images[i].Base), hexAddr(images[i].Start)))
	}
	if len(p.Problems) > 0 {
		checks = append(checks, Check{Name: "decode is self-consistent", Expected: "no problems", Actual: strings.Join(p.Problems, "; ")})
	}
	return checks
}

func (e *Expected) checkImages(m *Map) []Check {
	checks := []Check{cmpCheck("image count", fmt.Sprint(e.Totals.Images), fmt.Sprint(len(m.Images)))}
	for idx, want := range e.Images {
		number := idx + 1
		block := detailFor(m, number)
		if block == nil {
			checks = append(checks, Check{Name: fmt.Sprintf("image #%d present in OBJECT DETAILS", number), Expected: "present", Actual: "missing"})
			continue
		}
		checks = append(checks, cmpCheck(fmt.Sprintf("image #%d source", number), sortedCommas(want.Source), sortedCommas(block.Source)))
		var gotMethods, wantMethods []string
		for _, r := range block.Methods {
			gotMethods = append(gotMethods, strings.ToUpper(r.Name))
		}
		for _, n := range want.Methods {
			wantMethods = append(wantMethods, strings.ToUpper(n))
		}
		checks = append(checks, cmpCheck(fmt.Sprintf("image #%d methods", number), sortedJoin(wantMethods), sortedJoin(gotMethods)))
		for _, name := range want.Methods {
			found := false
			for _, r := range block.Methods {
				found = found || strings.EqualFold(r.Name, name)
			}
			checks = append(checks, presence(fmt.Sprintf("Method '%s' present in image #%d", name, number), found))
		}
		for _, d := range want.Dat {
			var row *DatRow
			for i := range block.Dat {
				if strings.EqualFold(block.Dat[i].Name, d.Name) {
					row = &block.Dat[i]
				}
			}
			if row == nil {
				checks = append(checks, Check{Name: fmt.Sprintf("DAT '%s' present in image #%d", d.Name, number), Expected: "present", Actual: "missing"})
				continue
			}
			checks = append(checks, cmpCheck(fmt.Sprintf("DAT '%s' type (#%d)", d.Name, number), d.Type, row.Type))
		}
		for _, name := range want.PasmLabels {
			found := false
			for _, r := range block.Pasm {
				found = found || strings.EqualFold(r.Name, name)
			}
			checks = append(checks, presence(fmt.Sprintf("PASM label '%s' present in image #%d", name, number), found))
		}
	}
	return checks
}

func sortedCommas(s string) string {
	parts := strings.Split(s, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return sortedJoin(parts)
}

func sortedJoin(parts []string) string {
	c := slices.Clone(parts)
	slices.Sort(c)
	return strings.Join(c, ",")
}

func (e *Expected) checkInstances(m *Map) []Check {
	checks := []Check{cmpCheck("instance count", fmt.Sprint(e.Totals.Instances), fmt.Sprint(len(m.Tree)))}
	for _, inst := range e.Instances {
		row := treeRowFor(m, inst.Path)
		if row == nil {
			checks = append(checks, Check{Name: fmt.Sprintf("Instance '%s' present in OBJECT TREE", inst.Path), Expected: "present", Actual: "missing"})
			continue
		}
		checks = append(checks, cmpCheck(fmt.Sprintf("Instance '%s' image", inst.Path), fmt.Sprintf("#%d", inst.Image+1), fmt.Sprintf("#%d", row.Image)))
		overrides := "-"
		if inst.Overrides != nil {
			overrides = *inst.Overrides
		}
		checks = append(checks, cmpCheck(fmt.Sprintf("Instance '%s' overrides", inst.Path), overrides, row.Overrides))

		var vars []VarRow
		if block := detailFor(m, row.Image); block != nil {
			for _, v := range block.Vars {
				if strings.EqualFold(v.Instance, inst.Path) {
					vars = append(vars, v)
				}
			}
		}
		var blockRow *VarBlockRow
		for i := range m.VarBlocks {
			if strings.EqualFold(m.VarBlocks[i].Instance, inst.Path) {
				blockRow = &m.VarBlocks[i]
				break
			}
		}
		for _, want := range inst.Vars {
			var found *VarRow
			for i := range vars {
				if strings.EqualFold(vars[i].Name, want.Name) {
					found = &vars[i]
					break
				}
			}
			if found == nil {
				checks = append(checks, Check{Name: fmt.Sprintf("VAR '%s' in instance '%s'", want.Name, inst.Path), Expected: "present", Actual: "missing"})
				continue
			}
			checks = append(checks, cmpCheck(fmt.Sprintf("VAR '%s' (%s) type", want.Name, inst.Path), want.Type, found.Type))
			checks = append(checks, cmpCheck(fmt.Sprintf("VAR '%s' (%s) size", want.Name, inst.Path), fmt.Sprint(want.Size), fmt.Sprint(found.Size)))
			if blockRow != nil {
				checks = append(checks, cmpCheck(fmt.Sprintf("VAR '%s' (%s) address == instance VAR base + offset", want.Name, inst.Path),
					hexAddr(blockRow.Start+found.Offset), hexAddr(found.Address)))
			}
		}
	}
	return checks
}

// Verify checks a map against an expected.json and the listing image the same
// build produced. The listing is decoded by Decode, never by the map's parser.
func Verify(e *Expected, mapText string, listing RawImage) ([]Check, error) {
	m, err := ParseMap(mapText)
	if err != nil {
		return nil, err
	}
	var checks []Check
	if e.Version != nil {
		checks = append(checks, cmpCheck("Language version", fmt.Sprintf("Spin2_v%d", *e.Version), fmt.Sprintf("Spin2_v%d", m.Header.LanguageVersion)))
	}
	checks = append(checks, e.checkImages(m)...)
	checks = append(checks, e.checkInstances(m)...)
	checks = append(checks, CheckMethodEntries(m)...)
	checks = append(checks, CheckOffsetRows(m)...)
	checks = append(checks, CheckImageBases(m, listing)...)
	return checks, nil
}

// Failed returns the checks that did not pass.
func Failed(checks []Check) []Check {
	var out []Check
	for _, c := range checks {
		if !c.Passed {
			out = append(out, c)
		}
	}
	return out
}

// Format is the checks as a report, each failure with what was expected.
func Format(name string, checks []Check) string {
	var b strings.Builder
	fmt.Fprintf(&b, "=== Map Verification: %s ===\n", name)
	for _, c := range checks {
		if c.Passed {
			fmt.Fprintf(&b, "  [PASS] %s\n", c.Name)
			continue
		}
		fmt.Fprintf(&b, "  [FAIL] %s\n         Expected: %s\n         Actual:   %s\n", c.Name, c.Expected, c.Actual)
	}
	return b.String()
}
