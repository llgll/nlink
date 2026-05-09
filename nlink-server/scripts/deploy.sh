#!/bin/bash

# Deploy script for nlink-server using Docker Compose
set -e

echo "Deploying nlink-server with Docker Compose..."

# Change to the docker directory
cd "$(dirname "$0")/../docker"

# Check if .env file exists
if [ ! -f .env ]; then
    echo "Error: .env file not found in docker directory"
    echo "Please create .env file with DB_PASSWORD and MYSQL_ROOT_PASSWORD"
    exit 1
fi

# Build and start services
docker-compose up -d --build

echo "Deployment complete"
echo "Services running:"
docker-compose ps
