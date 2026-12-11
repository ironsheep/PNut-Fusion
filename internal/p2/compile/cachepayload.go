package compile

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/cache"
	"github.com/ironsheep/PNut-Fusion/internal/p2/layout"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// What a cached object keeps, besides its object file, is two JSON payloads
// that the cache stores beside it. The .dbg holds what a hit replays into the
// compile that skips the object: its DEBUG records, the places in the object
// file that hold their numbers, the preprocessor symbols its subtree
// exported, and the like. The .sym holds the object's names and its tree of
// children, which the memory map is written from.

// dbgPayload is the content of an entry's .dbg file.
type dbgPayload struct {
	Version int `json:"cacheFormatVersion"`
	// Records are the DEBUG records the object and the objects below it
	// entered, in the order they were entered, each once. A record is known by
	// its place in this list, from 1: the number it would have had in a
	// program with no other DEBUG record.
	Records []dbgRecord `json:"records"`
	// BrkSites are the places in the object file that hold a record's number,
	// each naming the record by its place in Records.
	BrkSites []dbgSite `json:"brkSites"`
	// SubtreeExports are the preprocessor symbols the objects below this one
	// exported with #pragma exportdef, in the order they did.
	SubtreeExports []string `json:"subtreeExports"`
	// Levels is how many levels of objects lie below this one.
	Levels int `json:"levels"`
	// DownloadBaud is the DOWNLOAD_BAUD the last object of the subtree to
	// define it set, absent when none did.
	DownloadBaud *uint32 `json:"downloadBaud,omitempty"`
	// Loc is the DAT location counter as the object's compile left it. A
	// later object's $ outside DAT reads it, so a hit restores it.
	Loc dbgLoc `json:"loc"`
	// Reads are the reads of the files the object stands for, after its own
	// file and includes, in the order its compile reads them: the data files
	// of its FILE statements, and the file, includes and data files of each
	// object below it.
	// An object file the build had read before, which the compile did not read
	// again, is among them: the entry may serve a build that has not read it,
	// and a record of the files a build read keeps each file once.
	Reads []source.Reading `json:"reads"`
	// RemovedBytes is the bytes the object distiller removed from this object
	// and those below it: its share of the listing's total. It stays the last
	// field, a number, as upstream's manifest-integrity checks expect.
	RemovedBytes int `json:"removedBytes"`
}

type dbgLoc struct {
	HubMode bool   `json:"hubMode"`
	HubOrg  uint32 `json:"hubOrg"`
	CogOrg  uint32 `json:"cogOrg"`
}

type dbgRecord struct {
	Index int    `json:"i"`
	Bytes string `json:"b"` // base64, the terminator included
}

type dbgSite struct {
	Offset int `json:"o"`
	// Kind is 0 for a byte of a method and 1 for the long of a BRK instruction.
	Kind  int `json:"k"`
	Index int `json:"i"`
}

// symPayload is the content of an entry's .sym file.
type symPayload struct {
	Version int `json:"cacheFormatVersion"`
	// Symbols are the object's own symbols.
	Symbols []symEntry `json:"symbols"`
	// Own is the rest of the object's own record.
	Own *symOwn `json:"own"`
	// Variants are the distinct compiles of the objects below this one, which
	// Instances point into: a hit never compiles them, so what each produced
	// is kept when it ran.
	Variants []symVariant `json:"variants"`
	// Instances are the objects below, each declaration in the order its
	// compile began, naming the declaration it is under.
	Instances []symInstance `json:"instances"`
}

type symOwn struct {
	File  string    `json:"f"`
	Sizes []varSize `json:"z"`
	Own   int       `json:"w"`
}

type symVariant struct {
	File    string     `json:"f"`
	Symbols []symEntry `json:"s"`
	Sizes   []varSize  `json:"z"`
	Own     int        `json:"w"`
}

// symEntry is a symbol of the memory map. T is the symbol's kind, and Y the
// data type of a label or a variable.
type symEntry struct {
	Name  string   `json:"n"`
	T     int      `json:"t"`
	V     symValue `json:"v"`
	Y     string   `json:"y,omitempty"`
	Label int      `json:"i,omitempty"`
}

// symValue is a symbol's value, tagged so a number is not mistaken for text.
type symValue struct {
	Decimal string `json:"$b"`
}

// varSize is the bytes a VAR variable takes, written [name, bytes].
type varSize struct {
	Name  string
	Bytes int
}

func (v varSize) MarshalJSON() ([]byte, error) { return json.Marshal([]any{v.Name, v.Bytes}) }

func (v *varSize) UnmarshalJSON(data []byte) error {
	var pair []json.RawMessage
	if err := json.Unmarshal(data, &pair); err != nil || len(pair) != 2 {
		return errors.New("a variable size is a name and a number")
	}
	if err := json.Unmarshal(pair[0], &v.Name); err != nil {
		return err
	}
	return json.Unmarshal(pair[1], &v.Bytes)
}

type symInstance struct {
	// RelativeParent is -1 for a declaration of the cached object itself, or
	// the place in Instances of the declaration it is under.
	RelativeParent int           `json:"relativeParent"`
	ChildPosition  int           `json:"childPosition"`
	SourceFileName string        `json:"sourceFileName"`
	Overrides      []symOverride `json:"overrides"`
	ElementCount   int           `json:"elementCount"`
	IsArray        bool          `json:"isArray"`
	Variant        int           `json:"variant"`
}

// symOverride is a constant an OBJ line set, its value the decimal of the 32
// bits stored, which for a float is its single-precision bits.
type symOverride struct {
	Name    string `json:"name"`
	Value   string `json:"value"`
	IsFloat bool   `json:"isFloat"`
}

// metaNote is the content of an entry's .meta file.
type metaNote struct {
	Source             string `json:"source"`
	Overrides          string `json:"overrides"`
	CompilerVersion    string `json:"compilerVersion"`
	EnableDebug        bool   `json:"enableDebug"`
	CacheFormatVersion int    `json:"cacheFormatVersion"`
	Timestamp          int64  `json:"timestamp"`
	BinarySize         int    `json:"binarySize"`
	SymbolCount        int    `json:"symbolCount"`
}

func (n metaNote) bytes() []byte {
	data, _ := json.MarshalIndent(n, "", "  ")
	return data
}

// encodeSym makes the .sym payload of an object: its own variant, under the
// name of its file, and the tree of children its compile recorded.
func encodeSym(name string, own layout.Variant, kids []*layout.Node) ([]byte, int, error) {
	p := symPayload{
		Version:   cache.FormatVersion,
		Symbols:   encodeSymbols(own.Symbols),
		Own:       &symOwn{File: name, Sizes: encodeSizes(own.VarSizes), Own: own.OwnVar},
		Variants:  []symVariant{},
		Instances: []symInstance{},
	}
	seen := make(map[string]int)
	var walk func(nodes []*layout.Node, parent int) error
	walk = func(nodes []*layout.Node, parent int) error {
		for _, n := range nodes {
			v := symVariant{File: n.Source, Symbols: encodeSymbols(n.Variant.Symbols), Sizes: encodeSizes(n.Variant.VarSizes), Own: n.Variant.OwnVar}
			content, err := json.Marshal(v)
			if err != nil {
				return err
			}
			index, ok := seen[string(content)]
			if !ok {
				index = len(p.Variants)
				p.Variants = append(p.Variants, v)
				seen[string(content)] = index
			}
			here := len(p.Instances)
			p.Instances = append(p.Instances, symInstance{
				RelativeParent: parent,
				ChildPosition:  n.Position,
				SourceFileName: n.Source,
				Overrides:      encodeOverrides(n.Overrides),
				ElementCount:   n.Elements,
				IsArray:        n.Array,
				Variant:        index,
			})
			if err := walk(n.Children, here); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(kids, -1); err != nil {
		return nil, 0, err
	}
	data, err := json.Marshal(p)
	return data, len(p.Symbols), err
}

func encodeSymbols(symbols []layout.Symbol) []symEntry {
	out := make([]symEntry, len(symbols))
	for i, s := range symbols {
		out[i] = symEntry{Name: s.Name, T: int(s.Kind), V: symValue{strconv.FormatUint(uint64(s.Value), 10)}, Y: s.Type}
		if s.Inline {
			out[i].Label = 1
		}
	}
	return out
}

func encodeSizes(sizes map[string]int) []varSize {
	out := make([]varSize, 0, len(sizes))
	for _, name := range slices.Sorted(maps.Keys(sizes)) {
		out = append(out, varSize{name, sizes[name]})
	}
	return out
}

func encodeOverrides(overrides []layout.Override) []symOverride {
	out := make([]symOverride, len(overrides))
	for i, o := range overrides {
		out[i] = symOverride{Name: o.Name, Value: strconv.FormatUint(uint64(o.Bits), 10), IsFloat: o.Float}
	}
	return out
}

// cachedObject is an object as its entry's .sym file gives it back: its own
// variant and file name, and the tree of objects it declared.
type cachedObject struct {
	name    string
	variant layout.Variant
	kids    []*layout.Node
}

// decodeSym reads a .sym payload. A payload that is of another format, lacks a
// part, or points outside itself is not one, and the error says so.
func decodeSym(data []byte) (*cachedObject, error) {
	var p symPayload
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	if p.Version != cache.FormatVersion || p.Symbols == nil || p.Own == nil || p.Variants == nil || p.Instances == nil {
		return nil, errors.New("not a payload of this format")
	}
	own, err := decodeVariant(p.Symbols, p.Own.Sizes, p.Own.Own)
	if err != nil {
		return nil, err
	}
	variants := make([]layout.Variant, len(p.Variants))
	for i, v := range p.Variants {
		if variants[i], err = decodeVariant(v.Symbols, v.Sizes, v.Own); err != nil {
			return nil, err
		}
	}
	nodes := make([]*layout.Node, len(p.Instances))
	var kids []*layout.Node
	for i, in := range p.Instances {
		if in.Variant < 0 || in.Variant >= len(variants) || in.RelativeParent < -1 || in.RelativeParent >= i {
			return nil, errors.New("an instance points outside the payload")
		}
		n := &layout.Node{
			Source:   in.SourceFileName,
			Position: in.ChildPosition,
			Elements: in.ElementCount,
			Array:    in.IsArray,
			Variant:  variants[in.Variant],
		}
		for _, o := range in.Overrides {
			bits, err := strconv.ParseUint(o.Value, 10, 32)
			if err != nil {
				return nil, err
			}
			n.Overrides = append(n.Overrides, layout.Override{Name: o.Name, Bits: uint32(bits), Float: o.IsFloat})
		}
		nodes[i] = n
		if in.RelativeParent == -1 {
			kids = append(kids, n)
		} else {
			nodes[in.RelativeParent].Children = append(nodes[in.RelativeParent].Children, n)
		}
	}
	return &cachedObject{name: p.Own.File, variant: own, kids: kids}, nil
}

func decodeVariant(symbols []symEntry, sizes []varSize, own int) (layout.Variant, error) {
	v := layout.Variant{OwnVar: own, VarSizes: make(map[string]int, len(sizes))}
	for _, s := range symbols {
		value, err := strconv.ParseUint(s.V.Decimal, 10, 32)
		if err != nil {
			return layout.Variant{}, err
		}
		v.Symbols = append(v.Symbols, layout.Symbol{
			Name: s.Name, Kind: layout.Kind(s.T), Type: s.Y, Value: uint32(value), Inline: s.Label == 1,
		})
	}
	for _, z := range sizes {
		v.VarSizes[z.Name] = z.Bytes
	}
	return v, nil
}

// encodeDbg makes the .dbg payload.
func encodeDbg(p dbgPayload) ([]byte, error) {
	p.Version = cache.FormatVersion
	if p.Records == nil {
		p.Records = []dbgRecord{}
	}
	if p.BrkSites == nil {
		p.BrkSites = []dbgSite{}
	}
	if p.SubtreeExports == nil {
		p.SubtreeExports = []string{}
	}
	if p.Reads == nil {
		p.Reads = []source.Reading{}
	}
	return json.Marshal(p)
}

// base64Of is a DEBUG record as the payload holds it.
func base64Of(record []byte) string { return base64.StdEncoding.EncodeToString(record) }

// decodeDbg reads a .dbg payload. A payload that is of another format or lacks
// a part is not one.
func decodeDbg(data []byte) (*dbgPayload, [][]byte, error) {
	var p dbgPayload
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, nil, err
	}
	if p.Version != cache.FormatVersion || p.Records == nil || p.BrkSites == nil || p.SubtreeExports == nil || p.Reads == nil {
		return nil, nil, errors.New("not a payload of this format")
	}
	records := make([][]byte, len(p.Records))
	for i, r := range p.Records {
		b, err := base64.StdEncoding.DecodeString(r.Bytes)
		if err != nil {
			return nil, nil, err
		}
		records[i] = b
	}
	return &p, records, nil
}

// patchBrkSite writes the break code code at the site in an object file: the
// byte of a method, or bits 9 to 16 of the long of a BRK instruction, whose
// other bits are kept.
func patchBrkSite(bin []byte, site BrkSite, code int) error {
	if code < 0 || code > 0xFF {
		return fmt.Errorf("patchBrkSite: brkCode %d out of range (0-255)", code)
	}
	switch site.Kind {
	case BrkSpin:
		if site.Offset >= len(bin) {
			return fmt.Errorf("patchBrkSite: spin offset %d >= bin length %d", site.Offset, len(bin))
		}
		bin[site.Offset] = byte(code)
	default:
		if site.Offset+3 >= len(bin) {
			return fmt.Errorf("patchBrkSite: pasm offset %d+3 >= bin length %d", site.Offset, len(bin))
		}
		bin[site.Offset+1] = bin[site.Offset+1]&0x01 | byte(code&0x7F)<<1
		bin[site.Offset+2] = bin[site.Offset+2]&0xFE | byte(code>>7)&0x01
	}
	return nil
}

// recomputeChildChecksum sets the checksum byte of an object file so that its
// bytes sum to zero, as the loader checks. Changing a break code changes the
// sum.
func recomputeChildChecksum(bin []byte) error {
	if len(bin) < 9 {
		return fmt.Errorf("recomputeChildChecksum: binary too short (%d bytes) to contain a Spin object header", len(bin))
	}
	psize := int(int32(binary.LittleEndian.Uint32(bin[4:])))
	at := 8 + psize
	if at >= len(bin) {
		return fmt.Errorf("recomputeChildChecksum: checksum offset %d >= binary length %d (psize=%d)", at, len(bin), psize)
	}
	if at < 0 {
		return fmt.Errorf("recomputeChildChecksum: checksum offset %d is before the start of the binary (psize=%d)", at, psize)
	}
	bin[at] = 0
	var sum byte
	for _, b := range bin {
		sum -= b
	}
	bin[at] = sum
	return nil
}

// overridesNote is the OBJ line's constants as the .meta file shows them:
// name:type:value, by name.
func overridesNote(o []cache.Override) string {
	sorted := slices.Clone(o)
	slices.SortFunc(sorted, func(a, b cache.Override) int { return strings.Compare(a.Name, b.Name) })
	parts := make([]string, len(sorted))
	for i, c := range sorted {
		parts[i] = c.Name + ":" + strconv.Itoa(c.Kind) + ":" + strconv.FormatUint(uint64(c.Value), 10)
	}
	return strings.Join(parts, ",")
}
