#!/bin/bash
# build-all-platforms.sh - Build pack tools for all platforms

set -e

echo "Building pack tools for all platforms..."
echo ""

# Clean
rm -rf bin/*
mkdir -p bin

# Build for Windows (on any platform)
echo "Building Windows pack tool..."
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o bin/pack-windows.exe ./cmd/pack/
echo "  bin/pack-windows.exe"

# Build for macOS
echo "Building macOS pack tool..."
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o bin/pack-macos ./cmd/pack/
echo "  bin/pack-macos"

# Build for Linux
echo "Building Linux pack tool..."
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o bin/pack-linux ./cmd/pack/
echo "  bin/pack-linux"

echo ""
echo "Build complete!"
ls -lh bin/