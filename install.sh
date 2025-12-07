#!/bin/bash
set -e

REPO="vanpeiyu/with"
INSTALL_DIR="/usr/local/bin"

detect_platform() {
    OS=$(uname -s | tr '[:upper:]' '[:lower:]')
    ARCH=$(uname -m)
    
    case "$OS" in
        linux)
            OS="linux"
            ;;
        darwin)
            OS="darwin"
            ;;
        *)
            echo "Unsupported OS: $OS"
            exit 1
            ;;
    esac
    
    case "$ARCH" in
        x86_64)
            ARCH="amd64"
            ;;
        arm64|aarch64)
            ARCH="arm64"
            ;;
        *)
            echo "Unsupported architecture: $ARCH"
            exit 1
            ;;
    esac
    
    echo "${OS}-${ARCH}"
}

main() {
    PLATFORM=$(detect_platform)
    echo "Detected platform: $PLATFORM"
    
    LATEST_RELEASE=$(curl -s "https://api.github.com/repos/$REPO/releases/latest" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')
    
    if [ -z "$LATEST_RELEASE" ]; then
        echo "Failed to fetch latest release"
        exit 1
    fi
    
    echo "Installing with $LATEST_RELEASE..."
    
    BINARY_URL="https://github.com/$REPO/releases/download/$LATEST_RELEASE/with-$PLATFORM"
    TEMP_FILE=$(mktemp)
    
    curl -L -o "$TEMP_FILE" "$BINARY_URL"
    chmod +x "$TEMP_FILE"
    
    if [ -w "$INSTALL_DIR" ]; then
        mv "$TEMP_FILE" "$INSTALL_DIR/with"
    else
        sudo mv "$TEMP_FILE" "$INSTALL_DIR/with"
    fi
    
    echo "with installed successfully to $INSTALL_DIR/with"
    echo "Run 'with --help' to get started"
}

main
