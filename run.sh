#!/bin/bash
# run.sh - One-click build installer for current platform

set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
CONFIG="${CONFIG:-$SCRIPT_DIR/config.yaml}"

echo "========================================="
echo "  NPM Offline - Build Installer"
echo "========================================="
echo ""

# Detect current platform
CURRENT_OS="$(go env GOOS)"
CURRENT_ARCH="$(go env GOARCH)"

echo "Current platform: $CURRENT_OS-$CURRENT_ARCH"
echo "Using config: $CONFIG"
echo ""

# Select pack tool
case "$CURRENT_OS-$CURRENT_ARCH" in
  linux-amd64)
    pack_bin="$SCRIPT_DIR/bin/pack-linux-amd64/pack"
    output_name="npm-offline-linux-amd64.sh"
    ;;
  darwin-arm64)
    pack_bin="$SCRIPT_DIR/bin/pack-darwin-arm64/pack"
    output_name="npm-offline-macos-arm64.sh"
    ;;
  darwin-amd64)
    pack_bin="$SCRIPT_DIR/bin/pack-darwin-amd64/pack"
    output_name="npm-offline-macos-amd64.sh"
    ;;
  windows-amd64)
    pack_bin="$SCRIPT_DIR/bin/pack-windows-amd64/pack.exe"
    output_name="npm-offline-windows-amd64.exe"
    ;;
  *)
    echo "Unsupported platform: $CURRENT_OS-$CURRENT_ARCH"
    exit 1
    ;;
esac

# Check pack tool exists
if [ ! -f "$pack_bin" ]; then
    echo "Pack tool not found: $pack_bin"
    echo "Run build.sh first!"
    exit 1
fi

echo "Building installer..."
"$pack_bin" --config "$CONFIG"

# Find and rename output
mkdir -p "$SCRIPT_DIR/dist"

case "$CURRENT_OS" in
  windows)
    if [ -f "$SCRIPT_DIR/npm-offline-windows.exe" ]; then
      mv "$SCRIPT_DIR/npm-offline-windows.exe" "$SCRIPT_DIR/dist/$output_name"
      echo "Created: dist/$output_name"
    fi
    ;;
  linux)
    if [ -f "$SCRIPT_DIR/npm-offline-linux.sh" ]; then
      mv "$SCRIPT_DIR/npm-offline-linux.sh" "$SCRIPT_DIR/dist/$output_name"
      echo "Created: dist/$output_name"
    fi
    ;;
  darwin)
    if [ -f "$SCRIPT_DIR/npm-offline-macos.sh" ]; then
      mv "$SCRIPT_DIR/npm-offline-macos.sh" "$SCRIPT_DIR/dist/$output_name"
      echo "Created: dist/$output_name"
    fi
    ;;
esac

echo ""
echo "Done!"