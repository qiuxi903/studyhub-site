#!/usr/bin/env bash
# 非正常学习 - 一键启动（macOS / Linux / Git Bash）
# 说明：根目录的 studyhub-server.exe 为 Windows 构建；其它系统需用本脚本从源码构建。
set -e
cd "$(dirname "$0")"

if [ ! -f "web/dist/index.html" ]; then
  echo "[提示] 未找到 web/dist，请先执行: cd web && npm install && npm run build"
  exit 1
fi

BIN="studyhub-server"
if [ -f "studyhub-server.exe" ]; then
  BIN="studyhub-server.exe"
else
  (cd server && go build -o ../studyhub-server .)
fi

echo "正在启动 非正常学习 服务: http://127.0.0.1:18090"
exec "./$BIN" "$@"
