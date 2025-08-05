#!/bin/bash
set -e

# Go proxy 빌드
go build -o proxy-server main.go

# 바이너리 이동
sudo mv proxy-server /usr/local/bin/

# 서비스 파일 설치
sudo tee /etc/systemd/system/proxy.service > /dev/null <<EOF
[Unit]
Description=Go Reverse Proxy Server
After=network.target

[Service]
ExecStart=/usr/local/bin/proxy-server
Restart=always
User=root
Environment=PORT=80
WorkingDirectory=/usr/local/bin
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
EOF

# systemd 등록 및 실행
sudo systemctl daemon-reexec
sudo systemctl daemon-reload
sudo systemctl enable proxy.service
sudo systemctl restart proxy.service

echo "✅ proxy.service 설치 및 실행 완료"
