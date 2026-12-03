package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// miniAsm holds every marker the extractor looks for, with CRLF line ends as
// p2com.asm has them.
var miniAsm = strings.ReplaceAll(`;************************************************
;*	       Spin2 Compiler v99		*
;*	 (C) 2006-2030 by Parallax, Inc.	*
;*	    Last Updated: 2030/01/02		*
;************************************************
@@tens		dd	1,10,100
get_float:	push	edx
@@tens		dd	0.001		;1e-3
		dd	0.01
		dd	0.1
		mov	eax,1
cordic_qlog:	clc
		jmp	cordic_q
dbx		@@exp
fp_log10:	mov	ebx,04D104D42h
fp_log:		mov	ebx,0B17217F8h
fp_exp10:	mov	ebx,0D49A784Ch
fp_exp:		mov	ebx,05C551D95h
`, "\n", "\r\n")

func TestBuild(t *testing.T) {
	got, err := build(miniAsm)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"# Spin2 Compiler v99, Last Updated 2030/01/02\n",
		"# (C) 2006-2030 by Parallax, Inc.\n",
		"#section cordic_qlog 12-13\ncordic_qlog:\tclc\n\t\tjmp\tcordic_q\n#end\n",
		"#section cordic_end 14-14\ndbx\t\t@@exp\n#end\n",
		"#section tens 8-10\n@@tens\t\tdd\t0.001\t\t;1e-3\n\t\tdd\t0.01\n\t\tdd\t0.1\n#end\n",
		"#section scale_exp 18-18\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the extract lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "\r") {
		t.Error("the extract holds a carriage return")
	}
}

func TestBuildMarkersMissing(t *testing.T) {
	for _, remove := range []string{
		"cordic_qlog:", "dbx", "get_float:", "fp_log10:", "fp_exp:", "Last Updated", "Spin2 Compiler",
	} {
		t.Run(remove, func(t *testing.T) {
			var kept []string
			for _, line := range strings.Split(miniAsm, "\r\n") {
				if !strings.Contains(line, remove) {
					kept = append(kept, line)
				}
			}
			if out, err := build(strings.Join(kept, "\r\n")); err == nil {
				t.Errorf("build succeeded without %q:\n%s", remove, out)
			}
		})
	}
}

func TestRunLeavesOutputOnFailure(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "extract.txt")
	if err := os.WriteFile(out, []byte("committed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	broken := filepath.Join(dir, "broken.asm")
	if err := os.WriteFile(broken, []byte(strings.ReplaceAll(miniAsm, "get_float:", "get_flot:")), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, asm := range []string{filepath.Join(dir, "missing.asm"), broken} {
		if err := run(asm, out); err == nil {
			t.Errorf("run(%s) succeeded", asm)
		}
		if got, err := os.ReadFile(out); err != nil || string(got) != "committed\n" {
			t.Errorf("after run(%s) the output is %q, %v", asm, got, err)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 2 {
		t.Errorf("the directory holds %d entries (%v), want the output and the broken source only", len(entries), err)
	}
}

func TestRunWritesExtract(t *testing.T) {
	dir := t.TempDir()
	asm := filepath.Join(dir, "p2com.asm")
	out := filepath.Join(dir, "extract.txt")
	if err := os.WriteFile(asm, []byte(miniAsm), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run(asm, out); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(out)
	if err != nil || !strings.HasPrefix(string(got), "# Spin2 Compiler v99") {
		t.Errorf("output = %q, %v", got, err)
	}
}
