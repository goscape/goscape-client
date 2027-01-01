# Makefile for goscape-client — a Go desktop port of the RuneScape 2
# (rev #225) Java client.
#
# Tailored from the goscape *server* Makefile: all the server/infra scaffolding
# (Docker/OCI images, Helm, mixins, jsonnet, protobuf, ClickHouse/Redpanda demo,
# Snyk, release workflows, cross-compilation, vendoring) was removed. This is a
# single-binary GUI application, so the build/test/lint surface is small.

SHELL := /usr/bin/env bash -o pipefail

BUILD_TAG    ?= $(shell ./tools/build-tag)
GIT_REVISION := $(shell git rev-parse --short HEAD)
GIT_BRANCH   := $(shell git rev-parse --abbrev-ref HEAD)

# Build flags
VPREFIX      := github.com/zsrv/goscape-client/pkg/util/build
GO_LDFLAGS   := -X $(VPREFIX).Branch=$(GIT_BRANCH) \
                -X $(VPREFIX).Version=$(BUILD_TAG) \
                -X $(VPREFIX).Revision=$(GIT_REVISION) \
                -X $(VPREFIX).BuildUser=$(shell whoami)@$(shell hostname) \
                -X $(VPREFIX).BuildDate=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

GO_FLAGS     := -ldflags "-s -w $(GO_LDFLAGS)"

# The one client binary.
CMD := ./cmd/client
BIN := bin/client

# Default args for `make run`. The client now reads flags (not positional args):
# -node-id N -mem high|low -world-type free|members, plus optional
# -world-server / -ondemand-server URLs (see cmd/client/main.go).
# Override like: make run ARGS="-node-id 10 -mem low -world-type free"
ARGS ?= -node-id 10 -mem high -world-type members

# System build dependencies, shared with the devcontainer image. Evaluated
# lazily (recursive '=') so non-setup targets don't shell out to grep.
APT_PACKAGES = $(shell grep -vE '^[[:space:]]*#|^[[:space:]]*$$' .devcontainer/apt-packages.txt)

.DEFAULT_GOAL := help

.PHONY: help build run test test-race test-wasm test-window vet vet-wasm lint fmt check-fmt check-workflows check-notices vulncheck fuzz ci setup clean wasm wasm-serve web-image web-image-check

help: ## Display this help
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

build: ## Build all packages
	go build $(GO_FLAGS) ./...

run: ## Run the client (override args with ARGS="...")
	go run $(GO_FLAGS) $(CMD) $(ARGS)

$(BIN): ## Build the client binary into bin/client
	go build $(GO_FLAGS) -o $(BIN) $(CMD)

# The packages with code of their own for the browser.
WASM_TEST_PKGS := ./pkg/jagex2/platform ./pkg/jagex2/sound/audio ./pkg/jagex2/client/sign/signlink

# Browser build directory (plain go build output: index.html, main.wasm, wasm_exec.js).
WASM_OUT := build/web

wasm: ## Build the browser (js/wasm) client into build/web/
	mkdir -p $(WASM_OUT)
	GOOS=js GOARCH=wasm go build $(GO_FLAGS) -o $(WASM_OUT)/main.wasm $(CMD)
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" $(WASM_OUT)/wasm_exec.js
	cp web/index.html $(WASM_OUT)/index.html

wasm-serve: ## Serve the browser build at http://localhost:8080 (run `make wasm` first)
	go run $(GO_FLAGS) ./cmd/wasmserve -dir $(WASM_OUT)

# The same two as a container image. OCI_FLAGS are further flags for the build,
# e.g. --build-arg GOPROXY=...
OCI       ?= podman
OCI_FLAGS ?=
WEB_IMAGE ?= goscape/goscape-client-web:$(BUILD_TAG)
web-image: ## Build the browser client as a container image (OCI=docker for Docker)
	$(OCI) build $(OCI_FLAGS) -f cmd/wasmserve/Dockerfile -t $(WEB_IMAGE) \
		--build-arg IMAGE_TAG=$(BUILD_TAG) \
		--build-arg GIT_REVISION=$(GIT_REVISION) \
		--build-arg GIT_BRANCH=$(GIT_BRANCH) .

web-image-check: ## Start the browser client's image and see that it serves a client that runs
	OCI=$(OCI) tools/web-image-check.sh $(WEB_IMAGE)

test: ## Run unit tests
	go test $(GO_FLAGS) ./...

test-race: ## Run unit tests under the race detector
	go test $(GO_FLAGS) -race ./...

# The tests of what only the browser build has, under node, which stands in for
# the browser. They get an environment of their own: what Go's wasm_exec.js hands
# on has to be small.
test-wasm: ## Run the tests of the browser build, under node
	GOOS=js GOARCH=wasm go test $(GO_FLAGS) \
		-exec "env -i PATH=$$PATH TMPDIR=$${TMPDIR:-/tmp} $$(go env GOROOT)/lib/wasm/go_js_wasm_exec" $(WASM_TEST_PKGS)

# The tests that open a window, on a virtual screen that exists for them alone.
# They need xvfb-run and a software OpenGL (.devcontainer/apt-packages.txt).
test-window: ## Run the tests of the native window, under Xvfb
	TEST_WINDOW=1 xvfb-run -a -s "-screen 0 1600x1200x24" go test $(GO_FLAGS) -count=1 -run Window ./pkg/jagex2/platform

vet: ## Run go vet
	go vet $(GO_FLAGS) ./...

vet-wasm: ## Run go vet on the browser build
	GOOS=js GOARCH=wasm go vet $(GO_FLAGS) ./...

lint: ## Run golangci-lint (config: .golangci.yml)
	golangci-lint run

# Plain gofmt (no -s): this is a bug-for-bug Java port, so we enforce canonical
# formatting but deliberately avoid -s simplifications, which rewrite constructs
# that intentionally mirror the Java source (see PORTING.md / .golangci.yml).
fmt: ## Format all Go code (gofmt)
	gofmt -w $$(find . -path ./.gocache -prune -o -name '*.go' -print)

check-fmt: ## Fail if any Go file is not gofmt-formatted
	@unformatted=$$(gofmt -l $$(find . -path ./.gocache -prune -o -name '*.go' -print)); \
	if [ -n "$$unformatted" ]; then \
		echo "These files are not gofmt-formatted:"; echo "$$unformatted"; \
		echo "Run 'make fmt'."; exit 1; \
	fi

# A tag such as @v7 is a name the action's owner can point at other code at any
# time, and that code runs with this repository's token and, in the release
# workflow, builds what we publish. A full commit hash cannot be moved. So every
# third-party action is written `owner/repo@<40 hex digits> # vX.Y.Z`; only this
# repository's own workflows (./...) are exempt. To take a newer version of an
# action, replace the hash and the comment together.
check-workflows: ## Fail if a workflow runs a third-party action that is not pinned by full commit hash
	@if ! grep -rqE '^[[:space:]]*-?[[:space:]]*uses:[[:space:]]' .github; then \
		echo "No 'uses:' line found under .github; this check is broken."; exit 1; \
	fi
	@unpinned=$$(grep -rnE '^[[:space:]]*-?[[:space:]]*uses:[[:space:]]' .github \
		| grep -vE 'uses:[[:space:]]+\./' \
		| grep -vE 'uses:[[:space:]]+[^@[:space:]]+@[0-9a-f]{40}([[:space:]]|$$)' || true); \
	if [ -n "$$unpinned" ]; then \
		echo "Not pinned by a full commit hash (write owner/repo@<40 hex digits> # vX.Y.Z):"; \
		echo "$$unpinned"; exit 1; \
	fi

# What is released, and the texts that have to go along with it (tools/notices).
RELEASE_TARGETS := linux/amd64,linux/arm64,darwin/amd64,darwin/arm64,windows/amd64,js/wasm
check-notices: ## Fail if a module that is linked into the client has no licence text
	go run ./tools/notices -check -targets $(RELEASE_TARGETS) $(CMD)

# How long each target gets: make fuzz FUZZTIME=10m
FUZZTIME ?= 1m
fuzz: ## Feed the client what a hostile server could send, for a while
	tools/fuzz.sh $(FUZZTIME)

# Known vulnerabilities, from the Go vulnerability database, in the modules this
# code requires and in the Go release that runs the scan. govulncheck follows
# the call graph and reports only what the code can reach, so every finding is
# one to act on: raise the module it names, or move to a newer Go (the image in
# .devcontainer/Dockerfile). Needs the network, and its answer changes whenever
# the database does, so it is not part of `make ci`; the CI gate runs it as a
# step of its own. The scanner version is fixed so that a result changes only
# when the code or the database does.
GOVULNCHECK_VERSION := v1.11.0
vulncheck: ## Scan for known vulnerabilities the code can reach (needs the network)
	go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...

ci: check-fmt check-workflows check-notices vet vet-wasm wasm test-race test-wasm test-window lint ## Run the full CI gate (fmt check, workflow pins, licence texts, vet, browser build, tests, lint)

setup: ## Install Linux system build dependencies (Debian/Ubuntu; uses sudo)
	sudo apt-get update
	sudo apt-get install -y --no-install-recommends $(APT_PACKAGES)

clean: ## Remove build artifacts and clean the Go build cache
	rm -rf bin/
	go clean ./...
