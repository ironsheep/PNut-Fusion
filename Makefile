# PNut-Fusion build, test and coverage entry points.
#
#   make            build ./dist/pnut-fusion for this machine
#   make test       unit + regression tests (race detector on)
#   make cover      tests with coverage across every package -> coverage.out
#   make cover-html coverage.out rendered to coverage.html
#   make regress    P2 golden regression suite against the Go compiler
#   make regress-ref the same suite against the reference pnut-ts (proves the harness)
#   make regress-cover regression suite with coverage of every package -> regress.cover.out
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
REGRESS := PNUT_FUSION_REGRESS=1 go test -count=1 -timeout 60m ./internal/regress/

.PHONY: all build test cover cover-html regress regress-ref regress-cover lint cross clean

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

regress-ref:
	PNUT_FUSION_COMPILER=$(PNUT_TS) $(REGRESS)

regress-cover:
	$(REGRESS) -covermode=atomic -coverpkg=./... -coverprofile=regress.cover.out
	go tool cover -func=regress.cover.out | tail -1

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
