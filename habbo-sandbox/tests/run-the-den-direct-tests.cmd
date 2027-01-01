@echo off
setlocal
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0test-the-den-direct.ps1" %*
exit /b %ERRORLEVEL%
