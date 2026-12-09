#!/usr/bin/env bash
# Build the pinned P1 reference tools from local files only; nothing is fetched.
#
#   tools/p1-tools.sh openspin       OpenSpin, plain build
#   tools/p1-tools.sh openspin-gcov  OpenSpin built with --coverage, plus the signal shim
#   tools/p1-tools.sh openspin-san   OpenSpin built with the address and undefined-behaviour sanitizers
#   tools/p1-tools.sh spinc          Spin Tools, unpacked from its release archive
#
# Inputs and outputs come from the environment; make p1-tools passes them,
# with their defaults:
#   OPENSPIN_SRC    OpenSpin source tree, checked against tools/p1ref/openspin-d1991aa.sha256
#   SPIN_TOOLS_TGZ  Spin Tools release archive for this machine
#   OPENSPIN, OPENSPIN_GCOV, OPENSPIN_SAN, SPINC  the tools to produce
#
# OpenSpin is copied to dist/ref/openspin-src and built there, so nothing is
# ever written into OPENSPIN_SRC. A tool that exists and is newer than every
# input of its recipe, and than the objects in its build folder, is left alone:
# objects rebuilt for another output path force a relink.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

ref=dist/ref
list=tools/p1ref/openspin-d1991aa.sha256
shim=tools/p1ref/gcov-dump-on-signal.c
copy=$ref/openspin-src
spin_tools_page=https://github.com/maccasoft/spin-tools/releases/tag/0.58.1

for var in OPENSPIN_SRC SPIN_TOOLS_TGZ OPENSPIN OPENSPIN_GCOV OPENSPIN_SAN SPINC; do
	[ -n "${!var:-}" ] || { echo "p1-tools: $var is not set; run make p1-tools" >&2; exit 1; }
done

die() { echo "p1-tools: $*" >&2; exit 1; }

# run echoes the command it runs, so it can be repeated by hand.
run() { echo "+ $*"; "$@"; }

# fresh TOOL INPUT...: true when TOOL exists and no INPUT is newer. An INPUT
# that does not exist is never newer.
fresh() {
	local tool=$1 input
	shift
	[ -e "$tool" ] || return 1
	for input in "$@"; do
		[ "$input" -nt "$tool" ] && return 1
	done
	return 0
}

# check_tree DIR: DIR holds exactly the files of the checksum list, unchanged.
check_tree() {
	local dir=$1 listed found path
	[ -d "$dir" ] || die "$dir is not a directory"
	listed=$(awk '{print $2}' "$root/$list" | sort)
	found=$(cd "$dir" && find . -type f | sed 's|^\./||' | sort)
	for path in $(comm -13 <(echo "$listed") <(echo "$found")); do
		die "$dir/$path is not in $list (extra file)"
	done
	for path in $(comm -23 <(echo "$listed") <(echo "$found")); do
		die "$dir/$path is listed in $list but missing"
	done
	echo "+ (cd $dir && sha256sum -c --quiet $root/$list)"
	if ! (cd "$dir" && sha256sum -c --quiet "$root/$list" >"$root/$ref/.sha-check" 2>&1); then
		path=$(grep ': FAILED' "$root/$ref/.sha-check" | head -n 1 | sed 's/: FAILED.*//')
		rm -f "$root/$ref/.sha-check"
		die "$dir/$path differs from $list (changed file)"
	fi
	rm -f "$root/$ref/.sha-check"
}

# stage_openspin: verify OPENSPIN_SRC, then make dist/ref/openspin-src a verified copy of it.
stage_openspin() {
	mkdir -p "$ref"
	check_tree "$OPENSPIN_SRC"
	if [ -d "$copy" ] && (cd "$copy" && sha256sum -c --quiet "$root/$list" >/dev/null 2>&1); then
		return 0
	fi
	rm -rf "$copy"
	run cp -a "$OPENSPIN_SRC" "$copy"
	check_tree "$copy"
}

# smoke_openspin BIN: compile a one-line program without -q; exit 0 and the version line.
smoke_openspin() {
	local bin=$1 dir=$ref/smoke out rc=0
	rm -rf "$dir"
	mkdir -p "$dir"
	echo "PUB main" >"$dir/smoke.spin"
	echo "+ $bin -o $dir/smoke.binary $dir/smoke.spin"
	# The sanitizer build reports its findings on every compile; these options
	# keep its reports to one line and its stop-on-first-error checks to the
	# ones that matter. The other builds ignore them.
	out=$(UBSAN_OPTIONS=print_stacktrace=0 ASAN_OPTIONS=detect_leaks=0:new_delete_type_mismatch=0 \
		"$bin" -o "$dir/smoke.binary" "$dir/smoke.spin" 2>&1) || rc=$?
	echo "$out"
	[ "$rc" -eq 0 ] || die "$bin: smoke test exited $rc, want 0"
	echo "$out" | grep -q 'Version 1\.00\.81' || die "$bin: smoke test output lacks the Version 1.00.81 line"
	rm -rf "$dir"
}

build_openspin() {
	local build=$root/$ref/build/plain
	fresh "$OPENSPIN" "$list" "$0" "$build/openspin.o" && { echo "p1-tools: $OPENSPIN is up to date"; return 0; }
	stage_openspin
	rm -rf "$build"
	run make -C "$copy" BUILD="$build"
	run mkdir -p "$(dirname "$OPENSPIN")"
	run cp "$build/openspin" "$OPENSPIN"
	smoke_openspin "$OPENSPIN"
}

build_openspin_gcov() {
	local build=$root/$ref/build/gcov
	fresh "$OPENSPIN_GCOV" "$list" "$shim" "$0" "$build/openspin.o" && { echo "p1-tools: $OPENSPIN_GCOV is up to date"; return 0; }
	stage_openspin
	rm -rf "$build"
	run mkdir -p "$build"
	run gcc -c -o "$build/gcov-dump-on-signal.o" "$shim"
	run make -C "$copy" BUILD="$build" MSTATIC=--coverage
	# OpenSpin's own link line has no place for another object, so the link is
	# repeated with the shim added.
	run mkdir -p "$(dirname "$OPENSPIN_GCOV")"
	run g++ -o "$OPENSPIN_GCOV" -Wall -g --coverage \
		"$build/openspin.o" "$build/pathentry.o" "$build/gcov-dump-on-signal.o" \
		"$build/PropellerCompiler/libopenspin.a"
	smoke_openspin "$OPENSPIN_GCOV"
}

build_openspin_san() {
	local build=$root/$ref/build/san
	fresh "$OPENSPIN_SAN" "$list" "$0" "$build/openspin.o" && { echo "p1-tools: $OPENSPIN_SAN is up to date"; return 0; }
	stage_openspin
	rm -rf "$build"
	run mkdir -p "$build"
	run make -C "$copy" BUILD="$build" \
		MSTATIC="-fsanitize=address,undefined,float-cast-overflow -fno-omit-frame-pointer"
	run mkdir -p "$(dirname "$OPENSPIN_SAN")"
	run cp "$build/openspin" "$OPENSPIN_SAN"
	[ -x "$OPENSPIN_SAN" ] || die "$OPENSPIN_SAN was not produced"
	smoke_openspin "$OPENSPIN_SAN"
}

# spin_tools_sha ARCH: the sha256 of the pinned release archive for ARCH.
spin_tools_sha() {
	case $1 in
	aarch64) echo abb852533edf8dbd7416a3103c842ad4eabc9aa167502c3afa564b5eaa044499 ;;
	x86_64) echo d15f613cbb33cf2ffb2cc7d730694907b50bfc43d2a82de4200da90834fa99c5 ;;
	*) die "no pinned Spin Tools archive for machine type $1" ;;
	esac
}

build_spinc() {
	local arch want got tmp out rc=0
	arch=$(uname -m)
	[ -f "$SPIN_TOOLS_TGZ" ] || die "$SPIN_TOOLS_TGZ is missing; download it from $spin_tools_page"
	want=$(spin_tools_sha "$arch")
	echo "+ sha256sum $SPIN_TOOLS_TGZ"
	got=$(sha256sum "$SPIN_TOOLS_TGZ" | awk '{print $1}')
	[ "$got" = "$want" ] || die "$SPIN_TOOLS_TGZ has sha256 $got, want $want"
	# The stamp names the archive the unpacked tree came from.
	if [ -x "$SPINC" ] && [ "$(cat "$ref/spin-tools/.archive-sha256" 2>/dev/null)" = "$want" ]; then
		echo "p1-tools: $SPINC is up to date"
		return 0
	fi
	tmp=$ref/spin-tools.tmp
	rm -rf "$tmp"
	run mkdir -p "$tmp"
	run tar -xzf "$SPIN_TOOLS_TGZ" -C "$tmp"
	rm -rf "$ref/spin-tools"
	run mv "$tmp/spin-tools" "$ref/spin-tools"
	rm -rf "$tmp"
	echo "$want" >"$ref/spin-tools/.archive-sha256"
	[ "$SPINC" -ef "$ref/spin-tools/spinc" ] || die "$SPINC is not the unpacked $ref/spin-tools/spinc"
	echo "+ $SPINC"
	out=$("$SPINC" 2>&1) || rc=$?
	echo "$out"
	[ "$rc" -eq 1 ] || die "$SPINC: smoke test exited $rc, want 1"
	echo "$out" | grep -q '^Spin Tools Compiler - Version 0\.58\.1' || die "$SPINC: smoke test output lacks the Spin Tools Compiler - Version 0.58.1 line"
}

case ${1:-all} in
openspin) build_openspin ;;
openspin-gcov) build_openspin_gcov ;;
openspin-san) build_openspin_san ;;
spinc) build_spinc ;;
all)
	build_openspin
	build_openspin_gcov
	build_openspin_san
	build_spinc
	;;
*) die "usage: tools/p1-tools.sh [openspin|openspin-gcov|openspin-san|spinc|all]" ;;
esac
