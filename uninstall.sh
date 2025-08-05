#!/bin/bash
set -e

# 서비스 중지 및 비활성화
sudo systemctl stop proxy.service || true
sudo systemctl disable proxy.service || true

# 파일 삭제
sudo rm -f /usr/local/bin/proxy-server
sudo rm -f /etc/systemd/system/proxy.service

# systemd 갱신
sudo systemctl daemon-reexec
sudo systemctl daemon-reload

echo "🗑️ proxy.service 제거 완료"
