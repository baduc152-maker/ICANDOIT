#!/usr/bin/env bash
# Build file DatMatKhau.exe (một file duy nhất, chạy ngay trên Windows 10/11 64-bit).
# Chạy được trên Linux/macOS/Windows(Git Bash) có cài Go:  bash exe/build.sh
set -euo pipefail
cd "$(dirname "$0")"
go run github.com/akavel/rsrc@v0.10.2 -manifest app.manifest -arch amd64 -o rsrc_windows_amd64.syso
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H windowsgui" -o ../dist/DatMatKhau.exe .
echo "Đã tạo: $(cd .. && pwd)/dist/DatMatKhau.exe"
