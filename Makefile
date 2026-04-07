.PHONY: test lint fmt vet build clean tidy

## test: Run all tests
test:
	go test -race -coverprofile=coverage.out ./...

## test-verbose: Run tests with verbose output
test-verbose:
	go test -race -v -coverprofile=coverage.out ./...

## cover: Show test coverage in browser
cover: test
	go tool cover -html=coverage.out

## lint: Run golangci-lint
lint:
	golangci-lint run ./...

## fmt: Format code
fmt:
	gofmt -s -w .
	goimports -w .

## vet: Run go vet
vet:
	go vet ./...

## tidy: Tidy and verify dependencies
tidy:
	go mod tidy
	go mod verify

## build: Verify the package builds
build:
	go build ./...

## clean: Remove generated files
clean:
	rm -f coverage.out

## check: Run all checks (fmt, vet, lint, test)
check: fmt vet lint test

## help: Show this help
help:
	@echo "Available targets:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'
