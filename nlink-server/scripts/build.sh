#!/bin/bash

# Build script for nlink-server
set -e

echo "Building nlink-server..."

# Change to the project root directory
cd "$(dirname "$0")/.."

# Build the Go binary
CGO_ENABLED=0 GOOS=linux go build -o bin/nlink-server ./cmd/server

echo "Build complete: bin/nlink-server"
