GO ?= go

.PHONY: test vet fmt fmt-check check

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
