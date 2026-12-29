.PHONY: build test lint check bench site

build:
	go build ./...

test:
	go test ./...

lint:
	golangci-lint run ./...

check: build lint test

# Speed and memory with a big log. For a log of your own: make bench LOG=path
LOG ?= .bench/logs
bench: $(LOG)
	BENCH_LOG='$(abspath $(LOG))' go test ./cmd/datapuppy -run '^$$' -bench . -count 3 -timeout 1h

.bench/logs: docs/demo_logs.py Makefile
	rm -rf $@
	python3 docs/demo_logs.py $@ --lines 50000 --time 2026-01-01T12:00:00+00:00

# The website, with datapuppy itself in it. To see it: make site && python3 -m http.server -d dist/site
site:
	rm -rf dist/site
	mkdir -p dist
	cp -R site dist/site
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" dist/site/
	GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o dist/site/datapuppy.wasm ./cmd/web
