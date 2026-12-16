package prune_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/dce/prune"
)

const (
	top  dce.Key = "top"
	dead dce.Key = "dead"
	live dce.Key = "live"
)

// topSource is an object that declares two OBJ lines, one of which it drops, and
// has a VAR block of two lines, a DAT block and two methods, one of which is
// never called.
const topSource = `CON
  K = 1

OBJ
  dead : "dead"
  live : "live"

VAR
  long used, gone1, gone2[4]
  byte flag, spare

DAT
  org 0
  nop

PUB main()
  used := 1
  flag := dead.FRACT + dead.COUNT

PRI never()
  used := 2
`

// built is the graph the analysis of topSource records, and what the mark of it
// removes: the OBJ line dead, the variables gone1, gone2 and spare, the DAT
// region and the method never.
func built(t *testing.T, baud func(*prune.Instance)) (*dce.Result, []prune.Instance) {
	t.Helper()
	g := &dce.Graph{}
	span := func(key dce.Key, line, end int) dce.Span {
		return dce.Span{File: string(key) + ".spin2", Line: line, End: end}
	}
	g.DeclareMethod(top, "MAIN", span(top, 16, 18))
	g.DeclareMethod(top, "NEVER", span(top, 20, 21))
	g.DeclareInstance(top, "DEAD", dead, 1, span(top, 5, 5))
	g.DeclareInstance(top, "LIVE", live, 1, span(top, 6, 6))
	g.DeclareVarStatement(top, 0, span(top, 8, 10))
	for i, v := range []struct {
		name string
		line int
	}{{"USED", 9}, {"GONE1", 9}, {"GONE2", 9}, {"FLAG", 10}, {"SPARE", 10}} {
		g.DeclareVariable(top, v.name, 0, i, span(top, v.line, v.line))
	}
	g.DeclareDatRegion(top, 0, span(top, 12, 14))
	g.DeclareMethod(dead, "UNUSED", span(dead, 1, 2))
	g.DeclareMethod(live, "GO", span(live, 1, 2))
	g.SetRoot(dce.MethodNode(top, "MAIN"))
	g.AddEdge(dce.Edge{Kind: dce.ChildCall, From: dce.MethodNode(top, "MAIN"), To: dce.MethodNode(live, "GO"), Via: "LIVE"})
	g.AddEdge(dce.Edge{Kind: dce.VariableUse, From: dce.MethodNode(top, "MAIN"), To: dce.VariableNode(top, "USED")})
	g.AddEdge(dce.Edge{Kind: dce.VariableUse, From: dce.MethodNode(top, "MAIN"), To: dce.VariableNode(top, "FLAG")})
	g.AddEdge(dce.Edge{Kind: dce.ConstantUse, From: dce.MethodNode(top, "MAIN"), To: dce.InstanceNode(top, "DEAD")})
	res, err := g.Mark()
	if err != nil {
		t.Fatal(err)
	}
	constant := func(name, line string) prune.Constant {
		return prune.Constant{Name: name, Source: func(as string, _ func(string) string) ([]string, error) {
			return []string{"  " + as + " = " + line}, nil
		}}
	}
	instances := []prune.Instance{
		{Parent: top, Name: "DEAD", File: "top.spin2", Line: 5,
			Constants: []prune.Constant{constant("FRACT", "3.14159e+00"), constant("COUNT", "41"), constant("UNUSED", "0")}},
		{Parent: top, Name: "LIVE", File: "top.spin2", Line: 6},
	}
	if baud != nil {
		for i := range instances {
			baud(&instances[i])
		}
	}
	return res, instances
}

func write(t *testing.T, res *dce.Result, instances []prune.Instance, own func(dce.Key) bool, sources map[string]string) (map[string]string, error) {
	t.Helper()
	out, err := prune.Write(prune.Input{
		Result: res, Instances: instances, OwnBaud: own, Member: '.',
		Read: func(name string) ([]byte, error) {
			if s, ok := sources[name]; ok {
				return []byte(s), nil
			}
			return nil, errors.New("no such file " + name)
		},
	})
	if err != nil {
		return nil, err
	}
	files := make(map[string]string)
	for name, data := range out.Files {
		files[name] = string(data)
	}
	return files, nil
}

var sources = map[string]string{
	"top.spin2":  topSource,
	"dead.spin2": "PUB unused()\n  return 1\n",
	"live.spin2": "PUB go()\n  return 2\n",
}

// TestWriteDeletesWhatIsRemoved: every removal is deleted, and nothing else of
// the kept text changes: a method, an OBJ line, a DAT block, and the
// variables of a VAR line that keeps others, whose type goes on.
func TestWriteDeletesWhatIsRemoved(t *testing.T) {
	res, instances := built(t, nil)
	files, err := write(t, res, instances, nil, sources)
	if err != nil {
		t.Fatal(err)
	}
	want := `CON
  FRACT = 3.14159e+00
  COUNT = 41

CON
  K = 1

OBJ
  live : "live"

VAR
  long used
  byte flag


PUB main()
  used := 1
  flag := FRACT + COUNT

`
	if got := files["top.spin2"]; got != want {
		t.Errorf("top.spin2 written as\n%s\nwant\n%s", got, want)
	}
	if _, ok := files["live.spin2"]; ok {
		t.Error("live.spin2 is written, and nothing in it is removed")
	}
	if got := files["dead.spin2"]; got != "" {
		t.Errorf("dead.spin2, a dropped object's file, is written: %q", got)
	}
}

// TestWriteSplitsAMultiNameVarLine: the declarators of a VAR line that are
// removed go, each by its name, and the type of one that goes passes to the
// next one that stays.
func TestWriteSplitsAMultiNameVarLine(t *testing.T) {
	res, instances := built(t, nil)
	src := strings.Replace(topSource, "  long used, gone1, gone2[4]\n", "  long gone1, used, gone2[4]\n", 1)
	files, err := write(t, res, instances, nil, map[string]string{"top.spin2": src, "dead.spin2": "", "live.spin2": ""})
	if err != nil {
		t.Fatal(err)
	}
	if got := files["top.spin2"]; !strings.Contains(got, "\n  long used\n  byte flag\n") {
		t.Errorf("the VAR lines are not split as expected:\n%s", got)
	}
}

// TestWriteSplitsAVarLineAfterADocComment: a {{ comment does not nest, so one
// that holds another {{ ends at the first }} and the VAR lines after it are
// still read as code.
func TestWriteSplitsAVarLineAfterADocComment(t *testing.T) {
	res, instances := built(t, nil)
	src := strings.Replace(topSource, "CON\n  K = 1\n", "CON {{ doc {{ nested\n  K = 1 }} 'x\n", 1)
	files, err := write(t, res, instances, nil, map[string]string{"top.spin2": src, "dead.spin2": "", "live.spin2": ""})
	if err != nil {
		t.Fatal(err)
	}
	if got := files["top.spin2"]; !strings.Contains(got, "\n  long used\n  byte flag\n") {
		t.Errorf("the VAR lines after the comment are not split as expected:\n%s", got)
	}
}

// TestWriteKeepsABlockKeyword: a keyword on the line of a removed OBJ or VAR
// item stays alone when the lines after it still belong to its block.
func TestWriteKeepsABlockKeyword(t *testing.T) {
	g := &dce.Graph{}
	span := func(line, end int) dce.Span { return dce.Span{File: "top.spin2", Line: line, End: end} }
	g.DeclareMethod(top, "MAIN", span(8, 9))
	g.DeclareMethod(live, "GO", dce.Span{File: "live.spin2", Line: 1, End: 1})
	g.DeclareMethod(dead, "NOTHING", dce.Span{File: "dead.spin2", Line: 1, End: 1})
	g.DeclareInstance(top, "DEAD", dead, 1, span(1, 1))
	g.DeclareInstance(top, "LIVE", live, 1, span(2, 2))
	g.DeclareVarStatement(top, 0, span(4, 5))
	g.DeclareVariable(top, "GONE", 0, 0, span(4, 4))
	g.DeclareVariable(top, "USED", 0, 1, span(5, 5))
	g.SetRoot(dce.MethodNode(top, "MAIN"))
	g.AddEdge(dce.Edge{Kind: dce.ChildCall, From: dce.MethodNode(top, "MAIN"), To: dce.MethodNode(live, "GO"), Via: "LIVE"})
	g.AddEdge(dce.Edge{Kind: dce.VariableUse, From: dce.MethodNode(top, "MAIN"), To: dce.VariableNode(top, "USED")})
	res, err := g.Mark()
	if err != nil {
		t.Fatal(err)
	}
	instances := []prune.Instance{{Parent: top, Name: "DEAD", File: "top.spin2", Line: 1}, {Parent: top, Name: "LIVE", File: "top.spin2", Line: 2}}
	src := "OBJ dead : \"dead\"\n  live : \"live\"\n\nVAR long gone\n  long used\n\n\nPUB main()\n  live.go()\n"
	files, err := write(t, res, instances, nil, map[string]string{"top.spin2": src})
	if err != nil {
		t.Fatal(err)
	}
	want := "OBJ\n  live : \"live\"\n\nVAR\n  long used\n\n\nPUB main()\n  live.go()\n"
	if got := files["top.spin2"]; got != want {
		t.Errorf("written as\n%q\nwant\n%q", got, want)
	}
}

// TestWriteDownloadBaud: a dropped object that set DOWNLOAD_BAUD, last among
// its parent's, has the value written into the parent's CON; a later object
// that set it, or the parent's own setting, takes the place of it.
func TestWriteDownloadBaud(t *testing.T) {
	baud := uint32(115200)
	later := uint32(230400)
	tests := []struct {
		name  string
		set   func(*prune.Instance)
		own   func(dce.Key) bool
		wants bool
	}{
		{"dropped object sets it", func(i *prune.Instance) {
			if i.Name == "DEAD" {
				i.Baud = &baud
			}
		}, nil, true},
		{"a kept object after it sets it", func(i *prune.Instance) {
			switch i.Name {
			case "DEAD":
				i.Baud = &baud
			case "LIVE":
				i.Baud = &later
			}
		}, nil, false},
		{"the parent sets it", func(i *prune.Instance) {
			if i.Name == "DEAD" {
				i.Baud = &baud
			}
		}, func(dce.Key) bool { return true }, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, instances := built(t, tt.set)
			files, err := write(t, res, instances, tt.own, sources)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(files["top.spin2"], "  DOWNLOAD_BAUD = 115200\n"); got != tt.wants {
				t.Errorf("DOWNLOAD_BAUD written: %v, want %v\n%s", got, tt.wants, files["top.spin2"])
			}
		})
	}
}

// TestWriteRefusesWhatItCannotWrite: a removed item whose text has no form the
// package writes stops the write with an error that names it.
func TestWriteRefusesWhatItCannotWrite(t *testing.T) {
	res, instances := built(t, nil)
	t.Run("a variable in a list continued over lines", func(t *testing.T) {
		src := strings.Replace(topSource, "  long used, gone1, gone2[4]\n", "  long used, ...\n       gone1, gone2[4]\n", 1)
		_, err := write(t, res, instances, nil, map[string]string{"top.spin2": src})
		var u *prune.UnwritableError
		if !errors.As(err, &u) {
			t.Fatalf("error %v, want an *UnwritableError", err)
		}
		if !strings.Contains(u.Construct, "GONE1") && !strings.Contains(u.Construct, "GONE2") {
			t.Errorf("the error does not name the variable: %q", u.Construct)
		}
	})
	t.Run("a dropped object of which nothing was recorded", func(t *testing.T) {
		_, err := write(t, res, nil, nil, sources)
		var u *prune.UnwritableError
		if !errors.As(err, &u) || !strings.Contains(u.Construct, "DEAD") {
			t.Fatalf("error %v, want an *UnwritableError naming DEAD", err)
		}
	})
	t.Run("a constant that has no source form", func(t *testing.T) {
		bad := []prune.Instance{{Parent: top, Name: "DEAD", File: "top.spin2", Line: 5, Constants: []prune.Constant{
			{Name: "FRACT", Source: func(string, func(string) string) ([]string, error) { return nil, errors.New("no form") }},
			{Name: "COUNT", Source: func(string, func(string) string) ([]string, error) { return []string{"  COUNT = 1"}, nil }},
		}}}
		_, err := write(t, res, bad, nil, sources)
		var u *prune.UnwritableError
		if !errors.As(err, &u) || !strings.Contains(u.Construct, "FRACT") || !strings.Contains(u.Construct, "DEAD") {
			t.Fatalf("error %v, want an *UnwritableError naming FRACT of DEAD", err)
		}
	})
}
