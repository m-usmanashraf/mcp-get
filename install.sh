#!/usr/bin/env bash
#
# mcp-get installer
# Usage: curl -fsSL https://raw.githubusercontent.com/m-usmanashraf/mcp-get/main/install.sh | sh
#

set -e

REPO="m-usmanashraf/mcp-get"
INSTALL_DIR="/usr/local/bin"
BINARY_NAME="mcp-get"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo ""
echo "📦 Installing mcp-get..."
echo ""

# Detect OS
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
case "$OS" in
    linux*)   OS="linux" ;;
    darwin*)  OS="darwin" ;;
    *)
        echo -e "${RED}❌ Unsupported OS: $OS${NC}"
        echo "   Windows users: please download the .exe from https://github.com/${REPO}/releases"
        exit 1
        ;;
esac

# Detect CPU architecture
ARCH="$(uname -m)"
case "$ARCH" in
    x86_64)  ARCH="amd64" ;;
    arm64)   ARCH="arm64" ;;
    aarch64) ARCH="arm64" ;;
    *)
        echo -e "${RED}❌ Unsupported architecture: $ARCH${NC}"
        exit 1
        ;;
esac

echo "   Detected: $OS/$ARCH"

# Fetch the latest release version
echo "   Finding latest release..."
LATEST_VERSION=$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')

if [ -z "$LATEST_VERSION" ]; then
    echo -e "${RED}❌ Could not find a release. Has one been published yet?${NC}"
    echo "   Check https://github.com/${REPO}/releases"
    exit 1
fi

echo "   Latest version: $LATEST_VERSION"

# Construct download URL
DOWNLOAD_URL="https://github.com/${REPO}/releases/download/${LATEST_VERSION}/${BINARY_NAME}-${OS}-${ARCH}"

# Download to temp location
TMP_FILE=$(mktemp)
echo "   Downloading..."
if ! curl -fsSL -o "$TMP_FILE" "$DOWNLOAD_URL"; then
    echo -e "${RED}❌ Download failed from: $DOWNLOAD_URL${NC}"
    rm -f "$TMP_FILE"
    exit 1
fi

# Make it executable
chmod +x "$TMP_FILE"

# Install to /usr/local/bin (may require sudo)
if [ -w "$INSTALL_DIR" ]; then
    mv "$TMP_FILE" "${INSTALL_DIR}/${BINARY_NAME}"
else
    echo -e "${YELLOW}   Installing to ${INSTALL_DIR} requires sudo...${NC}"
    sudo mv "$TMP_FILE" "${INSTALL_DIR}/${BINARY_NAME}"
fi

echo ""
echo -e "${GREEN}✅ mcp-get installed successfully!${NC}"
echo ""
echo "   Try it out:"
echo "     mcp-get list --available"
echo ""
echo "   Docs: https://github.com/${REPO}"
echo ""