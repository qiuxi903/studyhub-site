#!/usr/bin/env bash
# 一键打包 Linux (amd64) 部署包：deploy/studyhub-linux-amd64.tar.gz
# 在 Windows 的 Git Bash 或任意 Linux/macOS 机器上执行：bash deploy/package-linux.sh
set -euo pipefail
cd "$(dirname "$0")/.."

echo "[1/4] 构建前端 (web/dist)..."
(cd web && npm ci --no-audit --no-fund && npm run build)

echo "[2/4] 交叉编译 Linux amd64 后端..."
(cd server && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o ../studyhub-server-linux-amd64 .)

echo "[3/4] 组装部署目录..."
STAGE=$(mktemp -d)
mkdir -p "$STAGE/studyhub/web" "$STAGE/studyhub/deploy"
cp studyhub-server-linux-amd64 "$STAGE/studyhub/studyhub-server"
cp -r web/dist "$STAGE/studyhub/web/dist"
cp deploy/studyhub.service deploy/nginx-studyhub.conf "$STAGE/studyhub/deploy/"
cp README.md "$STAGE/studyhub/" 2>/dev/null || true

echo "[4/4] 压缩为 deploy/studyhub-linux-amd64.tar.gz ..."
tar -czf deploy/studyhub-linux-amd64.tar.gz -C "$STAGE" studyhub
rm -rf "$STAGE" studyhub-server-linux-amd64
ls -lh deploy/studyhub-linux-amd64.tar.gz
echo "完成：上传并解压到 /opt/ ，然后按 README「部署指南」启动。"
