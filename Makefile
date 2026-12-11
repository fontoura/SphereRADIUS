BIN_DIR := bin
CMDS := spherad-controlplane spherad-dataplane spherad spherad-testclient

GO ?= go
GOLANGCI_LINT ?= golangci-lint

.PHONY: all build test lint fmt vet tidy clean $(CMDS)

all: build

build: $(CMDS)

spherad-controlplane:
	$(GO) build -o $(BIN_DIR)/spherad-controlplane ./cmd/spherad-controlplane

spherad-dataplane:
	$(GO) build -o $(BIN_DIR)/spherad-dataplane ./cmd/spherad-dataplane

spherad:
	$(GO) build -o $(BIN_DIR)/spherad ./cmd/spherad-cli

spherad-testclient:
	$(GO) build -o $(BIN_DIR)/spherad-testclient ./cmd/spherad-testclient

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	$(GO) fmt ./...

lint:
	$(GOLANGCI_LINT) run

tidy:
	$(GO) mod tidy

clean:
	rm -rf $(BIN_DIR)
