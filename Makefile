.PHONY: generate test bench vet lint fmt tidy coverage fuzz

generate:
	go generate ./...

test:
	go test -race -v ./...

bench:
	go test -bench=. -benchmem ./...

vet:
	go vet ./...

fmt:
	gofmt -s -w .

lint: vet
	@test -z "$$(gofmt -l .)" || (echo "Unformatted files:"; gofmt -l .; exit 1)

tidy:
	go mod tidy

coverage:
	go test -coverpkg=./... -coverprofile=coverage.out ./...
	@sh internal/coverage.sh coverage.out

FUZZTIME ?= 5s
FUZZWORKERS ?= 2

fuzz:
	@set -eu; \
	packages=$$(go list ./...); \
	for pkg in $$packages; do \
		tests=$$(go test -list '^Fuzz' "$$pkg"); \
		for target in $$(printf '%s\n' "$$tests" | awk '/^Fuzz[[:alnum:]_]+$$/'); do \
			echo "$$pkg $$target"; \
			go test "$$pkg" -run='^$$' -fuzz="^$$target$$" -fuzztime="$(FUZZTIME)" -parallel="$(FUZZWORKERS)"; \
		done; \
	done
