#!/bin/bash

# Build script for LinkedIn Automation Tool

echo "Building LinkedIn Automation Tool..."

# Set build variables
APP_NAME="linkedin-automation"
VERSION="1.0.0"
BUILD_TIME=$(date -u '+%Y-%m-%d_%H:%M:%S')
GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Create output directory
mkdir -p bin

# Build for current platform
echo "Building for current platform..."
go build -ldflags "-X main.VERSION=${VERSION} -X main.BUILD_TIME=${BUILD_TIME} -X main.GIT_COMMIT=${GIT_COMMIT}" \
    -o bin/${APP_NAME} \
    ./cmd/linkedin-automation

if [ $? -eq 0 ]; then
    echo "✓ Build successful: bin/${APP_NAME}"
    echo "  Version: ${VERSION}"
    echo "  Commit: ${GIT_COMMIT}"
    echo "  Build Time: ${BUILD_TIME}"
else
    echo "✗ Build failed"
    exit 1
fi

# Optional: Build for multiple platforms
# Uncomment to build for Windows, Linux, and macOS

# echo "Building for Windows (amd64)..."
# GOOS=windows GOARCH=amd64 go build -ldflags "-X main.VERSION=${VERSION}" \
#     -o bin/${APP_NAME}-windows-amd64.exe \
#     ./cmd/linkedin-automation

# echo "Building for Linux (amd64)..."
# GOOS=linux GOARCH=amd64 go build -ldflags "-X main.VERSION=${VERSION}" \
#     -o bin/${APP_NAME}-linux-amd64 \
#     ./cmd/linkedin-automation

# echo "Building for macOS (amd64)..."
# GOOS=darwin GOARCH=amd64 go build -ldflags "-X main.VERSION=${VERSION}" \
#     -o bin/${APP_NAME}-darwin-amd64 \
#     ./cmd/linkedin-automation

echo ""
echo "Done! Run with: ./bin/${APP_NAME} -help"
