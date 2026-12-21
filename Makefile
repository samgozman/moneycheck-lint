BINARY := ./bin/custom-gcl

# Build golangci-lint at the version .custom-gcl.yml pins, with the same Go
# that `make run` then lints with: a binary built with an older Go than the
# code or standard library it loads fails to type-check them. go run switches
# up on its own if golangci-lint needs a newer Go than the local one.
GCL_VERSION := $(shell awk '/^version:/ {print $$2}' .custom-gcl.yml)

COVERAGE_MIN := 90

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help
	@grep -hE '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

.PHONY: build
build: ## Build the custom golangci-lint binary (reads .custom-gcl.yml)
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GCL_VERSION) custom

.PHONY: run
run: ## Lint this repo with the custom binary
	$(BINARY) run

.PHONY: test
test: ## Run the Go test suite
	go test -race -v ./...

.PHONY: test-cov
test-cov: ## Run the Go test suite with coverage
	go test -race -coverprofile=coverage.out ./...

.PHONY: cover-check
cover-check: test-cov ## Run tests with coverage and fail below COVERAGE_MIN
	@total=$$(go tool cover -func=coverage.out | awk '/^total:/ {print $$3}' | tr -d '%'); \
	echo "total coverage: $$total% (minimum $(COVERAGE_MIN)%)"; \
	awk "BEGIN { exit !($$total >= $(COVERAGE_MIN)) }" || \
		{ echo "FAIL: coverage $$total% is below minimum $(COVERAGE_MIN)%"; exit 1; }

.PHONY: vet
vet: ## Run go vet
	go vet ./...

# The same assertions are built twice: against the real library, and against
# the stub the fixtures use (through a replace in a throwaway copy of
# conformance/go.mod), so a drift on either side fails. The stub is a local
# directory, so the second build needs no download and writes no go.sum.
STUB := $(CURDIR)/moneycheck/internal/decimalstub

.PHONY: conformance
conformance: ## Build the conformance module against the real decimal libraries and the stubs
	go -C conformance build ./...
	@tmp=$$(mktemp -d) && trap 'rm -rf "$$tmp"' EXIT && \
		go -C conformance mod edit -replace "github.com/shopspring/decimal=$(STUB)" -print > "$$tmp/go.mod" && \
		echo "go -C conformance build -modfile=<tmp>/go.mod ./...  (decimal => stub)" && \
		go -C conformance build -modfile="$$tmp/go.mod" ./...

# Every module in the repo: the root, each rule's testdata/ fixture module,
# the decimal stub and the conformance module, which ./... never reaches.
MODULES = $(sort $(patsubst %/go.mod,%,$(shell find . -name go.mod -not -path './bin/*')))

.PHONY: tidy
tidy: ## Tidy every module (root, fixture, stub and conformance modules)
	@for m in $(MODULES); do \
		echo "go mod tidy ($$m)"; \
		go -C "$$m" mod tidy || exit 1; \
	done
