#!/usr/bin/env bash
# The release's two Linux binaries and the release gate's builds of them.
#
#   tools/release-hashes.sh build VERSION OUTDIR GOVERSION
#       Builds pnuts for linux-x64 and for linux-arm64 into OUTDIR/linux-x64/ and
#       OUTDIR/linux-arm64/ (the file keeps the name pnuts, which the program
#       reports itself by) the way release.yml builds them, and writes OUTDIR/tag-message.txt: the
#       message of the annotated tag v<VERSION>, which holds each binary's
#       sha256. The build runs in a fresh clone of HEAD tagged v<VERSION>, with
#       the Go toolchain GOVERSION exactly, so that the binary carries what the
#       release's checkout of the tag gives it: the tag as its module version,
#       the commit and its time, and no modification. Refuses a working tree
#       with changes, which is not the commit that gets built.
#
#   tools/release-hashes.sh confirm OUTDIR
#       Fails unless the tree is clean and HEAD is the commit build ran on, then
#       says how to create the tag.
#
#   tools/release-hashes.sh check TAG PKGDIR
#       Run by release.yml in the checkout of TAG, after it built the binaries
#       into PKGDIR: the sha256 of each of PKGDIR/linux-x64/pnuts and
#       PKGDIR/linux-arm64/pnuts must equal the one in the message of the
#       annotated tag TAG (refs/tags/TAG, already fetched). A mismatch, a
#       lightweight tag or a tag message without the hashes fails.
#
# Only pnuts is hashed. The pnut-fusion a package ships beside it is a link to
# that file on Unix and a byte-for-byte copy of it on Windows, made when the
# package is assembled, so it is not a second binary to regress.
#
# The build flags here are those of release.yml's build step and the Makefile's
# build target; a change to one is a change to all three.

set -eu

die() {
  echo "release-hashes: $*" >&2
  exit 1
}

platforms="linux-x64:amd64 linux-arm64:arm64"

case "${1:-}" in
  build)
    [ $# -eq 4 ] || die "usage: $0 build VERSION OUTDIR GOVERSION"
    version=$2
    gover=$4
    repo=$(cd "$(dirname "$0")/.." && pwd)
    if [ -n "$(git -C "$repo" status --porcelain)" ]; then
      die "the working tree has changes; the release builds a commit, so commit them first"
    fi
    commit=$(git -C "$repo" rev-parse HEAD)
    mkdir -p "$3"
    out=$(cd "$3" && pwd)
    tmp=$(mktemp -d "${TMPDIR:-/tmp}/release-hashes.XXXXXX")
    trap 'rm -rf "$tmp"' EXIT
    git clone --quiet "$repo" "$tmp/src"
    git -C "$tmp/src" checkout --quiet --detach "$commit"
    git -C "$tmp/src" tag -f "v$version" >/dev/null
    {
      echo "PNut-Fusion v$version"
      echo
      echo "The binaries the release of this tag must build, from the release gate"
      echo "(commit $commit, Go $gover):"
      echo
    } >"$out/tag-message.txt"
    for entry in $platforms; do
      name=${entry%%:*}
      arch=${entry##*:}
      mkdir -p "$out/$name"
      (cd "$tmp/src" && GOTOOLCHAIN="go$gover" CGO_ENABLED=0 GOOS=linux GOARCH="$arch" \
        go build -trimpath -ldflags="-s -w -X main.version=$version" \
        -o "$out/$name/pnuts" ./cmd/pnuts)
      (cd "$out" && sha256sum "$name/pnuts") >>"$out/tag-message.txt"
    done
    echo "$commit" >"$out/commit"
    cat "$out/tag-message.txt"
    ;;

  confirm)
    [ $# -eq 2 ] || die "usage: $0 confirm OUTDIR"
    repo=$(cd "$(dirname "$0")/.." && pwd)
    [ -f "$2/commit" ] || die "$2/commit is missing: run build first"
    if [ -n "$(git -C "$repo" status --porcelain)" ]; then
      die "the gate left changes in the working tree; the binaries it hashed are not those of any commit"
    fi
    [ "$(git -C "$repo" rev-parse HEAD)" = "$(cat "$2/commit")" ] ||
      die "HEAD is no longer the commit the gate built ($(cat "$2/commit"))"
    echo "release-hashes: HEAD is the commit the gate built. Tag it with the gate's message, so the release can check its binaries:"
    echo "  git tag -a v<VERSION> -F $2/tag-message.txt"
    ;;

  check)
    [ $# -eq 3 ] || die "usage: $0 check TAG PKGDIR"
    tag=$2
    pkgs=$3
    kind=$(git cat-file -t "refs/tags/$tag" 2>/dev/null) || die "no tag $tag in this checkout"
    [ "$kind" = tag ] ||
      die "$tag is a lightweight tag, so it holds no hashes from the release gate; create it with git tag -a $tag -F <the gate's tag-message.txt>"
    msg=$(git for-each-ref --format='%(contents)' "refs/tags/$tag")
    bad=0
    for entry in $platforms; do
      name=${entry%%:*}
      want=$(printf '%s\n' "$msg" | sed -n "s|^\([0-9a-f]\{64\}\)  $name/pnuts\$|\1|p")
      [ -n "$want" ] || die "the message of tag $tag has no sha256 line for $name/pnuts"
      got=$(sha256sum "$pkgs/$name/pnuts" | cut -d' ' -f1)
      if [ "$got" = "$want" ]; then
        echo "ok       $name/pnuts $got"
      else
        echo "MISMATCH $name/pnuts: built $got, the release gate built $want" >&2
        bad=1
      fi
    done
    [ $bad -eq 0 ] || die "a binary of this release is not the one the release gate built and regressed"
    ;;

  *)
    die "usage: $0 build|confirm|check ..."
    ;;
esac
