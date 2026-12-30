@echo off
set "HUB=%~dp0"
certutil -addstore -f ROOT "%HUB%certs\localdev_ca.pem" >nul 2>&1
powershell -NoProfile -ExecutionPolicy Bypass -Command "Set-Content -Path $env:windir\System32\drivers\etc\hosts -Value '127.0.0.1       localhost','127.0.0.2 game-ous.habbo.com' -Encoding ASCII -Force"
ipconfig /flushdns >nul 2>&1
exit /b
