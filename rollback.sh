#!/bin/bash
set -e

VPS_USER=${VPS_USER:-"ubuntu"}
VPS_IP=${VPS_IP:-"127.0.0.1"}
TARGET_DIR="/var/www/tasks"

echo "=== Rollback Tasks Service to Previous Version ==="

if [ "$VPS_IP" = "127.0.0.1" ]; then
    echo "--------------------------------------------------------"
    echo "Notice: VPS_IP is set to default (127.0.0.1)."
    echo "Rollback commands skipped."
    echo "To roll back on a real VPS, run:"
    echo "  VPS_IP=your_vps_ip VPS_USER=your_user ./rollback.sh"
    echo "--------------------------------------------------------"
    exit 0
fi

echo "Restoring backup binary on remote host..."
ssh -o ConnectTimeout=5 $VPS_USER@$VPS_IP "
  if [ -f $TARGET_DIR/server.bak ]; then
    echo 'Backup binary found. Restoring...'
    sudo systemctl stop tasks
    mv $TARGET_DIR/server $TARGET_DIR/server.latest
    cp $TARGET_DIR/server.bak $TARGET_DIR/server
    sudo systemctl start tasks
    echo 'Rollback complete. Checking service status:'
    sudo systemctl status tasks
  else
    echo 'Error: Backup file server.bak not found in $TARGET_DIR!'
    exit 1
  fi
"
