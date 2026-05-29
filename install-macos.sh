#!/bin/bash
# install-macos.sh - macOS installation script

set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
NVM_DIR="${NVM_DIR:-$HOME/.nvm}"
INSTALL_TARGET="${INSTALL_TARGET:-$HOME/npm-offline-packages}"
PKG_DIR="$SCRIPT_DIR/packages"
MODEL_DIR="$SCRIPT_DIR/models"
QMD_CACHE_DIR="${XDG_CACHE_HOME:-$HOME/.cache}/qmd/models"

echo "NPM Offline Environment Installer (macOS)"
echo "=========================================="

setup_nvm() {
    [ -f "$NVM_DIR/nvm.sh" ] && . "$NVM_DIR/nvm.sh"
}

install_nvm() {
    if [ -f "$NVM_DIR/nvm.sh" ]; then
        echo "  NVM already installed"
        return 0
    fi
    echo "  Installing NVM..."
    mkdir -p "$NVM_DIR"

    local NVM_TAR="$SCRIPT_DIR/nvm.tar.gz"
    if [ -f "$NVM_TAR" ]; then
        tar -xzf "$NVM_TAR" -C "$NVM_DIR"
    else
        curl -sL "https://github.com/nvm-sh/nvm/archive/refs/tags/v0.39.7.tar.gz" -o /tmp/nvm.tar.gz
        tar -xzf /tmp/nvm.tar.gz -C /tmp
        mv /tmp/nvm-0.39.7/* "$NVM_DIR/"
        rm -rf /tmp/nvm.tar.gz /tmp/nvm-0.39.7
    fi
    echo "  NVM installed to $NVM_DIR"
}

install_node() {
    local ver="$1"
    setup_nvm
    echo "  Installing Node.js v${ver}..."
    if nvm list "$ver" 2>/dev/null | grep -q "v${ver}"; then
        echo "  v${ver} already installed"
    else
        nvm install "$ver"
    fi
    nvm alias default "$ver" 2>/dev/null || true
    echo "  Node.js v${ver} installed"
}

install_pkg() {
    local pkg="$1"
    local dir="$2"
    local tgz=$(ls "${dir}/${pkg}"-*.tgz 2>/dev/null | head -1)
    if [ -n "$tgz" ] && [ -f "$tgz" ]; then
        echo "  Installing ${pkg}..."
        npm install -g "$tgz" 2>/dev/null && echo "    ${pkg} done" || echo "    ${pkg} failed"
    else
        echo "  ${pkg} not found, trying online..."
        npm install -g "$pkg" 2>/dev/null && echo "    ${pkg} done" || echo "    ${pkg} failed"
    fi
}

install_qmd_models() {
    if [ -d "$MODEL_DIR" ] && [ "$(ls -A $MODEL_DIR 2>/dev/null)" ]; then
        echo "  Installing QMD models..."
        mkdir -p "$QMD_CACHE_DIR"
        cp -f "$MODEL_DIR"/* "$QMD_CACHE_DIR/"
        echo "    Models installed to $QMD_CACHE_DIR"
    fi
}

main() {
    local in_packages=0
    local pkgs=""
    while IFS= read -r line; do
        line=$(echo "$line" | tr -d '\r')
        if echo "$line" | grep -q "npm_packages:"; then
            in_packages=1
            continue
        fi
        if echo "$line" | grep -qE "^(node_version|nvm|install_target):"; then
            in_packages=0
            continue
        fi
        if [ $in_packages -eq 1 ] && echo "$line" | grep -qE "^[[:space:]]*-[[:space:]]+"; then
            pkg=$(echo "$line" | sed 's/.*-\s*//' | tr -d ' "\047')
            [ -n "$pkg" ] && pkgs="$pkgs $pkg"
        fi
    done < "$SCRIPT_DIR/config.yaml"
    pkgs=${pkgs# }

    local ver=$(grep "^node_version:" "$SCRIPT_DIR/config.yaml" | sed 's/.*:\s*["\x27]*\([0-9.]*\)["\x27]*/\1/' | tr -d ' "')
    [ -z "$ver" ] && ver="20"

    echo ""
    echo "Step 1: Installing NVM"
    install_nvm

    echo ""
    echo "Step 2: Installing Node.js v${ver}"
    install_node "$ver"

    echo ""
    echo "Step 3: Installing packages"
    setup_nvm

    mkdir -p "$INSTALL_TARGET"

    for pkg in $pkgs; do
        [ -n "$pkg" ] && install_pkg "$pkg" "$PKG_DIR"
    done

    echo ""
    echo "Step 4: Installing QMD models"
    install_qmd_models

    cp -r "$PKG_DIR"/* "$INSTALL_TARGET/" 2>/dev/null || true

    echo ""
    echo "Packages saved to: ${INSTALL_TARGET}"
    echo "QMD models saved to: ${QMD_CACHE_DIR}"
    echo "All done!"
}

main "$@"