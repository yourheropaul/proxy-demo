###############################################################################
# Tooling configuration. 
#
# All executable names should be defined as variables so that they can be
# overloaded.
###############################################################################

GO             ?= go
DOCKER_COMPOSE ?= docker compose
DOCKER         ?= docker
GOLANGCI_LINT  ?= golangci-lint
GODOG          ?= godog
ATLAS          ?= atlas
BOBGEN         ?= $(GO) run github.com/stephenafamo/bob/gen/bobgen-psql@v0.38.0

.PHONY: go-toolchain
go-toolchain:
	@which $(GO) >/dev/null 2>&1 || \
		(echo "Golang. Please manually install"; exit 1)

.PHONY: docker-toolchain
docker-toolchain:
	@which $(DOCKER) >/dev/null 2>&1 || \
		(echo "Docker is not vailable. Please manually install"; exit 1)

.PHONY: docker-compose-toolchain
docker-compose-toolchain:
	@which $(DOCKER_COMPOSE) >/dev/null 2>&1 || \
		(echo "Docker Compose is not vailable. Please manually install"; exit 1)

.PHONY: golangci-lint-toolchain 
golangci-lint-toolchain:
	@which $(GOLANGCI_LINT) >/dev/null 2>&1 || \
		(echo "Golangci-lint is not available. Please manually install. See https://golangci-lint.run/usage/install"; exit 1)

.PHONY: process-compose-toolchain
process-compose-toolchain:
	@go install github.com/f1bonacc1/process-compose@latest
