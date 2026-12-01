# Source Code Portal. Every target is one command that CI runs the same way. `make help` lists them.
.DEFAULT_GOAL := help
SHELL := bash
.SHELLFLAGS := -eu -o pipefail -c

GOLANGCI_LINT_VERSION := 2.15.0
PNPM ?= pnpm
VERSION ?= dev
CONFIG ?= scp.yaml
BUILD_ID ?= $(shell git rev-parse HEAD 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.build=$(BUILD_ID)

.PHONY: help web build server gen lint test e2e rehearse measure check hooks image run dev clean need-golangci

help: ## list targets
	@grep -hE '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-8s %s\n", $$1, $$2}'

web: ## build the web UI into web/bundle (the Next.js server scp serve runs)
	$(PNPM) -C web install --frozen-lockfile
	BUILD_ID=$(BUILD_ID) $(PNPM) -C web build

build: ## build bin/scp
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/scp ./cmd/scp

server: ## build bin/scp-server, the server build: the shared site only, without scp personal (the container image is this one)
	CGO_ENABLED=0 go build -tags server -trimpath -ldflags "$(LDFLAGS)" -o bin/scp-server ./cmd/scp

gen: ## regenerate generated sources (Go, chroma.css, the TypeScript API types)
	go generate ./...
	$(PNPM) -C web gen

need-golangci:
	@golangci-lint version --short 2>/dev/null | grep -qx '$(GOLANGCI_LINT_VERSION)' \
		|| { echo "golangci-lint $(GOLANGCI_LINT_VERSION) is required (https://golangci-lint.run/docs/welcome/install/)"; exit 1; }

lint: need-golangci ## vet, golangci-lint, govulncheck, eslint, tsc, prettier
	go vet ./...
	go vet -tags server ./...
	golangci-lint run
	golangci-lint run --build-tags server
	go tool govulncheck ./...
	$(PNPM) -C web lint
	$(PNPM) -C web typecheck
	$(PNPM) -C web format:check

test: ## Go tests with the race detector, web tests (the server build is compiled and vetted by lint)
	CGO_ENABLED=1 go test -race -count=1 -timeout 10m ./...
	$(PNPM) -C web test

e2e: web ## Playwright against the server running the web bundle and a fake GitHub (needs `pnpm -C web exec playwright install chromium`)
	$(PNPM) -C web e2e

rehearse: ## the store's upgrade and rollback between the newest release and this tree, and a killed instance coming back, offline (scripts/upgrade-rehearsal.sh, scripts/crash-rehearsal.sh)
	scripts/upgrade-rehearsal.sh
	scripts/crash-rehearsal.sh

measure: ## now and then, not in the gate: the 1,000-repository load and the index's size, and the rehearsals (before a release; after a change to the store, the snapshot or the search index)
	go test -v -count=1 -p 1 -run '^(TestLoad1000|TestIndexSize)$$' ./cmd/scp ./internal/feature/search
	$(MAKE) rehearse

check: gen ## the gate: generated code current, modules tidy, lint, test, the browser tests
	git diff --exit-code
	go mod tidy -diff
	scripts/check-neutral.sh tree
	$(MAKE) lint test e2e

hooks: ## switch on the pre-commit hook (gofmt and Prettier on what is staged) for this clone
	git config core.hooksPath .githooks

image: ## build the container image scp:dev
	docker build -f deploy/Dockerfile --build-arg VERSION=$(VERSION) --build-arg BUILD_ID=$(BUILD_ID) -t scp:dev .

run: build web ## build and serve with scp.yaml (a copy of deploy/config.example.yaml; CONFIG= overrides) and web/bundle
	SCP_WEB_DIR=web/bundle bin/scp serve --config $(CONFIG)

dev: ## serve the API on :9090 and the web UI with hot reload on :3000
	go run ./cmd/scp serve --config $(CONFIG) & \
	trap 'kill $$!' EXIT; $(PNPM) -C web dev

clean: ## remove build output
	rm -rf bin dist web/.next web/bundle web/playwright-report web/test-results
