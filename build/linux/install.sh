#!/usr/bin/env bash
set -euo pipefail

# syncthat-agent Linux installer
# This script is generated per-agent by syncthat-admin and contains
# the agent binary, certificates, and configuration embedded as a
# self-extracting payload.

INSTALL_DIR="/opt/syncthat"
CONFIG_DIR="/etc/syncthat"
STATE_DIR="/var/lib/syncthat"
SERVICE_NAME="syncthat-agent"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

echo "=== syncthat-agent installer ==="

# Check root
if [[ $EUID -ne 0 ]]; then
    echo "Error: this installer must be run as root" >&2
    exit 1
fi

# Create directories
mkdir -p "$INSTALL_DIR" "$CONFIG_DIR" "$STATE_DIR"

# Install binary
echo "Installing agent binary..."
cp "$SCRIPT_DIR/syncthat-agent" "$INSTALL_DIR/syncthat-agent"
chmod 755 "$INSTALL_DIR/syncthat-agent"

# Install certificates
echo "Installing certificates..."
cp "$SCRIPT_DIR/swarm_ca.crt" "$CONFIG_DIR/swarm_ca.crt"
cp "$SCRIPT_DIR/agent.crt" "$CONFIG_DIR/agent.crt"
cp "$SCRIPT_DIR/agent.key" "$CONFIG_DIR/agent.key"
chmod 644 "$CONFIG_DIR/swarm_ca.crt" "$CONFIG_DIR/agent.crt"
chmod 600 "$CONFIG_DIR/agent.key"

# Install config
echo "Installing configuration..."
cp "$SCRIPT_DIR/agent.yaml" "$CONFIG_DIR/agent.yaml"
chmod 644 "$CONFIG_DIR/agent.yaml"

# Install systemd service
echo "Installing systemd service..."
cp "$SCRIPT_DIR/syncthat-agent.service" /etc/systemd/system/
systemctl daemon-reload
systemctl enable "$SERVICE_NAME"
systemctl start "$SERVICE_NAME"

echo "=== Installation complete ==="
echo "Agent service: systemctl status $SERVICE_NAME"
echo "Config: $CONFIG_DIR/agent.yaml"
echo "Logs: journalctl -u $SERVICE_NAME -f"
