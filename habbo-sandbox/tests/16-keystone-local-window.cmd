@echo off
setlocal
set "SCRIPT_DIR=%~dp0"
set "KEYSTONE_LOCAL_ENABLED=1"
set "DEV_SERVER_ENABLED=1"
if defined TEST_BATCH (
    powershell -NoProfile -ExecutionPolicy Bypass -Command ^
        "Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public struct RECT { public int Left; public int Top; public int Right; public int Bottom; } public class Win32Rect { [DllImport(\"user32.dll\")] public static extern bool GetWindowRect(IntPtr hWnd, out RECT lpRect); }';" ^
        "$studio = Join-Path '%SCRIPT_DIR%' '..\clients\Studio';" ^
        "$exe = Join-Path $studio 'habbo_client_dev.exe';" ^
        "$out = Join-Path $env:TEMP ('habbo_keystone_local_out_' + $PID + '.txt');" ^
        "$err = Join-Path $env:TEMP ('habbo_keystone_local_err_' + $PID + '.txt');" ^
        "$p = Start-Process -FilePath $exe -ArgumentList '--window','--no-steam','--verbose' -WorkingDirectory $studio -RedirectStandardOutput $out -RedirectStandardError $err -PassThru;" ^
        "$deadline = (Get-Date).AddSeconds(6); $title = ''; $size = ''; $hwnd = [IntPtr]::Zero;" ^
        "while (-not $p.HasExited -and (Get-Date) -lt $deadline) { Start-Sleep -Milliseconds 250; $p.Refresh(); if ($p.MainWindowHandle -ne [IntPtr]::Zero) { $hwnd = $p.MainWindowHandle; $title = $p.MainWindowTitle; Start-Sleep -Milliseconds 1000; $p.Refresh(); if ($p.MainWindowTitle) { $title = $p.MainWindowTitle }; $r = New-Object RECT; if ([Win32Rect]::GetWindowRect($hwnd, [ref]$r)) { $size = ([string]($r.Right - $r.Left)) + 'x' + ([string]($r.Bottom - $r.Top)) }; break } }" ^
        "Write-Output ('[studio-check] MainWindowTitle=' + $title);" ^
        "Write-Output ('[studio-check] MainWindowSize=' + $size);" ^
        "if (-not $p.HasExited) { $p.CloseMainWindow() | Out-Null; if (-not $p.WaitForExit(3000)) { $p.Kill(); $p.WaitForExit(2000) | Out-Null } }" ^
        "if (Test-Path $out) { Get-Content $out; Remove-Item $out -Force };" ^
        "if (Test-Path $err) { Get-Content $err; Remove-Item $err -Force };" ^
        "if ($hwnd -ne [IntPtr]::Zero) { exit 0 } else { exit 1 }"
    exit /b %ERRORLEVEL%
)
pushd "%SCRIPT_DIR%..\clients\Studio"
habbo_client_dev.exe --window --no-steam --verbose %*
set "RC=%ERRORLEVEL%"
popd
if not "%RC%"=="0" (
    echo.
    echo [16-keystone-local-window] Exit code: %RC%
    pause
)
exit /b %RC%
