#!/usr/bin/env bash

SERVICE_NAME="goweb"
SERVICE_FILE="/etc/systemd/system/${SERVICE_NAME}.service"

# Create the systemd service file
sudo tee "$SERVICE_FILE" > /dev/null <<EOF
[Unit]
Description=goweb

[Service]
Type=simple
Restart=always
RestartSec=5s
EnvironmentFile=/var/www/html/ilyes/.env
WorkingDirectory=/var/www/html/ilyes
ExecStart=/var/www/html/ilyes/server

[Install]
WantedBy=multi-user.target
EOF

# Reload systemd, enable and start the service
sudo systemctl daemon-reload
sudo systemctl enable "$SERVICE_NAME"
sudo systemctl start "$SERVICE_NAME"
sudo systemctl restart "$SERVICE_NAME"
sudo systemctl restart nginx

echo "Service '$SERVICE_NAME' has been created and started."