.PHONY: build clean install test help

# Build both binaries
build:
	@echo "Building vlt_go..."
	go build -o vlt_go.exe ./cmd/vlt_go
	@echo "Building vlt_daemon_go..."
	go build -o vlt_daemon_go.exe ./cmd/vlt_daemon_go
	@echo "Build complete!"

# Install binaries to GOPATH/bin
install:
	@echo "Installing vlt_go..."
	go install ./cmd/vlt_go
	@echo "Installing vlt_daemon_go..."
	go install ./cmd/vlt_daemon_go
	@echo "Installation complete!"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	del /Q vlt_go.exe vlt_daemon_go.exe 2>nul || echo "No binaries to clean"
	@echo "Clean complete!"

# Run tests
test:
	go test ./...

# Show help
help:
	@echo "Available targets:"
	@echo "  build    - Build both binaries"
	@echo "  install  - Install binaries to GOPATH/bin"
	@echo "  clean    - Remove build artifacts"
	@echo "  test     - Run tests"
	@echo "  help     - Show this help message"
