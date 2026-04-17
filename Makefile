.PHONY: all build run test clean

# Build the application
build:
	@echo "Building the Go server..."
	@go build -o bin/server cmd/api/main.go

# Run the application
run:
	@echo "Starting the server..."
	@go run cmd/api/main.go

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Clean build artifacts
clean:
	@echo "Cleaning up..."
	@rm -rf bin/
