#!/usr/bin/env bash
# Build the OpenSpin regression package: the P1 corpus with its goldens,
# expected files and defect ledger, the checker (p1gold -check) for the six
# platforms, the public list of OpenSpin's issues and the package's README,
# zipped as dist/openspin-handoff-<version>.zip. Run from make
# openspin-handoff; nothing outside dist/ is written.
#
# The corpus is the tracked files of testdata/p1, less what only PNut-Fusion
# reads: its own listings, maps and multi-error cases, and the Spin Tools
# research.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

version=$(git describe --tags --always --dirty)
name=openspin-handoff-$version
work=dist/openspin-handoff
stage=$work/$name
zip=dist/$name.zip

rm -rf "$work" "$zip"
mkdir -p "$stage/bin"

# The corpus keeps its repository path, which is the checker's default and
# where OpenSpinIssues.md's links to the ledger point.
echo "openspin-handoff: corpus"
git ls-files -z testdata/p1 |
	grep -z -v -E '^testdata/p1/(LISTINGS|MAPS|MULTI-ERROR-tests|spinc-research)/|^testdata/p1/spinc-classes\.txt$' |
	tar --null -T - -cf - |
	tar -xf - -C "$stage"

# The six platforms of a PNut-Fusion release, named as its packages name them.
for target in linux/amd64:linux-x64 linux/arm64:linux-arm64 darwin/amd64:macos-x64 \
	darwin/arm64:macos-arm64 windows/amd64:windows-x64 windows/arm64:windows-arm64; do
	platform=${target%%:*}
	dir=${target##*:}
	exe=p1gold
	[ "${platform%%/*}" = windows ] && exe=p1gold.exe
	echo "openspin-handoff: checker for $dir"
	CGO_ENABLED=0 GOOS=${platform%%/*} GOARCH=${platform##*/} \
		go build -trimpath -o "$stage/bin/$dir/$exe" ./internal/tools/p1gold
done

cp tools/openspin-handoff/README.md "$stage/README.md"
# The page's links to the repository's other pages lead to them on GitHub.
sed -E 's#\]\((LICENSE|copyright|[A-Za-z][A-Za-z0-9_-]*\.md)([)#])#](https://github.com/ironsheep/PNut-Fusion/blob/main/\1\2#g' \
	OpenSpinIssues.md >"$stage/OpenSpinIssues.md"
printf 'PNut-Fusion %s (commit %s)\n' "$version" "$(git rev-parse HEAD)" >"$stage/VERSION"

(cd "$work" && zip -qr "../$name.zip" "$name")
echo "openspin-handoff: wrote $zip ($(du -h "$zip" | cut -f1))"
