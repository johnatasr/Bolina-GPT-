#!/bin/bash

echo "🎀 Bolina Chat - Local Development Setup"
echo "========================================"
echo ""

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "⚠️  Docker not found! Installing Docker..."
    echo ""
    echo "Please install Docker first:"
    echo "  Ubuntu/Debian: curl -fsSL https://get.docker.com | sh"
    echo "  Mac: brew install --cask docker"
    echo "  Or visit: https://docs.docker.com/get-docker/"
    echo ""
    exit 1
fi

# Check if docker-compose is available
if ! command -v docker-compose &> /dev/null && ! docker compose version &> /dev/null; then
    echo "⚠️  docker-compose not found!"
    echo "Please install docker-compose:"
    echo "  https://docs.docker.com/compose/install/"
    exit 1
fi

# Start PostgreSQL
echo "🐳 Starting PostgreSQL..."
docker-compose up -d postgres

# Wait for PostgreSQL to be ready
echo "⏳ Waiting for PostgreSQL to be ready..."
sleep 5

# Check if PostgreSQL is healthy
if docker-compose ps | grep -q "healthy"; then
    echo "✅ PostgreSQL is ready!"
else
    echo "⚠️  PostgreSQL may not be fully ready. Waiting a bit more..."
    sleep 5
fi

echo ""
echo "🔧 Building application..."
make build

echo ""
echo "🚀 Starting Bolina Chat..."
echo "🌐 Visit http://localhost:8080"
echo ""
echo "💡 Tips:"
echo "  - Press Ctrl+C to stop the server"
echo "  - Set OPENAI_API_KEY or OPENROUTER_API_KEY for better responses"
echo "  - Use 'make stop' to stop everything"
echo ""

./bolina-chat
