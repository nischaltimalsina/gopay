#!/usr/bin/env bash
# hsm-init.sh — Initialize SoftHSM2 for development
# This script creates a token slot and generates the root master key placeholder.
# For production, use YubiHSM2 with a proper key ceremony.

set -euo pipefail

SLOT_LABEL="gopay"
USER_PIN="1234"
SO_PIN="5678"
TOKEN_DIR="${SOFTHSM2_CONF:-/etc/softhsm2.conf}"

echo "=== SoftHSM2 Development Setup ==="
echo ""

# Check if softhsm2-util is available
if ! command -v softhsm2-util &>/dev/null; then
    echo "ERROR: softhsm2-util not found."
    echo "Install with: brew install softhsm (macOS) or apt install softhsm2 (Ubuntu)"
    exit 1
fi

# Show current config
echo "SoftHSM2 config: $(softhsm2-util --version 2>&1 || true)"
echo ""

# Initialize token (ignore error if already exists)
echo "Initializing token slot..."
softhsm2-util --init-token --free --label "$SLOT_LABEL" --pin "$USER_PIN" --so-pin "$SO_PIN" 2>/dev/null && \
    echo "Token '$SLOT_LABEL' initialized." || \
    echo "Token '$SLOT_LABEL' already exists (skipping init)."

echo ""

# List slots
echo "Available slots:"
softhsm2-util --show-slots

echo ""
echo "=== SoftHSM2 Ready ==="
echo "Token label: $SLOT_LABEL"
echo "User PIN:    $USER_PIN  (development only!)"
echo "SO PIN:      $SO_PIN    (development only!)"
echo ""
echo "WARNING: These PINs are for development only."
echo "Production uses YubiHSM2 with a proper key ceremony."
