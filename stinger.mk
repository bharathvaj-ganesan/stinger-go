# stinger.mk: make targets every stinger-go project shares. Synced from stinger-go
# (`go run ./.stinger sync`): add a project's own targets to its Makefile,
# which includes this file, never here.
#
# A project's Makefile sets, before `include stinger.mk`:
#   APP      the binary name, built from ./cmd/$(APP)          (required)

ifndef APP
$(error set APP (the binary name, built from ./cmd/APP) before including stinger.mk)
endif

# Keep the including Makefile's default goal: stinger.mk's targets must
# not become what a bare `make` runs.
_stinger_default_goal := $(.DEFAULT_GOAL)

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS ?= -s -w -X main.version=$(VERSION)
# pnpm reads web/package.json's packageManager; never let it swap itself. The
# second setting is pnpm 11 and later's: without it, --frozen-lockfile fails
# because the lockfile doesn't list pnpm.
PNPM ?= npm_config_manage_package_manager_versions=false pnpm_config_pm_on_fail=ignore pnpm
STINGER ?= go run ./.stinger

.PHONY: web web-dev go-build go-test go-vet stinger-test \
	stinger-check stinger-sync stinger-resolve stinger-upstream stinger-version

web: ## build the UI into web/dist (embedded by go:embed)
	$(PNPM) --dir web install --frozen-lockfile
	$(PNPM) --dir web build

web-dev: ## run the UI with live reload on :5173 (proxies the API to the Go server)
	$(PNPM) --dir web install
	$(PNPM) --dir web dev

go-build: ## build ./cmd/$(APP) into bin/ with whatever web/dist holds
	CGO_ENABLED=0 go build -ldflags '$(LDFLAGS)' -o bin/$(APP) ./cmd/$(APP)

go-vet:
	go vet ./...
	go vet ./.stinger

go-test: ## Go tests, the sync tool's included
	go test ./...
	go test ./.stinger

stinger-check: ## dry run: what `stinger-sync` would change
	$(STINGER) check

stinger-sync: ## pull stinger-go updates (3-way merge; conflicts get markers)
	$(STINGER) sync

stinger-resolve: ## resolve sync conflicts with an AI coding agent
	$(STINGER) resolve

stinger-upstream: ## send your stinger/ fixes back to stinger-go as a pull request
	$(STINGER) upstream

stinger-version: ## the stinger-go version this project last synced
	@$(STINGER) version

.DEFAULT_GOAL := $(_stinger_default_goal)
