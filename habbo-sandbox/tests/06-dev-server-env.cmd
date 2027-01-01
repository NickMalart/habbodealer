@echo off
setlocal
set "DEV_SERVER_ENABLED=1"
set "HABBO_UNCAP_FPS=0"
pushd "%~dp0..\clients\Studio"
habbo_client_dev.exe --no-steam --verbose --frames 5 %*
set "RC=%ERRORLEVEL%"
popd
if not defined TEST_BATCH (
    echo.
    echo [06-dev-server-env] Exit code: %RC%
    pause
)
exit /b %RC%
