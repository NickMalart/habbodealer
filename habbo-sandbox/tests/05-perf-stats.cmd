@echo off
setlocal
pushd "%~dp0..\clients\Studio"
habbo_client_dev.exe --perf-stats --perf-interval 2 --no-steam --verbose --frames 6 %*
set "RC=%ERRORLEVEL%"
popd
if not defined TEST_BATCH (
    echo.
    echo [05-perf-stats] Exit code: %RC%
    pause
)
exit /b %RC%
