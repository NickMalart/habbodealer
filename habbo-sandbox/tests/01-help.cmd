@echo off
setlocal
pushd "%~dp0..\clients\Studio"
habbo_client_dev.exe --help --no-steam %*
set "RC=%ERRORLEVEL%"
popd
if not defined TEST_BATCH (
    echo.
    echo [01-help] Exit code: %RC%
    pause
)
exit /b %RC%
