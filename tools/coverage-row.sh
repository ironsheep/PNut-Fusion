#!/bin/sh
# coverage-row.sh <version>
#
# Checks that Coverage.md has a history row for <version> whose coverage
# percentage (one decimal place) and needs-test count equal those of the latest
# make coverage and make coverage-check run.
#
# A row is a markdown table row whose first cell is the version (a leading "v"
# and backticks are ignored). The second cell begins with the coverage
# percentage and the third with the needs-test count; text after the number,
# such as "(was 91.0%)", is ignored:
#
#   | 0.1.0 | 92.6% (no previous release) | 333 (no previous release) |
#
# Exit status: 0 the row matches; 1 the row is missing or differs (or
# Coverage.md does not exist); 2 the check could not run (no version given, or
# no record of a coverage-check run).
#
# The figures come from the record of the latest make coverage-check run. On a
# checkout that has no such record (the release workflow, which runs no
# coverage), they come from the committed report's history instead: the entry
# for <version> in docs/coverage/history.json, which make coverage-report wrote
# from that run.
#
# COVERAGE_MD, COVERAGE_STATS and COVERAGE_HISTORY name the three files; they
# default to Coverage.md, dist/coverage/stats.txt and docs/coverage/history.json,
# relative to the working directory.

version=${1:-}
if [ -z "$version" ] || [ $# -ne 1 ]; then
	echo "usage: tools/coverage-row.sh <version>" >&2
	exit 2
fi
version=${version#v}
doc=${COVERAGE_MD:-Coverage.md}
stats=${COVERAGE_STATS:-dist/coverage/stats.txt}
history=${COVERAGE_HISTORY:-docs/coverage/history.json}

if [ -f "$stats" ]; then
	want_cov=$(sed -n 's/^coverage: //p' "$stats")
	want_need=$(sed -n 's/^needs-test: //p' "$stats")
	source=$stats
elif [ -f "$history" ]; then
	entry=$(grep "\"version\": *\"$version\"" "$history")
	want_cov=$(printf '%s' "$entry" | sed -n 's/.*"coverage": *"\([0-9][0-9]*\.[0-9]\)".*/\1/p')
	want_need=$(printf '%s' "$entry" | sed -n 's/.*"needsTest": *\([0-9][0-9]*\).*/\1/p')
	source=$history
else
	echo "coverage-row: no record of a coverage-check run at $stats and no report history at $history (run make coverage and make coverage-check)" >&2
	exit 2
fi
if [ -z "$want_cov" ] || [ -z "$want_need" ]; then
	echo "coverage-row: $source has no coverage and needs-test figures for $version" >&2
	exit 2
fi

if [ ! -f "$doc" ]; then
	echo "coverage-row: $doc does not exist; it needs a row for $version: coverage ${want_cov}%, needs-test $want_need" >&2
	exit 1
fi

row=$(awk -F'|' -v want="$version" '
	function trim(s) { gsub(/^[ \t`]+|[ \t`]+$/, "", s); return s }
	/^[ \t]*\|/ {
		v = trim($2)
		sub(/^v/, "", v)
		if (v == want) { print trim($3) "|" trim($4); exit }
	}
' "$doc")
if [ -z "$row" ]; then
	echo "coverage-row: $doc has no row for $version; it needs: coverage ${want_cov}%, needs-test $want_need" >&2
	exit 1
fi

have_cov=$(printf '%s' "${row%%|*}" | sed -n 's/^\([0-9][0-9]*\.[0-9]\)%\{0,1\}\([^0-9].*\)\{0,1\}$/\1/p')
have_need=$(printf '%s' "${row#*|}" | sed -n 's/^\([0-9][0-9]*\)\([^0-9].*\)\{0,1\}$/\1/p')
if [ -z "$have_cov" ] || [ -z "$have_need" ]; then
	echo "coverage-row: the $version row of $doc is not '| $version | NN.N% | N |' (found '${row%%|*}' and '${row#*|}')" >&2
	exit 1
fi

status=0
if [ "$have_cov" != "$want_cov" ]; then
	echo "coverage-row: $doc says coverage ${have_cov}% for $version; the latest run measured ${want_cov}%" >&2
	status=1
fi
if [ "$have_need" != "$want_need" ]; then
	echo "coverage-row: $doc says needs-test $have_need for $version; the latest run measured $want_need" >&2
	status=1
fi
if [ $status -eq 0 ]; then
	echo "coverage-row: $doc row for $version matches: coverage ${want_cov}%, needs-test $want_need"
fi
exit $status
