@echo off
setlocal EnableDelayedExpansion
pushd "%~dp0"
if not exist "results" mkdir "results"

set "TEST_BATCH=1"
echo Running Habbo Sandbox CLI test suite...
echo.

set "META_FILE=results\_meta.csv"
echo Test,ExitCode,LogFile> "%META_FILE%"

for %%F in (0*.cmd 1*.cmd) do (
    set "BASE=%%~nF"
    set "LOG=results\!BASE!.log"
    echo [RUN] %%F
    call "%%F" > "!LOG!" 2>&1
    set "RC=!ERRORLEVEL!"
    echo       -^> exit=!RC!
    echo %%F,!RC!,!BASE!.log>> "%META_FILE%"
)

powershell -NoProfile -ExecutionPolicy Bypass -Command "$dir=(Get-Location).Path; $res=Join-Path $dir 'results'; $meta=Import-Csv (Join-Path $res '_meta.csv'); $rows=@(); $details=@(); $pass=0; $fail=0; foreach($m in $meta){ $logPath=Join-Path $res $m.LogFile; $lines=if(Test-Path $logPath){Get-Content -Encoding UTF8 $logPath}else{@()}; $raw=if(Test-Path $logPath){Get-Content -Encoding UTF8 -Raw $logPath}else{''}; $blocked=if($raw -match 'this build ignores these launch arguments'){'YES'}else{'No'}; $rc=[int]$m.ExitCode; if($rc -eq 0 -and $blocked -eq 'No'){$pass++; $st='PASS'}else{$fail++; $st='FAIL'}; $note=($lines|Where-Object{$_ -match 'opened standalone studio|stage-dump: wrote|MainWindowTitle|cannot open scene|expedition|reached frame'}|Select-Object -First 1); if(-not $note){$note=($lines|Where-Object{$_.Trim() -ne ''}|Select-Object -Last 1)}; if(-not $note){$note='(no output)'}; $note=$note.Trim(); if($note.Length -gt 105){$note=$note.Substring(0,102)+'...'}; $note=$note -replace '\|','\|'; $rows+='| `'+$m.Test+'` | '+$st+' | '+$rc+' | '+$blocked+' | '+$note+' | ['+$m.LogFile+']('+$m.LogFile+') |'; $cmdLine=(Get-Content (Join-Path $dir $m.Test)|Where-Object{$_ -match '^\s*habbo_client_dev\.exe'}|Select-Object -First 1); if($cmdLine){$cmdLine=$cmdLine.Trim()}else{$cmdLine=$m.Test}; $details+='### '+[System.IO.Path]::GetFileNameWithoutExtension($m.Test); $details+='- **Command:** `'+$cmdLine+'`'; $details+='- **Status:** '+$st+' (exit code `'+$rc+'`, '+$lines.Count+' log lines)'; $hi=$lines|Where-Object{$_ -match 'studio|frame|stage-dump|stage:|perf:|uncap|dev_server|construction|error|warn|ignore|ugc|room|scene|network|endpoints|MainWindowTitle|MainWindowSize|expedition|mobile|prelogin|moodlight'}|Select-Object -First 8; if($hi){$details+='- **Highlights:**'; foreach($h in $hi){$details+='  - `'+($h.Trim() -replace '`','''')+'`'}}; $details+='' }; $ts=(Get-Date -Format 'yyyy-MM-dd HH:mm:ss'); $md=@('# Habbo Sandbox - Test Run Summary','',('- **Timestamp:** '+$ts),'- **Binary:** `..\clients\Studio\habbo_client_dev.exe`',('- **Results:** '+$pass+' passed, '+$fail+' failed ('+$meta.Count+' total)'),'','## Overview','','| Test | Status | Exit | Allowlist Blocked | Key Output | Log |','| --- | --- | --- | --- | --- | --- |')+$rows+@('','## Per-Test Highlights','')+$details; [System.IO.File]::WriteAllLines((Join-Path $res 'SUMMARY.md'),$md,[System.Text.Encoding]::UTF8); Remove-Item (Join-Path $res '_meta.csv') -Force; Write-Host ''; Write-Host ('Summary written to: '+(Join-Path $res 'SUMMARY.md')); if($fail -gt 0){exit 1}else{exit 0}"
set "SUITE_RC=%ERRORLEVEL%"

popd
if not defined NO_PAUSE (
    echo.
    pause
)
exit /b %SUITE_RC%
