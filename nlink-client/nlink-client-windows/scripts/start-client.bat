@echo off
chcp 65001 >nul 2>&1
cd /d "%~dp0\.."
echo ========================================
echo   NLink Client Starting...
echo   Press Ctrl+C to stop
echo ========================================
echo.
go run ./cmd/main.go start --token 059d420ed5b8e2eab7f266c958b8b8dcb4effd15a74ce0f40f2da6f09a3350c0
echo.
echo ========================================
echo   NLink Client Stopped.
echo ========================================
pause
