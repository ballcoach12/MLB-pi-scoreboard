#!/bin/bash
# Create a custom Raspberry Pi SD card image with MLB Scoreboard pre-installed

set -e
set -u

# Script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

# Configuration
IMAGE_NAME="mlb-scoreboard-pi"
IMAGE_VERSION="${VERSION:-1.0.0}"
BASE_IMAGE_URL="https://downloads.raspberrypi.org/raspios_lite_arm64/images/raspios_lite_arm64-2024-03-15/2024-03-15-raspios-bookworm-arm64-lite.img.xz"
OUTPUT_DIR="${PROJECT_ROOT}/images"
WORK_DIR="/tmp/mlb-scoreboard-image-$$"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

log_step() {
    echo -e "${BLUE}[STEP]${NC} $1"
}

# Check prerequisites
check_prerequisites() {
    log_info "Checking prerequisites..."
    
    local missing_tools=()
    
    for tool in wget curl unxz fdisk losetup mount umount; do
        if ! command -v "$tool" &> /dev/null; then
            missing_tools+=("$tool")
        fi
    done
    
    if [ ${#missing_tools[@]} -gt 0 ]; then
        log_error "Missing required tools: ${missing_tools[*]}"
        log_error "Install with: sudo apt-get install wget xz-utils fdisk mount"
        exit 1
    fi
    
    # Check for root privileges
    if [ "$EUID" -ne 0 ]; then 
        log_error "This script must be run as root (for mounting images)"
        log_error "Please run: sudo $0"
        exit 1
    fi
    
    log_info "All prerequisites met"
}

# Create working directory
setup_workspace() {
    log_step "Setting up workspace..."
    
    mkdir -p "${OUTPUT_DIR}"
    mkdir -p "${WORK_DIR}"
    
    log_info "Workspace created: ${WORK_DIR}"
}

# Download base Raspberry Pi OS image
download_base_image() {
    log_step "Downloading base Raspberry Pi OS image..."
    
    local image_file="${WORK_DIR}/base-image.img.xz"
    
    if [ ! -f "${image_file}" ]; then
        log_info "Downloading from: ${BASE_IMAGE_URL}"
        wget -O "${image_file}" "${BASE_IMAGE_URL}" || {
            log_error "Failed to download base image"
            exit 1
        }
    else
        log_info "Using cached image: ${image_file}"
    fi
    
    log_step "Extracting image..."
    unxz -k "${image_file}"
    
    log_info "Base image ready"
}

# Mount the image
mount_image() {
    local image_path=$1
    
    log_step "Mounting image..."
    
    # Get partition info
    local loop_device=$(losetup -f)
    losetup -P "${loop_device}" "${image_path}"
    
    # Mount root partition (usually partition 2)
    mkdir -p "${WORK_DIR}/rootfs"
    mount "${loop_device}p2" "${WORK_DIR}/rootfs"
    
    # Mount boot partition
    mkdir -p "${WORK_DIR}/bootfs"
    mount "${loop_device}p1" "${WORK_DIR}/bootfs"
    
    echo "${loop_device}"
}

# Unmount the image
unmount_image() {
    local loop_device=$1
    
    log_step "Unmounting image..."
    
    umount "${WORK_DIR}/rootfs" 2>/dev/null || true
    umount "${WORK_DIR}/bootfs" 2>/dev/null || true
    losetup -d "${loop_device}" 2>/dev/null || true
}

# Install scoreboard into image
install_scoreboard() {
    local rootfs="${WORK_DIR}/rootfs"
    
    log_step "Installing MLB Scoreboard into image..."
    
    # Create directory structure
    mkdir -p "${rootfs}/opt/mlb-scoreboard"/{bin,config,logs}
    
    # Copy binary (detect architecture from image)
    local binary="${PROJECT_ROOT}/bin/mlb-scoreboard-linux-arm64"
    if [ ! -f "${binary}" ]; then
        log_error "Binary not found: ${binary}"
        log_error "Run './scripts/build.sh all' first"
        exit 1
    fi
    
    cp "${binary}" "${rootfs}/opt/mlb-scoreboard/bin/mlb-scoreboard"
    chmod +x "${rootfs}/opt/mlb-scoreboard/bin/mlb-scoreboard"
    
    # Copy configuration
    if [ -f "${PROJECT_ROOT}/configs/config.json" ]; then
        cp "${PROJECT_ROOT}/configs/config.json" "${rootfs}/opt/mlb-scoreboard/config/"
    fi
    
    # Copy systemd service
    cp "${SCRIPT_DIR}/mlb-scoreboard.service" "${rootfs}/etc/systemd/system/"
    
    # Enable service (create symlink)
    mkdir -p "${rootfs}/etc/systemd/system/multi-user.target.wants"
    ln -sf "/etc/systemd/system/mlb-scoreboard.service" \
        "${rootfs}/etc/systemd/system/multi-user.target.wants/mlb-scoreboard.service"
    
    # Set ownership (will be owned by pi user)
    chown -R 1000:1000 "${rootfs}/opt/mlb-scoreboard"
    
    log_info "MLB Scoreboard installed"
}

# Customize image
customize_image() {
    local rootfs="${WORK_DIR}/rootfs"
    
    log_step "Customizing image..."
    
    # Create first-boot script
    cat > "${rootfs}/opt/mlb-scoreboard/first-boot.sh" << 'EOF'
#!/bin/bash
# First boot setup script

# Expand filesystem
raspi-config --expand-rootfs

# Update hostname if needed
# hostnamectl set-hostname mlb-scoreboard

# Enable I2C and SPI for LED matrix (if needed)
# raspi-config nonint do_i2c 0
# raspi-config nonint do_spi 0

echo "MLB Scoreboard first boot complete"
EOF
    
    chmod +x "${rootfs}/opt/mlb-scoreboard/first-boot.sh"
    
    # Add README
    cat > "${rootfs}/opt/mlb-scoreboard/README.txt" << EOF
MLB LED Scoreboard - Raspberry Pi Image v${IMAGE_VERSION}

This Raspberry Pi image comes pre-installed with the MLB LED Scoreboard.

Quick Start:
1. Flash this image to an SD card (8GB or larger)
2. Boot your Raspberry Pi
3. Connect to WiFi: sudo raspi-config
4. Edit configuration: nano /opt/mlb-scoreboard/config/config.json
5. Restart service: sudo systemctl restart mlb-scoreboard

Service Management:
- Status: sudo systemctl status mlb-scoreboard
- Logs: sudo journalctl -u mlb-scoreboard -f
- Stop: sudo systemctl stop mlb-scoreboard
- Start: sudo systemctl start mlb-scoreboard
- Disable: sudo systemctl disable mlb-scoreboard

Configuration:
Edit /opt/mlb-scoreboard/config/config.json

Documentation:
https://github.com/yourusername/mlb-pi-scoreboard

Support:
Open an issue on GitHub
EOF
    
    log_info "Image customization complete"
}

# Compress final image
compress_image() {
    local image_path=$1
    local output_name="${IMAGE_NAME}-${IMAGE_VERSION}.img"
    local output_path="${OUTPUT_DIR}/${output_name}"
    
    log_step "Copying and compressing final image..."
    
    cp "${image_path}" "${output_path}"
    
    log_info "Compressing image (this may take a while)..."
    xz -9 -T0 "${output_path}"
    
    log_info "Final image: ${output_path}.xz"
    ls -lh "${output_path}.xz"
    
    # Generate SHA256 checksum
    sha256sum "${output_path}.xz" > "${output_path}.xz.sha256"
    log_info "Checksum: ${output_path}.xz.sha256"
}

# Cleanup
cleanup() {
    log_step "Cleaning up..."
    
    # Unmount if mounted
    local loop_devices=$(losetup -a | grep "${WORK_DIR}" | cut -d: -f1 || true)
    for dev in $loop_devices; do
        unmount_image "$dev"
    done
    
    # Remove work directory
    rm -rf "${WORK_DIR}"
    
    log_info "Cleanup complete"
}

# Main function
main() {
    log_info "MLB Scoreboard Raspberry Pi Image Creator"
    echo "=========================================="
    echo "Version: ${IMAGE_VERSION}"
    echo "Output:  ${OUTPUT_DIR}"
    echo "=========================================="
    echo ""
    
    # Trap cleanup
    trap cleanup EXIT
    
    check_prerequisites
    setup_workspace
    download_base_image
    
    local base_image="${WORK_DIR}/base-image.img"
    local loop_device=$(mount_image "${base_image}")
    
    install_scoreboard
    customize_image
    
    unmount_image "${loop_device}"
    
    compress_image "${base_image}"
    
    echo ""
    log_info "Image creation completed successfully!"
    echo ""
    log_info "Flash to SD card with:"
    echo "  sudo dd if=${OUTPUT_DIR}/${IMAGE_NAME}-${IMAGE_VERSION}.img.xz of=/dev/sdX bs=4M status=progress"
    echo ""
    log_info "Or use Raspberry Pi Imager with the .img.xz file"
}

# Run main
main "$@"
