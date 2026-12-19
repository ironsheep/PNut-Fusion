package main

import (
	"fmt"
	"path"
	"slices"
	"sort"
	"strings"
)

// The source and the reference, as SOURCES.md names them.
const (
	sourceRepo     = "parallaxinc/propeller"
	sourceFolder   = "libraries/community/p1"
	sourceCommit   = "dc21f6a11fe5a16dc8cc8c9751b622f48a68ce05"
	openSpinLevel  = "1.00.81"
	openSpinCommit = "d1991aa821179209cbd21396dfd1d88f226eb99d"
	openSpinPin    = "tools/p1ref/openspin-d1991aa.sha256"
)

// sourceName names the source in one line.
func sourceName() string {
	return fmt.Sprintf("%s %s at %s", sourceRepo, sourceFolder, sourceCommit[:7])
}

// cell escapes text for a Markdown table cell.
func cell(s string) string {
	s = strings.ReplaceAll(s, "|", `\|`)
	return strings.ReplaceAll(s, "\n", " ")
}

// code writes s as inline code in a table cell.
func code(s string) string {
	if strings.Contains(s, "`") {
		return "``" + cell(s) + "``"
	}
	return "`" + cell(s) + "`"
}

// licenceNotes are the findings SOURCES.md records about licence texts that
// stay in place, each with the package or file it concerns.
var licenceNotes = []struct{ subject, note string }{
	{"ADB bridge full (for Android interfacing)/spin/adb-shell-module-autoenum.spin",
		`says "license: NAVCOM license", which names no terms; the package ships no licence file, so the repository's MIT grant covers it.`},
	{"Adafruit OLED Driver and Demo/OLED_AsmFast.spin",
		`says "BSD license, check license.txt", and the package ships no license.txt; the notice in the file is kept as it is.`},
	{"OLED96 Spin Driver Parallax Product ID 28087",
		"`OLED96_AsmFast.spin` says \"BSD license, check license.txt\", and the package ships no license.txt; the notice in the file is kept as it is."},
	{"ADB Double Bridger", "Apache License, Version 2.0, http://www.apache.org/licenses/LICENSE-2.0 (the URL the headers give). No licence file or NOTICE is shipped; the headers stay in place."},
	{"ADB bridge beta (Also contains android and source)", "Apache License, Version 2.0, http://www.apache.org/licenses/LICENSE-2.0 (the URL the headers give). No licence file or NOTICE is shipped; the headers stay in place."},
	{"Nintendo Game Boy Printer interface", "Creative Commons Attribution 3.0 United States, http://creativecommons.org/licenses/by/3.0/us/ (Joe Grand, Grand Idea Studio). The attribution is the header, kept in place."},
	{"LRFCam (LRF + Game Boy Printer)", "Creative Commons Attribution 3.0 United States, http://creativecommons.org/licenses/by/3.0/us/ (Joe Grand, Grand Idea Studio). The attribution is the header, kept in place."},
}

// authorOf returns the author a package's README.md names on its "By:" line.
func (p *pipeline) authorOf(pkg string) string {
	data, err := p.read(pkg + "/README.md")
	if err != nil {
		return "not stated"
	}
	for _, line := range textLines(decodeText(data)) {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "By:"); ok {
			if a := strings.TrimSpace(rest); a != "" {
				return a
			}
		}
	}
	return "not stated"
}

// sourcesDoc returns SOURCES.md.
func (p *pipeline) sourcesDoc(l *layout, files []committed, counts map[string]int, extra []string) (string, error) {
	var b strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }
	w("<!-- %s -->\n\n", generatedBy)
	w("# Sources of the P1 program corpus\n\n")
	w("## Notice\n\n")
	w("The files under `PROGRAMS/` are other authors' work. They are included only as inputs to the compiler's\n")
	w("regression tests, each under its author's licence, and PNut-Fusion's licence does not cover them. Each is\n")
	w("copied byte for byte from the source below, with one exception: the MCP2515 package, which its author\n")
	w("relicensed to MIT for this repository (below). No single licence covers `PROGRAMS/`, so it has no\n")
	w("`LICENSE` of its own: a file's licence is the text in the file, its package's licence file where the package\n")
	w("ships one (copied into the case folder beside the sources), or else the source repository's MIT grant.\n\n")
	w("This file is the single record of where the files came from. The dead-code removal tests hold copies of these\n")
	w("programs in `../dcr/p1/prog_*/`, under the same licences. Those in a `pruned/` folder are modified, with the\n")
	w("unused code taken out, and are not for distribution ([dcr](../dcr/README.md)).\n\n")

	w("## Provenance\n\n")
	w("- Source: `%s`, folder `%s`, commit `%s`, read from its `All/` folder only.\n", sourceRepo, sourceFolder, sourceCommit)
	w("- The source's licence: its `LICENSE.txt` is MIT, \"Copyright (c) 2019 Parallax Inc.\", and its `readme.md` says\n")
	w("  \"All source code in the _libraries_ folder is [MIT Licensed](https://github.com/parallaxinc/propeller/wiki/Propeller-Object-License-(MIT)).\"\n")
	w("- Reference: the goldens are captured from OpenSpin %s, `parallaxinc/OpenSpin` commit `%s`, built from\n", openSpinLevel, openSpinCommit)
	w("  the sources whose digests `%s` pins.\n", openSpinPin)
	w("- Every judgement below was made in a copy of the source on a case-sensitive file system, with the pinned\n")
	w("  OpenSpin run from each top's own folder, and each top's read set traced with `strace -f -e trace=openat`.\n")
	w("- The tree holds the case folders `internal/tools/p1import/keep.txt` lists, each with the reason it is kept;\n")
	w("  every other top of `All/` that would be a case, or a duplicate of one, is under \"Tops not kept\" below.\n\n")

	okD, failD, okU, failU := p.caseCounts()
	bytes := 0
	for _, f := range files {
		bytes += len(f.data)
	}
	w("## Counts\n\n")
	w("- %s.\n", p.accountingLine(counts))
	w("- Cases: %d compile and %d fail for a language reason (error goldens) by default; %d and %d with unused\n", okD, failD, okU, failU)
	w("  method elimination.\n")
	w("- `PROGRAMS/` holds %d case folders, %d files, %d bytes, besides its `MANIFEST`.\n", len(l.cases), len(files), bytes)
	for _, e := range extra {
		w("- %s\n", e)
	}
	w("\n")

	if err := p.writeLicenceDecisions(&b, files); err != nil {
		return "", err
	}
	p.writeShared(&b, l)
	p.writePackages(&b, l, files)

	w("## Case folders\n\n")
	w("A case folder is one folder of `All/`, its name slugged; the file names in it are the source's.\n\n")
	w("| Case folder | Folder in `All/` | Case tops |\n|---|---|---|\n")
	for _, cf := range l.cases {
		var tops []string
		for _, c := range cf.tops {
			tops = append(tops, code(path.Base(c.top)))
		}
		w("| %s | %s | %s |\n", code(cf.name), code(cf.obex), strings.Join(tops, ", "))
	}
	w("\n")

	w("## Duplicate tops\n\n")
	w("A top whose read set (its name, and every file it reads by name and content) is the same as an earlier\n")
	w("top's, in path order, gives the same outputs, so it is folded into that top's case.\n\n")
	w("| Top | Folded into |\n|---|---|\n")
	for _, top := range sortedKeys(p.dupOf) {
		w("| %s | %s |\n", code(top), code(p.dupOf[top]))
	}
	w("\n")

	w("## Tops not kept\n\n")
	w("The import makes a case of every top it proves and folds the rest into them; the corpus keeps the case\n")
	w("folders `keep.txt` lists. These tops are the cases of the other folders, and the duplicates folded into them.\n")
	w("Their sources are not in the tree. A program comes back by adding its case folder to `keep.txt` and importing\n")
	w("again.\n\n")
	w("| Top | Case folder | Folded into |\n|---|---|---|\n")
	for _, top := range p.t.tops {
		if d := p.disp[top]; d.kind == dispNotKept {
			into := ""
			if d.detail != "" {
				into = code(d.detail)
			}
			w("| %s | %s | %s |\n", code(top), code(d.class), into)
		}
	}
	w("\n")

	var refusedTops []string
	for _, top := range p.t.tops {
		if p.disp[top].kind == dispRefused {
			refusedTops = append(refusedTops, top)
		}
	}
	if len(refusedTops) > 0 {
		w("## Tops the command line refuses\n\n")
		w("OpenSpin names its output after the top, which must hold \".spin\" in lower case when no output file\n")
		w("is given; the corpus never gives one (the harness chooses outputs). These tops are refused before\n")
		w("they are compiled (\"%s\"), so they are not cases.\n\n", extensionRefusal)
		for _, top := range refusedTops {
			w("- %s\n", code(top))
		}
		w("\n")
	}
	return b.String(), nil
}

// writeLicenceDecisions writes the excluded packages, the grant-less files,
// the MCP2515 relicensing and the findings.
func (p *pipeline) writeLicenceDecisions(b *strings.Builder, files []committed) error {
	w := func(format string, args ...any) { fmt.Fprintf(b, format, args...) }
	w("## Licence decisions\n\n")
	w("A file is committed only verbatim, with its author's licence. Packages whose terms forbid redistribution\n")
	w("are left out whole, and so is any case whose read set holds, by content, a file that reserves all rights\n")
	w("and grants none. Excluded sources stay out of the tree; a focused case may exercise the same compiler path,\n")
	w("written from scratch.\n\n")
	w("### Excluded packages\n\n")
	w("| Package | Terms | The line that decides it | Tops |\n|---|---|---|---|\n")
	tops := map[string]int{}
	for _, top := range p.t.tops {
		if p.disp[top].kind == dispExcluded {
			tops[packageOf(top)]++
		}
	}
	for _, list := range [][]licenceTerm{gplPackages, termsPackages} {
		for _, term := range list {
			q, err := findPhrase(p.t, term.pkg, term.phrase, p.read)
			if err != nil {
				return err
			}
			w("| %s | %s | %s | %d |\n", code(term.pkg), cell(term.why), cell(q.String()), tops[term.pkg])
		}
	}
	w("\n")
	w("### Files that reserve all rights and grant nothing\n\n")
	w("Found by content: the file's text says \"All rights reserved\" and names no grant of any kind. No case reads\n")
	w("one; a version of a shared file that is one is never chosen.\n\n")
	w("| sha256 | Copies | The line |\n|---|---|---|\n")
	for _, h := range sortedKeys(p.grantless) {
		q, err := p.firstMatch(p.grantless[h][0], "all rights reserved")
		if err != nil {
			return err
		}
		var copies []string
		for _, c := range p.grantless[h] {
			copies = append(copies, code(c))
		}
		w("| `%s` | %s | %s |\n", h, strings.Join(copies, "<br>"), cell(fmt.Sprintf("line %d: \"%s\"", q.line, q.text)))
	}
	w("\n")
	w("### Tops left out by the licence rule\n\n")
	w("| Top | Class | Why |\n|---|---|---|\n")
	for _, top := range p.t.tops {
		if d := p.disp[top]; d.kind == dispExcluded {
			w("| %s | %s | %s |\n", code(top), cell(d.class), cell(d.detail))
		}
	}
	w("\n")
	w("### MCP2515 Engine (custom SPI), relicensed by its author\n\n")
	w("The package was published under the GNU GPL, version 2 or later. Its author, who holds the copyright of all\n")
	w("three sources (\"%s\"), relicensed this repository's copy to MIT and gave permission to use the\n", mcpCopyright)
	w("package. Our copy differs from the source's only in licence text: in the headers of %s the GPL paragraph is\n", strings.Join(quoteAll(mcpFiles), ", "))
	w("replaced by the MIT permission text, inside the same box; the copyright line stays, and each file keeps its\n")
	w("UTF-16 encoding, byte-order mark and line endings. `COPYING` (the GPL) is replaced by an MIT `LICENSE` in the\n")
	w("case folder. OpenSpin's default and unused-method-elimination outputs for each of its case tops are byte-identical\n")
	w("before and after the change.")
	var changed []string
	for _, top := range sortedKeys(p.mcpChanged) {
		changed = append(changed, fmt.Sprintf("%s (%s)", code(path.Base(top)), strings.Join(p.mcpChanged[top], ", ")))
	}
	if len(changed) > 0 {
		w(" The modes that print the header's documentation comment show the new text: %s.", strings.Join(changed, "; "))
	}
	w("\n\n")
	var findings []string
	for _, n := range licenceNotes {
		if holds(files, n.subject) {
			findings = append(findings, fmt.Sprintf("- %s: %s\n", code(n.subject), n.note))
		}
	}
	if s := unmodifiedFinding(files); s != "" {
		findings = append(findings, s)
	}
	if len(findings) > 0 {
		w("### Findings about licence texts that stay in place\n\n")
		for _, f := range findings {
			w("%s", f)
		}
		w("\n")
	}
	return nil
}

// holds reports whether the tree holds subject: the file of that source path,
// or a file of the package of that name.
func holds(files []committed, subject string) bool {
	for _, f := range files {
		if f.src == subject || strings.HasPrefix(f.src, subject+"/") {
			return true
		}
	}
	return false
}

// unmodifiedLicences are the licence texts that allow use or redistribution of
// unmodified code; each is a class of licenceClasses and the phrase
// SOURCES.md uses for it.
var unmodifiedLicences = []struct {
	class, phrase string
	plural        bool
}{
	{`"Distribute Freely Unmodified"`, `files under "Distribute Freely Unmodified"`, true},
	{"redistribution of unmodified code only (4D Systems)", `the 4D Systems "Redistribution of unmodified code is permitted"`, false},
	{"Propeller-only permission", "the `Basic_I2C_Driver` family's \"Permission is given to use this in any program for the Parallax Propeller processor as long as this copyright notice is included\"", false},
}

// unmodifiedFinding returns the bullet that says which of the unmodified
// licences the tree's files carry, or "" when it holds none.
func unmodifiedFinding(files []committed) string {
	present := map[string]bool{}
	for _, f := range files {
		if f.src == "" {
			continue
		}
		for _, c := range licenceOf(f.src, f.data).classes {
			present[c] = true
		}
	}
	var phrases []string
	plural := false
	for _, u := range unmodifiedLicences {
		if present[u.class] {
			phrases = append(phrases, u.phrase)
			plural = plural || u.plural
		}
	}
	if len(phrases) == 0 {
		return ""
	}
	list := phrases[0]
	if last := len(phrases) - 1; last == 1 {
		list += " and " + phrases[1]
	} else if last > 1 {
		list = strings.Join(phrases[:last], ", ") + ", and " + phrases[last]
	}
	verb := "is"
	if plural || len(phrases) > 1 {
		verb = "are"
	}
	return fmt.Sprintf("- %s%s %s committed unmodified, with every notice in place.\n", strings.ToUpper(list[:1]), list[1:], verb)
}

func quoteAll(names []string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = "`" + n + "`"
	}
	return out
}

// firstMatch returns the first line of the file rel that holds phrase,
// letter case ignored.
func (p *pipeline) firstMatch(rel, phrase string) (quote, error) {
	data, err := p.read(rel)
	if err != nil {
		return quote{}, err
	}
	for i, line := range textLines(decodeText(data)) {
		if strings.Contains(strings.ToLower(line), phrase) {
			return quote{file: rel, line: i + 1, text: cleanLine(line)}, nil
		}
	}
	return quote{}, fmt.Errorf("%s holds no %q", rel, phrase)
}

// writeShared writes the versions lib/ and lib2/ hold and why.
func (p *pipeline) writeShared(b *strings.Builder, l *layout) {
	w := func(format string, args ...any) { fmt.Fprintf(b, format, args...) }
	w("## Shared folders\n\n")
	w("`lib/` holds one copy of each file a program names that its own folder lacks and another package of the\n")
	w("source has: the version most common in the source (by sha256 of every copy), ties broken by path order. When\n")
	w("a top then failed for a reason the file's interface causes, the next version in frequency order was tried, and\n")
	w("kept when no other top stopped compiling.")
	if slices.ContainsFunc(l.shared, func(sf *sharedFolder) bool { return sf.name == lib2Dir }) {
		w(" A version that makes a top compile but would stop others goes to\n")
		w("`lib2/`, which that top's runs search ahead of `lib/`.")
	}
	w(" A version that reserves all rights is never chosen.\n")
	w("Each file is committed once, under its name in the package it was taken from; `lib/ALIASES` lists the other\n")
	w("spellings programs ask for, which staging creates.\n\n")
	for _, sf := range l.shared {
		w("### %s/\n\n", sf.name)
		w("| File | Version chosen | Copies in the source (versions) | Taken from | Why | Licence |\n|---|---|---|---|---|---|\n")
		for _, name := range sortedKeys(sf.files) {
			v := sf.versionOf[name]
			lname := strings.ToLower(name)
			all := p.t.versions(lname, func(string) bool { return true }, isExcludedPackage)
			rank, copies := 0, 0
			for i, a := range all {
				copies += len(a.paths)
				if a.sha == v.sha {
					rank = i + 1
				}
			}
			why := p.res.why(sf.name, lname, v, all)
			data, _ := p.read(v.source)
			w("| %s | v%d of %d, `%s` | %d (%d) | %s | %s | %s |\n", code(name), rank, len(all), v.sha[:12], copies, len(all),
				code(v.source), cell(why), cell(licenceOf(v.source, data).summary()))
		}
		if len(sf.aliases) > 0 {
			w("\nOther spellings (`%s/ALIASES`): ", sf.name)
			var as []string
			for _, sp := range sortedKeys(sf.aliases) {
				as = append(as, fmt.Sprintf("%s for %s", code(sp), code(sf.aliases[sp])))
			}
			w("%s.\n", strings.Join(as, "; "))
		}
		w("\n")
	}
}

// writePackages writes, per package, its case folders, author and licence.
func (p *pipeline) writePackages(b *strings.Builder, l *layout, files []committed) {
	w := func(format string, args ...any) { fmt.Fprintf(b, format, args...) }
	w("## Packages\n\n")
	w("Every package with a case, from `%s`. The licence is the text the committed files carry, with the line\n", sourceName())
	w("quoted; where a package's files differ, each group of files is listed. A file with no licence text of its own\n")
	w("is covered by the repository's MIT grant.\n\n")
	w("| Package | Case folders | Author | Licence | Quoted |\n|---|---|---|---|---|\n")
	folders := map[string][]string{}
	written := map[string]bool{}
	for _, cf := range l.cases {
		folders[cf.pkg] = append(folders[cf.pkg], cf.name)
		for rel := range cf.write {
			written[cf.files[rel]] = true
		}
	}
	type group struct {
		files  []string
		quotes []quote
	}
	for _, pkg := range sortedKeys(folders) {
		groups := map[string]*group{}
		seen := map[string]bool{}
		for _, f := range files {
			if f.src == "" || packageOf(f.src) != pkg || seen[f.src] || strings.HasPrefix(f.path, libDir+"/") || strings.HasPrefix(f.path, lib2Dir+"/") {
				continue
			}
			seen[f.src] = true
			rel := strings.TrimPrefix(f.src, pkg+"/")
			var summary string
			var quotes []quote
			switch {
			case written[f.src]:
				summary = "MIT (relicensed by the author, above)"
			case reLicenceFile.MatchString(path.Base(f.src)):
				lic := licenceOf(f.src, f.data)
				summary = "the package's licence file: " + lic.summary()
			default:
				lic := licenceOf(f.src, f.data)
				summary, quotes = lic.summary(), lic.quotes
			}
			g := groups[summary]
			if g == nil {
				g = &group{}
				groups[summary] = g
			}
			g.files = append(g.files, rel)
			if len(g.quotes) == 0 {
				g.quotes = quotes
			}
		}
		var licence, quoted []string
		keys := sortedKeys(groups)
		for _, k := range keys {
			g := groups[k]
			sort.Strings(g.files)
			var qs []string
			for _, q := range g.quotes {
				qs = append(qs, fmt.Sprintf("%s line %d: \"%s\"", code(strings.TrimPrefix(q.file, pkg+"/")), q.line, q.text))
			}
			if len(keys) == 1 {
				licence = append(licence, k)
				quoted = append(quoted, qs...)
				continue
			}
			var fs []string
			for _, f := range g.files {
				fs = append(fs, code(f))
			}
			licence = append(licence, k+": "+strings.Join(fs, ", "))
			quoted = append(quoted, qs...)
		}
		var cfs []string
		for _, n := range folders[pkg] {
			cfs = append(cfs, code(n))
		}
		w("| %s | %s | %s | %s | %s |\n", code(pkg), strings.Join(cfs, "<br>"), cell(p.authorOf(pkg)),
			cell(strings.Join(licence, "<br>")), cell(strings.Join(quoted, "<br>")))
	}
	w("\n")
}

// why says why the shared folder area holds version v of lname.
func (r *resolver) why(area, lname string, v version, all []version) string {
	if area == lib2Dir {
		tops := sortedKeys(r.lib2Tops)
		return fmt.Sprintf("makes %s compile, searched ahead of lib/, whose version the other tops need", strings.Join(tops, ", "))
	}
	if reason, ok := r.fallbackWhy[lname]; ok {
		return reason
	}
	skipped := 0
	for _, a := range all {
		if a.sha == v.sha {
			break
		}
		if !r.eligible(a.sha) {
			skipped++
		}
	}
	if skipped > 0 {
		return fmt.Sprintf("the most common version that grants use: the %d ranked above it reserve all rights", skipped)
	}
	return "the most common version"
}

// noncompilingDoc returns NONCOMPILING.md.
func (p *pipeline) noncompilingDoc() string {
	var b strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }
	w("<!-- %s -->\n\n", generatedBy)
	w("# P1 programs that do not compile for a missing file\n\n")
	w("Every top of `All/` in `%s` that fails only because OpenSpin cannot open a file it names,\n", sourceName())
	w("judged in a case-sensitive copy, in the plain tree or, for a top a missing dependency stopped there, after the\n")
	w("shared `lib/` was applied. These tops are not cases. Nothing here is\n")
	w("recovered: a top is recovered only when the coverage review needs it and no written case reaches the path.\n")
	w("The recovery note names the method that would recover the top, found by trying it in a scratch copy.\n\n")
	w("Categories: *case mismatch*, the file is in the top's folder under another letter case (the top was written\n")
	w("where names fold case); *dependency absent*, no file of that name is in the folder; *empty file*, the file\n")
	w("is there but holds no bytes, and OpenSpin treats an empty file as one it cannot open.\n\n")
	counts := map[string]int{}
	for _, row := range p.register {
		counts[row.category.String()+" ("+row.stage+")"]++
	}
	w("Rows: %d.", len(p.register))
	for _, k := range sortedKeys(counts) {
		w(" %s: %d.", k, counts[k])
	}
	w("\n\n| Top | Category | Stage | File OpenSpin could not open | Recovery |\n|---|---|---|---|---|\n")
	for _, row := range p.register {
		w("| %s | %s | %s | %s | %s |\n", code(row.top), row.category, row.stage, code(row.file), cell(row.note))
	}
	return b.String()
}
