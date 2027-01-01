@echo off
setlocal
pushd "%~dp0..\clients\Studio"
habbo_client_dev.exe --room --no-steam --verbose --frames 5 %*
set "RC=%ERRORLEVEL%"
popd
if not defined TEST_BATCH (
    echo.
    echo [03-room-mode] Exit code: %RC%
    pause
)
exit /b %RC%
