#!/bin/bash
# MLB LED Scoreboard Deployment Script
# Deploys the scoreboard to a Raspberry Pi

set -e  # Exit on error
set -u  # Exit on undefined variable

# Script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

# Configuration defaults
BINARY_NAME="mlb-scoreboard"
REMOTE_USER="${REMOTE_USER:-pi}"
REMOTE_HOST="${REMOTE_HOST}"
REMOTE_DIR="${REMOTE_DIR:-/opt/mlb-scoreboard}"
SERVICE_NAME="mlb-scoreboard"
SYSTEMD_DIR="/etc/systemd/system"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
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

log_step() {
    echo -e "${BLUE}[STEP]${NC} $1"
}

# Print deployment information
print_deploy_info() {
    log_info "MLB LED Scoreboard Deployment System"
    echo "======================================"
    echo "Remote User:  ${REMOTE_USER}"
    echo "Remote Host:  ${REMOTE_HOST}"
    echo "Remote Dir:   ${REMOTE_DIR}"
    echo "Service Name: ${SERVICE_NAME}"
    echo "======================================"
    echo ""
}

# Check prerequisites
check_prerequisites() {
    log_info "Checking prerequisites..."
    
    # Check if binary exists
    if [ ! -f "${PROJECT_ROOT}/bin/${BINARY_NAME}-linux-arm64" ] && \
       [ ! -f "${PROJECT_ROOT}/bin/${BINARY_NAME}-linux-armv7" ] && \
       [ ! -f "${PROJECT_ROOT}/bin/${BINARY_NAME}-linux-armv6" ]; then
        log_error "No ARM binary found in ${PROJECT_ROOT}/bin/"
        log_error "Run './scripts/build.sh all' first"
        exit 1
    fi
    
    # Check SSH connection
    if ! ssh -o ConnectTimeout=5 -q "${REMOTE_USER}@${REMOTE_HOST}" exit 2>/dev/null; then
        log_error "Cannot connect to ${REMOTE_USER}@${REMOTE_HOST}"
        log_error "Check your SSH configuration and network connection"
        exit 1
    fi
    
    log_info "Prerequisites check passed"
}

# Detect Pi architecture
detect_pi_arch() {
    log_info "Detecting Raspberry Pi architecture..."
    
    local arch=$(ssh "${REMOTE_USER}@${REMOTE_HOST}" "uname -m" 2>/dev/null)
    
    case "${arch}" in
        aarch64)
            echo "arm64"
            ;;
        armv7l)
            echo "armv7"
            ;;
        armv6l)
            echo "armv6"
            ;;
        *)
            log_error "Unsupported architecture: ${arch}"
            exit 1
            ;;
    esac
}

# Select appropriate binary
select_binary() {
    local arch=$1
    local binary_path="${PROJECT_ROOT}/bin/${BINARY_NAME}-linux-${arch}"
    
    if [ -f "${binary_path}" ]; then
        echo "${binary_path}"
    else
        log_error "Binary not found for architecture: ${arch}"
        log_error "Expected: ${binary_path}"
        exit 1
    fi
}

# Stop the service
stop_service() {
    log_step "Stopping existing service..."
    
    ssh "${REMOTE_USER}@${REMOTE_HOST}" "
        if systemctl is-active --quiet ${SERVICE_NAME}; then
            sudo systemctl stop ${SERVICE_NAME}
            echo 'Service stopped'
        else
            echo 'Service not running'
        fi
    " || log_warn "Failed to stop service (may not exist yet)"
}

# Create remote directory
create_remote_dir() {
    log_step "Creating remote directory..."
    
    ssh "${REMOTE_USER}@${REMOTE_HOST}" "
        sudo mkdir -p ${REMOTE_DIR}/{bin,config,logs}
        sudo chown -R ${REMOTE_USER}:${REMOTE_USER} ${REMOTE_DIR}
    "
    
    log_info "Remote directory created: ${REMOTE_DIR}"
}

# Deploy binary
deploy_binary() {
    local binary_path=$1
    
    log_step "Deploying binary..."
    
    scp "${binary_path}" "${REMOTE_USER}@${REMOTE_HOST}:${REMOTE_DIR}/bin/${BINARY_NAME}"
    
    ssh "${REMOTE_USER}@${REMOTE_HOST}" "
        chmod +x ${REMOTE_DIR}/bin/${BINARY_NAME}
    "
    
    log_info "Binary deployed successfully"
}

# Deploy configuration
deploy_config() {
    log_step "Deploying configuration..."
    
    # Deploy default config if exists
    if [ -f "${PROJECT_ROOT}/configs/config.json" ]; then
        scp "${PROJECT_ROOT}/configs/config.json" \
            "${REMOTE_USER}@${REMOTE_HOST}:${REMOTE_DIR}/config/config.json"
        log_info "Configuration deployed"
    else
        log_warn "No default config found at ${PROJECT_ROOT}/configs/config.json"
    fi
    
    # Deploy example config for reference
    if [ -f "${PROJECT_ROOT}/configs/example.json" ]; then
        scp "${PROJECT_ROOT}/configs/example.json" \
            "${REMOTE_USER}@${REMOTE_HOST}:${REMOTE_DIR}/config/example.json"
    fi
}

# Create systemd service
create_systemd_service() {
    log_step "Creating systemd service..."
    
    local service_content="[Unit]
Description=MLB LED Scoreboard
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=${REMOTE_USER}
Group=${REMOTE_USER}
WorkingDirectory=${REMOTE_DIR}
ExecStart=${REMOTE_DIR}/bin/${BINARY_NAME} --config ${REMOTE_DIR}/config/config.json
Restart=always
RestartSec=10
StandardOutput=append:${REMOTE_DIR}/logs/scoreboard.log
StandardError=append:${REMOTE_DIR}/logs/scoreboard.log

# Security hardening
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=${REMOTE_DIR}

[Install]
WantedBy=multi-user.target"

    ssh "${REMOTE_USER}@${REMOTE_HOST}" "
        echo '${service_content}' | sudo tee ${SYSTEMD_DIR}/${SERVICE_NAME}.service > /dev/null
        sudo systemctl daemon-reload
        sudo systemctl enable ${SERVICE_NAME}
    "
    
    log_info "Systemd service created and enabled"
}

# Start the service
start_service() {
    log_step "Starting service..."
    
    ssh "${REMOTE_USER}@${REMOTE_HOST}" "
        sudo systemctl start ${SERVICE_NAME}
        sleep 2
        sudo systemctl status ${SERVICE_NAME} --no-pager
    "
    
    log_info "Service started successfully"
}

# Show service logs
show_logs() {
    log_step "Recent service logs:"
    echo "======================================"
    
    ssh "${REMOTE_USER}@${REMOTE_HOST}" "
        sudo journalctl -u ${SERVICE_NAME} -n 20 --no-pager
    "
    
    echo "======================================"
}

# Create backup
create_backup() {
    log_step "Creating backup of current installation..."
    
    ssh "${REMOTE_USER}@${REMOTE_HOST}" "
        if [ -d ${REMOTE_DIR} ]; then
            BACKUP_DIR=\"${REMOTE_DIR}.backup.\$(date +%Y%m%d-%H%M%S)\"
            sudo cp -a ${REMOTE_DIR} \"\${BACKUP_DIR}\"
            echo \"Backup created: \${BACKUP_DIR}\"
        else
            echo 'No existing installation to backup'
        fi
    " || log_warn "Backup creation failed"
}

# Rollback deployment
rollback() {
    log_warn "Rolling back to previous version..."
    
    ssh "${REMOTE_USER}@${REMOTE_HOST}" "
        LATEST_BACKUP=\$(ls -dt ${REMOTE_DIR}.backup.* 2>/dev/null | head -1)
        if [ -n \"\${LATEST_BACKUP}\" ]; then
            sudo systemctl stop ${SERVICE_NAME}
            sudo rm -rf ${REMOTE_DIR}
            sudo cp -a \"\${LATEST_BACKUP}\" ${REMOTE_DIR}
            sudo systemctl start ${SERVICE_NAME}
            echo \"Rolled back to: \${LATEST_BACKUP}\"
        else
            echo 'No backup found for rollback'
            exit 1
        fi
    "
    
    log_info "Rollback completed"
}

# Main deployment function
main() {
    local action="${1:-deploy}"
    
    # Check required environment variable
    if [ -z "${REMOTE_HOST:-}" ]; then
        log_error "REMOTE_HOST environment variable is required"
        echo ""
        echo "Usage:"
        echo "  REMOTE_HOST=raspberrypi.local $0 [deploy|rollback|logs]"
        echo ""
        echo "Examples:"
        echo "  REMOTE_HOST=192.168.1.100 $0 deploy"
        echo "  REMOTE_HOST=raspberrypi.local REMOTE_USER=pi $0 deploy"
        echo "  REMOTE_HOST=raspberrypi.local $0 logs"
        exit 1
    fi
    
    print_deploy_info
    
    case "${action}" in
        deploy)
            check_prerequisites
            
            local arch=$(detect_pi_arch)
            log_info "Detected architecture: ${arch}"
            
            local binary=$(select_binary "${arch}")
            log_info "Using binary: ${binary}"
            
            create_backup
            stop_service
            create_remote_dir
            deploy_binary "${binary}"
            deploy_config
            create_systemd_service
            start_service
            show_logs
            
            echo ""
            log_info "Deployment completed successfully!"
            log_info "View logs with: ssh ${REMOTE_USER}@${REMOTE_HOST} 'sudo journalctl -u ${SERVICE_NAME} -f'"
            ;;
            
        rollback)
            rollback
            ;;
            
        logs)
            show_logs
            ;;
            
        status)
            ssh "${REMOTE_USER}@${REMOTE_HOST}" "sudo systemctl status ${SERVICE_NAME}"
            ;;
            
        restart)
            log_step "Restarting service..."
            ssh "${REMOTE_USER}@${REMOTE_HOST}" "sudo systemctl restart ${SERVICE_NAME}"
            log_info "Service restarted"
            show_logs
            ;;
            
        *)
            log_error "Unknown action: ${action}"
            echo "Usage: $0 [deploy|rollback|logs|status|restart]"
            exit 1
            ;;
    esac
}

# Run main function with arguments
main "$@"
