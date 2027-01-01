@echo off
setlocal
if defined TEST_BATCH (
    powershell -NoProfile -ExecutionPolicy Bypass -Command ^
        "$studio = Join-Path '%~dp0' '..\clients\Studio';" ^
        "$exe = Join-Path $studio 'habbo_client_dev.exe';" ^
        "$out = Join-Path $env:TEMP ('habbo_studio_out_' + $PID + '.txt');" ^
        "$err = Join-Path $env:TEMP ('habbo_studio_err_' + $PID + '.txt');" ^
        "$p = Start-Process -FilePath $exe -ArgumentList '--ugc-studio','--window','--no-steam','--verbose' -WorkingDirectory $studio -RedirectStandardOutput $out -RedirectStandardError $err -PassThru;" ^
        "$deadline = (Get-Date).AddSeconds(6); $title = '';" ^
        "while (-not $p.HasExited -and (Get-Date) -lt $deadline) { Start-Sleep -Milliseconds 250; $p.Refresh(); if ($p.MainWindowHandle -ne [IntPtr]::Zero) { $title = $p.MainWindowTitle; Start-Sleep -Milliseconds 1000; break } }" ^
        "Write-Output ('[studio-check] MainWindowTitle=' + $title);" ^
        "if (-not $p.HasExited) { $p.CloseMainWindow() | Out-Null; if (-not $p.WaitForExit(3000)) { $p.Kill(); $p.WaitForExit(2000) | Out-Null } }" ^
        "if (Test-Path $out) { Get-Content $out; Remove-Item $out -Force };" ^
        "if (Test-Path $err) { Get-Content $err; Remove-Item $err -Force };" ^
        "if ($title -eq 'Habbo Experience Studio') { exit 0 } else { exit 1 }"
    exit /b %ERRORLEVEL%
)
pushd "%~dp0..\clients\Studio"
habbo_client_dev.exe --ugc-studio --window --no-steam --verbose %*
set "RC=%ERRORLEVEL%"
popd
if not "%RC%"=="0" (
    echo.
    echo [08-ugc-studio-window] Exit code: %RC%
    pause
)
exit /b %RC%
