BINARY := bin/gorobocop

.PHONY: fmt vet test build lint verify clean

fmt:
	@unformatted=$$(gofmt -l .); \
	if [ -n "$$unformatted" ]; then \
		echo "Unformatted Go files:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

vet:
	go vet ./...

test:
	go test -race -cover ./...

build:
	go build -o $(BINARY) ./cmd/gorobocop

lint:
	go run ./cmd/gorobocop ./...

verify: fmt vet test build lint

clean:
	rm -rf bin coverage.out
