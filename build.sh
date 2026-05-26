#!/bin/bash
# build.sh - Build all tools for all platforms

set -e

echo "========================================="
echo "  NPM Offline - Build All Platforms"
echo "========================================="
echo ""

# Clean
rm -rf bin/*
mkdir -p bin

# Build install tool
echo ">>> Building install tool..."

# Linux amd64
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o bin/install-linux-amd64/install ./cmd/install/
echo "  bin/install-linux-amd64/install"

# macOS arm64
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o bin/install-darwin-arm64/install ./cmd/install/
echo "  bin/install-darwin-arm64/install"

# macOS amd64
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o bin/install-darwin-amd64/install ./cmd/install/
echo "  bin/install-darwin-amd64/install"

# Windows amd64
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o bin/install-windows-amd64/install.exe ./cmd/install/
echo "  bin/install-windows-amd64/install.exe"

echo ""
echo ">>> Building pack tool..."

# Linux amd64
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o bin/pack-linux-amd64/pack ./cmd/pack/
echo "  bin/pack-linux-amd64/pack"

# macOS arm64
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o bin/pack-darwin-arm64/pack ./cmd/pack/
echo "  bin/pack-darwin-arm64/pack"

# macOS amd64
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o bin/pack-darwin-amd64/pack ./cmd/pack/
echo "  bin/pack-darwin-amd64/pack"

# Windows amd64
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o bin/pack-windows-amd64/pack.exe ./cmd/pack/
echo "  bin/pack-windows-amd64/pack.exe"

echo ""
echo "========================================="
echo "  Build complete!"
echo "========================================="
ls -laR bin/