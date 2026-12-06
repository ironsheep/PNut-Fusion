package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// The classes a reviewed block falls into.
const (
	classNeedsTest   = "needs-test"   // a test could reach it and none does yet
	classDefensive   = "defensive"    // a guard no valid or invalid source can fire
	classHostFailure = "host-failure" // an operating-system or I/O failure
)

var classes = []string{classNeedsTest, classDefensive, classHostFailure}

func validClass(c string) bool {
	for _, k := range classes {
		if c == k {
			return true
		}
	}
	return false
}

// entry is one reviewed block. At is where the block was when it was emitted;
// it helps the reviewer, is not part of the key, and is never stored.
type entry struct {
	key
	Class  string `json:"class"`
	Reason string `json:"reason"`
	At     string `json:"at,omitempty"`
}

// reviewFile is the committed document, coverage/reviewed.json.
type reviewFile struct {
	Entries []entry `json:"entries"`
}

// placeholders are reasons that say nothing.
var placeholders = map[string]bool{
	"": true, "todo": true, "tbd": true, "fixme": true, "xxx": true, "wip": true,
	"?": true, "??": true, "...": true, "-": true, "n/a": true, "na": true, "none": true,
	"reason": true, "unknown": true, "later": true, "review": true,
}

// reasonProblem says why a reason is no reason, or returns "" when it is one.
func reasonProblem(reason string) string {
	r := strings.ToLower(strings.TrimSpace(reason))
	switch {
	case placeholders[r]:
		return "has no real reason"
	case strings.HasPrefix(r, "todo") || strings.HasPrefix(r, "tbd") || strings.HasPrefix(r, "fixme"):
		return "has a placeholder reason"
	case strings.ContainsAny(r, "\n\r"):
		return "has a reason of more than one line"
	}
	return ""
}

// problems lists what is wrong with the stored entries: an unknown class, a
// missing or placeholder reason, a key with no file or function. The text may
// be empty: a block can be an empty one.
func (f reviewFile) problems() []string {
	var out []string
	for _, e := range f.Entries {
		where := fmt.Sprintf("%s %s %q", e.File, e.Func, e.Text)
		switch {
		case e.File == "" || e.Func == "":
			out = append(out, fmt.Sprintf("entry %s has an incomplete key", where))
		case !validClass(e.Class):
			out = append(out, fmt.Sprintf("entry %s has class %q, not one of %s", where, e.Class, strings.Join(classes, ", ")))
		case reasonProblem(e.Reason) != "":
			out = append(out, fmt.Sprintf("entry %s (%s) %s", where, e.Class, reasonProblem(e.Reason)))
		}
	}
	return out
}

// index maps each key to its entry; a repeated key keeps the first.
func (f reviewFile) index() map[key]*entry {
	m := make(map[key]*entry, len(f.Entries))
	for i := range f.Entries {
		if _, dup := m[f.Entries[i].key]; !dup {
			m[f.Entries[i].key] = &f.Entries[i]
		}
	}
	return m
}

// loadReview reads the reviewed document. exists is false when there is no
// file, which is an empty review.
func loadReview(file string) (rf reviewFile, exists bool, err error) {
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return reviewFile{}, false, nil
	}
	if err != nil {
		return reviewFile{}, false, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&rf); err != nil {
		return reviewFile{}, true, fmt.Errorf("%s: %w", file, err)
	}
	for i := range rf.Entries {
		rf.Entries[i].At = ""
	}
	return rf, true, nil
}

// sortEntries puts entries in key order and drops repeated keys.
func sortEntries(es []entry) []entry {
	sort.SliceStable(es, func(i, j int) bool { return es[i].less(es[j].key) })
	out := es[:0]
	for i, e := range es {
		if i > 0 && e.key == out[len(out)-1].key {
			continue
		}
		out = append(out, e)
	}
	return out
}

// marshalEntries writes entries as one JSON object per line.
func marshalEntries(es []entry, indent string) ([]byte, error) {
	var buf bytes.Buffer
	for i, e := range es {
		var line bytes.Buffer
		enc := json.NewEncoder(&line)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(e); err != nil {
			return nil, err
		}
		buf.WriteString(indent)
		buf.Write(bytes.TrimRight(line.Bytes(), "\n"))
		if i < len(es)-1 {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	return buf.Bytes(), nil
}

// writeReview stores rf with its entries sorted, one per line, so the file
// diffs cleanly.
func writeReview(file string, rf reviewFile) error {
	entries := sortEntries(append([]entry(nil), rf.Entries...))
	body, err := marshalEntries(entries, "  ")
	if err != nil {
		return err
	}
	var out bytes.Buffer
	out.WriteString("{\n \"entries\": [\n")
	out.Write(body)
	out.WriteString(" ]\n}\n")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, out.Bytes(), 0o644)
}

// mergeReviewed adds the entries of the classified file src to the reviewed
// document dst: a new key is added and an existing key takes the new class
// and reason. Nothing is written unless every entry of src is valid.
func mergeReviewed(dst, src string) (added, updated int, problems []string, err error) {
	incoming, exists, err := loadReview(src)
	if err != nil {
		return 0, 0, nil, err
	}
	if !exists {
		return 0, 0, nil, fmt.Errorf("%s does not exist", src)
	}
	if problems := incoming.problems(); len(problems) > 0 {
		return 0, 0, problems, nil
	}
	current, _, err := loadReview(dst)
	if err != nil {
		return 0, 0, nil, err
	}
	at := make(map[key]int, len(current.Entries))
	for i, e := range current.Entries {
		if _, dup := at[e.key]; !dup {
			at[e.key] = i
		}
	}
	for _, e := range incoming.Entries {
		if i, ok := at[e.key]; ok {
			old := &current.Entries[i]
			if old.Class != e.Class || old.Reason != e.Reason {
				updated++
			}
			old.Class, old.Reason = e.Class, e.Reason
			continue
		}
		at[e.key] = len(current.Entries)
		current.Entries = append(current.Entries, e)
		added++
	}
	return added, updated, nil, writeReview(dst, current)
}
