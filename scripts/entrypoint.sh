#!/bin/sh
set -e

echo "Running migrations..."
goose -dir /app/migrations postgres "$POSTGRES_DSN" up

echo "Starting api..."
/app/api