.PHONY: build test lint check check-tests-unchanged

build:
	go build ./...

test:
	go test ./...

lint:
	golangci-lint run ./...

check: build lint test

# Fails if a test or its data changed since TEST_BASELINE, a commit.
check-tests-unchanged:
	@test -n "$(TEST_BASELINE)" || { echo "set TEST_BASELINE=<commit>"; exit 1; }
	git diff --exit-code --stat $(TEST_BASELINE) -- '*_test.go' '*/testdata/*'
	@test -z "$$(git ls-files --others --exclude-standard -- '*_test.go' '*/testdata/*')" || { echo "new test files"; exit 1; }
