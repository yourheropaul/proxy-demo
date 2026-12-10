INCLUDED_BY_ROOT_MAKEFILE := true
PROJECT_NAME := demo-chat
GO_MODULE_NAME ?= $(shell go list -m)

include help.mk
include toolchain.mk
include projects/demo-chat/docker-compose.mk

#######################################################################
## Chat API
#######################################################################

CHAT_MAIN_PACKAGE  ?= $(GO_MODULE_NAME)/projects/demo-chat/chat-api/cmd
CHAT_BINARY        ?= yhp-chat
CHAT_IMAGE         ?= yhp-chat

.PHONY: chat-build # Compile $(CHAT_BINARY)
chat-build:
	$(GO) build -o $(CHAT_BINARY) $(CHAT_MAIN_PACKAGE)

.PHONY: chat-build-docker # Build docker image $(CHAT_IMAGE)
chat-build-docker:
	$(DOCKER) build -t $(CHAT_IMAGE) -f projects/demo/chat-api/Dockerfile .
