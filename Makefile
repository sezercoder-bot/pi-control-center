.PHONY: all test test-go test-py test-js build build-arm64 check-ts clean

GO ?= go
PYTHON ?= python3
NODE ?= node
NPX ?= npx

all: test

test: test-go test-py test-js

test-go:
	$(GO) test -v ./...

test-py:
	$(PYTHON) -m unittest -v

test-js:
	$(NODE) --test test-panel.mjs

build:
	$(GO) build -o pi-panel .

build-arm64:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 $(GO) build -o pi-panel-arm64 .

check-ts:
	$(NPX) --package typescript@5.8.3 tsc app.ts --strict --target es2020 --noEmit

clean:
	rm -f pi-panel pi-panel-arm64
