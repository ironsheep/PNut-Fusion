package compile

import (
	"encoding/binary"
	"errors"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/cache"
	"github.com/ironsheep/PNut-Fusion/internal/objtree"
	"github.com/ironsheep/PNut-Fusion/internal/p2/debugdata"
	"github.com/ironsheep/PNut-Fusion/internal/source"
	"github.com/ironsheep/PNut-Fusion/internal/trace"
)

// The object cache makes a compile that finds an object unchanged skip it: the
// object, and the objects below it, are not read, parsed or compiled. What the
// compile would have had from them has to come from the entry instead, and
// each piece of it is what a compile that ran them would have left:
//
//   - the object file, which the parent links;
//   - the object's break sites, patched to the numbers the DEBUG records get in
//     this compile, whose table the object's records are entered into again;
//   - the preprocessor symbols the subtree exported, which the files read after
//     it are preprocessed with;
//   - the bytes the distillers removed from it, and the DOWNLOAD_BAUD its CON
//     blocks set, which later objects and the listing read;
//   - its names and its tree of children, which the memory map is written from;
//   - its manifest, which the parent's entry folds into its own;
//   - the reads of the files it stands for, its data files and the files of the
//     objects below it, which a record of the files the build read is told of.
//
// A payload that is not what a compile stored is a damaged cache, and stops
// the build: it is never compiled over in silence.

// injection is a DEBUG record entered in the table, and the number it got.
type injection struct {
	record []byte
	index  int
}

// subtreeMark is where the compile stood when it began an object, so that
// what the object's subtree added after it can be told from what was there
// before.
type subtreeMark struct {
	name  string
	depth int
	// The lengths of the compile's records, and its settings, at the object.
	exports, injects, manifests, removed, bauds, reads int
	// deepest is the deepest level begun, before this object.
	deepest int
}

// markSubtree is the mark of the object name, begun depth levels below the
// top.
func (s *Session) markSubtree(name string, depth int) subtreeMark {
	return subtreeMark{
		name:      name,
		depth:     depth,
		exports:   len(s.exported),
		injects:   len(s.injects),
		manifests: len(s.manifests),
		removed:   s.removedTotal,
		bauds:     s.baudSets,
		reads:     len(s.reads),
	}
}

// measure starts the measure of the subtree the mark begins, which compiles:
// its depth is the deepest level begun so far.
func (s *Session) measure(m *subtreeMark) { m.deepest, s.deepest = s.deepest, m.depth }

// leftBehind ends the measure of the subtree begun at m, and returns what the
// subtree left for the objects compiled after it, the paths of its reads
// mapped by scope: the record a compile that does not compile the subtree
// replays, or checks its own against. It holds no DEBUG record, which only the
// object cache keeps (keepRecords).
func (s *Session) leftBehind(m *subtreeMark, scope func(string) string) dbgPayload {
	p := dbgPayload{
		Reads:          source.MapPaths(s.reads[m.reads:], scope),
		SubtreeExports: slices.Clone(s.exported[m.exports:]),
		Levels:         s.deepest - m.depth,
		RemovedBytes:   s.removedTotal - m.removed,
		Loc:            dbgLoc{HubMode: s.loc.hubMode, HubOrg: s.loc.hubOrg, CogOrg: s.loc.cogOrg},
	}
	s.deepest = max(m.deepest, s.deepest)
	if s.baudSets != m.bauds {
		v := s.downloadBaud
		p.DownloadBaud = &v
	}
	return p
}

// cacheMark is where the compile stood when it reached an object the cache
// looks up, and what the cache knows the object by.
type cacheMark struct {
	subtreeMark
	key       string
	overrides []cache.Override
	// own are the object's source and the files it kept with #include, as they
	// were when the object was read.
	own []cache.File
}

// cacheError is an error of the cache found while compiling the object at the
// parser's place.
func (s *Session) cacheError(format string, args ...any) error {
	return &Error{Msg: fmt.Sprintf(format, args...), Pos: s.parserAt}
}

// sidecarError is the text for a payload file that is not what the entry says.
func (s *Session) sidecarError(what, name, key string) error {
	return s.cacheError("Object cache: %s for [%s] (key=%s...). Run with --cache-clear to rebuild.", what, name, key[:12])
}

// objectName is the name of an object's file as its compile calls it.
func objectName(src ObjectSource) string {
	if src.Name == "" && src.Source != nil {
		return src.Source.Base
	}
	return src.Name
}

// noteReads adds the reads of an object's file and its includes to those of
// the compile, as the object begins: read now, or, for a file the build read
// before, when it was first read.
func (s *Session) noteReads(src ObjectSource) {
	if src.Read.Path != "" {
		s.reads = append(s.reads, src.Read)
	}
	if src.Source != nil {
		s.reads = append(s.reads, src.Source.IncludeReads...)
	}
}

// keyInputs is what decides what the object compiles to, as the object cache
// keys it: its name and text, the constants its OBJ line sets, and the
// settings of the compile. Without a cache the compiler's version, the -I
// folders, the -U symbols and whether the files are preprocessed are left out,
// which are the same for every object of the compile; so is the folder of the
// top file, without one.
func (s *Session) keyInputs(src ObjectSource, d objDecl) cache.KeyInputs {
	in := cache.KeyInputs{
		Target:  cache.P2,
		Name:    objectName(src),
		Debug:   s.opts.Debug,
		Defines: slices.Concat(s.opts.Defined, s.exported),
	}
	if d.overrides != nil {
		for sym := range d.overrides.All() {
			in.Overrides = append(in.Overrides, cache.Override{Name: sym.Name, Kind: int(sym.Value.Type), Value: sym.Value.Value})
		}
	}
	if doc := src.Source; doc != nil {
		in.Lines = make([]string, len(doc.Lines))
		for i, l := range doc.Lines {
			in.Lines[i] = l.Text
		}
	}
	if s.opts.Source != nil {
		in.Root = filepath.Dir(s.opts.Source.Path)
	}
	if c := s.opts.Cache; c != nil {
		in.Version, in.Undefines, in.Includes, in.NoPreprocess = c.Version, c.Undefines, c.Includes, c.NoPreprocess
	}
	return in
}

// cacheLookup looks the object up in the cache. It returns the unit that
// stands in for the object's compile when the entry is found current, and
// otherwise the mark the compile of the object stores its entry with.
func (s *Session) cacheLookup(src ObjectSource, d objDecl, depth int) (objtree.Unit[objDecl, *built], *cacheMark, error) {
	doc := src.Source
	if doc == nil || s.opts.Source == nil {
		return nil, nil, nil
	}
	c := s.opts.Cache
	m := &cacheMark{subtreeMark: s.markSubtree(objectName(src), depth)}
	in := s.keyInputs(src, d)
	m.overrides = in.Overrides
	m.key = c.Store.Key(in)
	for _, path := range slices.Concat([]string{doc.Path}, doc.Includes) {
		f, err := cache.FileOf(path)
		if err != nil {
			return nil, nil, s.cacheError("%s", err)
		}
		m.own = append(m.own, f)
	}

	// A compile that records line tables or forms is served nothing: an entry
	// holds neither. It still compiles into the cache.
	var hit *cache.Hit
	var err error
	if !s.opts.Lines && !s.opts.Forms {
		hit, err = c.Store.Lookup(m.key)
	}
	if corrupt, ok := errors.AsType[*cache.CorruptError](err); ok {
		return nil, nil, s.sidecarError(corrupt.File+" sidecar does not match its manifest", m.name, m.key)
	} else if err != nil {
		return nil, nil, s.cacheError("%s", err)
	}
	if hit != nil {
		u, served, err := s.replay(m, hit, depth)
		if err != nil {
			return nil, nil, err
		}
		if served {
			if tr := s.opts.Trace; tr.On(trace.Outline) {
				tr.Printf(trace.Outline, "%s: served from the object cache", m.name)
			}
			return u, nil, nil
		}
		if tr := s.opts.Trace; tr.On(trace.Outline) {
			tr.Printf(trace.Outline, "%s: object cache entry cannot be used, compiling", m.name)
		}
	} else if tr := s.opts.Trace; tr.On(trace.Outline) {
		tr.Printf(trace.Outline, "%s: not in the object cache, compiling", m.name)
	}
	// The object compiles: its subtree is measured from here.
	s.measure(&m.subtreeMark)
	return nil, m, nil
}

// replay puts an entry found current into the compile as the object's compile
// would have left it. It reports false, having changed nothing, when the entry
// cannot be used because the compile it replaces would have stopped, which the
// compile of the object, run in its place, reports from the object's own file
// and line: a DEBUG table that would overflow, object files that would pass
// the limit, or objects nested past the most a program may.
func (s *Session) replay(m *cacheMark, hit *cache.Hit, depth int) (objtree.Unit[objDecl, *built], bool, error) {
	dbg, records, err := decodeDbg(hit.Dbg)
	if err != nil {
		return nil, false, s.sidecarError("missing or invalid .dbg sidecar", m.name, m.key)
	}
	sym, err := decodeSym(hit.Sym)
	if err != nil {
		return nil, false, s.sidecarError("missing or invalid .sym sidecar", m.name, m.key)
	}
	if depth+dbg.Levels >= objStackLimit {
		return nil, false, nil
	}

	bin := slices.Clone(hit.Bin)
	var sites []BrkSite
	var saved *debugdata.Snapshot
	injectsAt := len(s.injects)
	undo := func() {
		if saved != nil {
			s.debug.Restore(saved)
		}
		s.injects = s.injects[:injectsAt]
	}
	if s.opts.Debug {
		saved = s.debug.Snapshot()
		numbers := make(map[int]int, len(records))
		for i, rec := range records {
			n, err := s.debug.Inject(rec)
			if err != nil {
				undo()
				return nil, false, nil
			}
			s.injects = append(s.injects, injection{record: rec, index: n})
			numbers[dbg.Records[i].Index] = n
		}
		for _, st := range dbg.BrkSites {
			n, ok := numbers[st.Index]
			if !ok {
				return nil, false, s.sidecarError(fmt.Sprintf("brkSite origIndex %d not in records map", st.Index), m.name, m.key)
			}
			site := BrkSite{Offset: st.Offset, Kind: BrkKind(st.Kind), Index: n}
			if err := patchBrkSite(bin, site, n); err != nil {
				return nil, false, s.cacheError("%s", err)
			}
			sites = append(sites, site)
		}
		if len(sites) > 0 {
			// A new break code changes the sum the loader checks.
			if err := recomputeChildChecksum(bin); err != nil {
				return nil, false, s.cacheError("%s", err)
			}
		}
	}
	if s.children.exceeds(bin) {
		undo()
		return nil, false, nil
	}
	reads := source.MapPaths(dbg.Reads, s.opts.Cache.Store.Unscope)
	if err := s.opts.Cache.Files.ReplayAll(reads); err != nil {
		return nil, false, s.cacheError("%s", err)
	}
	s.reads = append(s.reads, reads...)

	s.exported = append(s.exported, dbg.SubtreeExports...)
	if r, ok := s.opts.Objects.(ExportReplayer); ok {
		r.Replay(dbg.SubtreeExports)
	}
	s.removedTotal += dbg.RemovedBytes
	if dbg.DownloadBaud != nil {
		s.downloadBaud = *dbg.DownloadBaud
		s.baudSets++
	}
	s.deepest = max(s.deepest, depth+dbg.Levels)
	s.manifests = append(s.manifests, hit.Manifest)
	s.loc = location{hubMode: dbg.Loc.HubMode, hubOrg: dbg.Loc.HubOrg, cogOrg: dbg.Loc.CogOrg}

	b := &built{name: m.name, file: bin, brk: sites, variant: sym.variant, kids: sym.kids}
	if len(bin) >= 8 {
		b.program = int(binary.LittleEndian.Uint32(bin[4:]))
	}
	return &cachedUnit{s: s, b: b, removed: dbg.RemovedBytes}, true, nil
}

// cachedUnit stands in for the compile of an object served from the cache: it
// declares no children, as the compile of its subtree is done.
type cachedUnit struct {
	s       *Session
	b       *built
	removed int
}

func (u *cachedUnit) Children() []objDecl { return nil }

func (u *cachedUnit) Adopt([]*built) error { return nil }

// Finish deposits the object file where its parents find it, as the compile of
// the object would have.
func (u *cachedUnit) Finish() (*built, int, error) {
	if err := u.s.children.deposit(u.b.file); err != nil {
		return nil, 0, u.s.cacheError("%s", err)
	}
	return u.b, u.removed, nil
}

// store keeps the object the unit compiled in the cache, with what a compile
// that skips it will need.
func (u *objUnit) store(b *built) error {
	o, m := u.o, u.mark
	s := o.s
	c := s.opts.Cache

	manifest := cache.Merge(append(slices.Clone(s.manifests[m.manifests:]), m.own)...)
	blobs := make([]cache.File, 0, len(o.files))
	for _, f := range o.files {
		// Every file is found and read: one that was not stopped the compile
		// before the object was finished.
		blobs = append(blobs, cache.File{Path: f.path, Hash: cache.HashBytes(f.data)})
	}
	manifest = cache.Merge(manifest, blobs)
	s.manifests = append(s.manifests[:m.manifests], manifest)

	dbg := s.leftBehind(&m.subtreeMark, c.Store.Scope)
	if s.opts.Debug {
		if err := s.keepRecords(&dbg, b, s.injects[m.injects:]); err != nil {
			return o.atEOF(err)
		}
	}
	dbgBytes, err := encodeDbg(dbg)
	if err != nil {
		return err
	}
	symBytes, symbols, err := encodeSym(m.name, b.variant, b.kids)
	if err != nil {
		return err
	}
	note := metaNote{
		Source:             m.name,
		Overrides:          overridesNote(m.overrides),
		CompilerVersion:    c.Version,
		EnableDebug:        s.opts.Debug,
		CacheFormatVersion: cache.FormatVersion,
		BinarySize:         len(b.file),
		SymbolCount:        symbols,
	}
	if !c.Now.IsZero() {
		note.Timestamp = c.Now.UnixMilli()
	}
	return c.Store.Put(m.key, cache.Entry{
		Bin: b.file, Sym: symBytes, Dbg: dbgBytes, Meta: note.bytes(), Manifest: manifest,
	})
}

// keepRecords puts into the payload the DEBUG records the object's subtree
// entered, once each in the order they were entered, and the object's break
// sites, which name them by their places in that list: the numbers the records
// would get in a program that has no other.
func (s *Session) keepRecords(p *dbgPayload, b *built, log []injection) error {
	place := make(map[int]int) // a number this compile gave, to the record's place
	seen := make(map[string]int)
	for _, in := range log {
		at, ok := seen[string(in.record)]
		if !ok {
			at = len(p.Records) + 1
			seen[string(in.record)] = at
			p.Records = append(p.Records, dbgRecord{Index: at, Bytes: base64Of(in.record)})
		}
		if _, ok := place[in.index]; !ok {
			place[in.index] = at
		}
	}
	for _, site := range b.brk {
		at, ok := place[site.Index]
		if !ok {
			return fmt.Errorf("internal error: the break site at %d names DEBUG record %d, which the object did not enter", site.Offset, site.Index)
		}
		p.BrkSites = append(p.BrkSites, dbgSite{Offset: site.Offset, Kind: int(site.Kind), Index: at})
	}
	return nil
}
