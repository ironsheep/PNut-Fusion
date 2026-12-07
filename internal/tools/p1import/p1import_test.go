package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"
)

func TestSlugAndCaseName(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"Spinneret & Micro SD Card Web Page", "Spinneret_Micro_SD_Card_Web_Page"},
		{"MCP2515 Engine (custom SPI)", "MCP2515_Engine_custom_SPI"},
		{"SodaMachine_-_Archive__[Date_2015.05.06__Time_18.09]", "SodaMachine_-_Archive_Date_2015.05.06_Time_18.09"},
		{"name. ", "name"},
		{".hidden", "hidden"},
		{"&&&", "_"},
	} {
		if got := slug(tc.in); got != tc.want {
			t.Errorf("slug(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if got, want := caseName("FAT16&32 Full File System Driver/Full_File_System_Driver_3"), "FAT16_32_Full_File_System_Driver__Full_File_System_Driver_3"; got != want {
		t.Errorf("caseName = %q, want %q", got, want)
	}
}

func TestRelFrom(t *testing.T) {
	for _, tc := range []struct{ dir, rel, want string }{
		{"pkg", "pkg/a.spin", "a.spin"},
		{"pkg/sub", "pkg/sub/d/x.dat", "d/x.dat"},
		{"pkg/sub", "pkg/a.spin", "../a.spin"},
		{"pkg/sub", "pkg/other/a.spin", "../other/a.spin"},
		{".", "a.spin", "a.spin"},
	} {
		if got := relFrom(tc.dir, tc.rel); got != tc.want {
			t.Errorf("relFrom(%q, %q) = %q, want %q", tc.dir, tc.rel, got, tc.want)
		}
	}
}

func TestParseOpenat(t *testing.T) {
	hex := func(s string) string {
		var b strings.Builder
		for _, c := range []byte(s) {
			fmt.Fprintf(&b, `\x%02x`, c)
		}
		return b.String()
	}
	log := strings.Join([]string{
		`4242  openat(AT_FDCWD, "` + hex("/etc/ld.so.cache") + `", O_RDONLY|O_CLOEXEC) = 3`,
		`4242  openat(AT_FDCWD, "` + hex("Child.spin") + `", O_RDONLY) = 3`,
		`4242  openat(AT_FDCWD, "` + hex("missing.spin") + `", O_RDONLY) = -1 ENOENT (No such file or directory)`,
		`4242  openat(AT_FDCWD, "` + hex("top.binary") + `", O_WRONLY|O_CREAT|O_TRUNC, 0666) = 4`,
		`4242  --- SIGCHLD {si_signo=SIGCHLD} ---`,
	}, "\n")
	got, err := parseOpenat([]byte(log), "/w/pkg")
	if err != nil {
		t.Fatal(err)
	}
	want := []access{{"/etc/ld.so.cache", true}, {"/w/pkg/Child.spin", true}, {"/w/pkg/missing.spin", false}}
	if !slices.Equal(got, want) {
		t.Errorf("parseOpenat = %v, want %v", got, want)
	}
	if _, err := parseOpenat([]byte(`openat(AT_FDCWD, "plain", O_RDONLY) = 3`), "/w"); err == nil {
		t.Error("a line without -xx escapes was accepted")
	}
}

func TestMissingFile(t *testing.T) {
	for _, tc := range []struct {
		out  string
		want missing
		ok   bool
	}{
		{"Parallax Serial Terminal.spin : error : Can not find/open file.\n", missing{name: "Parallax Serial Terminal.spin"}, true},
		{"Cannot find/open dat file: test.blv \n", missing{name: "test.blv", dat: true}, true},
		{"top.spin(3:5) : error : Expected a subroutine name\n", missing{}, false},
	} {
		got, ok := missingFile([]byte(tc.out))
		if ok != tc.ok || got != tc.want {
			t.Errorf("missingFile(%q) = %v, %v; want %v, %v", tc.out, got, ok, tc.want, tc.ok)
		}
	}
}

// utf16File encodes lines as a UTF-16LE file with a byte-order mark and CR LF
// line endings, as the MCP2515 sources have them.
func utf16File(lines []string) []byte {
	var b bytes.Buffer
	b.Write([]byte{0xFF, 0xFE})
	for _, u := range utf16.Encode([]rune(strings.Join(lines, "\r\n") + "\r\n")) {
		b.WriteByte(byte(u))
		b.WriteByte(byte(u >> 8))
	}
	return b.Bytes()
}

// mcpHeader builds a header as the MCP2515 sources have it, with paragraph
// as the text of its middle section.
func mcpHeader(paragraph []string) []string {
	const width = 95
	row := func(s string) string {
		return "│  " + s + strings.Repeat(" ", width-4-utf8.RuneCountInString(s)) + "│"
	}
	lines := []string{"{{File: Queue.spin}}", "{{", "", "┌" + strings.Repeat("─", width-2) + "┐",
		"│ Queue v1.0" + strings.Repeat(" ", 24) + "│ " + mcpCopyright + strings.Repeat(" ", width-39-utf8.RuneCountInString(mcpCopyright)) + "│",
		"├" + strings.Repeat("─", width-2) + "┤"}
	for _, p := range paragraph {
		lines = append(lines, row(p))
	}
	return append(lines, "├"+strings.Repeat("─", width-2)+"┤", row("Premise: a queue."), "└"+strings.Repeat("─", width-2)+"┘", "", "}}", "", "PUB main", "")
}

func TestRelicenseReplacesOnlyTheGPLParagraph(t *testing.T) {
	orig := utf16File(mcpHeader(mcpGPLParagraph))
	got, err := relicense(orig)
	if err != nil {
		t.Fatal(err)
	}
	text := decodeText(got)
	if !bytes.HasPrefix(got, []byte{0xFF, 0xFE}) {
		t.Error("the byte-order mark is gone")
	}
	if strings.Contains(text, "General Public License") || !strings.Contains(text, "Permission is hereby granted, free of charge") {
		t.Errorf("the paragraph was not replaced:\n%s", text)
	}
	if !strings.Contains(text, mcpCopyright) {
		t.Error("the copyright line is gone")
	}
	if strings.Count(text, "\n") != strings.Count(text, "\r\n") {
		t.Error("a line ending changed")
	}
	for _, line := range textLines(text) {
		if strings.HasPrefix(line, "│") && utf8.RuneCountInString(line) != 95 {
			t.Errorf("box line of width %d: %q", utf8.RuneCountInString(line), line)
		}
	}
	// Every byte before and after the paragraph is the original's.
	before := utf16File(mcpHeader(nil)[:6])
	if !bytes.HasPrefix(got, before) {
		t.Error("the bytes before the paragraph changed")
	}
	after := utf16File(mcpHeader(nil)[6:])[2:]
	if !bytes.HasSuffix(got, after) {
		t.Error("the bytes after the paragraph changed")
	}
}

func TestRelicenseRefusesAnUnexpectedHeader(t *testing.T) {
	changed := slices.Clone(mcpGPLParagraph)
	changed[3] = "(at your option) any later version, or not."
	for name, data := range map[string][]byte{
		"8-bit":            []byte(strings.Join(mcpHeader(mcpGPLParagraph), "\r\n")),
		"no paragraph":     utf16File(mcpHeader([]string{"Permission is hereby granted"})),
		"changed sentence": utf16File(mcpHeader(changed)),
	} {
		if _, err := relicense(data); err == nil {
			t.Errorf("%s: relicense accepted it", name)
		}
	}
}

func TestGrantless(t *testing.T) {
	for _, tc := range []struct {
		text string
		want bool
	}{
		{"' Copyright (C) 2006 Parallax, Inc. All rights reserved\nPUB main\n", true},
		{"' All Rights Reserved\n' Permission is hereby granted, free of charge, to any person\n", false},
		{"' 4D Systems (c) 2007 All rights reserved. Redistribution of unmodified code is permitted\n", false},
		{"PUB main\n", false},
	} {
		if got := grantless([]byte(tc.text)); got != tc.want {
			t.Errorf("grantless(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
	if !grantless(utf16File([]string{"' All rights reserved"})) {
		t.Error("a UTF-16 grant-less file was not recognised")
	}
}

func TestCheckContentNamesAPlantedFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ok.spin"), []byte("PUB main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	planted := []byte("' All rights reserved\n")
	forbidden := map[string]string{digestOf(planted): "grant-less: X/Float32.spin"}
	if _, err := checkContent(dir, forbidden); err != nil {
		t.Fatalf("clean folder: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "case"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "case", "Float32.spin"), planted, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := checkContent(dir, forbidden)
	if err == nil || !strings.Contains(err.Error(), "case/Float32.spin holds forbidden content (grant-less: X/Float32.spin)") {
		t.Errorf("planted file: %v", err)
	}
}

func TestQuoteToken(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"top.spin", "top.spin"},
		{"Parallax Serial Terminal.spin", `"Parallax Serial Terminal.spin"`},
		{"#x.spin", `"#x.spin"`},
		{"a\"b", `"a\"b"`},
	} {
		if got := quoteToken(tc.in); got != tc.want {
			t.Errorf("quoteToken(%q) = %s, want %s", tc.in, got, tc.want)
		}
	}
}
