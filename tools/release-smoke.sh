#!/usr/bin/env bash
# Smoke-tests one shipped PNut-Fusion binary against committed golden cases.
#
#   tools/release-smoke.sh BINARY VERSION
#
# BINARY is the compiler to test, as a release package ships it (pnuts, or
# pnuts.exe), with the pnut-fusion the package ships beside it; VERSION is the
# version it must report (the tag version, 1.0.3 or 1.0.3-test1). It runs under
# bash on Linux, macOS and Windows (Git Bash), reads only the committed
# testdata, writes only to a temporary folder, and needs no reference tool.
#
# The checks, each named in its report:
#   version        -V reports VERSION
#   names          each of the two names, pnuts and pnut-fusion, reports itself
#                  by the name it was started as
#   alias          pnut-fusion compiles the P2 program of p2-golden to the same
#                  golden image, and its lines begin with its own name
#   p2-golden      a P2 program with an OBJ child compiles to its golden image
#   p1-golden      a P1 program compiles to its golden image
#   include        an #include of a file in a subfolder compiles to the golden
#                  image, spelt as committed and spelt with the platform's
#                  separator and the folder and file name in another letter case
#   error          a P2 syntax error exits 1 and reports the golden's message
#   cache          two compiles with the object cache: the first stores the
#                  child, the second is served from the cache, and both images
#                  equal the golden
#
# Every check runs even after another fails. The exit status is 0 only when all
# passed; a binary that cannot be started stops at once.

set -u

if [ $# -ne 2 ]; then
  echo "usage: $0 BINARY VERSION" >&2
  exit 2
fi

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
want=$2
if [ ! -f "$1" ]; then
  echo "SMOKE FAIL [binary]: $1 is not a file" >&2
  exit 1
fi
bin="$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"

p2data="$root/testdata/p2"
p1data="$root/testdata/p1"

work=$(mktemp -d "${TMPDIR:-/tmp}/release-smoke.XXXXXX") || exit 2
trap 'rm -rf "$work"' EXIT

failures=0
fail() {
  echo "SMOKE FAIL [$1]: $2" >&2
  failures=$((failures + 1))
}
pass() { echo "ok   [$1] $2"; }

# need FILE... : every fixture the checks read must be in the checkout.
for f in \
  "$p2data/OBJ-tests/spin_test10.spin2" "$p2data/OBJ-tests/spin_test10_child.spin2" \
  "$p2data/OBJ-tests/spin_test10.bin.GOLD" \
  "$p1data/CON-tests/free_only/top.spin" "$p1data/CON-tests/free_only/top.binary.GOLD" \
  "$p2data/INCLUDE-tests/inc_nested.spin2" "$p2data/INCLUDE-tests/inc_nested/mid.spin2" \
  "$p2data/INCLUDE-tests/flattened/inc_nested.bin.GOLD" \
  "$p2data/EXCEPT-tests/gen_err_c_ecolon_case.spin2" \
  "$p2data/EXCEPT-tests/gen_err_c_ecolon_case.errout.GOLD"; do
  if [ ! -f "$f" ]; then
    echo "SMOKE FAIL [fixtures]: $f is missing from the checkout" >&2
    exit 2
  fi
done

# version: also the check that the binary starts at all.
out=$("$bin" -V 2>&1)
rc=$?
if [ $rc -ne 0 ]; then
  echo "SMOKE FAIL [version]: $bin -V exited $rc: $out" >&2
  echo "  host: $(uname -sm 2>/dev/null)" >&2
  file "$bin" >&2 2>/dev/null || true
  exit 1
fi
case "$out" in
  *" v$want "*) pass version "$out" ;;
  *) fail version "wanted v$want, got: $out" ;;
esac

# names: the program calls itself by the name it was started as, the .exe left
# off, and the package ships a second name for it, pnut-fusion, beside it: a
# link on Linux and macOS, a copy on Windows. Both names report the version and
# say their own name.
ext=""
case "$bin" in
  *.exe) ext=".exe" ;;
esac
name=$(basename "$bin" "$ext")
case "$out" in
  "$name v"*) pass names "$name -V says $name" ;;
  *) fail names "$name -V does not start with its own name: $out" ;;
esac
alias_bin="$(dirname "$bin")/pnut-fusion$ext"
if [ "$name" = pnut-fusion ]; then
  fail names "give the binary as shipped, pnuts, not its alias"
elif [ ! -f "$alias_bin" ]; then
  fail names "$alias_bin is not a file: the package ships pnut-fusion beside $name"
else
  alias_out=$("$alias_bin" -V 2>&1)
  case "$alias_out" in
    "pnut-fusion v$want "*) pass names "pnut-fusion -V says pnut-fusion" ;;
    *) fail names "pnut-fusion -V: wanted pnut-fusion v$want, got: $alias_out" ;;
  esac
fi

# run DIR LOG ARGS... compiles in DIR with the binary; stdout and stderr go to
# LOG.out and LOG.err in DIR, and the exit status is left in $rc.
run() {
  local dir=$1 log=$2
  shift 2
  (cd "$dir" && "${runbin:-$bin}" "$@" >"$log.out" 2>"$log.err")
  rc=$?
}

# image CHECK DIR FILE GOLD : the compiled FILE in DIR equals GOLD byte for byte.
image() {
  if [ ! -f "$2/$3" ]; then
    fail "$1" "$3 was not written; stderr: $(tail -n 3 "$2"/*.err 2>/dev/null | tr '\n' ' ')"
  elif ! cmp -s "$2/$3" "$4"; then
    fail "$1" "$3 differs from $4"
  else
    return 0
  fi
  return 1
}

# p2-golden: a parent with an OBJ child, no cache.
d="$work/p2"
mkdir -p "$d"
cp "$p2data/OBJ-tests/spin_test10.spin2" "$p2data/OBJ-tests/spin_test10_child.spin2" "$d/"
run "$d" log spin_test10.spin2
if [ $rc -ne 0 ]; then
  fail p2-golden "compile exited $rc: $(tr '\n' ' ' <"$d/log.err")"
elif image p2-golden "$d" spin_test10.bin "$p2data/OBJ-tests/spin_test10.bin.GOLD"; then
  pass p2-golden "spin_test10.bin equals its golden"
fi

# alias: the same program compiled under the second name, and its own name on
# the line it prints about itself.
if [ -f "$alias_bin" ]; then
  d="$work/alias"
  mkdir -p "$d"
  cp "$p2data/OBJ-tests/spin_test10.spin2" "$p2data/OBJ-tests/spin_test10_child.spin2" "$d/"
  runbin=$alias_bin run "$d" log spin_test10.spin2
  if [ $rc -ne 0 ]; then
    fail alias "compile exited $rc: $(tr '\n' ' ' <"$d/log.err")"
  elif ! grep -q '^pnut-fusion: ' "$d/log.out"; then
    fail alias "its lines do not begin with pnut-fusion: ; stdout: $(head -n 3 "$d/log.out" | tr '\n' ' ')"
  elif image alias "$d" spin_test10.bin "$p2data/OBJ-tests/spin_test10.bin.GOLD"; then
    pass alias "pnut-fusion compiles spin_test10.bin to its golden"
  fi
fi

# p1-golden
d="$work/p1"
mkdir -p "$d"
cp "$p1data/CON-tests/free_only/top.spin" "$d/"
run "$d" log -q top.spin
if [ $rc -ne 0 ]; then
  fail p1-golden "compile exited $rc: $(tr '\n' ' ' <"$d/log.err")"
elif image p1-golden "$d" top.binary "$p1data/CON-tests/free_only/top.binary.GOLD"; then
  pass p1-golden "top.binary equals its golden"
fi

# include: the committed nested include, then the same source naming its first
# include with the platform's separator and the folder and file in capitals;
# the include inside that file is then searched in the folder as the disk
# spells it.
d="$work/inc"
mkdir -p "$d"
cp -R "$p2data/INCLUDE-tests/inc_nested.spin2" "$p2data/INCLUDE-tests/inc_nested" "$d/"
gold="$p2data/INCLUDE-tests/flattened/inc_nested.bin.GOLD"
sep='/'
case "$(uname -s)" in
  MINGW* | MSYS* | CYGWIN*) sep='\\' ;;
esac
sed "s|#include \"inc_nested/mid\"|#include \"INC_NESTED${sep}MID\"|" "$d/inc_nested.spin2" >"$d/inc_case.spin2"
if cmp -s "$d/inc_nested.spin2" "$d/inc_case.spin2"; then
  fail include "the include line of inc_nested.spin2 is not the one this check rewrites"
else
  ok=1
  for src in inc_nested inc_case; do
    run "$d" "log_$src" "$src.spin2"
    if [ $rc -ne 0 ]; then
      fail include "$src.spin2 exited $rc: $(tr '\n' ' ' <"$d/log_$src.err")"
      ok=0
    elif ! image include "$d" "$src.bin" "$gold"; then
      ok=0
    fi
  done
  [ $ok -eq 1 ] && pass include "inc_nested.bin equals its golden, as committed and as INC_NESTED${sep}MID"
fi

# error: the message and the exit status.
d="$work/err"
mkdir -p "$d"
cp "$p2data/EXCEPT-tests/gen_err_c_ecolon_case.spin2" "$d/"
run "$d" log gen_err_c_ecolon_case.spin2
want_msg=$(tr -d '\r' <"$p2data/EXCEPT-tests/gen_err_c_ecolon_case.errout.GOLD" | sed -n '1p')
want_msg=${want_msg#*gen_err_c_ecolon_case.spin2:}
got_msg=$(tr -d '\r' <"$d/log.err" | sed '/^[[:space:]]*$/d' | tail -n 1)
got_msg=${got_msg#*gen_err_c_ecolon_case.spin2:}
got_msg=${got_msg% (m[0-9]*)}
if [ $rc -ne 1 ]; then
  fail error "exit status $rc, wanted 1"
elif [ "$got_msg" != "$want_msg" ]; then
  fail error "message [$got_msg], wanted [$want_msg]"
else
  pass error "exit 1, $want_msg"
fi

# cache: the first compile stores the child, the second is served.
d="$work/cache"
mkdir -p "$d"
cp "$p2data/OBJ-tests/spin_test10.spin2" "$p2data/OBJ-tests/spin_test10_child.spin2" "$d/"
gold="$p2data/OBJ-tests/spin_test10.bin.GOLD"
run "$d" log1 -C -v spin_test10.spin2
if [ $rc -ne 0 ]; then
  fail cache "first compile exited $rc: $(tr '\n' ' ' <"$d/log1.err")"
elif ! grep -q 'Object cache: 0 hit(s), 1 miss(es)' "$d/log1.out" "$d/log1.err"; then
  fail cache "first compile did not store the child: $(grep -h 'Object cache' "$d/log1.out" "$d/log1.err")"
elif image cache "$d" spin_test10.bin "$gold"; then
  rm -f "$d/spin_test10.bin"
  run "$d" log2 -C -v spin_test10.spin2
  if [ $rc -ne 0 ]; then
    fail cache "second compile exited $rc: $(tr '\n' ' ' <"$d/log2.err")"
  elif ! grep -q 'Object cache: 1 hit(s), 0 miss(es)' "$d/log2.out" "$d/log2.err"; then
    fail cache "second compile was not served: $(grep -h 'Object cache' "$d/log2.out" "$d/log2.err")"
  elif image cache "$d" spin_test10.bin "$gold"; then
    pass cache "stored, then served; both images equal the golden"
  fi
fi

if [ $failures -ne 0 ]; then
  echo "release-smoke: $failures check(s) failed for $bin" >&2
  exit 1
fi
echo "release-smoke: all checks passed for $bin"
