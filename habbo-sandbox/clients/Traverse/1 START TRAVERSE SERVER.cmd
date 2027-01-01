@echo off
setlocal
title Traverse Town - Local Server (keep this window open)
cd /d "%~dp0"
echo ============================================================
echo  TRAVERSE TOWN - LOCAL SERVER
echo  Keep this window open while playing.
echo  Game: 127.0.0.1:40003   MUS: 127.0.0.1:40002
echo  Press Ctrl+C to stop the server.
echo ============================================================
echo.
python "%~dp0local-origins-server.py"
set "RC=%ERRORLEVEL%"
echo.
echo Traverse server stopped. Exit code: %RC%
pause
exit /b %RC%
