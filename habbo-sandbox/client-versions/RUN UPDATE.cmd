@echo off
setlocal
cd /d "%~dp0.."
call "%~dp0..\update-client.cmd" %*
set "EXIT_CODE=%ERRORLEVEL%"
echo.
pause
exit /b %EXIT_CODE%
