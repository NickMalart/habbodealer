@echo off
setlocal
set "HABBO_CONSTRUCTION_CREW=1"
pushd "%~dp0..\clients\Studio"
habbo_client_dev.exe --no-steam --verbose --frames 5 %*
set "RC=%ERRORLEVEL%"
popd
if not defined TEST_BATCH (
    echo.
    echo [07-construction-crew-env] Exit code: %RC%
    pause
)
exit /b %RC%
