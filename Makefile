# sntool — build, test, install. Pure Go; no system libraries required.

GO ?= go
BIN := sntool

.PHONY: build test test-samples vet install clean

build:
	$(GO) build ./...

# Unit tests only (no external samples or tools needed).
test:
	$(GO) test ./...

# Full cross-checks: metadata vs `supernote-tool`, SVG raster vs `rsvg-convert`.
# Set SAMPLES to a directory of .note files.
test-samples:
	SNTOOL_SAMPLES=$(SAMPLES) $(GO) test ./...

vet:
	$(GO) vet ./...

install:
	$(GO) install ./cmd/$(BIN)

clean:
	$(GO) clean
