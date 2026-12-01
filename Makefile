# Tracemine build targets. The Go side needs only the standard library; the
# web interface needs Node and the TypeScript compiler.

GO      ?= go
BIN_DIR ?= bin
EVENTS  ?= 5000000

.PHONY: all build test vet fmt fmt-check check web conformance conformance-verbose \
        conformance-json bench gen serve clean

all: check

build:
	$(GO) build -o $(BIN_DIR)/tracemine ./cmd/tracemine
	$(GO) build -o $(BIN_DIR)/tmgen ./cmd/tmgen
	$(GO) build -o $(BIN_DIR)/conformance ./cmd/conformance
	$(GO) build -o $(BIN_DIR)/tmbench ./cmd/tmbench

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	gofmt -w cmd internal

fmt-check:
	@out=$$(gofmt -l cmd internal); if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

check: fmt-check vet test

web:
	cd web && npm install --no-audit --no-fund && npm run build

# Suites report pass/total. Failures are expected until the engine is done.
conformance:
	$(GO) run ./cmd/conformance

conformance-verbose:
	$(GO) run ./cmd/conformance -v

conformance-json:
	$(GO) run ./cmd/conformance -json

bench:
	$(GO) run ./cmd/tmbench -events $(EVENTS)

gen:
	$(GO) run ./cmd/tmgen -cases 10000 -out demo.csv -print-tree

serve: web
	$(GO) run ./cmd/tracemine -demo 20000

clean:
	rm -rf $(BIN_DIR) web/dist demo.csv
