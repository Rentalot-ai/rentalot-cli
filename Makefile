
.PHONY: help install i test test-v test-coverage lint lint-go format clean build run go-install uninstall sync-schema release patch minor major prep-release hooks secret-scan

MODULE_PATH=github.com/Rentalot-ai/rentalot-cli
VERSION?=$(shell git tag --sort=-v:refname 2>/dev/null | head -1)
ifeq ($(VERSION),)
  VERSION=dev
endif
COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS=-ldflags="-X ${MODULE_PATH}/internal/version.Version=${VERSION} \
                   -X ${MODULE_PATH}/internal/version.Commit=${COMMIT} \
                   -X ${MODULE_PATH}/internal/version.BuildDate=${BUILD_DATE} \
                   -s -w"

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

install: ## Download dependencies
	go mod download

i: install ## Alias for install

go-install: ## Install rentalot to GOPATH/bin
	go install ${LDFLAGS} ./cmd/rentalot/

test: ## Run tests
	go test ./...

test-v: ## Run tests (verbose)
	go test -v ./...

test-coverage: ## Run tests with coverage
	go test -race -coverprofile=coverage.out ./...

lint: lint-go ## Run all linters

lint-go: ## Run Go linters
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run --allow-serial-runners; \
	else \
		echo "golangci-lint not installed, running go vet"; \
		go vet ./...; \
	fi

format: ## Format code
	go fmt ./...

hooks: ## Install the gitleaks pre-commit secret scan into the active git hooks dir (idempotent)
	@hook="$$(git rev-parse --path-format=absolute --git-path hooks)/pre-commit"; \
	if grep -qs 'gitleaks git' "$$hook"; then echo "gitleaks pre-commit already installed: $$hook"; else \
		mkdir -p "$$(dirname "$$hook")"; \
		[ -f "$$hook" ] || printf '#!/usr/bin/env sh\n' > "$$hook"; \
		printf '%s\n' '# --- gitleaks secret scan (make hooks) ---' 'gitleaks git --pre-commit --staged --redact --verbose --no-banner || exit 1' >> "$$hook"; \
		chmod +x "$$hook"; echo "installed gitleaks pre-commit: $$hook"; \
	fi

secret-scan: ## Scan the full working tree for secrets with gitleaks (config: .gitleaks.toml)
	@gitleaks dir . --redact=100 --no-banner --log-level warn

clean: ## Clean build artifacts
	go clean
	rm -rf bin/ coverage.out

build: ## Build binary with version info
	go build ${LDFLAGS} -o bin/rentalot ./cmd/rentalot/

run: ## Run main package
	go run ${LDFLAGS} ./cmd/rentalot/

uninstall: ## Uninstall rentalot
	@./uninstall.sh

SCHEMA_URL ?= https://rentalot.ai/api/v1/openapi.json
API_CONTRACT = cmd/rentalot/testdata/api-contract.json
sync-schema: ## Refresh the API contract the command tests check (SCHEMA_URL=file:///path/openapi.json for a local export)
	@curl -sfL "$(SCHEMA_URL)" | jq -S -f scripts/api-contract.jq > $(API_CONTRACT).tmp
	@test -s $(API_CONTRACT).tmp && mv -f $(API_CONTRACT).tmp $(API_CONTRACT)
	@echo "Wrote $(API_CONTRACT)"

##@ E2E Tests

e2e: ## Run E2E tests against dev (requires .env)
	RENTALOT_E2E_TARGET=dev go test -v -count=1 -tags e2e ./e2e/...

e2e-dev: e2e ## Alias for e2e (dev target)

e2e-prod: ## Run E2E tests against production (requires .env)
	RENTALOT_E2E_TARGET=prod go test -v -count=1 -tags e2e ./e2e/...

##@ Release
prep-release: ## Full release flow (usage: make prep-release VERSION=v0.1.0)
	@./scripts/release.sh $(VERSION)

release: ## Create a release tag and push (usage: make release VERSION=v1.0.0)
	@if [ "$(VERSION)" = "dev" ] || [ -z "$(VERSION)" ]; then \
		echo "Error: VERSION is required (e.g., make release VERSION=v1.0.0)"; \
		exit 1; \
	fi
	git tag -a $(VERSION) -m "Release $(VERSION)"
	git push origin $(VERSION)
	git push gh $(VERSION)

patch: ## Bump patch version and release
	$(eval CURRENT=$(shell git tag --sort=-v:refname | head -1 | sed 's/^v//'))
	$(eval NEXT=v$(shell echo $(CURRENT) | awk -F. '{printf "%d.%d.%d", $$1, $$2, $$3+1}'))
	@echo "Bumping $(CURRENT) -> $(NEXT)"
	$(MAKE) release VERSION=$(NEXT)

minor: ## Bump minor version and release
	$(eval CURRENT=$(shell git tag --sort=-v:refname | head -1 | sed 's/^v//'))
	$(eval NEXT=v$(shell echo $(CURRENT) | awk -F. '{printf "%d.%d.0", $$1, $$2+1}'))
	@echo "Bumping $(CURRENT) -> $(NEXT)"
	$(MAKE) release VERSION=$(NEXT)

major: ## Bump major version and release
	$(eval CURRENT=$(shell git tag --sort=-v:refname | head -1 | sed 's/^v//'))
	$(eval NEXT=v$(shell echo $(CURRENT) | awk -F. '{printf "%d.0.0", $$1+1}'))
	@echo "Bumping $(CURRENT) -> $(NEXT)"
	$(MAKE) release VERSION=$(NEXT)
