@echo off
setlocal
cd /d "%~dp0"
if "%~1"=="" (
    python "%~dp0tests\update_client_ui.py"
) else (
    python "%~dp0tests\update_client.py" %*
)
exit /b %ERRORLEVEL%
