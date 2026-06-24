.PHONY: all dev build run test tidy lint clean vet migrate seed help

# Default target
all: dev

# Run the server in development mode (with go run)
dev:
	go run cmd/server/main.go

# Build the binary
build:
	go build -o server cmd/server/main.go

# Run the built binary
run: build
	./server

# Download and verify dependencies
tidy:
	go mod tidy
	go mod verify

# Run tests
test:
	go test ./...

# Run vet
vet:
	go vet ./...

# Build and run with auto-restart (requires air: go install github.com/air-verse/air@latest)
air:
	air

# Clean build artifacts
clean:
	rm -f server

# Format code
fmt:
	gofmt -w .

# Full check (tidy, vet, build)
check: tidy vet build

# Show help
help:
	@echo "Available targets:"
	@echo "  make dev     - Run the server in development mode (go run)"
	@echo "  make build   - Build the binary"
	@echo "  make run     - Build and run the binary"
	@echo "  make tidy    - Download and verify dependencies"
	@echo "  make test    - Run all tests"
	@echo "  make vet     - Run go vet for static analysis"
	@echo "  make clean   - Remove build artifacts"
	@echo "  make fmt     - Format Go code"
	@echo "  make check   - Full check (tidy, vet, build)"
	@echo "  make air     - Run with auto-restart (requires air)"
	@echo "  make help    - Show this help message"
