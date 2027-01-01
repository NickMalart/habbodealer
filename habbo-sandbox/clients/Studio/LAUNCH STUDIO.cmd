@echo off
setlocal
pushd "%~dp0"
habbo_client_dev.exe --ugc-studio --window --no-steam --verbose %*
set "EXIT_CODE=%ERRORLEVEL%"
popd
if not "%EXIT_CODE%"=="0" (
    echo.
    echo Habbo Experience Studio exited with code %EXIT_CODE%.
    pause
)
exit /b %EXIT_CODE%
