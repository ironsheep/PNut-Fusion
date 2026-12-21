# PNut-Fusion build, test and coverage entry points.
#
#   make            build ./dist/pnuts for this machine
#   make test       unit tests (race detector on); the regression suites are opt-in, see make regress
#   make regress    builds dist/pnuts with the release flags and runs the golden suites (P2, and the P1 areas listed) against that binary, the pruned-program leg over both corpora, the DCR cases (testdata/dcr) and the multi-error cases of both chips; prints each declared case
#   make regress-inproc the same suites with the compiler called from the test process, for development speed; builds nothing and certifies nothing
#   make release-linux VERSION=x.y.z  builds the release's two Linux binaries, as release.yml builds them, from a clone of HEAD tagged v<VERSION> -> dist/release-linux/ with the sha256 lines of the tag message; HEAD must be committed
#   make regress-release VERSION=x.y.z  the golden suites against both binaries of release-linux (the amd64 one under emulation on an arm64 host)
#   make regress-ref the golden suites against the reference pnut-ts at the corpus's REFERENCE level (proves the harness), and each P2 multi-error case's chain on pnut-ts against its .errlist.GOLD (MULTI_ERROR_FLAGS=-update-errlists writes them)
#   make regress-diff the diagnostic cases (EXCEPT, EXCEPT-debug, LANG-EXCEPT, PREPROC warnings) against pnut-ts, line for line, (mNNN) codes included; needs the reference binary, so not in CI
#   make coverage   one merged, unfiltered coverage profile over make test and every regress suite -> dist/coverage/ (needs the reference binary)
#   make coverage-check  every unexecuted block must be reviewed in coverage/reviewed.json; exit 0 reviewed, 1 new block, 2 not evaluable, 3 entry without a reason
#   make coverage-report VERSION=x.y.z  the release's report (summary, the languages' names and forms, the code no test runs) -> docs/coverage/<version>/, and the progress over all releases -> docs/coverage/README.md; needs make coverage and make p1-refcover runs
#   make coverage-compare VERSION=x.y.z  fails when the coverage of our code, of OpenSpin or of a language's names and forms is worse than at the last release, and names what; exit 0 nothing is worse, 1 something is, 2 not evaluable
#   make language-coverage  which names and forms of the two languages the golden suites prove, from one in-process run -> dist/language/
#   make release-gate VERSION=x.y.z  the thirteen checks that must pass on the committed tree before it is tagged, P2 and P1; run locally, stops at the first failure
#   make ref-extract regenerate the committed extract of PNut's p2com.asm that the pfloat audits read (needs PNut v55's p2com.asm, see REF_ASM)
#   make p1-tools   build the pinned P1 reference tools (OpenSpin, its coverage and sanitizer builds, Spin Tools) into dist/ref from local files; a second run rebuilds nothing
#   make p1-openspin, p1-spinc, p1-openspin-gcov  build only that one tool; each P1 target below builds the one it uses
#   make regress-p1-ref the P1 golden corpus (testdata/p1) against the pinned OpenSpin at the corpus's REFERENCE level, and each P1 multi-error case's chain on OpenSpin against its .errlist.GOLD; P1_PARALLEL bounds the OpenSpin processes
#   make regress-dcr-ref pnut-ts and the pinned OpenSpin judge dead-code removal: each is given the pruned tree of every corpus program (Leg B) and of each P1 PROGRAMS program and each DCR case with one more kept item deleted (Leg C), the DCR image golds are made again from the committed pruned trees, and the run-time exposure sites are held to testdata/dcr/CENSUS (DCR_FLAGS=-update-census writes it, -update-golds the DCR cases' golds, pruned trees and manifest); needs pnut-ts and make p1-tools
#   make regress-p1-spinc the P1 corpus's default and unused compiles with Spin Tools' spinc against the goldens; the disagreement list (dist/p1-spinc) must equal testdata/p1/spinc-classes.txt
#   make p1-refcover the coverage build of OpenSpin over every run of the P1 corpus -> per-line report of OpenSpin's lines in dist/p1-refcover (needs make p1-tools)
#   make p1-coverage-check every unexecuted or partial OpenSpin line in dist/p1-refcover must be reviewed in coverage/openspin-reviewed.json; exit codes as coverage-check
#   make openspin-handoff the OpenSpin regression package: the P1 corpus, its ledger, the checker p1gold -check for six platforms and tools/openspin-handoff/README.md -> dist/openspin-handoff-<version>.zip
#   make lint       golangci-lint (same version as CI)
#   make cross      CGO-off builds for the six release platforms -> dist/
#   make clean      remove build and coverage outputs

BINARY  := pnuts
MAIN    := ./cmd/pnuts
DIST    := dist
# The version is carried in the binary (pnuts -V). Release builds pass
# VERSION from the tag; local builds take it from the nearest tag.
VERSION ?= $(or $(patsubst v%,%,$(shell git describe --tags --always --dirty 2>/dev/null)),dev)
# Fixed once, so the version stamped into the binary and the one the regression
# harness holds it to are the same string within one make run.
VERSION := $(VERSION)
LDFLAGS := -s -w -X main.version=$(VERSION)

PNUT_TS ?= /usr/local/bin/pnut-ts
# The regression targets run go test in local-directory mode (go -C, no
# package argument), which shows a passing run's output: make regress must
# print each declared case.
REGRESS := PNUT_FUSION_REGRESS=1 go -C internal/regress test -count=1 -timeout 60m

# Coverage outputs. Everything make coverage and make coverage-check produce
# lives under dist/coverage, which is ignored and removed by make clean.
COVDIR     := dist/coverage
COVPROFILE := $(COVDIR)/coverage.out
COVFUNC    := $(COVDIR)/func.txt
COVSTAMP   := $(COVDIR)/run.stamp
COVLOG     := $(COVDIR)/go-test.log
comma      := ,
COVSTATS   := $(COVDIR)/stats.txt
# The names and forms of the two languages the golden suites compiled to output
# that equalled an expected file. The suites write it, and only when all of them
# ran whole and passed.
COVLANG    := $(COVDIR)/language.tsv
# The names and forms no reference compiler can judge, each with the reason.
COVNOTES   := coverage/language-notes.json
LANGDIR    := dist/language
COVREVIEW  := coverage/reviewed.json
COVREPORT  := docs/coverage
# The coverage denominator is every package the release binary links: the
# compiler and its libraries. The regression harness (internal/regress), the
# test support (internal/testkit) and the developer tools (tools/,
# internal/tools) are not shipped and exist to measure the compiler, so their
# own lines would only dilute the figure. They still run their tests.
COVPKGS    := $(shell go list -deps -f '{{if not .Standard}}{{.ImportPath}}{{"\n"}}{{end}}' $(MAIN) | paste -sd, -)
# Extra go test flags for a one-off experiment. A run that uses them is
# recorded as filtered, and make coverage-check refuses it (exit 2).
COVER_EXTRA ?=
# Under coverage the regression package compiles the whole P1 and P2 corpora
# in-process, which takes about 4 minutes with nothing else running; the
# timeout leaves room for a busy machine, and still ends a run that hangs. The
# mode is set: the review asks only whether a block ran, and atomic counters
# make the same run three times as long for the same answer.
COVER_ARGS  := -count=1 -timeout 120m -covermode=set -coverpkg=$(COVPKGS) -coverprofile=$(CURDIR)/$(COVPROFILE)

# The PNut release whose p2com.asm the pfloat transcription audits compare
# against, and the committed extract of it. A new release is a new REF_ASM
# (and a deliberate update of the audits' expected version). PNut v55's source
# is in https://github.com/parallaxinc/P2_PNut_Public, and its p2com.asm is
# placed at REF_ASM, in the git-ignored ref-inputs folder.
REF_ASM     ?= ref-inputs/PNut-v55/p2com.asm
REF_EXTRACT := internal/p2/pfloat/testdata/p2com_extract.txt

# The P1 reference tools, built on demand into dist/ref from files already in
# the working tree (nothing is fetched). OPENSPIN_SRC and SPIN_TOOLS_TGZ are
# the inputs; OPENSPIN, OPENSPIN_GCOV, OPENSPIN_SAN and SPINC are the tools produced.
# OPENSPIN_GCOV is the --coverage build, which also links the signal shim.
# OPENSPIN_SAN is the address and undefined-behaviour sanitizer build that
# p1gold runs every capture through.
# SPIN_TOOLS_TGZ is the release archive for this machine type.
# Where to get each input, and the commit or release it is pinned to, is in
# BUILD-RUN.md, section "The P1 reference tools".
OPENSPIN       ?= dist/ref/openspin
OPENSPIN_GCOV  ?= dist/ref/openspin-gcov
OPENSPIN_SAN   ?= dist/ref/openspin-san
SPINC          ?= dist/ref/spin-tools/spinc
OPENSPIN_SRC   ?= ref-inputs/OpenSpin-master
SPIN_TOOLS_TGZ ?= ref-inputs/spin-tools-0.58.1-linux-$(shell uname -m).tar.gz
export OPENSPIN OPENSPIN_GCOV OPENSPIN_SAN SPINC OPENSPIN_SRC SPIN_TOOLS_TGZ
# How many P1 runs regress-p1-ref compiles at once: each is one OpenSpin process.
# One by default, so a run leaves the machine's other work its share.
P1_PARALLEL ?= 1

.PHONY: all build test regress regress-inproc release-linux regress-release regress-ref regress-diff regress-p1-ref regress-dcr-ref regress-p1-spinc coverage coverage-check coverage-report coverage-compare language-coverage release-gate ref-extract lint cross clean p1-tools p1-openspin p1-openspin-gcov p1-spinc p1-refcover p1-coverage-check openspin-handoff

all: build

build:
	@mkdir -p $(DIST)
	CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o $(DIST)/$(BINARY) $(MAIN)

test:
	go test -race ./...

# The certifying run: the golden suites (P2, then the P1 areas that are listed)
# and the multi-error areas of both chips against dist/pnuts, built just now
# with the release flags and run as the binary it is. The harness tells it from
# a reference by its own -V, and holds its -V to VERSION, the string stamped
# into it by the build above, which it is given in the environment. REGRESS_RUN
# narrows the run, as go test -run.
REGRESS_RUN ?= ^(TestP2|TestP2Include|TestP1|TestPrunedProgramsOfTheCorpus|TestDCRCases|TestMultiError|TestMultiErrorEditedListFails)$$
regress: build
	PNUT_FUSION_COMPILER=$(abspath $(DIST)/$(BINARY)) PNUT_FUSION_P1_COMPILER=$(abspath $(DIST)/$(BINARY)) PNUT_FUSION_STAMPED_VERSION=$(VERSION) $(REGRESS) -run '$(REGRESS_RUN)'

# The same suites through the in-process compiler, for development speed; no
# binary is built, so it certifies nothing.
regress-inproc:
	$(REGRESS) -run '$(REGRESS_RUN)'

# The release's two Linux binaries, built the way release.yml builds them: the
# Go toolchain RELEASE_GO exactly (GOTOOLCHAIN selects that patch release even
# when the local go is newer, and fetches it when the local go is older), in a
# fresh clone of HEAD tagged v$(VERSION), so the binary carries the commit, the
# tag and an unmodified tree, as the release's checkout of the tag gives it.
# RELEASE_GO is read from the GO_VERSION of .github/workflows/release.yml, so
# the two cannot differ. Only a commit can be built: a working tree with changes
# is refused. tag-message.txt in the output holds each binary's sha256, which the
# release workflow checks its own builds against when the tag is created with
# it (git tag -a v<VERSION> -F dist/release-linux/tag-message.txt).
RELEASE_GO    := $(shell sed -n "s/^  GO_VERSION: '\([^']*\)'.*/\1/p" .github/workflows/release.yml)
RELEASE_LINUX ?= $(DIST)/release-linux
release-linux:
	@[ "$(origin VERSION)" = "command line" ] || { echo "release-linux: pass the version to tag, VERSION=x.y.z" >&2; exit 2; }
	@[ -n "$(RELEASE_GO)" ] || { echo "release-linux: no GO_VERSION in .github/workflows/release.yml" >&2; exit 1; }
	tools/release-hashes.sh build $(VERSION) $(RELEASE_LINUX) $(RELEASE_GO)

# The certifying runs for both CPUs: the same golden suites as regress, against
# each of the two files release-linux built, which are the files the release
# ships when their hashes match; an arm64 host runs the amd64 one under
# emulation. Each binary is held to the version it was built with.
regress-release: release-linux
	@for bin in linux-arm64/pnuts linux-x64/pnuts; do \
	  echo "regress-release: $$bin"; \
	  PNUT_FUSION_COMPILER=$(abspath $(RELEASE_LINUX))/$$bin PNUT_FUSION_P1_COMPILER=$(abspath $(RELEASE_LINUX))/$$bin PNUT_FUSION_STAMPED_VERSION=$(VERSION) $(REGRESS) -run '$(REGRESS_RUN)' || exit 1; \
	done

# Only the golden suites and the P2 multi-error area run against an external
# compiler; it must report the level testdata/p2/REFERENCE names. Under
# MULTI_ERROR_REFERENCE=1 each multi-error case's chain runs on pnut-ts, which
# is never given --max-errors, and its list must equal the case's
# .errlist.GOLD. MULTI_ERROR_FLAGS carries -update-errlists to the test, which
# writes each P2 .errlist.GOLD from pnut-ts's chain in place of comparing.
MULTI_ERROR_FLAGS ?=
regress-ref:
	MULTI_ERROR_REFERENCE=1 PNUT_FUSION_COMPILER=$(PNUT_TS) $(REGRESS) -run '^(TestP2|TestP2Include|TestMultiError|TestMultiErrorEditedListFails)$$' -args $(MULTI_ERROR_FLAGS)

# The Go compiler and the reference each compile the diagnostic cases in their
# own copy of the corpus; any difference not in the declared list fails.
regress-diff:
	PNUT_FUSION_DIFF=$(PNUT_TS) $(REGRESS) -run '^(TestP2Diff|TestDiffDiagnostics.*|TestDiffIsStricterThanTheGoldenRule)$$'

# The P1 corpus against the pinned OpenSpin, which must first report the level
# testdata/p1/REFERENCE names. Every run compiles in its own staging folder, so
# the compiler is given as an absolute path. Every test that needs the P1
# compiler is named here, since it skips anywhere the variable is unset. Under
# MULTI_ERROR_REFERENCE=1 each P1 multi-error case's chain runs on OpenSpin and
# its list must equal the case's .errlist.GOLD; MULTI_ERROR_FLAGS (see
# regress-ref) set to -update-errlists writes each P1 .errlist.GOLD instead.
regress-p1-ref: p1-openspin
	MULTI_ERROR_REFERENCE=1 PNUT_FUSION_P1_COMPILER=$(abspath $(OPENSPIN)) go -C internal/regress test -count=1 -run '^(TestP1|TestP1NestedTopResolvesItsChildrenThere|TestMultiError|TestMultiErrorEditedListFails)$$' -timeout 20m -parallel $(P1_PARALLEL) -args $(MULTI_ERROR_FLAGS)

# Legs B and C of the pruned-program checks, and the exposure census, with the
# references as judges: pnut-ts for P2, the pinned OpenSpin for P1, each held to
# the level its corpus's REFERENCE names. A reference that is missing fails the
# target; it is never skipped. DCR_PARALLEL bounds the reference processes at
# once, DCR_FLAGS carries -update-census to the test, which writes the run-time
# sites of testdata/dcr/CENSUS, and -update-golds, which writes the golds, the
# pruned trees and the manifest of the DCR cases under testdata/dcr (the image
# golds are the reference's compile of each pruned tree; the report golds are
# PNut-Fusion's own). The two flags may be given together.
DCR_PARALLEL ?= $(P1_PARALLEL)
DCR_FLAGS ?=
# DCR_RUN narrows the run as go test -run does; the census is compared only when
# no subtest is chosen. The DCR cases of one chip alone:
# '^TestDCRReferenceLegs$$/^legs$$/^DCR-P2$$' or '^TestDCRReferenceLegs$$/^legs$$/^DCR-P1$$'.
DCR_RUN ?= ^TestDCRReferenceLegs$$
regress-dcr-ref: p1-openspin
	@command -v '$(PNUT_TS)' >/dev/null || { echo "regress-dcr-ref: reference compiler $(PNUT_TS) is missing" >&2; exit 1; }
	@[ -x '$(OPENSPIN)' ] || { echo "regress-dcr-ref: OpenSpin $(OPENSPIN) is missing; run make p1-tools" >&2; exit 1; }
	PNUT_FUSION_DCR_REF=1 PNUT_FUSION_DCR_P2_COMPILER=$(PNUT_TS) PNUT_FUSION_DCR_P1_COMPILER=$(abspath $(OPENSPIN)) go -C internal/regress test -count=1 -run '$(DCR_RUN)' -timeout 60m -parallel $(DCR_PARALLEL) -args $(DCR_FLAGS)

# The P1 corpus's default and unused compiles with Spin Tools' spinc, set against
# OpenSpin's goldens: the disagreements are written whole to P1_SPINC_OUT and
# must be the lines of testdata/p1/spinc-classes.txt. A spinc that is missing,
# does not start, or does not behave as a compiler fails the run; the list of a
# run that failed is removed first, so it is never a stale one. Every test that
# needs spinc is named here, since it skips anywhere the variable is unset.
P1_SPINC_OUT ?= dist/p1-spinc
regress-p1-spinc: p1-spinc
	@rm -f $(P1_SPINC_OUT)/p1-spinc-disagreements.txt
	PNUT_FUSION_P1_SPINC=$(abspath $(SPINC)) PNUT_FUSION_P1_SPINC_OUT=$(abspath $(P1_SPINC_OUT)) go -C internal/regress test -count=1 -run '^(TestP1Spinc|TestP1SpincNestedTopWritesWhereOpenSpinWould)$$' -timeout 45m -parallel $(P1_PARALLEL)
	@echo "the disagreement list is $(P1_SPINC_OUT)/p1-spinc-disagreements.txt"

# OpenSpin's own coverage, kept apart from PNut-Fusion's. Every run of the P1
# corpus, and the eeprom compile derived from each default compile, runs
# through the coverage build with its counters in one GCOV_PREFIX; gcov -j
# reports each object, and the reports are merged by source line into
# P1_REFCOVER/lines.tsv. The coverage build's objects and the source it
# compiled are where tools/p1-tools.sh builds it. p1-coverage-check judges the
# report against the review as coverage-check judges the Go profile.
P1_REFCOVER        ?= dist/p1-refcover
P1_REVIEW          := coverage/openspin-reviewed.json
OPENSPIN_GCOV_OBJS := dist/ref/build/gcov
OPENSPIN_GCOV_SRC  := dist/ref/openspin-src
p1-refcover: p1-openspin-gcov
	go run ./internal/tools/p1refcover -openspin $(OPENSPIN_GCOV) -objects $(OPENSPIN_GCOV_OBJS) -src $(OPENSPIN_GCOV_SRC) -out $(P1_REFCOVER) -timeout 90m

p1-coverage-check:
	go run ./tools/covercheck -gcov $(P1_REFCOVER) -reviewed $(P1_REVIEW) -stats $(P1_REFCOVER)/stats.txt

# One go test run covers make test's packages and every regress suite, so the
# profile is merged by the go command itself: it sums the counts of a block
# reached from several test binaries, and nothing here merges profiles by
# hand. The regression suites are opt-in through PNUT_FUSION_REGRESS and
# PNUT_FUSION_DIFF, so both are set; the golden suites then compile in-process
# and the diagnostic comparison drives the reference pnut-ts beside it, which
# is why this target needs the reference binary. (regress-ref compares only
# the reference with the corpus: it runs no Go code, so it adds no coverage.)
#
# -coverpkg credits a line in any package to whichever test ran it, so the
# regression suite, which drives the whole compiler through internal/cli,
# reports coverage for every compiler package, not just its own.
#
# The coverage percentage is the go tool cover -func total, to one decimal
# place. The stamp records the exact command so that make coverage-check can
# refuse a run that was filtered with -run, -skip or -short.
coverage:
	@mkdir -p $(COVDIR)
	@rm -f $(COVPROFILE) $(COVFUNC) $(COVSTAMP) $(COVSTATS) $(COVLANG)
	@echo "go test -covermode=set -coverpkg=<the $(words $(subst $(comma), ,$(COVPKGS))) packages the binary links> $(COVER_EXTRA) ./... (log: $(COVLOG))"
	@PNUT_FUSION_REGRESS=1 PNUT_FUSION_DIFF=$(PNUT_TS) PNUT_FUSION_LANGUAGE=$(CURDIR)/$(COVLANG) go test $(COVER_ARGS) $(COVER_EXTRA) ./... > $(COVLOG) 2>&1 || { cat $(COVLOG); exit 1; }
	go tool cover -func=$(COVPROFILE) > $(COVFUNC)
	@printf 'cmd: PNUT_FUSION_REGRESS=1 PNUT_FUSION_DIFF=%s PNUT_FUSION_LANGUAGE=%s GOFLAGS=%s go test %s %s ./...\n' '$(PNUT_TS)' '$(CURDIR)/$(COVLANG)' '$(GOFLAGS)' '$(COVER_ARGS)' '$(COVER_EXTRA)' > $(COVSTAMP)
	@tail -1 $(COVFUNC)

# Exit 0: every unexecuted block is reviewed in coverage/reviewed.json. 1: a
# block is not. 2: the run is not evaluable. 3: a reviewed entry has no
# reason. There is no percentage threshold.
coverage-check:
	go run ./tools/covercheck -profile $(COVPROFILE) -func $(COVFUNC) -stamp $(COVSTAMP) -reviewed $(COVREVIEW) -stats $(COVSTATS)

# The report for one release, as Markdown, in docs/coverage/<version>/: the
# summary, every name and form of each chip's language, and the code no test runs
# by package. docs/coverage/README.md shows every release's figures beside the
# others'. covercheck writes all of it from the latest make coverage and make
# p1-refcover runs, so two runs that cover the same things give the same bytes.
# The folders of the other releases are left as they are.
coverage-report:
	@[ "$(origin VERSION)" = "command line" ] || { echo "coverage-report: pass the release, VERSION=x.y.z" >&2; exit 2; }
	go run ./tools/covercheck -report $(COVREPORT) -version $(VERSION) -profile $(COVPROFILE) -func $(COVFUNC) -stamp $(COVSTAMP) -reviewed $(COVREVIEW) -language $(COVLANG) -language-notes $(COVNOTES) -openspin $(P1_REFCOVER) -stats $(COVSTATS)

# Coverage never gets worse from one release to the next. The latest make
# coverage and make p1-refcover runs are held to the last release before VERSION,
# as it is at its tag: exit 1 when the share of our code, of OpenSpin or of a
# language's names or forms is lower, or when a name or form that was covered is
# not, each of them named; exit 2 when there is nothing to judge, as with a
# filtered run or a missing tag. What is not covered, and was not, stops nothing.
coverage-compare:
	@[ "$(origin VERSION)" = "command line" ] || { echo "coverage-compare: pass the release, VERSION=x.y.z" >&2; exit 2; }
	go run ./tools/covercheck -compare -version $(VERSION) -history $(COVREPORT) -profile $(COVPROFILE) -func $(COVFUNC) -stamp $(COVSTAMP) -reviewed $(COVREVIEW) -language $(COVLANG) -language-notes $(COVNOTES) -openspin $(P1_REFCOVER)

# The languages' part of the report alone, from one in-process run of the golden
# suites: write a regression case, run this, and see which names and forms it
# covers.
language-coverage:
	@mkdir -p $(LANGDIR)
	@PNUT_FUSION_REGRESS=1 PNUT_FUSION_LANGUAGE=$(CURDIR)/$(LANGDIR)/language.tsv go test -count=1 -timeout 60m -run '^(TestP1|TestP2|TestP2Include|TestMultiError)$$' ./internal/regress > $(LANGDIR)/go-test.log 2>&1 || { cat $(LANGDIR)/go-test.log; exit 1; }
	@go run ./tools/covercheck -language-report $(LANGDIR) -language $(LANGDIR)/language.tsv -language-notes $(COVNOTES) -history $(COVREPORT)

# Run locally on the tree to be tagged; GitHub runs none of it. Any later edit
# means running it again. It stops at the first failure and never tags or
# pushes. A missing reference compiler, OpenSpin, spinc or coverage build is a
# failure, never a skip: steps 5, 6 and 9 each build only the P1 tool they use
# (make p1-openspin, p1-spinc, p1-openspin-gcov), so a missing one stops the
# step that needs it, check it, and run with PNUT_FUSION_P1_REQUIRE_REFS=1 (GATE_ON),
# which makes the P1 harness fail where it would otherwise skip. Every other
# step runs with the variable removed (GATE_OFF), so the by-design skips of
# make test stay skips. Step 7 builds OpenSpin itself and fails where pnut-ts
# or OpenSpin is missing. Step 10 is the one judgement of coverage: it fails when
# anything is worse than at the last release, and a gap that was there before
# stops nothing (coverage-check and p1-coverage-check, which keep the reasons of
# the gaps current, are not steps). Step 11 runs git check-ignore without -v: only that
# form leaves out the negated matches that keep docs/coverage tracked, so exit 1
# (nothing ignored) is the pass. The n/13 labels are held to covercheck's
# gateSteps by its tests: a step added or removed changes every one of them.
# Step 3 builds the release's Linux binaries from the committed tree and
# regresses both; it takes the place of make regress, whose binary differs from
# the arm64 one only in its stamp. Since only a commit is built, the gate
# refuses a tree with changes, and after step 13 it checks that the gate left
# the tree and HEAD as it found them, since the sha256 of those binaries are
# what the release is checked against. No step judges what the documents say:
# they are read against the code before the gate runs (Testing.md, "Before a
# release is tagged").
GATE_ON  := env PNUT_FUSION_P1_REQUIRE_REFS=1
GATE_OFF := env -u PNUT_FUSION_P1_REQUIRE_REFS
release-gate:
	@[ "$(origin VERSION)" = "command line" ] || { echo "release-gate: pass the version to tag, VERSION=x.y.z" >&2; exit 2; }
	@echo "release-gate $(VERSION): 1/13 lint"
	@$(GATE_OFF) $(MAKE) --no-print-directory lint
	@echo "release-gate $(VERSION): 2/13 test"
	@$(GATE_OFF) $(MAKE) --no-print-directory test
	@echo "release-gate $(VERSION): 3/13 regress-release"
	@$(GATE_OFF) $(MAKE) --no-print-directory regress-release
	@echo "release-gate $(VERSION): 4/13 regress-ref, regress-diff"
	@command -v '$(PNUT_TS)' >/dev/null || { echo "release-gate: step 4 regress-ref: reference compiler $(PNUT_TS) is missing" >&2; exit 1; }
	@$(GATE_OFF) $(MAKE) --no-print-directory regress-ref
	@$(GATE_OFF) $(MAKE) --no-print-directory regress-diff
	@echo "release-gate $(VERSION): 5/13 regress-p1-ref"
	@$(GATE_OFF) $(MAKE) --no-print-directory p1-openspin || { echo "release-gate: step 5 regress-p1-ref: make p1-openspin could not build OpenSpin $(OPENSPIN)" >&2; exit 1; }
	@[ -x '$(OPENSPIN)' ] || { echo "release-gate: step 5 regress-p1-ref: OpenSpin $(OPENSPIN) is missing" >&2; exit 1; }
	@$(GATE_ON) $(MAKE) --no-print-directory regress-p1-ref
	@echo "release-gate $(VERSION): 6/13 regress-p1-spinc"
	@$(GATE_OFF) $(MAKE) --no-print-directory p1-spinc || { echo "release-gate: step 6 regress-p1-spinc: make p1-spinc could not build spinc $(SPINC)" >&2; exit 1; }
	@[ -x '$(SPINC)' ] || { echo "release-gate: step 6 regress-p1-spinc: spinc $(SPINC) is missing" >&2; exit 1; }
	@$(GATE_ON) $(MAKE) --no-print-directory regress-p1-spinc
	@echo "release-gate $(VERSION): 7/13 regress-dcr-ref"
	@$(GATE_OFF) $(MAKE) --no-print-directory regress-dcr-ref
	@echo "release-gate $(VERSION): 8/13 coverage"
	@$(GATE_OFF) $(MAKE) --no-print-directory coverage
	@echo "release-gate $(VERSION): 9/13 p1-refcover"
	@$(GATE_OFF) $(MAKE) --no-print-directory p1-openspin-gcov || { echo "release-gate: step 9 p1-refcover: make p1-openspin-gcov could not build the OpenSpin coverage build $(OPENSPIN_GCOV)" >&2; exit 1; }
	@[ -x '$(OPENSPIN_GCOV)' ] || { echo "release-gate: step 9 p1-refcover: the OpenSpin coverage build $(OPENSPIN_GCOV) is missing" >&2; exit 1; }
	@$(GATE_ON) $(MAKE) --no-print-directory p1-refcover
	@echo "release-gate $(VERSION): 10/13 coverage-compare"
	@$(GATE_OFF) $(MAKE) --no-print-directory coverage-compare
	@echo "release-gate $(VERSION): 11/13 coverage-report, report files not ignored"
	@$(GATE_OFF) $(MAKE) --no-print-directory coverage-report
	@files=$$(find $(COVREPORT) -type f); [ -n "$$files" ] || { echo "release-gate: step 11: no files under $(COVREPORT)" >&2; exit 1; }; \
		hits=$$(git check-ignore --no-index $$files); rc=$$?; \
		[ $$rc -eq 1 ] || { echo "release-gate: step 11: git check-ignore (exit $$rc) reports ignored report files:" >&2; echo "$$hits" >&2; exit 1; }
	@echo "release-gate $(VERSION): 12/13 the report holds the release"
	@tools/coverage-row.sh $(VERSION)
	@echo "release-gate $(VERSION): 13/13 CHANGELOG.md section"
	@[ -x tools/changelog-section.sh ] || { echo "release-gate: step 13: tools/changelog-section.sh is missing or not executable" >&2; exit 1; }
	@tools/changelog-section.sh $(VERSION)
	@tools/release-hashes.sh confirm $(RELEASE_LINUX)
	@go run ./tools/covercheck -summary -version $(VERSION) -stats $(COVSTATS)

# Exits non-zero, leaving the committed extract as it was, when REF_ASM is
# missing or a marker is not found in it.
ref-extract:
	go run ./internal/tools/refextract -asm $(REF_ASM) -out $(REF_EXTRACT)

p1-tools:
	tools/p1-tools.sh all

# One tool each, so a target that needs one tool builds only that one, and a
# tool that cannot be built fails the target that uses it.
p1-openspin:
	tools/p1-tools.sh openspin
p1-openspin-gcov:
	tools/p1-tools.sh openspin-gcov
p1-spinc:
	tools/p1-tools.sh spinc

openspin-handoff:
	tools/openspin-handoff.sh

lint:
	golangci-lint run ./...

cross:
	@mkdir -p $(DIST)
	@for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do \
		os=$${target%/*}; arch=$${target#*/}; ext=""; [ $$os = windows ] && ext=.exe; \
		echo "build $$os/$$arch"; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags="$(LDFLAGS)" \
			-o $(DIST)/$(BINARY)-$$os-$$arch$$ext $(MAIN) || exit 1; \
	done

clean:
	rm -rf $(DIST)
