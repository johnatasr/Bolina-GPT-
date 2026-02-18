.PHONY: help build run dev stop clean deps docker-up docker-down

help:
	@echo "Bolina Chat - Makefile Commands"
	@echo "================================"
	@echo "make deps        - Install Go dependencies"
	@echo "make build       - Build the application binary"
	@echo "make docker-up   - Start PostgreSQL with Docker Compose"
	@echo "make docker-down - Stop PostgreSQL"
	@echo "make run         - Start the application (requires database)"
	@echo "make dev         - Start database and run application"
	@echo "make stop        - Stop the application and database"
	@echo "make clean       - Clean build artifacts and Docker volumes"

deps:
	@echo "📦 Installing dependencies..."
	go mod download
	go mod tidy

build: deps
	@echo "🔨 Building Bolina Chat..."
	go build -o bolina-chat ./cmd/server
	@echo "✅ Build complete! Binary: ./bolina-chat"

docker-up:
	@echo "🐳 Starting PostgreSQL..."
	docker-compose up -d postgres
	@echo "⏳ Waiting for PostgreSQL to be ready..."
	@sleep 5
	@echo "✅ PostgreSQL is ready!"

docker-down:
	@echo "🛑 Stopping Docker services..."
	docker-compose down

run: build
	@echo "🚀 Starting Bolina Chat..."
	@echo "🌐 Visit http://localhost:8080"
	@echo ""
	@echo "⚙️  Configuration:"
	@echo "   - Set OPENAI_API_KEY or OPENROUTER_API_KEY for LLM integration"
	@echo "   - Set LLM_BASE_URL to use custom API endpoint"
	@echo "   - Set LLM_MODEL to use specific model (default: gpt-3.5-turbo)"
	@echo ""
	./bolina-chat

dev: docker-up
	@echo "🔧 Starting in development mode..."
	@sleep 2
	@make run

stop:
	@echo "🛑 Stopping application..."
	@pkill -f bolina-chat || true
	@make docker-down

clean: stop
	@echo "🧹 Cleaning up..."
	@rm -f bolina-chat
	@docker-compose down -v
	@echo "✅ Clean complete!"

.DEFAULT_GOAL := help
