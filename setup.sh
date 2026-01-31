#!/bin/bash

# AlgoRun Setup Script
# This script helps you set up AlgoRun quickly

set -e

echo "🚀 AlgoRun Setup Script"
echo "======================="
echo ""

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if Go is installed
check_go() {
    if command -v go &> /dev/null; then
        GO_VERSION=$(go version | awk '{print $3}')
        echo -e "${GREEN}✓${NC} Go installed: $GO_VERSION"
        return 0
    else
        echo -e "${RED}✗${NC} Go is not installed"
        echo "  Please install Go 1.21+ from https://go.dev/dl/"
        return 1
    fi
}

# Check if Docker is installed
check_docker() {
    if command -v docker &> /dev/null; then
        DOCKER_VERSION=$(docker --version | awk '{print $3}' | sed 's/,//')
        echo -e "${GREEN}✓${NC} Docker installed: $DOCKER_VERSION"
        return 0
    else
        echo -e "${YELLOW}⚠${NC} Docker is not installed (optional for local development)"
        echo "  Install from https://docs.docker.com/get-docker/"
        return 1
    fi
}

# Check if Docker Compose is installed
check_docker_compose() {
    if command -v docker-compose &> /dev/null; then
        DC_VERSION=$(docker-compose --version | awk '{print $3}' | sed 's/,//')
        echo -e "${GREEN}✓${NC} Docker Compose installed: $DC_VERSION"
        return 0
    else
        echo -e "${YELLOW}⚠${NC} Docker Compose is not installed (optional)"
        return 1
    fi
}

# Check if Python3 is installed
check_python() {
    if command -v python3 &> /dev/null; then
        PY_VERSION=$(python3 --version | awk '{print $2}')
        echo -e "${GREEN}✓${NC} Python3 installed: $PY_VERSION"
        return 0
    else
        echo -e "${YELLOW}⚠${NC} Python3 not installed (needed for Python submissions)"
        return 1
    fi
}

# Check if g++ is installed
check_cpp() {
    if command -v g++ &> /dev/null; then
        CPP_VERSION=$(g++ --version | head -n1 | awk '{print $3}')
        echo -e "${GREEN}✓${NC} g++ installed: $CPP_VERSION"
        return 0
    else
        echo -e "${YELLOW}⚠${NC} g++ not installed (needed for C++ submissions)"
        return 1
    fi
}

echo "📋 Checking prerequisites..."
echo ""

HAS_GO=0
HAS_DOCKER=0
HAS_PYTHON=0
HAS_CPP=0

check_go && HAS_GO=1
check_docker && HAS_DOCKER=1
check_docker_compose
check_python && HAS_PYTHON=1
check_cpp && HAS_CPP=1

echo ""

if [ $HAS_GO -eq 0 ]; then
    echo -e "${RED}ERROR: Go is required but not installed.${NC}"
    echo "Please install Go 1.21+ and run this script again."
    exit 1
fi

echo "📦 Installing Go dependencies..."
go mod download
echo -e "${GREEN}✓${NC} Dependencies installed"
echo ""

echo "🔨 Building AlgoRun..."
mkdir -p bin
go build -o bin/server ./cmd/server
go build -o bin/cli ./cmd/cli
echo -e "${GREEN}✓${NC} Build complete"
echo ""

echo "🧪 Running tests..."
if go test ./... -v; then
    echo -e "${GREEN}✓${NC} All tests passed"
else
    echo -e "${YELLOW}⚠${NC} Some tests failed (this is okay for development)"
fi
echo ""

echo "✅ Setup Complete!"
echo ""
echo "📖 Quick Start Guide:"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "1. Run locally:"
echo "   ./bin/server"
echo "   Then open: http://localhost:8080"
echo ""
echo "2. Use CLI tools:"
echo "   ./bin/cli list                  # List problems"
echo "   ./bin/cli generate two-sum      # Generate testcases"
echo ""

if [ $HAS_DOCKER -eq 1 ]; then
    echo "3. Run with Docker:"
    echo "   docker-compose up --build"
    echo ""
fi

echo "4. Run tests:"
echo "   make test"
echo ""
echo "5. See all commands:"
echo "   make help"
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

if [ $HAS_PYTHON -eq 0 ] || [ $HAS_CPP -eq 0 ]; then
    echo -e "${YELLOW}Note:${NC} Some language support is missing."
    echo "To run all language types, install:"
    [ $HAS_PYTHON -eq 0 ] && echo "  - Python 3: https://www.python.org/downloads/"
    [ $HAS_CPP -eq 0 ] && echo "  - g++: https://gcc.gnu.org/"
    echo ""
fi

echo "📚 Documentation:"
echo "  - README.md for overview"
echo "  - DEPLOYMENT.md for deployment guide"
echo ""

echo "🎉 Ready to start judging code!"