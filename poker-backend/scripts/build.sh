#!/bin/bash

# Build script for poker backend services

set -e

echo "🚀 Building Poker Backend Services..."

# Create bin directory if it doesn't exist
mkdir -p bin

# Build all services
echo "📦 Building auth-service..."
go build -o bin/auth-service ./cmd/auth-service

echo "📦 Building user-service..."
go build -o bin/user-service ./cmd/user-service

echo "📦 Building game-service..."
go build -o bin/game-service ./cmd/game-service

echo "📦 Building table-service..."
go build -o bin/table-service ./cmd/table-service

echo "📦 Building api-gateway..."
go build -o bin/api-gateway ./cmd/api-gateway

echo "✅ All services built successfully!"

# Make all binaries executable
chmod +x bin/*

echo "🎯 Binaries are ready in the bin/ directory"