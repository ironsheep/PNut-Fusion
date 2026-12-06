# PNut-Fusion build, test and coverage entry points.
#
#   make            build ./dist/pnut-fusion for this machine
#   make test       unit tests (race detector on); the regression suites are opt-in, see make regress
#   make cover      tests with coverage across every package -> coverage.out
#   make cover-html coverage.out rendered to coverage.html
#   make regress    P2 golden regression suites against the Go compiler; prints each declared case
#   make regress-ref the golden suites against the reference pnut-ts at the corpus's REFERENCE level (proves the harness)
#   make regress-diff the diagnostic cases (EXCEPT, EXCEPT-debug, PREPROC warnings) against pnut-ts, line for line, (mNNN) codes included; needs the reference binary, so not in CI
#   make regress-cover regression suites with coverage of every package -> regress.cover.out
#   make ref-extract regenerate the committed extract of PNut's p2com.asm that the pfloat audits read (needs REF-NO-COMMIT)
#   make doc-audit  report drift of the tracked documents from the built binary: ORPHAN, DUPLICATE, COUNT (advisory; prints its scope; fails only if it cannot run or its scope is empty)
#   make lint       golangci-lint (same version as CI)
#   make cross      CGO-off builds for the six release platforms -> dist/
#   make clean      remove build and coverage outputs

BINARY  := pnut-fusion
MAIN    := ./cmd/pnut-fusion
DIST    := dist
# The version is carried in the binary (pnut-fusion -V). Release builds pass
# VERSION from the tag; local builds take it from the nearest tag.
VERSION ?= $(or $(patsubst v%,%,$(shell git describe --tags --always --dirty 2>/dev/null)),dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

PNUT_TS ?= /usr/local/bin/pnut-ts
# The regression targets run go test in local-directory mode (go -C, no
# package argument), which shows a passing run's output: make regress must
# print each declared case.
REGRESS := PNUT_FUSION_REGRESS=1 go -C internal/regress test -count=1 -timeout 60m
MODULE  := $(shell go list -m)

# The PNut release whose p2com.asm the pfloat transcription audits compare
# against, and the committed extract of it. A new release is a new REF_ASM
# (and a deliberate update of the audits' expected version).
REF_ASM     ?= REF-NO-COMMIT/PNut-v55/p2com.asm
REF_EXTRACT := internal/p2/pfloat/testdata/p2com_extract.txt

.PHONY: all build test cover cover-html regress regress-ref regress-diff regress-cover ref-extract doc-audit lint cross clean

all: build

build:
	@mkdir -p $(DIST)
	CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o $(DIST)/$(BINARY) $(MAIN)

test:
	go test -race ./...

# -coverpkg=./... credits a line in any package to whichever test ran it, so
# the regression suite (which drives the whole compiler through internal/cli)
# reports coverage for every compiler package, not just its own.
cover:
	go test -covermode=atomic -coverpkg=./... -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -1

cover-html: cover
	go tool cover -html=coverage.out -o coverage.html

regress:
	$(REGRESS)

# Only the golden suites run against an external compiler; it must report
# the level testdata/p2/REFERENCE names.
regress-ref:
	PNUT_FUSION_COMPILER=$(PNUT_TS) $(REGRESS) -run '^(TestP2|TestP2Include)$$'

# The Go compiler and the reference each compile the diagnostic cases in their
# own copy of the corpus; any difference not in the declared list fails.
regress-diff:
	PNUT_FUSION_DIFF=$(PNUT_TS) $(REGRESS) -run '^(TestP2Diff|TestDiffDiagnostics.*|TestDiffIsStricterThanTheGoldenRule)$$'

# -coverpkg names the whole module by its import path: ./... would be read
# relative to internal/regress.
regress-cover:
	$(REGRESS) -covermode=atomic -coverpkg=$(MODULE)/... -coverprofile=$(CURDIR)/regress.cover.out
	go tool cover -func=regress.cover.out | tail -1

# Exits non-zero, leaving the committed extract as it was, when REF_ASM is
# missing or a marker is not found in it.
ref-extract:
	go run ./internal/tools/refextract -asm $(REF_ASM) -out $(REF_EXTRACT)

# Findings never change the exit status; see internal/tools/docaudit.
doc-audit: build
	go run ./internal/tools/docaudit -bin $(DIST)/$(BINARY)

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
	rm -rf $(DIST) coverage.out coverage.html
