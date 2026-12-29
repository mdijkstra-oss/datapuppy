.PHONY: build test lint check bench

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
