@echo off
setlocal
set "SCRIPT_DIR=%~dp0"
set "DUMP_PATH=%SCRIPT_DIR%results\stage-dump.txt"
if not exist "%SCRIPT_DIR%results" mkdir "%SCRIPT_DIR%results"
pushd "%SCRIPT_DIR%..\clients\Studio"
habbo_client_dev.exe --dump-stage "%DUMP_PATH%" --no-steam --verbose --frames 5 %*
set "RC=%ERRORLEVEL%"
popd
if not defined TEST_BATCH (
    echo.
    echo [04-dump-stage] Exit code: %RC%
    pause
)
exit /b %RC%
