BINARY := isitup
VERSION ?= dev

.PHONY: build test vet fmt fmt-check lint run clean

build:
	go build -ldflags "-X main.version=$(VERSION)" -o bin/$(BINARY) ./cmd/isitup

test:
	go test ./... -v

vet:
	go vet ./...

fmt:
	gofmt -w .

fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "gofmt found unformatted files:"; gofmt -l .; exit 1)

lint: fmt-check vet test

run: build
	./bin/$(BINARY) $(ARGS)

clean:
	rm -rf bin/ dist/
