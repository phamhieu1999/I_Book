#!/bin/bash

# Migration script for Bookstore API
# This script runs all database migrations in order

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Database connection (can be overridden by environment variables)
DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5433}"
DB_NAME="${DB_NAME:-bookstore}"
DB_USER="${DB_USER:-postgres}"
DB_PASSWORD="${DB_PASSWORD:-postgres}"

PGPASSWORD=$DB_PASSWORD

echo -e "${GREEN}Starting database migrations...${NC}"

# Check if psql is available
if ! command -v psql &> /dev/null; then
    echo -e "${RED}Error: psql is not installed. Please install PostgreSQL client.${NC}"
    exit 1
fi

# Test database connection
echo -e "${YELLOW}Testing database connection...${NC}"
CONNECTION_OUTPUT=$(PGPASSWORD=$DB_PASSWORD psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -c "SELECT 1;" 2>&1)
CONNECTION_EXIT_CODE=$?
if [ $CONNECTION_EXIT_CODE -ne 0 ]; then
    echo -e "${RED}Error: Cannot connect to database. Please check your connection settings.${NC}"
    echo -e "${RED}Connection details: host=$DB_HOST port=$DB_PORT user=$DB_USER database=$DB_NAME${NC}"
    echo -e "${RED}Error output: $CONNECTION_OUTPUT${NC}"
    exit 1
fi

echo -e "${GREEN}Database connection successful!${NC}"

# Run schema.sql (base schema)
echo -e "${YELLOW}Running base schema...${NC}"
PGPASSWORD=$DB_PASSWORD psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -f db/schema.sql
echo -e "${GREEN}✓ Base schema applied${NC}"

# Run migrations in order
MIGRATIONS_DIR="db/migrations"
if [ -d "$MIGRATIONS_DIR" ]; then
    for migration in $(ls -1 "$MIGRATIONS_DIR"/*.sql | sort); do
        echo -e "${YELLOW}Running migration: $(basename $migration)...${NC}"
        PGPASSWORD=$DB_PASSWORD psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -f "$migration"
        echo -e "${GREEN}✓ $(basename $migration) applied${NC}"
    done
else
    echo -e "${YELLOW}No migrations directory found, skipping...${NC}"
fi

# Run seed data (optional)
if [ "$1" == "--seed" ]; then
    echo -e "${YELLOW}Running seed data...${NC}"
    if [ -f "db/seed.sql" ]; then
        PGPASSWORD=$DB_PASSWORD psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -f db/seed.sql
        echo -e "${GREEN}✓ Seed data applied${NC}"
    fi
    if [ -f "mongo_seed.js" ]; then
        echo -e "${YELLOW}Running MongoDB seed...${NC}"
        if command -v mongosh &> /dev/null; then
            mongosh "$MONGO_URI" mongo_seed.js || echo -e "${YELLOW}MongoDB seed skipped (mongosh not available or connection failed)${NC}"
        elif command -v mongo &> /dev/null; then
            mongo "$MONGO_URI" mongo_seed.js || echo -e "${YELLOW}MongoDB seed skipped (mongo not available or connection failed)${NC}"
        else
            echo -e "${YELLOW}MongoDB seed skipped (mongo client not found)${NC}"
        fi
    fi
fi

echo -e "${GREEN}All migrations completed successfully!${NC}"

