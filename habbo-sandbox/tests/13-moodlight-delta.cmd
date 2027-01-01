@echo off
setlocal
set "SCRIPT_DIR=%~dp0"
pushd "%SCRIPT_DIR%..\clients\Studio"
habbo_client_dev.exe --moodlight-delta --no-steam --verbose --frames 5 %*
set "RC=%ERRORLEVEL%"
popd
if not defined TEST_BATCH (
    echo.
    echo [13-moodlight-delta] Exit code: %RC%
    pause
)
exit /b %RC%
