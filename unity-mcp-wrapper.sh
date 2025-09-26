#!/bin/bash

# Unity MCP Server Wrapper Script
# This script starts the Unity MCP server for Claude Code integration

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SERVER_DIR="$SCRIPT_DIR/unity-mcp/TestProjects/UnityMCPTests/Assets/UnityMcpBridge/UnityMcpServer~/src"

# Check if the server directory exists
if [ ! -d "$SERVER_DIR" ]; then
    echo "Error: Unity MCP server directory not found at $SERVER_DIR" >&2
    exit 1
fi

# Check if virtual environment exists
if [ ! -d "$SERVER_DIR/.venv" ]; then
    echo "Error: Python virtual environment not found at $SERVER_DIR/.venv" >&2
    exit 1
fi

# Change to server directory and activate virtual environment
cd "$SERVER_DIR"
source .venv/bin/activate

# Start the Unity MCP server
exec python server.py