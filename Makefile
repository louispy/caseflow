.PHONY: run test lint check

run:
	go run ./cmd/caseflow

test:
	go test ./...

lint:
	@unformatted="$$(gofmt -l .)"; if [ -n "$$unformatted" ]; then echo "Not gofmt-ed:"; echo "$$unformatted"; exit 1; fi
	go vet ./...

check: lint test
