package mapfile_test

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// The P1 map: the worked example on the page, the maps of five programs of the
// P1 corpus, and the facts every P1 map states, read back from the image the
// same build wrote beside it.

const (
	p1MapsRel    = "p1/MAPS"
	p1SpecRel    = p1MapsRel + "/spec-example"
	p1ProgramRel = p1MapsRel + "/programs"
	p1Top        = "map_demo.spin"
)

var p1SpecFiles = []string{"map_demo.spin", "demo_led.spin", "demo_motor.spin", "demo_buf.spin", "demo_twin.spin"}

// p1Programs are the programs of the P1 corpus whose maps are kept beside
// the corpus: a program with no object, a chain of three, an array of eight with
// a file name that holds spaces, an array of objects that each hold children, and an
// array beside a single child.
var p1Programs = []struct{ name, dir, top string }{
	{"Pause", "Pause", "Pause.spin"},
	{"MyPong", "MyPong", "MyPong.spin"},
	{"Eight_Talking_Cogs", "Eight_Talking_Cogs", "Eight Talking Cogs.spin"},
	{"MethodPointer", "MethodPointer", "test.spin"},
	{"SingingDemo", "Singing_16th_Century_4-part_Harmony__SingingDemo_-_Archive_Date_2008.02.27_Time_14.47", "SingingDemo.spin"},
}

func stageP1Spec(t testing.TB) string {
	t.Helper()
	return testkit.StageFiles(t, p1SpecRel, p1SpecFiles...)
}

// The sources of the P1 worked example, built with -m, make the map the page
// prints, byte for byte, apart from the Generated: line.
func TestP1WorkedExampleMatchesThePage(t *testing.T) {
	dir := stageP1Spec(t)
	build(t, dir, p1Top, "-m")
	got := stripGenerated(readMap(t, dir, p1Top))
	want := stripGenerated(pageExample(t, p1ExampleMarker))
	if got != want {
		t.Errorf("the map differs from the page's example\n%s", firstDifference(got, want))
	}
}

// The comparison can fail: an altered example does not match the map.
func TestP1WorkedExampleComparisonCanFail(t *testing.T) {
	dir := stageP1Spec(t)
	build(t, dir, p1Top, "-m")
	got := stripGenerated(readMap(t, dir, p1Top))
	altered := strings.Replace(stripGenerated(pageExample(t, p1ExampleMarker)), "TOGGLE", "TOGGLE_WRONG", 1)
	if altered == stripGenerated(pageExample(t, p1ExampleMarker)) {
		t.Fatal("the alteration changed nothing")
	}
	if got == altered {
		t.Error("an altered example still matches the map")
	}
}

// The page's example names the language, and the program, in its header.
func TestP1WorkedExampleHeader(t *testing.T) {
	lines := strings.SplitN(pageExample(t, p1ExampleMarker), "\n", 4)
	if lines[1] != "PNut-Fusion Memory Map: map_demo.spin" || lines[2] != "Spin1" {
		t.Errorf("header lines %q", lines[1:3])
	}
}

// Each program of the corpus listed above makes the map kept for it, apart from
// the Generated: line.
func TestP1ProgramMaps(t *testing.T) {
	for _, p := range p1Programs {
		t.Run(p.name, func(t *testing.T) {
			dir := testkit.StageCorpus(t, "p1/PROGRAMS/"+p.dir)
			build(t, dir, p.top, "-m")
			got := stripGenerated(readMap(t, dir, p.top))
			want, err := os.ReadFile(filepath.Join(testkit.Corpus(t, p1ProgramRel), p.name+".map"))
			if err != nil {
				t.Fatal(err)
			}
			if w := stripGenerated(string(want)); got != w {
				t.Errorf("the map differs from %s.map\n%s", p.name, firstDifference(got, w))
			}
		})
	}
}

// The facts a P1 map states are the facts of the image the build wrote beside
// it: the sizes and tables of each object, the variables' and the stack's
// places and the words the interpreter starts from.
func TestP1MapsAgreeWithTheirImages(t *testing.T) {
	check := func(t *testing.T, dir, top string) {
		build(t, dir, top, "-m")
		image, err := os.ReadFile(filepath.Join(dir, baseName(top)+".binary"))
		if err != nil {
			t.Fatal(err)
		}
		if problems := p1MapProblems(readMap(t, dir, top), image); len(problems) > 0 {
			t.Errorf("%s:\n%s", top, strings.Join(problems, "\n"))
		}
	}
	t.Run("the worked example", func(t *testing.T) { check(t, stageP1Spec(t), p1Top) })
	for _, p := range p1Programs {
		t.Run(p.name, func(t *testing.T) { check(t, testkit.StageCorpus(t, "p1/PROGRAMS/"+p.dir), p.top) })
	}
}

// The check can fail: a map that says one thing the image does not is reported.
func TestP1MapCheckCanFail(t *testing.T) {
	dir := stageP1Spec(t)
	build(t, dir, p1Top, "-m")
	image, err := os.ReadFile(filepath.Join(dir, "map_demo.binary"))
	if err != nil {
		t.Fatal(err)
	}
	text := readMap(t, dir, p1Top)
	if got := p1MapProblems(text, image); len(got) != 0 {
		t.Fatalf("the true map: %q", got)
	}
	for name, change := range map[string]func(string) string{
		"a stack base that is not after the variables": func(s string) string {
			return strings.Replace(s, "Stack base      $000C8", "Stack base      $000C0", 1)
		},
		"a method offset the table does not hold": func(s string) string {
			return strings.Replace(s, "TOGGLE  +$00008", "TOGGLE  +$0000C", 1)
		},
		"a child slot that points at another image": func(s string) string {
			return strings.Replace(s, "5     TRACE   #4", "5     TRACE   #3", 1)
		},
		"a VAR offset the table does not hold": func(s string) string {
			return strings.Replace(s, "3     LEFT    #3     +$00014", "3     LEFT    #3     +$00018", 1)
		},
	} {
		changed := change(text)
		if changed == text {
			t.Fatalf("%s: the change altered nothing", name)
		}
		if got := p1MapProblems(changed, image); len(got) == 0 {
			t.Errorf("%s: the check passed", name)
		}
	}
	if got := p1MapProblems(text, image[:len(image)-4]); len(got) == 0 {
		t.Error("an image four bytes short: the check passed")
	}
}

// ---- the check ---------------------------------------------------------

// p1MapProblems returns where the P1 map text disagrees with the RAM image the
// build wrote: from the image's own bytes, with the layout rules of the
// interpreter and of OpenSpin's composer, and not from the model the map is
// written from.
func p1MapProblems(text string, image []byte) []string {
	var problems []string
	bad := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	section := func(name string) []string {
		start := strings.Index(text, "=== "+name+" ===\n")
		if start < 0 {
			bad("no %s section", name)
			return nil
		}
		body := text[start+len(name)+9:]
		if end := strings.Index(body, "\n=== "); end >= 0 {
			body = body[:end]
		}
		return strings.Split(body, "\n")
	}
	value := func(lines []string, label string) int {
		for _, l := range lines {
			if rest, ok := strings.CutPrefix(strings.TrimLeft(l, " "), label); ok {
				rest = strings.TrimSpace(rest)
				base := 10
				if strings.HasPrefix(rest, "$") {
					rest, base = rest[1:], 16
				}
				n, err := strconv.ParseInt(rest, base, 64)
				if err != nil {
					bad("%s: %q is not a number", label, rest)
				}
				return int(n)
			}
		}
		bad("no %q line in the summary", label)
		return 0
	}
	summary := section("SUMMARY")
	code, vars := value(summary, "Code/DAT bytes"), value(summary, "VAR bytes")
	hubBase, stackBase := value(summary, "Hub base"), value(summary, "Stack base")
	hexOf := func(s string) int { n, _ := strconv.ParseInt(strings.TrimPrefix(s, "$"), 16, 64); return int(n) }

	// The header and the length of the image.
	word := func(at int) int {
		if at < 0 || at+2 > len(image) {
			bad("the image has no word at $%X", at)
			return -1
		}
		return int(binary.LittleEndian.Uint16(image[at:]))
	}
	if hubBase != 0x10 {
		bad("hub base $%X, want $10", hubBase)
	}
	if len(image) != hubBase+code {
		bad("the image is %d bytes; the map says a header of %d and %d of code", len(image), hubBase, code)
	}
	if got := word(8); got != (hubBase+code)&0xFFFF {
		bad("the image's vbase word is $%X; the images end at hub $%X", got, hubBase+code)
	}
	if stackBase != code+vars+8 {
		bad("stack base $%X is not the end of the VAR blocks, $%X, and 8 bytes of frames", stackBase, code+vars)
	}
	if got := word(10); got != (hubBase+stackBase)&0xFFFF {
		bad("the image's dbase word is $%X; the map puts the stack at hub $%X", got, hubBase+stackBase)
	}

	// The images, and what the image's tables say of each.
	type imageRow struct {
		base, size int
		instances  []string
	}
	rows := p1Table(section("MEMORY LAYOUT"), "Images")
	images := map[string]imageRow{}
	end := 0
	for _, r := range rows {
		rng := strings.Split(r[0], "-")
		base, last := hexOf(rng[0]), hexOf(rng[1])
		size, _ := strconv.Atoi(r[1])
		if base != end && base != (end+3)&^3 {
			bad("image %s starts at $%X, where the images before it end at $%X", r[2], base, end)
		}
		end = base + size
		if last != base+size-1 {
			bad("image %s: range %s is not %d bytes", r[2], r[0], size)
		}
		if got := word(hubBase + base); got != size {
			bad("image %s: the image's first word at $%X says %d bytes, the map %d", r[2], base, got, size)
		}
		images[r[2]] = imageRow{base: base, size: size, instances: p1Expand(r[4])}
	}
	if (end+3)&^3 != code {
		bad("the images end at $%X, which padded is not Code/DAT bytes, %d", end, code)
	}

	// Each image's methods and child slots, against its tables.
	details := strings.Split(strings.Join(section("OBJECT DETAILS"), "\n"), "\n--- ")
	for _, block := range details {
		head, body, _ := strings.Cut(block, " ---\n")
		fields := strings.Fields(head)
		if len(fields) == 0 || !strings.HasPrefix(strings.TrimPrefix(fields[0], "---"), "#") {
			continue
		}
		img, ok := images[strings.TrimPrefix(fields[0], "---")]
		if !ok {
			bad("details for the image %s, which MEMORY LAYOUT does not have", fields[0])
			continue
		}
		lines := strings.Split(body, "\n")
		at := hubBase + img.base
		objStart, objCount := 0, 0
		if at+4 <= len(image) {
			objStart, objCount = int(image[at+2]), int(image[at+3])
		}
		entries := map[int]bool{}
		for i := 1; i < objStart; i++ {
			entries[word(at+4*i)] = true
		}
		for _, r := range p1Table(lines, "Methods") {
			offset := hexOf(strings.TrimPrefix(r[1], "+"))
			if !entries[offset] {
				bad("image %s: method %s at +$%X is in no entry of the method table", fields[0], r[0], offset)
			}
			if addr := hexOf(r[2]); addr != img.base+offset {
				bad("image %s: method %s address $%X is not base+offset", fields[0], r[0], addr)
			}
		}
		slots := p1Table(lines, "Child slots")
		if len(slots) != objCount {
			bad("image %s: %d child slots in the map, %d entries in the object table", fields[0], len(slots), objCount)
		}
		for _, r := range slots {
			slot, _ := strconv.Atoi(r[0])
			entry := at + 4*(objStart+slot)
			target, ok := images[r[2]]
			if !ok {
				bad("image %s slot %d: no image %s", fields[0], slot, r[2])
				continue
			}
			if got := img.base + word(entry); got != target.base {
				bad("image %s slot %d: the table points at $%X, the map at image %s, $%X", fields[0], slot, got, r[2], target.base)
			}
			if got, want := word(entry+2), hexOf(strings.TrimPrefix(r[3], "+")); got != want {
				bad("image %s slot %d: the table's VAR offset is $%X, the map's $%X", fields[0], slot, got, want)
			}
		}
	}

	// The VAR blocks are contiguous from the end of the images and total the
	// variables; each instance of an image is a tree row.
	next, total := code, 0
	blocks := p1Table(section("MEMORY LAYOUT"), "VAR blocks")
	for _, r := range blocks {
		size, _ := strconv.Atoi(r[1])
		if size > 0 {
			rng := strings.Split(r[0], "-")
			if base := hexOf(rng[0]); base != next {
				bad("VAR block of %s starts at $%X, where the blocks before it end at $%X", r[3], base, next)
			}
		} else if r[0] != "-" {
			bad("VAR block of %s has no bytes but the range %s", r[3], r[0])
		}
		next += size
		total += size
	}
	if total != vars {
		bad("the VAR blocks total %d bytes, VAR bytes says %d", total, vars)
	}
	tree := p1Table(section("OBJECT TREE"), "")
	if len(tree) != len(blocks) {
		bad("%d rows in the tree, %d VAR blocks", len(tree), len(blocks))
	}
	users := 0
	for _, img := range images {
		users += len(img.instances)
	}
	if users != len(tree) {
		bad("%d instances in the images, %d rows in the tree", users, len(tree))
	}
	return problems
}

// p1Table returns the rows of the table in lines that follows the line title (a
// table with no title of its own, as OBJECT TREE has, is the first), each row
// split into its cells. A row ends at the blank line.
func p1Table(lines []string, title string) [][]string {
	i := 0
	if title != "" {
		for i < len(lines) && strings.TrimSpace(lines[i]) != title {
			i++
		}
		i++
	} else {
		for i < len(lines) && !strings.HasPrefix(lines[i], "  --") {
			i++
		}
		i--
	}
	var rows [][]string
	// i is at the header line; the rule comes next, then the rows.
	for i += 2; i >= 0 && i < len(lines) && strings.TrimSpace(lines[i]) != ""; i++ {
		rows = append(rows, strings.Fields(lines[i]))
	}
	return rows
}

var arrayRun = regexp.MustCompile(`^(.*)\[(\d+)\.\.(\d+)\]$`)

// p1Expand returns the instance paths of a list cell, each array run
// written out.
func p1Expand(cell string) []string {
	if cell == "-" {
		return nil
	}
	var out []string
	for _, item := range strings.Split(cell, ",") {
		if m := arrayRun.FindStringSubmatch(item); m != nil {
			first, _ := strconv.Atoi(m[2])
			last, _ := strconv.Atoi(m[3])
			for i := first; i <= last; i++ {
				out = append(out, fmt.Sprintf("%s[%d]", m[1], i))
			}
			continue
		}
		out = append(out, item)
	}
	return out
}
