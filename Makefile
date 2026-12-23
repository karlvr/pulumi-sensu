# Builds the provider and generates its schema and SDKs. The version comes from the latest git tag, such as v0.1.0.
VERSION ?= $(shell git describe --tags --match 'v*' 2>/dev/null | sed 's/^v//' || echo 0.0.1-dev)
LDFLAGS := -X github.com/karlvr/pulumi-sensu/provider.Version=$(VERSION)
PROVIDER := ./bin/pulumi-resource-sensu
LANGUAGES := nodejs python go dotnet

.PHONY: build
build:
	go build -ldflags "$(LDFLAGS)" -o $(PROVIDER) ./cmd/pulumi-resource-sensu

.PHONY: schema
schema: build
	pulumi package get-schema $(PROVIDER) > schema.json

# Generates the SDKs from the provider. The Go SDK is committed, so that Go programs can import it.
.PHONY: sdks
sdks: build
	rm -rf $(addprefix sdk/,$(LANGUAGES))
	for language in $(LANGUAGES); do \
		pulumi package gen-sdk $(PROVIDER) --language $$language --out sdk || exit 1; \
	done

# Installs the provider in $GOPATH/bin, where Pulumi finds it for local development
.PHONY: install
install:
	go install -ldflags "$(LDFLAGS)" ./cmd/pulumi-resource-sensu

.PHONY: test
test:
	go test ./...

# Runs the end-to-end test against a temporary Sensu backend in Docker
.PHONY: e2e
e2e: build
	./tests/e2e.sh

.PHONY: lint
lint:
	gofmt -l . | grep . && exit 1 || true
	go vet ./...

.PHONY: clean
clean:
	rm -rf bin dist
