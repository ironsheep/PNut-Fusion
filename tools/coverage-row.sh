#!/bin/sh
# coverage-row.sh <version>
#
# Checks that Coverage.md has a history row for <version> whose coverage
# percentage (one decimal place), needs-test count and counts of language names
# and forms equal those of the latest make coverage-report run.
#
# A row is a markdown table row whose first cell is the version (a leading "v"
# and backticks are ignored). The second cell begins with the coverage
# percentage and the third with the needs-test count. The sixth and seventh, after
# two that are not checked, begin with the names and the forms covered, "N of N",
# of both chips together. Text after a figure, such as "(was 91.0%)", is ignored:
#
#   | 0.4.1 | 95.5% (was 95.4%) | 350 (was 352) | 158 | 25 | 1129 of 1341 | 900 of 2000 |
#
# The names and forms are not checked where the record has none, as that of a
# release before 0.4.1 does not.
#
# Exit status: 0 the row matches; 1 the row is missing or differs (or
# Coverage.md does not exist); 2 the check could not run (no version given, or
# no record of a run).
#
# The figures come from the record of the latest run. On a checkout that has no
# such record (the release workflow, which runs no coverage), they come from the
# committed report's history instead: the entry for <version> in
# docs/coverage/history.json, which make coverage-report wrote from that run.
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

# both_chips <entry> <field>: the counts "p1<field>" and "p2<field>" of a history
# entry added together, as "N of N", or nothing when it has neither.
both_chips() {
	printf '%s' "$1" | tr ',{}' '\n\n\n' | sed -n "s/^\"p[12]$2\": *\"\([0-9]*\)\/\([0-9]*\)\"\$/\1 \2/p" |
		awk '{ covered += $1; all += $2 } END { if (NR > 0) print covered " of " all }'
}

if [ -f "$stats" ]; then
	want_cov=$(sed -n 's/^coverage: //p' "$stats")
	want_need=$(sed -n 's/^needs-test: //p' "$stats")
	want_names=$(sed -n 's/^names: //p' "$stats")
	want_forms=$(sed -n 's/^forms: //p' "$stats")
	source=$stats
elif [ -f "$history" ]; then
	entry=$(grep "\"version\": *\"$version\"" "$history")
	want_cov=$(printf '%s' "$entry" | sed -n 's/.*"coverage": *"\([0-9][0-9]*\.[0-9]\)".*/\1/p')
	want_need=$(printf '%s' "$entry" | sed -n 's/.*"needsTest": *\([0-9][0-9]*\).*/\1/p')
	want_names=$(both_chips "$entry" Names)
	want_forms=$(both_chips "$entry" Forms)
	source=$history
else
	echo "coverage-row: no record of a run at $stats and no report history at $history (run make coverage and make coverage-report)" >&2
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
		if (v == want) { print trim($3) "|" trim($4) "|" trim($7) "|" trim($8); exit }
	}
' "$doc")
# cell <n>: the nth of the row's four cells that are read.
cell() { printf '%s' "$row" | cut -d'|' -f"$1"; }
if [ -z "$row" ]; then
	echo "coverage-row: $doc has no row for $version; it needs: coverage ${want_cov}%, needs-test $want_need" >&2
	exit 1
fi

have_cov=$(cell 1 | sed -n 's/^\([0-9][0-9]*\.[0-9]\)%\{0,1\}\([^0-9].*\)\{0,1\}$/\1/p')
have_need=$(cell 2 | sed -n 's/^\([0-9][0-9]*\)\([^0-9].*\)\{0,1\}$/\1/p')
have_names=$(cell 3 | sed -n 's/^\([0-9][0-9]* of [0-9][0-9]*\)\([^0-9].*\)\{0,1\}$/\1/p')
have_forms=$(cell 4 | sed -n 's/^\([0-9][0-9]* of [0-9][0-9]*\)\([^0-9].*\)\{0,1\}$/\1/p')
if [ -z "$have_cov" ] || [ -z "$have_need" ]; then
	echo "coverage-row: the $version row of $doc is not '| $version | NN.N% | N |' (found '$(cell 1)' and '$(cell 2)')" >&2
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
if [ -n "$want_names" ] && [ "$have_names" != "$want_names" ]; then
	echo "coverage-row: $doc says names '$(cell 3)' for $version; the latest run measured $want_names" >&2
	status=1
fi
if [ -n "$want_forms" ] && [ "$have_forms" != "$want_forms" ]; then
	echo "coverage-row: $doc says forms '$(cell 4)' for $version; the latest run measured $want_forms" >&2
	status=1
fi
if [ $status -eq 0 ]; then
	echo "coverage-row: $doc row for $version matches: coverage ${want_cov}%, needs-test $want_need${want_names:+, names $want_names}${want_forms:+, forms $want_forms}"
fi
exit $status
