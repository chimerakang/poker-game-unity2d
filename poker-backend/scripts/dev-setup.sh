#!/bin/bash

# Development environment setup script

set -e

echo "🔧 Setting up Poker Backend Development Environment..."

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "❌ Docker is not installed. Please install Docker first."
    exit 1
fi

if ! docker compose version &> /dev/null; then
    echo "❌ Docker Compose is not available. Please install Docker Compose first."
    exit 1
fi

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21+ first."
    exit 1
fi

# Check Go version
GO_VERSION=$(go version | cut -d' ' -f3 | sed 's/go//')
echo "📋 Go version: $GO_VERSION"

# Create .env if it doesn't exist
if [ ! -f .env ]; then
    echo "📝 Creating .env file..."
    cp .env.example .env
    echo "✅ .env file created. Please review and update the configuration."
fi

# Start infrastructure services
echo "🐳 Starting infrastructure services..."
cd docker
docker compose -f docker-compose.dev.yml up -d postgres redis adminer

# Wait for services to be ready
echo "⏳ Waiting for services to be ready..."
sleep 10

# Check if PostgreSQL is ready
echo "🔍 Checking PostgreSQL connection..."
docker compose -f docker-compose.dev.yml exec -T postgres pg_isready -U poker -d poker_game

# Check if Redis is ready
echo "🔍 Checking Redis connection..."
docker compose -f docker-compose.dev.yml exec -T redis redis-cli -a redis123 ping

cd ..

# Initialize Go modules
echo "📦 Downloading Go modules..."
go mod tidy
go mod download

# Run database migrations (if we had migration tool)
echo "🗄️  Database migrations..."
echo "ℹ️  Manual migration required. Please run the SQL files in migrations/ directory."

echo "✅ Development environment setup complete!"
echo ""
echo "🌐 Services available at:"
echo "  - PostgreSQL: localhost:5432"
echo "  - Redis: localhost:6379"
echo "  - Adminer (DB GUI): http://localhost:8090"
echo ""
echo "🚀 To start development:"
echo "  1. Review and update .env file"
echo "  2. Run database migrations manually"
echo "  3. Use './scripts/build.sh' to build services"
echo "  4. Start individual services or use docker-compose"