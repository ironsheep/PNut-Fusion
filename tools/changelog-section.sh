#!/bin/sh
# changelog-section.sh <version>
#
# Prints the body of the CHANGELOG.md section for <version> (a leading "v" is
# ignored), which is what the release workflow publishes as the release body:
# the lines under the section's heading, up to the next "## " heading, with
# runs of blank lines squeezed to one. Link-definition lines
# ("[v0.1.0]: https://...") are left out of it.
#
# A heading is "## [v0.1.0] (2026-12-05)", "## [0.1.0] - 2026-12-05" or
# "## v0.1.0 (2026-12-05)": the version, optionally in brackets and with a
# leading "v", followed by a space. Requiring that space keeps 0.1.1 from
# matching 0.1.10.
#
# Exit status: 0 the section was found and has text; 1 CHANGELOG.md has no
# section for <version>, or the section is empty; 2 no version was given or
# CHANGELOG.md cannot be read.
#
# CHANGELOG_MD names the file; it defaults to CHANGELOG.md in the working
# directory.

if [ $# -ne 1 ] || [ -z "$1" ]; then
	echo "usage: tools/changelog-section.sh <version>" >&2
	exit 2
fi
version=${1#v}
doc=${CHANGELOG_MD:-CHANGELOG.md}
if [ ! -r "$doc" ]; then
	echo "changelog-section: cannot read $doc" >&2
	exit 2
fi

# The version is matched as text, not as a pattern: the dots are literal.
section=$(awk -v want="$version" '
	function heading_version(line,   v) {
		v = line
		sub(/^## +/, "", v)
		sub(/^\[/, "", v)
		sub(/^v/, "", v)
		sub(/[] ].*$/, "", v)
		return v
	}
	/^## / {
		if (found) { exit }
		if (heading_version($0) == want && $0 ~ /^## +\[?v?[^ ]+ /) { found = 1 }
		next
	}
	found && !/^\[[^]]+\]: / { print }
' "$doc")

if ! found=$(printf '%s' "$section" | grep -c '[^[:space:]]') || [ "$found" -eq 0 ]; then
	echo "changelog-section: $doc has no section with text for $version (expected a heading like '## [v$version] (YYYY-MM-DD)')" >&2
	exit 1
fi
printf '%s\n' "$section" | sed '/^$/N;/^\n$/d'
