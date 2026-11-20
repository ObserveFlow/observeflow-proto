# Tool versions are pinned so generated code is the same on every machine.
BUF_VERSION           := v1.75.0
PROTOC_GEN_GO_VERSION := v1.36.12
CONNECT_VERSION       := v2.0.2

GO  ?= go
BIN := $(CURDIR)/bin

export PATH := $(BIN):$(PATH)

.PHONY: tools generate lint breaking clean

## tools: install buf and the protobuf code generators into ./bin
tools:
	GOBIN=$(BIN) $(GO) install github.com/bufbuild/buf/cmd/buf@$(BUF_VERSION)
	GOBIN=$(BIN) $(GO) install google.golang.org/protobuf/cmd/protoc-gen-go@$(PROTOC_GEN_GO_VERSION)
	GOBIN=$(BIN) $(GO) install connectrpc.com/connect/v2/cmd/protoc-gen-connect-go@$(CONNECT_VERSION)

## generate: regenerate Go code from the .proto files
generate:
	buf generate

## lint: lint the .proto files and vet the generated code
lint:
	buf lint
	$(GO) vet ./...

## breaking: check for breaking changes against main
breaking:
	buf breaking --against '.git#branch=main'

clean:
	rm -rf $(BIN)
