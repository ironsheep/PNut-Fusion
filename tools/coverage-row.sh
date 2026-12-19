#!/bin/sh
# coverage-row.sh <version>
#
# Checks that the coverage report holds <version> (a leading "v" is ignored): its
# figures in history.json, which the tables of the report's front page are written
# from, and its own folder with the front page of that release. make
# coverage-report writes both.
#
# Where there is a record of a coverage run, the figures must also be that run's:
# the coverage percentage, the needs-test count, and the names and forms of the two
# languages. A checkout with no such record (the release workflow, which runs no
# coverage) has only the report to look at.
#
# Exit status: 0 the report holds the version; 1 it does not, or differs from the
# run; 2 the check could not run (no version given, or no report).
#
# COVERAGE_REPORT names the report's folder and COVERAGE_STATS the record of the
# run; they default to docs/coverage and dist/coverage/stats.txt, relative to the
# working directory.

version=${1:-}
if [ -z "$version" ] || [ $# -ne 1 ]; then
	echo "usage: tools/coverage-row.sh <version>" >&2
	exit 2
fi
version=${version#v}
report=${COVERAGE_REPORT:-docs/coverage}
stats=${COVERAGE_STATS:-dist/coverage/stats.txt}
history=$report/history.json

if [ ! -f "$history" ]; then
	echo "coverage-row: there is no report at $history (run make coverage-report VERSION=$version)" >&2
	exit 2
fi
entry=$(grep -F "\"version\":\"$version\"" "$history")
if [ -z "$entry" ]; then
	echo "coverage-row: $history has no figures for $version (run make coverage-report VERSION=$version)" >&2
	exit 1
fi
if [ ! -f "$report/$version/README.md" ]; then
	echo "coverage-row: $report/$version has no README.md (run make coverage-report VERSION=$version)" >&2
	exit 1
fi

# both_chips <field>: the counts "p1<field>" and "p2<field>" of the entry added
# together, as "N of N", or nothing when it has neither.
both_chips() {
	printf '%s' "$entry" | tr ',{}' '\n\n\n' | sed -n "s/^\"p[12]$1\":\"\([0-9]*\)\/\([0-9]*\)\"\$/\1 \2/p" |
		awk '{ covered += $1; all += $2 } END { if (NR > 0) print covered " of " all }'
}

coverage=$(printf '%s' "$entry" | sed -n 's/.*"coverage":"\([0-9.]*\)".*/\1/p')
needs=$(printf '%s' "$entry" | sed -n 's/.*"needsTest":\([0-9]*\).*/\1/p')

status=0
# same <what> <the report's figure> <its name in the record>
same() {
	measured=$(sed -n "s/^$3: //p" "$stats")
	if [ -n "$measured" ] && [ "$2" != "$measured" ]; then
		echo "coverage-row: the report says $1 $2 for $version; the latest run measured $measured" >&2
		status=1
	fi
}
if [ -f "$stats" ]; then
	same coverage "$coverage" coverage
	same needs-test "$needs" needs-test
	same names "$(both_chips Names)" names
	same forms "$(both_chips Forms)" forms
fi
if [ $status -eq 0 ]; then
	echo "coverage-row: the report holds $version: coverage $coverage%, needs-test $needs"
fi
exit $status
