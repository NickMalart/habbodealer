@echo off
setlocal
set "SCRIPT_DIR=%~dp0"
pushd "%SCRIPT_DIR%..\clients\Studio"
habbo_client_dev.exe --expedition-shell test:easy --no-steam --verbose --frames 5 %*
set "RC=%ERRORLEVEL%"
popd
if not defined TEST_BATCH (
    echo.
    echo [10-expedition-shell] Exit code: %RC%
    pause
)
exit /b %RC%
