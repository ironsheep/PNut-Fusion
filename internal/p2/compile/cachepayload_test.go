package compile

import (
	"encoding/binary"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/cache"
	"github.com/ironsheep/PNut-Fusion/internal/p2/layout"
)

// The two payloads an entry carries are the compile's to read and write, and
// what they hold has to come back exactly: the objects below a hit are never
// compiled, so the entry is all that is left of them.

func TestDbgPayloadRoundTrips(t *testing.T) {
	records := [][]byte{
		{0x04, 0x06, 0x68, 0x69, 0x00, 0x83, 0x00},
		{0x04, 0x06, 0x6c, 0x6f, 0x6f, 0x70, 0x00, 0x43, 0x00},
		{0x04, 0x06, 0x64, 0x6f, 0x6e, 0x65, 0x00, 0x00},
	}
	want := dbgPayload{
		BrkSites:       []dbgSite{{Offset: 16, Kind: 0, Index: 1}, {Offset: 32, Kind: 1, Index: 2}, {Offset: 48, Kind: 0, Index: 3}},
		SubtreeExports: []string{"SD_INCLUDE_RAW", "GC_FEATURE"},
		Levels:         2,
		RemovedBytes:   40,
	}
	for i, r := range records {
		want.Records = append(want.Records, dbgRecord{Index: i + 1, Bytes: base64Of(r)})
	}
	data, err := encodeDbg(want)
	if err != nil {
		t.Fatal(err)
	}
	got, decoded, err := decodeDbg(data)
	if err != nil {
		t.Fatal(err)
	}
	for i := range records {
		if !slices.Equal(decoded[i], records[i]) || got.Records[i].Index != i+1 {
			t.Errorf("record %d: %v at %d", i, decoded[i], got.Records[i].Index)
		}
	}
	if !slices.Equal(got.BrkSites, want.BrkSites) || !slices.Equal(got.SubtreeExports, want.SubtreeExports) ||
		got.Levels != 2 || got.RemovedBytes != 40 || got.DownloadBaud != nil {
		t.Errorf("payload %+v", got)
	}
}

func TestDbgPayloadOfNothingStillHasEmptyArrays(t *testing.T) {
	data, err := encodeDbg(dbgPayload{})
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"records", "brkSites", "subtreeExports"} {
		if string(raw[field]) != "[]" {
			t.Errorf("%s is %s", field, raw[field])
		}
	}
	got, records, err := decodeDbg(data)
	if err != nil || len(records) != 0 || len(got.BrkSites) != 0 || len(got.SubtreeExports) != 0 {
		t.Errorf("%+v, %v, %v", got, records, err)
	}
}

// The symbols are kept as they came: in order, in their case, and repeated.
func TestDbgPayloadKeepsExportsInOrderCaseAndRepeats(t *testing.T) {
	want := []string{"ALPHA", "beta", "GAMMA", "ALPHA"}
	data, err := encodeDbg(dbgPayload{SubtreeExports: want})
	if err != nil {
		t.Fatal(err)
	}
	got, _, err := decodeDbg(data)
	if err != nil || !slices.Equal(got.SubtreeExports, want) {
		t.Errorf("%v, %v", got, err)
	}
}

func TestDbgPayloadThatIsNotOneIsRefused(t *testing.T) {
	version := func(v int) string { return `"cacheFormatVersion":` + itoa(v) }
	for name, text := range map[string]string{
		"missing":                        "",
		"malformed":                      "{not valid json",
		"another format":                 `{` + version(cache.FormatVersion+999) + `,"records":[],"brkSites":[],"subtreeExports":[]}`,
		"without brkSites":               `{` + version(cache.FormatVersion) + `,"records":[],"subtreeExports":[]}`,
		"without subtreeExports":         `{` + version(cache.FormatVersion) + `,"records":[],"brkSites":[]}`,
		"without records":                `{` + version(cache.FormatVersion) + `,"brkSites":[],"subtreeExports":[]}`,
		"with a record that is not text": `{` + version(cache.FormatVersion) + `,"records":[{"i":1,"b":"***"}],"brkSites":[],"subtreeExports":[],"reads":[]}`,
	} {
		if _, _, err := decodeDbg([]byte(text)); err == nil {
			t.Errorf("a payload %s was read", name)
		}
	}
}

func itoa(n int) string {
	data, _ := json.Marshal(n)
	return string(data)
}

func TestDownloadBaudIsKeptOnlyWhenTheSubtreeSetIt(t *testing.T) {
	baud := uint32(115200)
	data, err := encodeDbg(dbgPayload{DownloadBaud: &baud})
	if err != nil {
		t.Fatal(err)
	}
	got, _, err := decodeDbg(data)
	if err != nil || got.DownloadBaud == nil || *got.DownloadBaud != baud {
		t.Errorf("%+v, %v", got, err)
	}
	data, _ = encodeDbg(dbgPayload{})
	if strings.Contains(string(data), "downloadBaud") {
		t.Errorf("an unset baud is written: %s", data)
	}
}

// The payload ends with a number the file stays valid JSON through when a
// digit of it is changed, so that only the manifest's hash can tell.
func TestDbgPayloadEndsWithANumber(t *testing.T) {
	data, err := encodeDbg(dbgPayload{RemovedBytes: 12})
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	at := strings.LastIndex(text, "}") - 1
	if c := text[at]; c < '0' || c > '9' {
		t.Errorf("the last field is not a number: %s", text)
	}
}

func sampleVariant() layout.Variant {
	return layout.Variant{
		Symbols: []layout.Symbol{
			{Name: "COUNT", Kind: layout.KindVar, Type: "LONG", Value: 4},
			{Name: "FLIP", Kind: layout.KindDat, Type: "LONG", Value: 0x16, Inline: true},
			{Name: "GO", Kind: layout.KindMethod, Value: 0xFFFFFFFF},
		},
		VarSizes: map[string]int{"COUNT": 40, "ARR": 8},
		OwnVar:   44,
	}
}

func TestSymPayloadRoundTripsOwnVariantsAndInstances(t *testing.T) {
	leaf := layout.Variant{Symbols: []layout.Symbol{{Name: "TAG", Kind: layout.KindDat, Type: "LONG", Value: 8}}, VarSizes: map[string]int{}, OwnVar: 4}
	kids := []*layout.Node{
		{
			Source: "leaf.spin2", Position: 0, Elements: 3, Array: true, Variant: leaf,
			Overrides: []layout.Override{{Name: "RATE", Bits: 1075838976, Float: true}, {Name: "OFFSET", Bits: 4294967295}},
			Children:  []*layout.Node{{Source: "deep.spin2", Position: 1, Elements: 1, Variant: leaf}},
		},
		{Source: "leaf.spin2", Position: 1, Elements: 1, Variant: leaf},
	}
	data, symbols, err := encodeSym("mid.spin2", sampleVariant(), kids)
	if err != nil {
		t.Fatal(err)
	}
	if symbols != 3 {
		t.Errorf("%d symbols", symbols)
	}
	got, err := decodeSym(data)
	if err != nil {
		t.Fatal(err)
	}
	if got.name != "mid.spin2" || got.variant.OwnVar != 44 || got.variant.VarSizes["COUNT"] != 40 || len(got.variant.Symbols) != 3 {
		t.Errorf("own %+v", got)
	}
	if s := got.variant.Symbols[1]; !s.Inline || s.Type != "LONG" || s.Value != 0x16 || s.Kind != layout.KindDat {
		t.Errorf("symbol %+v", s)
	}
	if got.variant.Symbols[2].Value != 0xFFFFFFFF {
		t.Errorf("a 32-bit value is not kept: %+v", got.variant.Symbols[2])
	}
	if len(got.kids) != 2 || got.kids[0].Source != "leaf.spin2" || got.kids[0].Elements != 3 || !got.kids[0].Array {
		t.Fatalf("kids %+v", got.kids)
	}
	if want := kids[0].Overrides; !slices.Equal(got.kids[0].Overrides, want) {
		t.Errorf("overrides %+v, want %+v", got.kids[0].Overrides, want)
	}
	if len(got.kids[0].Children) != 1 || got.kids[0].Children[0].Source != "deep.spin2" || got.kids[0].Children[0].Position != 1 {
		t.Errorf("grandchild %+v", got.kids[0].Children)
	}
	if got.kids[1].Position != 1 || len(got.kids[1].Children) != 0 {
		t.Errorf("second kid %+v", got.kids[1])
	}
}

// The values of the overrides are the decimal of the bits stored: -1 is
// 4294967295 and 2.5 is its single-precision bits.
func TestSymPayloadWritesOverridesAsDecimalBits(t *testing.T) {
	kids := []*layout.Node{{
		Source: "kid.spin2", Elements: 1, Variant: layout.Variant{},
		Overrides: []layout.Override{{Name: "RATE", Bits: 1075838976, Float: true}, {Name: "OFFSET", Bits: 4294967295}},
	}}
	data, _, err := encodeSym("mid.spin2", layout.Variant{}, kids)
	if err != nil {
		t.Fatal(err)
	}
	var p struct {
		Instances []struct {
			Overrides []struct {
				Name    string `json:"name"`
				Value   string `json:"value"`
				IsFloat bool   `json:"isFloat"`
			} `json:"overrides"`
		} `json:"instances"`
	}
	if err := json.Unmarshal(data, &p); err != nil {
		t.Fatal(err)
	}
	got := p.Instances[0].Overrides
	if len(got) != 2 || got[0].Value != "1075838976" || !got[0].IsFloat || got[1].Value != "4294967295" || got[1].IsFloat {
		t.Errorf("%+v", got)
	}
}

// Variants that compiled the same are kept once.
func TestSymPayloadKeepsEachDistinctVariantOnce(t *testing.T) {
	a := layout.Variant{Symbols: []layout.Symbol{{Name: "A", Kind: layout.KindVar, Type: "LONG", Value: 4}}, OwnVar: 4}
	b := layout.Variant{Symbols: []layout.Symbol{{Name: "B", Kind: layout.KindVar, Type: "LONG", Value: 4}}, OwnVar: 4}
	kids := []*layout.Node{
		{Source: "x.spin2", Elements: 1, Variant: a},
		{Source: "x.spin2", Elements: 1, Variant: a},
		{Source: "x.spin2", Elements: 1, Variant: b},
	}
	data, _, err := encodeSym("p.spin2", layout.Variant{}, kids)
	if err != nil {
		t.Fatal(err)
	}
	var p symPayload
	if err := json.Unmarshal(data, &p); err != nil {
		t.Fatal(err)
	}
	if len(p.Variants) != 2 || len(p.Instances) != 3 || p.Instances[0].Variant != p.Instances[1].Variant || p.Instances[1].Variant == p.Instances[2].Variant {
		t.Errorf("%d variants, instances %+v", len(p.Variants), p.Instances)
	}
}

// A payload of another format, with no own record, or with an instance that
// points outside it, is not read.
func TestSymPayloadThatIsNotOneIsRefused(t *testing.T) {
	v := itoa(cache.FormatVersion)
	own := `"own":{"f":"x.spin2","z":[],"w":4}`
	for name, text := range map[string]string{
		"malformed":      "{nope",
		"another format": `{"cacheFormatVersion":9,"symbols":[],"instances":[],"subtreeSymbols":[]}`,
		"no own":         `{"cacheFormatVersion":` + v + `,"symbols":[],"variants":[],"instances":[]}`,
		"no variants":    `{"cacheFormatVersion":` + v + `,"symbols":[],` + own + `,"instances":[]}`,
		"no instances":   `{"cacheFormatVersion":` + v + `,"symbols":[],` + own + `,"variants":[]}`,
		"a variant that is not there": `{"cacheFormatVersion":` + v + `,"symbols":[],` + own + `,"variants":[],` +
			`"instances":[{"relativeParent":-1,"childPosition":0,"sourceFileName":"y.spin2","overrides":[],"elementCount":1,"isArray":false,"variant":0}]}`,
		"a parent that is not before it": `{"cacheFormatVersion":` + v + `,"symbols":[],` + own + `,"variants":[{"f":"y","s":[],"z":[],"w":0}],` +
			`"instances":[{"relativeParent":0,"childPosition":0,"sourceFileName":"y.spin2","overrides":[],"elementCount":1,"isArray":false,"variant":0}]}`,
	} {
		if _, err := decodeSym([]byte(text)); err == nil {
			t.Errorf("a payload %s was read", name)
		}
	}
}

func TestPatchBrkSite(t *testing.T) {
	t.Run("a method's site is the byte, and the others stay", func(t *testing.T) {
		bin := []byte{0x10, 0x05, 0xab, 0x20}
		if err := patchBrkSite(bin, BrkSite{Offset: 2, Kind: BrkSpin, Index: 0xab}, 0x42); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(bin, []byte{0x10, 0x05, 0x42, 0x20}) {
			t.Errorf("% x", bin)
		}
	})
	t.Run("a BRK's site is bits 9 to 16 of its long, and the others stay", func(t *testing.T) {
		bin := []byte{0x31, 0x0a, 0xfe, 0xfd}
		if err := patchBrkSite(bin, BrkSite{Offset: 0, Kind: BrkPasm, Index: 5}, 0xff); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(bin, []byte{0x31, 0xfe, 0xff, 0xfd}) {
			t.Errorf("% x", bin)
		}
		// And back again.
		if err := patchBrkSite(bin, BrkSite{Offset: 0, Kind: BrkPasm, Index: 0xff}, 5); err != nil {
			t.Fatal(err)
		}
		if bin[1] != 0x0a || bin[2] != 0xfe {
			t.Errorf("% x", bin)
		}
	})
	for _, c := range []struct {
		name string
		site BrkSite
		code int
		want string
	}{
		{"a code above 255", BrkSite{Kind: BrkSpin}, 256, "patchBrkSite: brkCode 256 out of range (0-255)"},
		{"a negative code", BrkSite{Kind: BrkPasm}, -1, "patchBrkSite: brkCode -1 out of range (0-255)"},
		{"a method's site past the end", BrkSite{Offset: 16, Kind: BrkSpin}, 5, "patchBrkSite: spin offset 16 >= bin length 16"},
		{"a BRK whose long runs past the end", BrkSite{Offset: 13, Kind: BrkPasm}, 5, "patchBrkSite: pasm offset 13+3 >= bin length 16"},
	} {
		t.Run("refuses "+c.name, func(t *testing.T) {
			if err := patchBrkSite(make([]byte, 16), c.site, c.code); err == nil || err.Error() != c.want {
				t.Errorf("%v, want %q", err, c.want)
			}
		})
	}
	t.Run("rewrites in-range sites in place", func(t *testing.T) {
		bin := make([]byte, 16)
		_ = patchBrkSite(bin, BrkSite{Offset: 2, Kind: BrkSpin}, 7)
		_ = patchBrkSite(bin, BrkSite{Offset: 4, Kind: BrkPasm}, 0x81)
		if bin[2] != 7 || bin[5] != 0x02 || bin[6] != 0x01 {
			t.Errorf("% x", bin)
		}
	})
}

func TestRecomputeChildChecksum(t *testing.T) {
	t.Run("refuses a binary shorter than a header", func(t *testing.T) {
		err := recomputeChildChecksum(make([]byte, 8))
		if err == nil || err.Error() != "recomputeChildChecksum: binary too short (8 bytes) to contain a Spin object header" {
			t.Errorf("%v", err)
		}
	})
	t.Run("refuses a code size that points past the end", func(t *testing.T) {
		bin := make([]byte, 16)
		bin[4] = 100
		err := recomputeChildChecksum(bin)
		if err == nil || err.Error() != "recomputeChildChecksum: checksum offset 108 >= binary length 16 (psize=100)" {
			t.Errorf("%v", err)
		}
	})
	t.Run("refuses a code size that is negative", func(t *testing.T) {
		bin := make([]byte, 16)
		binary.LittleEndian.PutUint32(bin[4:], 0xFFFFFFF0)
		if err := recomputeChildChecksum(bin); err == nil {
			t.Error("a negative code size was accepted")
		}
	})
	t.Run("makes a well-formed binary sum to zero", func(t *testing.T) {
		bin := make([]byte, 16)
		bin[4] = 4 // the checksum is at 12
		bin[9] = 0x41
		if err := recomputeChildChecksum(bin); err != nil {
			t.Fatal(err)
		}
		var sum byte
		for _, b := range bin {
			sum += b
		}
		if sum != 0 {
			t.Errorf("sums to %d", sum)
		}
	})
}
