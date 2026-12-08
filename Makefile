.PHONY: generate test bench vet lint fmt tidy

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
