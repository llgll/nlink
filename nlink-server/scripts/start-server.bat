@echo off
chcp 65001 >nul 2>&1
cd /d "%~dp0\.."
echo ========================================
echo   NLink Server Starting...
echo   Logs: logs\server.log
echo   Press Ctrl+C to stop
echo ========================================
echo.
go run cmd/server/main.go -config configs/config.yaml
echo.
echo ========================================
echo   NLink Server Stopped.
echo ========================================
pause
