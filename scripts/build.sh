#!/bin/bash
# MLB LED Scoreboard Build Script
# Builds binaries for multiple platforms including Raspberry Pi

set -e  # Exit on error
set -u  # Exit on undefined variable

# Script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

# Configuration
BINARY_NAME="mlb-scoreboard"
BUILD_DIR="${PROJECT_ROOT}/bin"
CMD_DIR="${PROJECT_ROOT}/cmd/scoreboard"

# Version information
VERSION=${VERSION:-$(git describe --tags --abbrev=0 2>/dev/null || echo "dev")}
COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")
DATE=$(date -u +"%Y-%m-%dT%H:%M:%SZ")

# Build flags
LDFLAGS="-s -w -X main.Version=${VERSION} -X main.Commit=${COMMIT} -X main.Date=${DATE}"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Helper functions
log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Print build information
print_build_info() {
    log_info "MLB LED Scoreboard Build System"
    echo "=================================="
    echo "Version:    ${VERSION}"
    echo "Commit:     ${COMMIT}"
    echo "Date:       ${DATE}"
    echo "Build Dir:  ${BUILD_DIR}"
    echo "=================================="
    echo ""
}

# Check prerequisites
check_prerequisites() {
    log_info "Checking prerequisites..."
    
    if ! command -v go &> /dev/null; then
        log_error "Go is not installed"
        exit 1
    fi
    
    log_info "Go version: $(go version)"
}

# Clean build directory
clean_build() {
    log_info "Cleaning build directory..."
    rm -rf "${BUILD_DIR}"
    mkdir -p "${BUILD_DIR}"
}

# Build for current platform
build_native() {
    log_info "Building for native platform..."
    
    cd "${PROJECT_ROOT}"
    go build -ldflags="${LDFLAGS}" -o "${BUILD_DIR}/${BINARY_NAME}" "${CMD_DIR}"
    
    if [ -f "${BUILD_DIR}/${BINARY_NAME}" ]; then
        log_info "Native build successful: ${BUILD_DIR}/${BINARY_NAME}"
        ls -lh "${BUILD_DIR}/${BINARY_NAME}"
    else
        log_error "Native build failed"
        exit 1
    fi
}

# Build for Raspberry Pi ARM64 (Pi 4, Pi 400, Pi 5)
build_arm64() {
    log_info "Building for ARM64 (Raspberry Pi 4+)..."
    
    cd "${PROJECT_ROOT}"
    GOOS=linux GOARCH=arm64 go build -ldflags="${LDFLAGS}" \
        -o "${BUILD_DIR}/${BINARY_NAME}-linux-arm64" "${CMD_DIR}"
    
    if [ -f "${BUILD_DIR}/${BINARY_NAME}-linux-arm64" ]; then
        log_info "ARM64 build successful: ${BUILD_DIR}/${BINARY_NAME}-linux-arm64"
        ls -lh "${BUILD_DIR}/${BINARY_NAME}-linux-arm64"
    else
        log_error "ARM64 build failed"
        exit 1
    fi
}

# Build for Raspberry Pi ARMv7 (Pi 2, Pi 3)
build_armv7() {
    log_info "Building for ARMv7 (Raspberry Pi 2/3)..."
    
    cd "${PROJECT_ROOT}"
    GOOS=linux GOARCH=arm GOARM=7 go build -ldflags="${LDFLAGS}" \
        -o "${BUILD_DIR}/${BINARY_NAME}-linux-armv7" "${CMD_DIR}"
    
    if [ -f "${BUILD_DIR}/${BINARY_NAME}-linux-armv7" ]; then
        log_info "ARMv7 build successful: ${BUILD_DIR}/${BINARY_NAME}-linux-armv7"
        ls -lh "${BUILD_DIR}/${BINARY_NAME}-linux-armv7"
    else
        log_error "ARMv7 build failed"
        exit 1
    fi
}

# Build for Raspberry Pi ARMv6 (Pi Zero, Pi 1)
build_armv6() {
    log_info "Building for ARMv6 (Raspberry Pi Zero/1)..."
    
    cd "${PROJECT_ROOT}"
    GOOS=linux GOARCH=arm GOARM=6 go build -ldflags="${LDFLAGS}" \
        -o "${BUILD_DIR}/${BINARY_NAME}-linux-armv6" "${CMD_DIR}"
    
    if [ -f "${BUILD_DIR}/${BINARY_NAME}-linux-armv6" ]; then
        log_info "ARMv6 build successful: ${BUILD_DIR}/${BINARY_NAME}-linux-armv6"
        ls -lh "${BUILD_DIR}/${BINARY_NAME}-linux-armv6"
    else
        log_error "ARMv6 build failed"
        exit 1
    fi
}

# Run tests before building
run_tests() {
    log_info "Running tests..."
    
    cd "${PROJECT_ROOT}"
    if go test -short ./...; then
        log_info "All tests passed"
    else
        log_error "Tests failed"
        exit 1
    fi
}

# Create release archive
create_archive() {
    local target=$1
    local archive_name="${BINARY_NAME}-${VERSION}-${target}.tar.gz"
    
    log_info "Creating archive: ${archive_name}"
    
    cd "${BUILD_DIR}"
    tar -czf "${archive_name}" "${BINARY_NAME}-${target}" || {
        log_error "Failed to create archive for ${target}"
        return 1
    }
    
    log_info "Archive created: ${BUILD_DIR}/${archive_name}"
    ls -lh "${BUILD_DIR}/${archive_name}"
}

# Main build function
main() {
    local build_target="${1:-all}"
    
    print_build_info
    check_prerequisites
    
    # Run tests if not skipped
    if [ "${SKIP_TESTS:-false}" != "true" ]; then
        run_tests
    else
        log_warn "Skipping tests (SKIP_TESTS=true)"
    fi
    
    clean_build
    
    case "${build_target}" in
        native)
            build_native
            ;;
        arm64)
            build_arm64
            ;;
        armv7)
            build_armv7
            ;;
        armv6)
            build_armv6
            ;;
        all|raspberry-pi)
            build_native
            build_arm64
            build_armv7
            build_armv6
            ;;
        release)
            build_arm64
            build_armv7
            build_armv6
            # Create archives for each platform
            create_archive "linux-arm64"
            create_archive "linux-armv7"
            create_archive "linux-armv6"
            ;;
        *)
            log_error "Unknown build target: ${build_target}"
            echo "Usage: $0 [native|arm64|armv7|armv6|all|raspberry-pi|release]"
            exit 1
            ;;
    esac
    
    log_info "Build completed successfully!"
    echo ""
    log_info "Build artifacts:"
    ls -lh "${BUILD_DIR}/"
}

# Run main function with arguments
main "$@"
