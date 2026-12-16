package program

import (
	"errors"
	"fmt"
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/cache"
	"github.com/ironsheep/PNut-Fusion/internal/objtree"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// The object cache makes a compile that finds an object below the top
// unchanged skip it: the object and the objects below it are not compiled.
// The object's own file and #includes are read and preprocessed as always,
// since its key is made from its text; what the compile of the rest would
// have left comes from the entry instead:
//
//   - the object's file, which its parent links, and its records, which the
//     memory map, the object tree and a removal of unused code read, with
//     those of every object its subtree stored in the heap, which a later
//     object may link;
//   - the files the subtree read, which the parent's entry vouches for, and
//     which a record of the files the compile reads is told of;
//   - the files it opened, which count, in their order, toward the most a
//     compile may open;
//   - the preprocessor's messages, and the state it handed on;
//   - the child files the walk reached, which OpenSpin prints its tree from;
//   - how deep the subtree nests, the paths of its objects, which the check
//     for a circular reference reads, and the bytes distilling removed.
//
// An entry is not served where the compile it stands for would not have done
// what the entry holds: where it would nest too deep, reach an object it is
// declared under, open too many files or fill the heap, or would link an
// object the heap held before it began. The object then compiles, and reports
// what stops it as it would without a cache. An entry whose payloads are not
// what a compile stores is a damaged cache, and stops the compile.

// fileRead is a file the compile read: how the search found it, and the
// SHA-256 of the bytes read, in hex.
type fileRead struct {
	source.Reading
	Hash string `json:"hash"`
}

// unscope is the path the entry's kept path p stands for: an entry keeps an
// absolute path relative to the folder the cache keeps paths relative to, so
// that an entry is the same whichever copy of a project stored it
// (cache.Store.Scope).
func (t *target) unscope(p text) string { return t.cfg.Cache.Store.Unscope(string(p)) }

// readings are the reads without their hashes.
func readings(reads []fileRead) []source.Reading {
	out := make([]source.Reading, len(reads))
	for i, r := range reads {
		out[i] = r.Reading
	}
	return out
}

// mapReads returns the reads with each path, the folder a search began in
// among them, as fn makes it (source.MapPaths).
func mapReads(reads []fileRead, fn func(string) string) []fileRead {
	out := make([]fileRead, len(reads))
	for i, r := range source.MapPaths(readings(reads), fn) {
		out[i] = fileRead{Reading: r, Hash: reads[i].Hash}
	}
	return out
}

// reachedFile is a child file the walk reached: its level below the top
// object, or in an entry below the cached object, and its name as OpenSpin
// names it.
type reachedFile struct {
	Level int  `json:"level"`
	File  text `json:"file"`
}

// trail is what the object cache keeps of a compile as it goes; the part of
// each record from where an object began is its subtree's.
type trail struct {
	// reads are the files the compile read, in order.
	reads []fileRead
	// reached are the child files the walk reached, in order.
	reached []reachedFile
	// begun are the paths of the objects begun, and deepest the deepest level
	// of an object begun.
	begun   []string
	deepest int
	// distilled is the bytes distilling removed from every object finished.
	distilled int
}

// begin notes an object begun, at the path, depth levels below the top.
func (tr *trail) begin(path string, depth int) {
	if tr == nil {
		return
	}
	tr.begun = append(tr.begun, path)
	tr.deepest = max(tr.deepest, depth)
}

// noteRead keeps the read of the file a search of the kind found, whose bytes
// are data, for a compile that uses the cache, and returns the place the read
// has among the compile's reads.
func (t *target) noteRead(kind source.Kind, file source.Located, data []byte) int {
	if t.trail == nil {
		return 0
	}
	at := len(t.trail.reads)
	t.trail.reads = append(t.trail.reads, fileRead{
		Reading: source.Reading{Kind: kind, Path: t.cfg.Files.Resolve(file.Path), Rel: file.Rel},
		Hash:    cache.HashBytes(data),
	})
	return at
}

// subtreeMark is where the compile stood when it began an object, so that what
// the object's subtree added can be told from what was there before.
type subtreeMark struct {
	depth int
	// The lengths of the compile's records at the mark.
	reads, opens, messages, reached, begun, distilled int
	// deepest is the deepest level begun before this object.
	deepest int
}

// markSubtree is the mark of an object depth levels below the top, begun now.
func (t *target) markSubtree(depth int) subtreeMark {
	tr := t.trail
	return subtreeMark{
		depth:     depth,
		reads:     len(tr.reads),
		opens:     len(t.opens.Opened()),
		messages:  len(t.messages),
		reached:   len(tr.reached),
		begun:     len(tr.begun),
		distilled: tr.distilled,
	}
}

// measure starts the measure of the subtree the mark begins, which compiles:
// its depth is the deepest level begun so far.
func (t *target) measure(m *subtreeMark) { m.deepest, t.trail.deepest = t.trail.deepest, m.depth }

// cacheMark is where the compile stood when it began an object the cache
// looks up, and what the cache knows the object by.
type cacheMark struct {
	subtreeMark
	key  string
	name string
	// own are the files the object's load read.
	own  []fileRead
	heap heapMark
}

// rulesOf names the preprocessor's rules, and whether an object with children
// is loaded again after them, for the key: the opens and messages an entry
// replays differ with it.
func rulesOf(cfg *Config) string {
	o := cfg.Preprocess
	return fmt.Sprintf("alternate=%t error-stop=%d reload=%t", o.Alternate, o.ErrorStop, cfg.ReloadParents)
}

// keyInputs are what decides what the object src compiles to, apart from the
// files of its subtree, which the entry's manifest vouches for. Without a
// cache the compiler's version is left out, which is the same for every
// object of the compile.
func (t *target) keyInputs(src *loaded) cache.KeyInputs {
	defs := src.in.Defs.All()
	in := cache.KeyInputs{
		Target:       cache.P1,
		Name:         src.name,
		Lines:        []string{string(src.text.Src)},
		Root:         t.cfg.Files.Resolve("."),
		Includes:     t.cfg.Includes,
		Defs:         make([]cache.Define, len(defs)),
		Rules:        rulesOf(&t.cfg),
		NoPreprocess: t.cfg.NoPreprocess,
		MemorySize:   t.cfg.EepromSize,
	}
	for i, d := range defs {
		in.Defs[i] = cache.Define{Name: d.Name, Value: d.Value}
	}
	if c := t.cfg.Cache; c != nil {
		in.Version = c.Version
	}
	return in
}

// damaged is the error of an entry whose files do not hold what a compile
// stores, found for the object of the file name.
func damaged(name, what, key string) error {
	return &Error{File: name, Msg: fmt.Sprintf(
		"Object cache: %s for [%s] (key=%s...). Run with --cache-clear to rebuild.", what, name, key[:12])}
}

// cacheLookup looks the object src, begun depth levels below the top, up in
// the cache. It returns the unit that stands in for the object's compile when
// the entry is found and can be served, and otherwise the mark the compile of
// the object stores its entry with.
func (t *target) cacheLookup(src *loaded, depth int) (objtree.Unit[decl, *Object], *cacheMark, error) {
	c := t.cfg.Cache
	m := &cacheMark{
		subtreeMark: t.markSubtree(depth),
		key:         c.Store.Key(t.keyInputs(src)),
		name:        src.name,
		own:         src.own,
		heap:        t.heap.mark(),
	}
	if !c.NoServe {
		hit, err := c.Store.Find(m.key)
		if corrupt, ok := errors.AsType[*cache.CorruptError](err); ok {
			return nil, nil, damaged(m.name, "the "+corrupt.File+" file does not match the entry's manifest", m.key)
		} else if err != nil {
			return nil, nil, &Error{File: m.name, Msg: err.Error()}
		}
		if hit != nil {
			u, err := t.replay(m, hit)
			if err != nil {
				return nil, nil, err
			}
			if u != nil {
				c.Store.Served()
				return u, nil, nil
			}
		}
		c.Store.Missed()
	}
	// The object compiles: its subtree is measured from here.
	t.measure(&m.subtreeMark)
	return nil, m, nil
}

// replay puts the entry hit, found current for the object of the mark, into
// the compile as the compile of the object and its subtree would have left
// it, and returns the unit that stands in for the object. It returns nil,
// having changed nothing, when the entry cannot be served here.
func (t *target) replay(m *cacheMark, hit *cache.Hit) (objtree.Unit[decl, *Object], error) {
	p, err := decodeReplay(hit.Dbg)
	if err != nil {
		return nil, damaged(m.name, "the .dbg file is missing or is not a payload of this format", m.key)
	}
	own, stored, err := decodeObjects(hit.Sym, hit.Bin, t.cfg.Cache.Store)
	if err != nil {
		return nil, damaged(m.name, "the .sym file is missing or is not a payload of this format", m.key)
	}
	begun := make([]string, len(p.Paths))
	for i, path := range p.Paths {
		begun[i] = t.unscope(path)
	}
	if !t.serves(m.depth, p, begun, own, stored) {
		return nil, nil
	}
	// serves has made sure the opens fit.
	if err := t.replayLeft(p, m.depth, t.cfg.Cache.Store.Unscope); err != nil {
		return nil, &Error{File: m.name, Msg: err.Error()}
	}
	for _, o := range stored {
		t.heap.store(o.Name, o)
	}
	return &cachedUnit{t: t, obj: own, depth: m.depth, distilled: p.Distilled}, nil
}

// replayLeft puts into the compile what the subtree of an object depth levels
// below the top left for the objects compiled after it, as p, the record
// leftBehind made of it, holds it, its paths mapped by unscope: the files it
// read, which the compile's Files are told of; the files it opened, which the
// caller has made sure fit the most a compile may open; the preprocessor's
// messages and the state it handed on; the child files the walk reached; and
// the objects begun and how deep they nest. The error is the Files'.
func (t *target) replayLeft(p *replayPayload, depth int, unscope func(string) string) error {
	reads := mapReads(p.Reads, unscope)
	if err := t.cfg.Files.ReplayAll(readings(reads)); err != nil {
		return err
	}
	tr := t.trail
	tr.reads = append(tr.reads, reads...)
	for _, path := range p.Opens {
		_ = t.opens.Record(unscope(string(path)))
	}
	t.messages = append(t.messages, p.messages()...)
	t.state = p.State.state()
	for _, r := range p.Reached {
		t.reach(depth+r.Level, string(r.File))
	}
	for _, path := range p.Paths {
		tr.begun = append(tr.begun, unscope(string(path)))
	}
	tr.deepest = max(tr.deepest, depth+p.Levels)
	return nil
}

// serves reports whether the entry of an object depth levels below the top,
// whose replay is p, the paths of whose subtree's objects are paths, and whose
// objects are own and stored, can stand for the
// object's compile here: the compile would nest no deeper than a program may,
// reach no object the object is declared under, open no more files than a
// compile may, and store in the heap the objects the entry holds, each new
// to the heap, with room for each.
func (t *target) serves(depth int, p *replayPayload, paths []string, own *Object, stored []*Object) bool {
	if depth+p.Levels >= nestLimit {
		return false
	}
	for _, path := range paths {
		if slices.Contains(t.paths[:depth], path) {
			return false
		}
	}
	if l := t.opens; l.Max > 0 && l.Before+len(l.Opened())+len(p.Opens) > l.Max {
		return false
	}
	need := len(stored)
	for _, o := range stored {
		if t.heap.holds(o.Name) {
			return false
		}
	}
	if !t.heap.holds(own.Name) {
		need++
	}
	return len(t.heap.objects)+need <= heapLimit
}

// cachedUnit stands in for the compile of an object served from the cache: it
// declares no children, as the compile of its subtree is done.
type cachedUnit struct {
	t         *target
	obj       *Object
	depth     int
	distilled int
}

func (u *cachedUnit) Children() []decl { return nil }

func (u *cachedUnit) Adopt([]*Object) error { return nil }

// Finish stores the object in the heap, as the compile of the object would
// have, and returns the heap's object of its file's name, and the bytes
// distilling removed from the object and its subtree.
func (u *cachedUnit) Finish() (*Object, int, error) {
	t := u.t
	held, ok := t.heap.store(u.obj.Name, u.obj)
	if !ok {
		return nil, 0, &Error{File: u.obj.Name, Msg: msgHeapOverflow}
	}
	t.trail.distilled += u.distilled
	t.level = u.depth - 1
	return held, u.distilled, nil
}

// store keeps obj, the object the compile begun at the mark finished, in the
// cache, with what a compile that serves it needs; heapAt is the heap's mark
// before the object was stored in it. An object whose subtree linked an object
// the heap held before the subtree began is not kept: its file would be
// another where the heap does not hold that object.
func (t *target) store(m *cacheMark, obj *Object, heapAt heapMark) error {
	tr := t.trail
	p := t.leftBehind(&m.subtreeMark, t.cfg.Cache.Store.Scope)
	for _, i := range t.heap.found[m.heap.found:heapAt.found] {
		if i < m.heap.objects {
			return nil
		}
	}
	stored := t.heap.objects[m.heap.objects:heapAt.objects]
	syms, ok := encodeObjects(obj, stored, t.cfg.Cache.Store)
	if !ok {
		return nil
	}
	dbg, err := encodeReplay(p)
	if err != nil {
		return err
	}
	c := t.cfg.Cache
	note := metaNote{
		Source:             m.name,
		Target:             string(cache.P1),
		CompilerVersion:    c.Version,
		CacheFormatVersion: cache.FormatVersion,
		BinarySize:         len(obj.Bytes),
		StoredObjects:      len(stored),
	}
	if !c.Now.IsZero() {
		note.Timestamp = c.Now.UnixMilli()
	}
	manifest := cache.Merge(manifestOf(m.own), manifestOf(tr.reads[m.reads:]))
	return c.Store.Put(m.key, cache.Entry{Bin: obj.Bytes, Sym: syms, Dbg: dbg, Meta: note.bytes(), Manifest: manifest})
}

// leftBehind ends the measure of the subtree begun at m, and returns what the
// subtree left for the objects compiled after it, its paths mapped by scope:
// the record a compile that does not compile the subtree replays
// (replayLeft).
func (t *target) leftBehind(m *subtreeMark, scope func(string) string) replayPayload {
	tr := t.trail
	p := replayPayload{
		Reads:     mapReads(tr.reads[m.reads:], scope),
		Levels:    tr.deepest - m.depth,
		Distilled: tr.distilled - m.distilled,
		State:     stateOf(t.state),
	}
	tr.deepest = max(m.deepest, tr.deepest)
	for _, path := range tr.begun[m.begun:] {
		p.Paths = append(p.Paths, text(scope(path)))
	}
	for _, path := range t.opens.Opened()[m.opens:] {
		p.Opens = append(p.Opens, text(scope(path)))
	}
	for _, msg := range t.messages[m.messages:] {
		p.Messages = append(p.Messages, messageOf(msg))
	}
	for _, r := range tr.reached[m.reached:] {
		p.Reached = append(p.Reached, reachedFile{Level: r.Level - m.depth, File: r.File})
	}
	return p
}

// manifestOf is the manifest entries of the reads.
func manifestOf(reads []fileRead) []cache.File {
	files := make([]cache.File, len(reads))
	for i, r := range reads {
		files[i] = cache.File{Path: r.Path, Hash: r.Hash}
	}
	return files
}
