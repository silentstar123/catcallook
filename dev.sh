#!/bin/bash

echo "Starting CatCal Looking Development Server..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "Error: Go is not installed. Please install Go first."
    exit 1
fi

# Check if PostgreSQL is installed
if ! command -v psql &> /dev/null; then
    echo "Error: PostgreSQL is not installed. Please install PostgreSQL first."
    echo "macOS: brew install postgresql"
    echo "Ubuntu: sudo apt-get install postgresql postgresql-contrib"
    exit 1
fi

# Install dependencies
echo "Installing dependencies..."
go mod tidy

# Run database migration
echo "Running database migration..."
psql -h localhost -U catcal -d catcal -f init_live_tables.sql 2>/dev/null || echo "Migration completed or database already initialized"

# Start the server
echo "Starting server..."
go run main.go
