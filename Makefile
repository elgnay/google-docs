.PHONY: all build clean install help gdocs xlsx test

# Default target
all: build

# Build both tools
build: gdocs xlsx

# Build gdocs tool
gdocs:
	@echo "Building gdocs..."
	@go build -o bin/gdocs ./cmd/gdocs

# Build xlsx tool
xlsx:
	@echo "Building xlsx..."
	@go build -o bin/xlsx ./cmd/xlsx

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@rm -f gdocs xlsx
	@echo "Clean complete"

# Install both tools to GOPATH/bin
install:
	@echo "Installing gdocs..."
	@go install ./cmd/gdocs
	@echo "Installing xlsx..."
	@go install ./cmd/xlsx
	@echo "Installation complete"

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies ready"

# Run tests
test:
	@echo "Running tests..."
	@go test ./...

# Display help
help:
	@echo "Available targets:"
	@echo "  make build    - Build both tools (default)"
	@echo "  make gdocs    - Build only gdocs tool"
	@echo "  make xlsx     - Build only xlsx tool"
	@echo "  make clean    - Remove build artifacts"
	@echo "  make install  - Install both tools to GOPATH/bin"
	@echo "  make deps     - Download and tidy dependencies"
	@echo "  make test     - Run tests"
	@echo "  make help     - Show this help message"
