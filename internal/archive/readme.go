package archive

import (
	"strings"
)

// The README is CRLF text in UTF-8, the same bytes on every host.
const (
	eol       = "\r\n"
	rule      = "─"
	title     = "Parallax Propeller Chip Project Archive"
	signature = "Iron Sheep Productions, LLC"

	// dateLayout is the day and time the README states: "Saturday, January 13,
	// 2024 at 6:50:29 PM".
	dateLayout = "Monday, January 2, 2006 at 3:04:05 PM"

	// treeIndent is how far the tree is set in from the left.
	treeIndent = 12
)

// Readme returns the text of the README of p: a title block, the project, the
// day it was archived and the tool that made the archive, the object tree, and
// the signature.
func Readme(p Project) string {
	lines := []string{
		strings.Repeat(rule, len(title)),
		title,
		strings.Repeat(rule, len(title)),
		"",
		` Project :  "` + p.Name + `"`,
		"",
		"Archived :  " + p.Now.Format(dateLayout),
		"",
		"    Tool :  " + p.Tool,
		"",
		"",
	}
	if p.Tree == nil {
		lines = append(lines, "NO Dependencies found!")
	} else {
		lines = append(lines, drawTree(p.Tree)...)
	}
	lines = append(lines, "", "", strings.Repeat(rule, 20), signature, "")
	return strings.Join(lines, eol) + eol
}

// drawing is the drawing of one tree: the lines so far, how many files there
// are to draw and how many are drawn, and which of the levels above the one
// being drawn still have files to come (so a bar is drawn through them).
type drawing struct {
	lines        []string
	total, drawn int
	open         []bool
}

// drawTree returns the lines of the tree under root. A file's line is followed
// by a line of the bars of the levels still open, except after the last file.
func drawTree(root *Node) []string {
	d := &drawing{total: count(root)}
	d.draw(0, root, false, false)
	return d.lines
}

// count is the number of files in the tree under n, n included.
func count(n *Node) int {
	total := 1
	for _, c := range n.Children {
		total += count(c)
	}
	return total
}

// draw draws the file n at depth, and then its children. lastParent is the flag
// the levels above n pass down: it is set when n is under the last child of the
// root. lastChild is set when n is the last child of its parent.
func (d *drawing) draw(depth int, n *Node, lastParent, lastChild bool) {
	haveChildren := len(n.Children) > 0
	elbow := "├"
	if lastChild {
		elbow = "└"
	}
	fileLine := strings.Repeat(" ", treeIndent-2)
	if depth == 0 {
		fileLine += "  "
	} else {
		fileLine += fill(d.open, elbow) + strings.Repeat("─", 2)
	}
	if len(d.open) > 1 {
		d.open[depth-1] = !lastChild
	}
	bars := d.open
	if haveChildren {
		bars = append(append([]bool(nil), d.open...), true)
	}
	spacer := strings.Repeat(" ", treeIndent-2)
	if depth == 0 {
		spacer += fill([]bool{true}, "│")
	} else {
		spacer += fill(bars, "│")
	}
	d.lines = append(d.lines, fileLine+n.File)
	d.drawn++
	if d.drawn < d.total {
		d.lines = append(d.lines, spacer)
	}
	for i, c := range n.Children {
		last := i == len(n.Children)-1
		nextLastParent := lastParent || (depth == 0 && last)
		d.open = append(d.open, !nextLastParent)
		d.draw(depth+1, c, nextLastParent, last)
	}
	if len(d.open) > 0 {
		d.open = d.open[:len(d.open)-1]
	}
}

// fill is the stretch of bars to the left of a file's line, or of the spacer
// line below it. Each level is five columns: a bar, drawn when the level is
// open, after four spaces. The last level ends in end, which on a file's line is
// its tee or elbow, always drawn, and on a spacer line a bar, drawn when the
// level is open.
func fill(open []bool, end string) string {
	spacer := end == "│"
	var b strings.Builder
	for i, show := range open {
		last := i == len(open)-1
		bar := "│"
		if last {
			bar = end
			show = show || !spacer
		}
		if show {
			b.WriteString("    " + bar)
		} else {
			b.WriteString("     ")
		}
	}
	return b.String()
}
