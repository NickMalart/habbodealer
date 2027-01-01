@echo off
setlocal
set "KEYSTONE_LOCAL_ENABLED=1"
set "DEV_SERVER_ENABLED=1"
pushd "%~dp0..\clients\Studio"
habbo_client_dev.exe --no-steam --verbose --frames 5 %*
set "RC=%ERRORLEVEL%"
popd
if not defined TEST_BATCH (
    echo.
    echo [15-keystone-local-env] Exit code: %RC%
    pause
)
exit /b %RC%
