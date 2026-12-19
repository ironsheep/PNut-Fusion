package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
)

// historyName is the history's name in the folder of every release's report.
const historyName = "history.json"

var versionPattern = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)(-[0-9A-Za-z.-]+)?$`)

// release is the figures of one release. A figure a release did not record is
// zero: the languages' and OpenSpin's are recorded from 0.4.1 on.
type release struct {
	Version    string `json:"version"`
	Coverage   string `json:"coverage"`
	NeedsTest  int    `json:"needsTest"`
	Statements count  `json:"statements,omitzero"`
	P1Code     count  `json:"p1Code,omitzero"`
	P2Code     count  `json:"p2Code,omitzero"`
	SharedCode count  `json:"sharedCode,omitzero"`
	OpenSpin   count  `json:"openspin,omitzero"` // the lines the P1 corpus executes
	P1Cases    int    `json:"p1Cases,omitzero"`
	P1Names    count  `json:"p1Names,omitzero"`
	P1Forms    count  `json:"p1Forms,omitzero"`
	P2Cases    int    `json:"p2Cases,omitzero"`
	P2Names    count  `json:"p2Names,omitzero"`
	P2Forms    count  `json:"p2Forms,omitzero"`
}

type history struct {
	Releases []release `json:"releases"`
}

// versionLess orders x.y.z versions numerically, a pre-release before its
// release.
func versionLess(a, b string) bool {
	am, bm := versionPattern.FindStringSubmatch(a), versionPattern.FindStringSubmatch(b)
	if am == nil || bm == nil {
		return a < b
	}
	for i := 1; i <= 3; i++ {
		x, _ := strconv.Atoi(am[i])
		y, _ := strconv.Atoi(bm[i])
		if x != y {
			return x < y
		}
	}
	switch {
	case am[4] == bm[4]:
		return false
	case am[4] == "":
		return false
	case bm[4] == "":
		return true
	}
	return am[4] < bm[4]
}

func readHistory(file string) (history, error) {
	data, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return history{}, nil
	}
	if err != nil {
		return history{}, err
	}
	return parseHistory(file, data)
}

// parseHistory reads the text of a history file. Its errors call the file name.
func parseHistory(name string, data []byte) (history, error) {
	var h history
	if err := json.Unmarshal(data, &h); err != nil {
		return history{}, fmt.Errorf("%s: %w", name, err)
	}
	return h, nil
}

// record sets the row for r.Version, keeping the history in version order.
func (h *history) record(r release) {
	replaced := false
	for i := range h.Releases {
		if h.Releases[i].Version == r.Version {
			h.Releases[i] = r
			replaced = true
		}
	}
	if !replaced {
		h.Releases = append(h.Releases, r)
	}
	sort.SliceStable(h.Releases, func(i, j int) bool { return versionLess(h.Releases[i].Version, h.Releases[j].Version) })
}

// before is the last release before version, nil when there is none. The last of
// all comes before "", the version of a tree that is not being released.
func (h history) before(version string) *release {
	for i := len(h.Releases) - 1; i >= 0; i-- {
		if version == "" || versionLess(h.Releases[i].Version, version) {
			return &h.Releases[i]
		}
	}
	return nil
}

func (h history) write(file string) error {
	var buf bytes.Buffer
	buf.WriteString("{\n \"releases\": [\n")
	for i, r := range h.Releases {
		line, err := json.Marshal(r)
		if err != nil {
			return err
		}
		buf.WriteString("  ")
		buf.Write(line)
		if i < len(h.Releases)-1 {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	buf.WriteString(" ]\n}\n")
	return os.WriteFile(file, buf.Bytes(), 0o644)
}
