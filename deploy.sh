#!/bin/bash
set -e

# Target VPS connection parameters (can be overridden)
VPS_USER=${VPS_USER:-"ubuntu"}
VPS_IP=${VPS_IP:-"127.0.0.1"} 
TARGET_DIR="/var/www/tasks"

echo "=== 1. Compiling stand-alone Go server for Linux (amd64) ==="
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o server_linux ./cmd/server

if [ "$VPS_IP" = "127.0.0.1" ]; then
    echo "--------------------------------------------------------"
    echo "Notice: VPS_IP is set to default (127.0.0.1)."
    echo "Local cross-compilation completed successfully (built: server_linux)."
    echo "SSH and SCP commands were skipped."
    echo "--------------------------------------------------------"
    echo "To deploy to a real VPS, run:"
    echo "  VPS_IP=your_vps_ip VPS_USER=your_user ./deploy.sh"
    echo "--------------------------------------------------------"
    rm server_linux
    exit 0
fi

echo "=== 2. Backing up active binary on VPS and uploading new version ==="
ssh -o ConnectTimeout=5 $VPS_USER@$VPS_IP "mkdir -p $TARGET_DIR"
ssh $VPS_USER@$VPS_IP "[ -f $TARGET_DIR/server ] && cp $TARGET_DIR/server $TARGET_DIR/server.bak || true"
scp server_linux $VPS_USER@$VPS_IP:$TARGET_DIR/server
scp tasks.env $VPS_USER@$VPS_IP:$TARGET_DIR/tasks.env

echo "=== 3. Uploading and configuring systemd service ==="
scp tasks.service $VPS_USER@$VPS_IP:/tmp/tasks.service
ssh $VPS_USER@$VPS_IP "sudo mv /tmp/tasks.service /etc/systemd/system/tasks.service"

echo "=== 4. Reloading systemd and restarting service ==="
ssh $VPS_USER@$VPS_IP "sudo systemctl daemon-reload && sudo systemctl enable tasks && sudo systemctl restart tasks"

echo "=== 5. Checking service status ==="
ssh $VPS_USER@$VPS_IP "sudo systemctl status tasks"

echo "=== Deployment completed successfully! ==="
rm server_linux
