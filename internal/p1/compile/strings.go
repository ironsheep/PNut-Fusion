package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// Limits of a method's string pool.
const (
	// maxStrings is the most STRINGs a method may hold. OpenSpin refuses the
	// 258th, and accepts a 257th, which writes past its tables and corrupts
	// the first (ledger entry 19).
	maxStrings = 256
	// poolLimit is the most bytes a method's strings may take, their
	// terminators included.
	poolLimit = 0x8000
)

// stringPool is the strings of one method, which follow its code: each
// STRING in the text is a site, whose characters are entered once, at the
// end of the pool, when the site is first compiled, and again over the same
// bytes each time it is compiled again (OpenSpin d1991aa
// StringConstantRoutines.cpp). Two sites never share their bytes, even when
// their characters are the same.
type stringPool struct {
	sites []stringSite
	// buf holds the characters entered, and n is how many of them the pool
	// holds: entering a site again sets n back to the site's start, and the
	// bytes past n are written over or left out.
	buf []byte
	n   int
	// allowed is clear where no STRING may be.
	allowed bool
	// patching is clear while a compile's bytes are being thrown away: a use
	// of a string compiled then is not the one the image keeps.
	patching bool
}

// stringSite is one STRING in the text.
type stringSite struct {
	// key is the token mark after the STRING's "(", which names the site.
	key int
	// line is the line of the text the STRING is on.
	line int
	// offset is where the site's characters start in the pool.
	offset int
	// patch is where in the image the address of the characters goes, or -1
	// when no use the image keeps has been compiled.
	patch int
}

func newStringPool() stringPool { return stringPool{allowed: true, patching: true} }

// poolMark is the state of a stringPool a compile that fails is taken back to.
type poolMark struct {
	sites, n          int
	allowed, patching bool
}

// mark returns the state of the pool, for restore.
func (s *stringPool) mark() poolMark {
	return poolMark{sites: len(s.sites), n: s.n, allowed: s.allowed, patching: s.patching}
}

// restore puts the pool back as it was at m: the sites entered since are
// forgotten, the characters entered since are written over, and a compile that
// ended in the middle of a skipped or STRING-free expression does not leave
// its settings behind.
func (s *stringPool) restore(m poolMark) {
	s.sites = s.sites[:m.sites]
	s.n, s.allowed, s.patching = m.n, m.allowed, m.patching
}

// site returns the site whose key is key, entering it, on line line, when it
// is new, and sets the pool to enter its characters from its start.
func (s *stringPool) site(key, line int) (int, errtext.Error) {
	for i := range s.sites {
		if s.sites[i].key == key {
			s.n = s.sites[i].offset
			return i, ""
		}
	}
	if len(s.sites) == maxStrings {
		return 0, errtext.TooManyStrings
	}
	s.sites = append(s.sites, stringSite{key: key, line: line, offset: s.n, patch: -1})
	return len(s.sites) - 1, ""
}

// add enters the character c of the string being entered.
func (s *stringPool) add(c byte) errtext.Error {
	if s.n >= poolLimit {
		return errtext.TooManyStringChars
	}
	if s.n < len(s.buf) {
		s.buf[s.n] = c
	} else {
		s.buf = append(s.buf, c)
	}
	s.n++
	return ""
}

// patch notes that the address of site i's characters goes at offset at of
// the image, unless the use is being thrown away.
func (s *stringPool) patch(i, at int) {
	if s.patching {
		s.sites[i].patch = at
	}
}

// place writes the pool after the method's return, and patches each use with
// the address of its characters: an offset in the object with bit 15 set,
// big-endian (OpenSpin d1991aa StringConstantRoutines.cpp:86-115). Each
// site's characters are entered in the line table as its line's.
func (s *stringPool) place(p *methodPass) *token.Error {
	at := p.o.Image.Len()
	for _, site := range s.sites {
		if site.patch >= 0 {
			addr := (at + site.offset) | 0x8000
			p.o.Image.set(site.patch, byte(addr>>8))
			p.o.Image.set(site.patch+1, byte(addr))
		}
	}
	for i, site := range s.sites {
		end := s.n
		if i+1 < len(s.sites) {
			end = min(end, s.sites[i+1].offset)
		}
		if site.offset >= end {
			continue
		}
		p.o.beginLine(site.line)
		for _, c := range s.buf[site.offset:end] {
			if err := p.put(c); err != nil {
				return err
			}
		}
		p.endLine()
	}
	return nil
}
