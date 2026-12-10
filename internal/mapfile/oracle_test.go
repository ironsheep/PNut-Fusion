package mapfile_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
	"github.com/ironsheep/PNut-Fusion/internal/testkit/mapcheck"
)

// The image decoder against the bytes the Windows PNut wrote, and proof that it
// can fail. The golden files are read in place; every corruption is made in a
// copy in memory. Nothing is compiled here.

const covRel = "p2/COV-tests"

func goldFile(t testing.TB, name string) string {
	t.Helper()
	return filepath.Join(testkit.Corpus(t, covRel), name)
}

func readGoldObj(t testing.TB, name string, kind mapcheck.ImageKind) (mapcheck.RawImage, error) {
	t.Helper()
	data, err := os.ReadFile(goldFile(t, name))
	if err != nil {
		t.Fatal(err)
	}
	return mapcheck.ParseObjFile(data, kind)
}

// goldImage is the image of coverage_001's golden .obj.
func goldImage(t testing.TB) mapcheck.RawImage {
	t.Helper()
	raw, err := readGoldObj(t, "coverage_001.obj.GOLD", mapcheck.Spin)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func readGoldListing(t testing.TB, name string) (mapcheck.RawImage, error) {
	t.Helper()
	data, err := os.ReadFile(goldFile(t, name))
	if err != nil {
		t.Fatal(err)
	}
	return mapcheck.ParseListingImage(string(data))
}

// countMethods counts PUB and PRI declarations straight from the source text,
// independent of any decoder.
func countMethods(t testing.TB, name string) int {
	t.Helper()
	data, err := os.ReadFile(goldFile(t, name))
	if err != nil {
		t.Fatal(err)
	}
	return len(regexp.MustCompile(`(?im)^\s*(pub|pri)\b`).FindAll(data, -1))
}

func TestDecoderAgainstGold(t *testing.T) {
	t.Run(".obj.GOLD header, checksum and image length", func(t *testing.T) {
		raw := goldImage(t)
		if raw.VarSize != 4384 || len(raw.Image) != 1072 {
			t.Errorf("VAR %d, image %d bytes; want 4384 and 1072", raw.VarSize, len(raw.Image))
		}
	})

	t.Run("decoded tree matches an independent read of the source", func(t *testing.T) {
		p := mapcheck.Decode(goldImage(t))
		if len(p.Problems) > 0 {
			t.Fatalf("problems: %v", p.Problems)
		}
		// OBJ fakeChild : "coverage_002" | ...; fakeChildren[2] : "coverage_002" is 3 slots.
		top := p.Images[0]
		if top.Base != 0 || len(top.Slots) != 3 {
			t.Errorf("top at %d with %d slots, want 0 with 3", top.Base, len(top.Slots))
		}
		if want := countMethods(t, "coverage_001.spin2"); len(top.Methods) != want {
			t.Errorf("top has %d methods, the source declares %d", len(top.Methods), want)
		}
		if len(p.Instances) != 4 {
			t.Errorf("%d instances, want 4", len(p.Instances))
		}
		// All three slots are coverage_002 with no image-changing difference.
		bases := map[int]bool{}
		for _, in := range p.Instances[1:] {
			bases[in.CodeBase] = true
		}
		if len(bases) != 1 {
			t.Fatalf("the children are in %d images, want 1", len(bases))
		}
		for base := range bases {
			i := slices.IndexFunc(p.Images, func(o mapcheck.ObjectImage) bool { return o.Base == base })
			if want := countMethods(t, "coverage_002.spin2"); len(p.Images[i].Methods) != want {
				t.Errorf("the child has %d methods, the source declares %d", len(p.Images[i].Methods), want)
			}
		}
		// coverage_001's VAR is 4 reserved + screen[1024] longs + color + myStack[64] longs.
		if want := 4 + 1024*4 + 4 + 64*4; p.Instances[0].OwnVar != want {
			t.Errorf("own VAR %d, want %d", p.Instances[0].OwnVar, want)
		}
		// coverage_002's is 4 reserved + i, 8 for each instance.
		for _, in := range p.Instances[1:] {
			if in.VarExtent != 8 {
				t.Errorf("child extent %d, want 8", in.VarExtent)
			}
		}
		if p.TopVarBase != 1072 {
			t.Errorf("top VAR base %d, want 1072", p.TopVarBase)
		}
	})

	t.Run("second Windows container: the .lst.GOLD image dump equals the .obj.GOLD image", func(t *testing.T) {
		fromListing, err := readGoldListing(t, "coverage_001.lst.GOLD")
		if err != nil {
			t.Fatal(err)
		}
		fromObj := goldImage(t)
		if fromListing.Kind != mapcheck.Spin || fromListing.VarSize != fromObj.VarSize || !bytes.Equal(fromListing.Image, fromObj.Image) {
			t.Error("the two containers disagree")
		}
	})

	t.Run("PASM-only GOLD: raw image, no header; reading it as Spin fails the checksum", func(t *testing.T) {
		fromListing, err := readGoldListing(t, "coverage_pasmonly_001.lst.GOLD")
		if err != nil {
			t.Fatal(err)
		}
		if fromListing.Kind != mapcheck.Pasm {
			t.Errorf("listing kind %s, want pasm", fromListing.Kind)
		}
		fromObj, err := readGoldObj(t, "coverage_pasmonly_001.obj.GOLD", mapcheck.Pasm)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(fromListing.Image, fromObj.Image) {
			t.Error("the two containers disagree")
		}
		if got := mapcheck.Decode(fromObj).Instances; len(got) != 0 {
			t.Errorf("instances %v", got)
		}
		if _, err := readGoldObj(t, "coverage_pasmonly_001.obj.GOLD", mapcheck.Spin); err == nil || !strings.Contains(err.Error(), "checksum") {
			t.Errorf("read as Spin: %v, want a checksum failure", err)
		}
	})
}

// Every check of the decoder can fail.
func TestDecoderCanFail(t *testing.T) {
	gold := func() mapcheck.RawImage {
		raw := goldImage(t)
		raw.Image = slices.Clone(raw.Image)
		return raw
	}
	problems := func(raw mapcheck.RawImage) string { return strings.Join(mapcheck.Decode(raw).Problems, "\n") }
	long := func(img []byte, at int) uint32 { return binary.LittleEndian.Uint32(img[at:]) }
	put := func(img []byte, at int, v uint32) { binary.LittleEndian.PutUint32(img[at:], v) }

	t.Run("the unmodified copy is clean (control)", func(t *testing.T) {
		if got := problems(gold()); got != "" {
			t.Errorf("problems: %s", got)
		}
	})
	t.Run("truncated image: regions no longer tile", func(t *testing.T) {
		raw := gold()
		raw.Image = raw.Image[:len(raw.Image)-4]
		if got := problems(raw); !strings.Contains(got, "do not tile") {
			t.Errorf("problems: %q", got)
		}
	})
	t.Run("slot 1 VAR offset rewritten onto slot 0: overlap reported", func(t *testing.T) {
		raw := gold()
		put(raw.Image, 12, long(raw.Image, 4))
		if got := problems(raw); !regexp.MustCompile(`instance 1: VAR offset .*overlaps`).MatchString(got) {
			t.Errorf("problems: %q", got)
		}
	})
	t.Run("slot 0 code offset zeroed: reported outside the image", func(t *testing.T) {
		raw := gold()
		put(raw.Image, 0, 0)
		if got := problems(raw); !regexp.MustCompile(`instance 0: code offset .* outside the image`).MatchString(got) {
			t.Errorf("problems: %q", got)
		}
	})
	t.Run("bit 31 cleared on the first method long: header walk inconsistency reported", func(t *testing.T) {
		raw := gold()
		put(raw.Image, 24, long(raw.Image, 24)&0x7FFFFFFF)
		if got := problems(raw); got == "" {
			t.Error("no problem reported")
		}
	})
	t.Run("one flipped byte in a .obj file copy: checksum error", func(t *testing.T) {
		data, err := os.ReadFile(goldFile(t, "coverage_001.obj.GOLD"))
		if err != nil {
			t.Fatal(err)
		}
		data[100] ^= 0x01
		if _, err := mapcheck.ParseObjFile(data, mapcheck.Spin); err == nil || !strings.Contains(err.Error(), "checksum") {
			t.Errorf("error %v, want a checksum failure", err)
		}
	})
	t.Run("listing dump with a missing line: rejected, not silently shortened", func(t *testing.T) {
		data, err := os.ReadFile(goldFile(t, "coverage_001.lst.GOLD"))
		if err != nil {
			t.Fatal(err)
		}
		var kept []string
		for _, l := range regexp.MustCompile(`\r\n|\r|\n`).Split(string(data), -1) {
			if !strings.HasPrefix(l, "00010-") {
				kept = append(kept, l)
			}
		}
		_, err = mapcheck.ParseListingImage(strings.Join(kept, "\n"))
		if err == nil || !errors.Is(err, mapcheck.ErrFormat) || !strings.Contains(err.Error(), "not contiguous") {
			t.Errorf("error %v, want a contiguity failure", err)
		}
	})
	t.Run("DAT marker: a present value is located, an absent value is reported missing", func(t *testing.T) {
		raw := gold()
		present := long(raw.Image, 0x20)
		const absent = 0x0badf00d
		if hits := mapcheck.FindLong(raw.Image, absent); len(hits) != 0 {
			t.Fatalf("the absent value is at %v", hits)
		}
		if hits := mapcheck.FindLong(raw.Image, present); !slices.Contains(hits, 0x20) {
			t.Errorf("the present value is at %v, not 0x20", hits)
		}
	})
}
