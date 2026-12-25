GO ?= go

.PHONY: coverage coverage-html coverage-func test vet fmt fmt-check check clean

COVERAGE_DIR := coverage
COVERAGE_FILE := $(COVERAGE_DIR)/coverage.out

coverage:
	mkdir -p $(COVERAGE_DIR)
	$(GO) test -coverprofile=$(COVERAGE_FILE) ./...

coverage-html: coverage
	$(GO) tool cover -html=$(COVERAGE_FILE)

coverage-func: coverage
	$(GO) tool cover -func=$(COVERAGE_FILE)

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	gofmt -w .

fmt-check:
	@set -e; \
	unformatted="$$(gofmt -l .)"; \
	if [ -n "$$unformatted" ]; then \
		printf 'Go files need formatting. Run make fmt:\n%s\n' "$$unformatted" >&2; \
		exit 1; \
	fi

check: fmt-check vet test

clean:
	rm -rf $(COVERAGE_DIR)
