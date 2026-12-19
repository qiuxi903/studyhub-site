@echo off
rem 非正常学习 - 一键启动（Windows）
cd /d "%~dp0"
if not exist "web\dist\index.html" (
  echo [提示] 未找到 web\dist，请先执行: cd web && npm install && npm run build
  pause
  exit /b 1
)
start "" cmd /c "timeout /t 1 /nobreak >nul & start http://127.0.0.1:18090"
echo 正在启动 非正常学习 服务: http://127.0.0.1:18090
studyhub-server.exe %*
