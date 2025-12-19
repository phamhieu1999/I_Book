#!/bin/bash

# Complete Seed Script for Bookstore Database
# This script seeds both PostgreSQL and MongoDB with sample data

set -e

echo "🌱 Starting database seeding..."

# Load environment variables
if [ -f .env ]; then
    export $(cat .env | grep -v '^#' | xargs)
fi

POSTGRES_DSN="${POSTGRES_DSN:-postgres://postgres:postgres@localhost:5433/bookstore?sslmode=disable}"
MONGO_URI="${MONGO_URI:-mongodb://localhost:27017}"
MONGO_DB="${MONGO_DB:-bookstore}"

echo ""
echo "📊 Seeding PostgreSQL..."
echo "DSN: $POSTGRES_DSN"

# Extract connection details from DSN
# Simple parsing (for postgres://user:pass@host:port/db format)
if [[ $POSTGRES_DSN =~ postgres://([^:]+):([^@]+)@([^:]+):([^/]+)/(.+) ]]; then
    PGUSER="${BASH_REMATCH[1]}"
    PGPASSWORD="${BASH_REMATCH[2]}"
    PGHOST="${BASH_REMATCH[3]}"
    PGPORT="${BASH_REMATCH[4]}"
    PGDATABASE="${BASH_REMATCH[5]%%\?*}"  # Remove query params
else
    echo "❌ Invalid POSTGRES_DSN format"
    exit 1
fi

export PGPASSWORD

# Run PostgreSQL seed
if [ -f "db/seed_complete.sql" ]; then
    psql -h "$PGHOST" -p "$PGPORT" -U "$PGUSER" -d "$PGDATABASE" -f db/seed_complete.sql
    echo "✅ PostgreSQL seeded successfully"
else
    echo "❌ db/seed_complete.sql not found"
    exit 1
fi

echo ""
echo "📊 Seeding MongoDB..."
echo "URI: $MONGO_URI"
echo "Database: $MONGO_DB"

# Run MongoDB seed
if [ -f "mongo_seed_complete.js" ]; then
    mongosh "$MONGO_URI/$MONGO_DB" mongo_seed_complete.js
    echo "✅ MongoDB seeded successfully"
else
    echo "❌ mongo_seed_complete.js not found"
    exit 1
fi

echo ""
echo "🎉 All databases seeded successfully!"
echo ""
echo "📊 Summary:"
echo "  PostgreSQL:"
echo "    • Users: 6 (1 admin, 5 users)"
echo "    • Books: 30"
echo "    • Coupons: 8"
echo "    • Orders: 5"
echo "    • Payments: 5"
echo "    • Wishlists: 10"
echo "    • Cart items: 5"
echo ""
echo "  MongoDB:"
echo "    • Book details: 15"
echo "    • Reviews: 12"
echo ""
echo "💡 Default password for all users: Password123!"

