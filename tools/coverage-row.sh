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
#   | 0.1.0 | 92.6% (was —) | 333 (was —) |
#
# Exit status: 0 the row matches; 1 the row is missing or differs (or
# Coverage.md does not exist); 2 the check could not run (no version given, or
# no record of a coverage-check run).
#
# COVERAGE_MD and COVERAGE_STATS name the two files; they default to
# Coverage.md and dist/coverage/stats.txt, relative to the working directory.

version=${1:-}
if [ -z "$version" ] || [ $# -ne 1 ]; then
	echo "usage: tools/coverage-row.sh <version>" >&2
	exit 2
fi
version=${version#v}
doc=${COVERAGE_MD:-Coverage.md}
stats=${COVERAGE_STATS:-dist/coverage/stats.txt}

if [ ! -f "$stats" ]; then
	echo "coverage-row: no record of a coverage-check run at $stats (run make coverage and make coverage-check)" >&2
	exit 2
fi
want_cov=$(sed -n 's/^coverage: //p' "$stats")
want_need=$(sed -n 's/^needs-test: //p' "$stats")
if [ -z "$want_cov" ] || [ -z "$want_need" ]; then
	echo "coverage-row: $stats has no coverage or needs-test line" >&2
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
