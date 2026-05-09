@echo off
chcp 65001 >nul 2>&1
cd /d "%~dp0\.."
echo ========================================
echo   NLink Client Starting...
echo   Press Ctrl+C to stop
echo ========================================
echo.
go run ./cmd/main.go start --token 7cfabe0f254c243a3ecbdd897dc2a80a8b2e82e7ab54d64ca99e724e73eeef9e
echo.
echo ========================================
echo   NLink Client Stopped.
echo ========================================
pause
