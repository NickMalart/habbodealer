@echo off
setlocal
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0launch-the-den.ps1" %*
set "RC=%ERRORLEVEL%"
if not defined TEST_BATCH (
    if not "%RC%"=="0" (
        echo.
        echo [The Den] Exit code: %RC%
        pause
    )
)
exit /b %RC%
