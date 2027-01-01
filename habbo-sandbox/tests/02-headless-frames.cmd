@echo off
setlocal
pushd "%~dp0..\clients\Studio"
habbo_client_dev.exe --no-steam --verbose --frames 5 %*
set "RC=%ERRORLEVEL%"
popd
if not defined TEST_BATCH (
    echo.
    echo [02-headless-frames] Exit code: %RC%
    pause
)
exit /b %RC%
