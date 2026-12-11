package program

import (
	"encoding/hex"
	"encoding/json"
	"errors"

	"github.com/ironsheep/PNut-Fusion/internal/cache"
	"github.com/ironsheep/PNut-Fusion/internal/p1/clock"
	"github.com/ironsheep/PNut-Fusion/internal/p1/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/objfile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
)

// A P1 entry keeps, besides the object's file, two JSON payloads. The .dbg
// holds what a hit replays into the compile that skips the object (cache.go);
// the .sym holds the objects: the object itself, and every object its subtree
// stored in the heap, each with what a parent links of it and what the stages
// after the compile read.

// errNotPayload is a payload of another format, or one that lacks a part or
// points outside itself.
var errNotPayload = errors.New("not a payload of this format")

// text is a string kept byte for byte. JSON holds text as UTF-8, and a name
// the compiler reads or makes may hold any byte: a file name is the bytes of
// the source, and a local label's name ends in a count.
type text string

func (t text) MarshalJSON() ([]byte, error) { return json.Marshal([]byte(t)) }

func (t *text) UnmarshalJSON(data []byte) error {
	var b []byte
	if err := json.Unmarshal(data, &b); err != nil {
		return err
	}
	*t = text(b)
	return nil
}

// replayPayload is the content of an entry's .dbg file.
type replayPayload struct {
	Version int `json:"cacheFormatVersion"`
	// Reads are the files the subtree read after the object's own load, in
	// order: its children's, the object's own again when it has children, and
	// its FILE data.
	Reads []fileRead `json:"reads"`
	// Opens are the opens the subtree made after the object's own load, as the
	// compile records them, in order: each counts toward the most a compile may
	// open.
	Opens []text `json:"opens"`
	// Messages are the preprocessor's messages of those loads, in order.
	Messages []messageRecord `json:"messages"`
	// State is the preprocessor's state when the object finished, which the
	// next object's load starts from.
	State stateRecord `json:"state"`
	// Reached are the child files the walk of the subtree reached, at their
	// levels below the object.
	Reached []reachedFile `json:"reached"`
	// Paths are the paths of the objects of the subtree begun, the object's
	// own first, which the check for a circular reference reads.
	Paths []text `json:"paths"`
	// Levels is how many levels of objects lie below the object.
	Levels int `json:"levels"`
	// Distilled is the bytes distilling removed from the object and the
	// objects below it.
	Distilled int `json:"distilled"`
}

type messageRecord struct {
	File  text          `json:"file"`
	Line  int           `json:"line"`
	Level preproc.Level `json:"level"`
	Text  text          `json:"text"`
}

func messageOf(m preproc.Message) messageRecord {
	return messageRecord{File: text(m.File), Line: m.Line, Level: m.Level, Text: text(m.Text)}
}

// messages are the payload's messages, as the preprocessor gave them.
func (p *replayPayload) messages() []preproc.Message {
	out := make([]preproc.Message, len(p.Messages))
	for i, m := range p.Messages {
		out[i] = preproc.Message{File: string(m.File), Line: m.Line, Level: m.Level, Text: string(m.Text)}
	}
	return out
}

// stateRecord is a preprocessor state: the names defined, with their text, and
// the brace comments open.
type stateRecord struct {
	Defs      []defRecord `json:"defs"`
	InComment int         `json:"inComment"`
}

type defRecord struct {
	Name  text `json:"name"`
	Value text `json:"value"`
}

func stateOf(s preproc.State) stateRecord {
	r := stateRecord{Defs: []defRecord{}, InComment: s.InComment}
	for _, d := range s.Defs.All() {
		r.Defs = append(r.Defs, defRecord{Name: text(d.Name), Value: text(d.Value)})
	}
	return r
}

// state is the state the record keeps: the same names defined to the same
// text, which is all a state is read for.
func (r stateRecord) state() preproc.State {
	var defs preproc.Defs
	for _, d := range r.Defs {
		defs = defs.Define(string(d.Name), string(d.Value))
	}
	return preproc.State{Defs: defs, InComment: r.InComment}
}

// nonNil is s, or an empty slice for none: a payload keeps every list as a list,
// so that a payload that lacks one is known from one whose list is empty.
func nonNil[S ~[]E, E any](s S) S {
	if s == nil {
		return S{}
	}
	return s
}

// encodeReplay makes the .dbg payload.
func encodeReplay(p replayPayload) ([]byte, error) {
	p.Version = cache.FormatVersion
	p.Reads = nonNil(p.Reads)
	p.Opens = nonNil(p.Opens)
	p.Messages = nonNil(p.Messages)
	p.Reached = nonNil(p.Reached)
	p.Paths = nonNil(p.Paths)
	return json.Marshal(p)
}

// decodeReplay reads a .dbg payload.
func decodeReplay(data []byte) (*replayPayload, error) {
	var p replayPayload
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	lists := p.Reads != nil && p.Opens != nil && p.Messages != nil && p.Reached != nil && p.Paths != nil
	if p.Version != cache.FormatVersion || !lists || p.State.Defs == nil || p.Levels < 0 {
		return nil, errNotPayload
	}
	return &p, nil
}

// objectsPayload is the content of an entry's .sym file.
type objectsPayload struct {
	Version int `json:"cacheFormatVersion"`
	// Own is the object itself, whose file is the entry's .bin.
	Own objectRecord `json:"own"`
	// Stored are the objects the subtree stored in the heap, in the order it
	// stored them. A record names its children by their places here.
	Stored []objectRecord `json:"stored"`
}

// objectRecord is an Object, but its line table and its report, which an
// entry does not keep.
type objectRecord struct {
	Name text   `json:"name"`
	Path text   `json:"path"`
	Key  string `json:"key"`
	// Bytes is the object's file; the Own record has none, as its file is the
	// entry's .bin.
	Bytes []byte `json:"bytes,omitempty"`
	// VarSize, Program and Interface are the object's file as a parent reads
	// it: the bytes of variables, the bytes of its program after the header,
	// and its interface.
	VarSize        int               `json:"varSize"`
	Program        int               `json:"program"`
	Interface      []objfile.Entry   `json:"interface"`
	Children       []int             `json:"children"`
	ChildFiles     []text            `json:"childFiles"`
	Methods        []compile.Method  `json:"methods"`
	FirstPubParams int               `json:"firstPubParams"`
	Edges          []compile.Edge    `json:"edges"`
	Objects        []compile.ObjDecl `json:"objects"`
	Labels         []labelRecord     `json:"labels"`
	Vars           []compile.VarDecl `json:"vars"`
	Dropped        []text            `json:"dropped"`
	Clock          clock.Result      `json:"clock"`
	Distilled      int               `json:"distilled"`
}

// labelRecord is a DAT label, its name kept byte for byte.
type labelRecord struct {
	Name   text         `json:"name"`
	Type   symbols.Type `json:"type"`
	Offset int          `json:"offset"`
	Cog    int          `json:"cog"`
	Org    bool         `json:"org"`
	Orgx   bool         `json:"orgx"`
}

func texts(s []string) []text {
	out := make([]text, len(s))
	for i, v := range s {
		out[i] = text(v)
	}
	return out
}

func strs(t []text) []string {
	if len(t) == 0 {
		return nil
	}
	out := make([]string, len(t))
	for i, v := range t {
		out[i] = string(v)
	}
	return out
}

// recordOf is the record of o, whose children are at their places in index, and
// whose path the store keeps (cache.Store.Scope). It reports false when a child
// is not there.
func recordOf(o *Object, index map[*Object]int, bytes bool, store *cache.Store) (objectRecord, bool) {
	r := objectRecord{
		Name:           text(o.Name),
		Path:           text(store.Scope(o.Path)),
		Key:            o.Key.String(),
		VarSize:        o.File.VarSize,
		Program:        len(o.File.Program),
		Interface:      o.File.Interface,
		Children:       make([]int, len(o.Children)),
		ChildFiles:     texts(o.ChildFiles),
		Methods:        o.Methods,
		FirstPubParams: o.FirstPubParams,
		Edges:          o.Edges,
		Objects:        o.Names.Objects,
		Vars:           o.Names.Vars,
		Labels:         make([]labelRecord, len(o.Names.Labels)),
		Dropped:        texts(o.Dropped),
		Clock:          o.Clock,
		Distilled:      o.Distilled,
	}
	if bytes {
		r.Bytes = o.Bytes
	}
	for i, c := range o.Children {
		at, ok := index[c]
		if !ok {
			return objectRecord{}, false
		}
		r.Children[i] = at
	}
	for i, l := range o.Names.Labels {
		r.Labels[i] = labelRecord{Name: text(l.Name), Type: l.Type, Offset: l.Offset, Cog: l.Cog, Org: l.Org, Orgx: l.Orgx}
	}
	return r, true
}

// encodeObjects makes the .sym payload of own, whose subtree stored the
// objects stored in the heap. It reports false when an object links one that
// is not among them.
func encodeObjects(own *Object, stored []*Object, store *cache.Store) ([]byte, bool) {
	index := make(map[*Object]int, len(stored))
	for i, o := range stored {
		index[o] = i
	}
	p := objectsPayload{Version: cache.FormatVersion, Stored: make([]objectRecord, len(stored))}
	var ok bool
	for i, o := range stored {
		if p.Stored[i], ok = recordOf(o, index, true, store); !ok {
			return nil, false
		}
	}
	if p.Own, ok = recordOf(own, index, false, store); !ok {
		return nil, false
	}
	data, err := json.Marshal(p)
	return data, err == nil
}

// object is the Object the record keeps, whose file is data and whose path the
// store made absolute again; its children are linked by the caller.
func (r objectRecord) object(data []byte, store *cache.Store) (*Object, error) {
	if r.Program < 0 || objfile.HeaderSize+r.Program > len(data) {
		return nil, errNotPayload
	}
	var key Key
	b, err := hex.DecodeString(r.Key)
	if err != nil || len(b) != len(key) {
		return nil, errNotPayload
	}
	copy(key[:], b)
	o := &Object{
		Name:  string(r.Name),
		Path:  store.Unscope(string(r.Path)),
		Key:   key,
		Bytes: data,
		File: objfile.File{
			VarSize:   r.VarSize,
			Program:   data[objfile.HeaderSize : objfile.HeaderSize+r.Program : objfile.HeaderSize+r.Program],
			Interface: r.Interface,
		},
		ChildFiles:     strs(r.ChildFiles),
		Methods:        r.Methods,
		FirstPubParams: r.FirstPubParams,
		Edges:          r.Edges,
		Names:          compile.Names{Objects: r.Objects, Vars: r.Vars},
		Dropped:        strs(r.Dropped),
		Clock:          r.Clock,
		Distilled:      r.Distilled,
	}
	for _, l := range r.Labels {
		o.Names.Labels = append(o.Names.Labels, compile.DatLabel{
			Name: string(l.Name), Type: l.Type, Offset: l.Offset, Cog: l.Cog, Org: l.Org, Orgx: l.Orgx,
		})
	}
	return o, nil
}

// link gives o the children the record names among stored.
func (r objectRecord) link(o *Object, stored []*Object) error {
	for _, at := range r.Children {
		if at < 0 || at >= len(stored) {
			return errNotPayload
		}
		o.Children = append(o.Children, stored[at])
	}
	return nil
}

// decodeObjects reads a .sym payload, whose own object's file is bin, and
// returns the object and the objects its subtree stored in the heap.
func decodeObjects(data, bin []byte, store *cache.Store) (*Object, []*Object, error) {
	var p objectsPayload
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, nil, err
	}
	if p.Version != cache.FormatVersion || p.Stored == nil {
		return nil, nil, errNotPayload
	}
	stored := make([]*Object, len(p.Stored))
	for i, r := range p.Stored {
		o, err := r.object(r.Bytes, store)
		if err != nil {
			return nil, nil, err
		}
		stored[i] = o
	}
	for i, r := range p.Stored {
		if err := r.link(stored[i], stored); err != nil {
			return nil, nil, err
		}
	}
	own, err := p.Own.object(bin, store)
	if err != nil {
		return nil, nil, err
	}
	if err := p.Own.link(own, stored); err != nil {
		return nil, nil, err
	}
	return own, stored, nil
}

// metaNote is the content of an entry's .meta file, a note for people.
type metaNote struct {
	Source             string `json:"source"`
	Target             string `json:"target"`
	CompilerVersion    string `json:"compilerVersion"`
	CacheFormatVersion int    `json:"cacheFormatVersion"`
	Timestamp          int64  `json:"timestamp"`
	BinarySize         int    `json:"binarySize"`
	StoredObjects      int    `json:"storedObjects"`
}

func (n metaNote) bytes() []byte {
	data, _ := json.MarshalIndent(n, "", "  ")
	return data
}
