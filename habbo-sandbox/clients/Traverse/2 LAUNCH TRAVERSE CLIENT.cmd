@echo off
setlocal
title Traverse Town - Client
echo Make sure "1 START TRAVERSE SERVER.cmd" is already running.
set "KEYSTONE_LOCAL_ENABLED=1"
set "DEV_SERVER_ENABLED=1"
set "HABBO_KEYSTONE_PORT=40003"
set "WINDOW_FLAG=--window"
if defined TEST_BATCH set "WINDOW_FLAG="
pushd "%~dp0..\Studio"
habbo_client_dev.exe %WINDOW_FLAG% --no-steam --verbose --realm tt %*
set "RC=%ERRORLEVEL%"
popd
if not "%RC%"=="0" (
    echo.
    echo [Traverse] Client exit code: %RC%
    pause
)
exit /b %RC%
