.PHONY: build run test clean migrate docker-build docker-run

# Build the application
build:
	go build -o bin/portfolio-api cmd/main.go

# Run the application
run:
	go run cmd/main.go

# Run tests
test:
	go test ./...

# Run tests with coverage
test-coverage:
	go test -cover ./...

# Clean build artifacts
clean:
	rm -rf bin/

# Run database migrations
migrate:
	go run cmd/migrate/main.go

# Build Docker image
docker-build:
	docker build -t portfolio-api .

# Run with Docker Compose
docker-run:
	docker-compose up --build

# Stop Docker Compose
docker-stop:
	docker-compose down

# Install dependencies
deps:
	go mod download

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Generate API documentation
docs:
	swag init -g cmd/main.go

# Create admin user (example)
create-admin:
	@echo "Creating admin user..."
	@echo '{"username":"admin","email":"admin@example.com","password":"admin123"}' | curl -X POST http://localhost:8080/api/auth/register -H "Content-Type: application/json" -d @-

# Health check
health:
	curl http://localhost:8080/health 