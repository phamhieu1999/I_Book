#!/bin/bash

# Development Startup Script
# This script starts everything needed for development

set -e

echo "🚀 Starting Bookstore API Development Environment..."
echo ""

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Check prerequisites
echo "📋 Checking prerequisites..."

if ! command -v go &> /dev/null; then
    echo -e "${RED}❌ Go is not installed${NC}"
    exit 1
fi

if ! command -v docker &> /dev/null; then
    echo -e "${RED}❌ Docker is not installed${NC}"
    exit 1
fi

if ! command -v docker-compose &> /dev/null; then
    echo -e "${RED}❌ Docker Compose is not installed${NC}"
    exit 1
fi

echo -e "${GREEN}✅ Prerequisites OK${NC}"
echo ""

# Step 1: Start databases
echo "📊 Step 1: Starting databases..."
if docker-compose ps | grep -q "Up"; then
    echo -e "${YELLOW}⚠️  Databases already running${NC}"
else
    docker-compose up -d
    echo "⏳ Waiting for databases to be ready..."
    sleep 5
fi
echo -e "${GREEN}✅ Databases started${NC}"
echo ""

# Step 2: Check if database exists
echo "📊 Step 2: Checking database..."
if docker-compose exec -T postgres psql -U postgres -lqt | cut -d \| -f 1 | grep -qw bookstore; then
    echo -e "${GREEN}✅ Database 'bookstore' exists${NC}"
else
    echo "📊 Creating database..."
    docker-compose exec -T postgres psql -U postgres -c "CREATE DATABASE bookstore;"
    echo -e "${GREEN}✅ Database created${NC}"
fi
echo ""

# Step 3: Run migrations
echo "📊 Step 3: Running migrations..."
if [ -f "scripts/migrate.sh" ]; then
    ./scripts/migrate.sh
else
    echo -e "${YELLOW}⚠️  migrate.sh not found, skipping migrations${NC}"
fi
echo ""

# Step 4: Seed data (optional)
read -p "🌱 Do you want to seed sample data? (y/n) " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "📊 Step 4: Seeding data..."
    if [ -f "scripts/seed_all.sh" ]; then
        ./scripts/seed_all.sh
    else
        echo -e "${YELLOW}⚠️  seed_all.sh not found, skipping seed${NC}"
    fi
else
    echo "⏭️  Skipping seed data"
fi
echo ""

# Step 5: Install dependencies
echo "📦 Step 5: Installing Go dependencies..."
go mod download
echo -e "${GREEN}✅ Dependencies installed${NC}"
echo ""

# Step 6: Build
echo "🔨 Step 6: Building application..."
go build -o bin/api ./cmd/api
echo -e "${GREEN}✅ Build successful${NC}"
echo ""

# Step 7: Start API
echo "🚀 Step 7: Starting API server..."
echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}  Bookstore API is starting...${NC}"
echo -e "${GREEN}  API URL: http://localhost:8080${NC}"
echo -e "${GREEN}  Health: http://localhost:8080/healthz${NC}"
echo -e "${GREEN}  Admin Dashboard: http://localhost:8080/admin${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo "Press Ctrl+C to stop"
echo ""

# Run API
go run ./cmd/api/main.go

