include help.mk
include toolchain.mk

GO_MODULE_NAME ?= $(shell go list -m)
GIT_TAG        ?= $(shell git describe --tags --always)
NOW            ?= $(shell date)
GO_VERSION     ?= $(shell go version)
DIST_DIR       ?= dist/
PWD            ?= $(shell pwd)

#######################################################################
## Build information
#######################################################################

VERSION_FILE := stdlib/version/current.go 

.PHONY: clean-version-file
clean-version-file:
	-@rm $(VERSION_FILE) 2>/dev/null || true

$(VERSION_FILE):
	@printf 'package version\n\nconst (\nTag = "%s"\nBuildDate = "%s"\nCompiler = "%s"\n)' "$(GIT_TAG)" "$(NOW)" "$(GO_VERSION)" > $(VERSION_FILE)
	@gofmt -s -w $(VERSION_FILE)

.PHONY: install # Install tools and required setup
install: go-toolchain
	@go install $(GO_MODULE_NAME)/cmd/yhp
	@go install $(GO_MODULE_NAME)/cmd/keygen

.PHONY: test # Test all code
test: go-toolchain $(VERSION_FILE)
	$(GO) test -short ./...

.PHONY: e2e # Run E2E tests
e2e: go-toolchain $(VERSION_FILE)
	$(GO) run cmd/e2e/*.go

ifdef logs
  E2E_FLAGS=-logs
else
  E2E_FLAGS=
endif 

.PHONY: lint # Run all code linters
lint: lint-go 

.PHONY: lint-go # Run Go code linter
lint-go: golangci-lint-toolchain
	@$(GOLANGCI_LINT) run

#######################################################################
## Proxy
#######################################################################

PROXY_MAIN_PACKAGE ?= $(GO_MODULE_NAME)/cmd/proxy
PROXY_BINARY       ?= yhp-proxy-$(GIT_TAG)
PROXY_BINARY_PATH  ?= $(DIST_DIR)$(PROXY_BINARY)
PROXY_IMAGE        ?= yhp-proxy:$(GIT_TAG)
PROXY_REPO         ?= https://yhp.services/

.PHONY: proxy-build # Compile $(PROXY_BINARY)
proxy-build: clean-version-file $(VERSION_FILE)
	CGO_ENABLED=0 VERSION=$(GIT_TAG) $(GO) build -o $(PROXY_BINARY_PATH) -a -ldflags '-extldflags "-static"' $(PROXY_MAIN_PACKAGE)

.PHONY: proxy-build-docker # Build docker image $(PROXY_IMAGE)
proxy-build-docker:
	$(DOCKER) build -t $(PROXY_IMAGE) -f services/proxy/Dockerfile .

.PHONY: proxy-release # Build and release proxy binaries
proxy-release: proxy-build
	go run cmd/make-release-json/main.go -binaries "linux/amd64=/bin/$(PROXY_BINARY)-linux_amd64" -url $(PROXY_REPO) > dist/proxy-$(GIT_TAG).json
	scp dist/proxy-$(GIT_TAG).json yhp-bootstrap:~/public/proxy.json
	scp $(PROXY_BINARY_PATH) yhp-bootstrap:~/public/bin/$(PROXY_BINARY)-linux_amd64

#######################################################################
## Docs
#######################################################################

.PHONY: deploy-docs # Build and release docs site
deploy-docs:
	go run cmd/make-download-snippet/main.go > docs/partials/most-recent-version.partial
	zensical build -c
	scp -prq dist/site/. yhp-bootstrap:~/private

.PHONY: deploy-docs-tryitout # Build and release docs tryitout server
deploy-docs-tryitout:
	CGO_ENABLED=0 go build -o dist/tryitout-$(GIT_TAG) -a -ldflags '-extldflags "-static"' $(GO_MODULE_NAME)/projects/docs/cmd/tryitout
	scp -prq dist/tryitout-$(GIT_TAG) yhp-bootstrap:~/bin

#######################################################################
## Demo
#######################################################################

.PHONY: demo # Run a demo server on port 8000
demo: install $(VERSION_FILE) process-compose-toolchain
	@yhp -p docs starti
