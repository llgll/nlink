#!/bin/bash

# Health check script for nlink-server
set -e

echo "Checking health of nlink-server..."

# Check if container is running
if ! docker ps | grep -q nlink-server; then
    echo "ERROR: nlink-server container is not running"
    exit 1
fi

# Check UDP port 8080
if nc -z -u localhost 8080 2>/dev/null; then
    echo "SUCCESS: nlink-server is listening on UDP port 8080"
else
    echo "WARNING: nlink-server may not be listening on UDP port 8080"
    exit 1
fi

# Check MySQL container
if ! docker ps | grep -q nlink-mysql; then
    echo "ERROR: nlink-mysql container is not running"
    exit 1
fi

echo "All services appear healthy"
