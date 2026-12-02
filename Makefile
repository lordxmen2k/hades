GO ?= go
BIN := bin
PKGS := ./...

.PHONY: all build test vet fmt fmt-check tidy clean run-scan

all: fmt-check vet test build

build:
	@mkdir -p $(BIN)
	$(GO) build -trimpath -o $(BIN)/hades ./cmd/hades
	$(GO) build -trimpath -o $(BIN)/hades-scan ./cmd/hades-scan
	$(GO) build -trimpath -o $(BIN)/hades-id ./cmd/hades-id

test:
	$(GO) test -race $(PKGS)

vet:
	$(GO) vet $(PKGS)

fmt:
	gofmt -w .

fmt-check:
	@out="$$(gofmt -l . )"; 	if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

tidy:
	$(GO) mod tidy

clean:
	rm -rf $(BIN)
