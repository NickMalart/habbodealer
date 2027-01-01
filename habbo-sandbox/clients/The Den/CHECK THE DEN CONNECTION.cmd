@echo off
setlocal
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0launch-the-den.ps1" -PreflightOnly
set "RC=%ERRORLEVEL%"
echo.
if "%RC%"=="0" (
    echo Preflight passed. This checks local configuration only; it does not prove the remote Den server is online.
) else (
    echo Preflight failed. Read the message above before launching.
)
pause
exit /b %RC%
