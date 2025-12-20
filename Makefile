.PHONY: all build test lint fmt vet tidy smoke smoke-azure

BIN ?= bin/evault
FIXTURES_ROOT ?= ./tests/fixtures

all: test

build:
	go build -o $(BIN) ./src/cli

test:
	go test ./...

lint:
	go vet ./...

fmt:
	gofmt -w ./src ./tests

vet: lint

tidy:
	go mod tidy

smoke: build
	$(BIN) scan --root $(FIXTURES_ROOT) --output json >/tmp/evault-scan.json
	$(BIN) apply --root $(FIXTURES_ROOT) --dry-run --output-json >/tmp/evault-apply.json
	$(BIN) vaults --provider auto
	$(BIN) map --provider auto --vault example-vault --query API_KEY --threshold 0.5 --output-json >/tmp/evault-map.json
	$(BIN) sync --provider auto --vault example-vault --secret API_KEY --output-json

smoke-azure: build
	@test -n "$(AZURE_SUBSCRIPTION_ID)" || (echo "AZURE_SUBSCRIPTION_ID required" && exit 1)
	@test -n "$(EVAULT_SMOKE_AZURE_VAULT)" || (echo "EVAULT_SMOKE_AZURE_VAULT required" && exit 1)
	$(BIN) vaults --provider azure --subscription-id "$(AZURE_SUBSCRIPTION_ID)"
	$(BIN) map --provider azure --subscription-id "$(AZURE_SUBSCRIPTION_ID)" --vault "$(EVAULT_SMOKE_AZURE_VAULT)" --query API_KEY --threshold 0.5 --output-json
	$(BIN) sync --provider azure --subscription-id "$(AZURE_SUBSCRIPTION_ID)" --vault "$(EVAULT_SMOKE_AZURE_VAULT)" --secret API_KEY --output-json
