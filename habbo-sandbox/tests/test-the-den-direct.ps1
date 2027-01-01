[CmdletBinding()]
param(
    [string]$OfficialRoot = 'D:\SteamLibrary\steamapps\common\Habbo Hotel Origins\habbo-origins-windows-x86_64'
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$workspaceRoot = Split-Path $PSScriptRoot -Parent
$launcherPath = Join-Path $workspaceRoot 'clients\The Den\launch-the-den.ps1'
$fixtures = @()
$mockRoot = $null
$environmentNames = @(
    'DEV_SERVER_ENABLED',
    'HABBO_REMOTE_TLS',
    'HABBO_FURNITURE_CONTENT_BASE',
    'KEYSTONE_LOCAL_ENABLED',
    'HABBO_KEYSTONE_CA',
    'HABBO_KEYSTONE_PORT',
    'HABBO_SERVER_ROOT',
    'HABBO_DATA_ROOT',
    'HABBO_RUNTIME_PACK',
    'HABBO_SCRIPT_BUNDLE',
    'HABBO_ASSET_BUNDLE_KEY'
)
$oldEnvironment = @{}

function New-HostsFixture {
    param([string[]]$Lines)

    $path = [System.IO.Path]::GetTempFileName()
    Set-Content -LiteralPath $path -Value $Lines -Encoding ASCII
    return $path
}

function Invoke-DirectPreflight {
    param([string]$HostsPath)

    # Expected negative cases write their refusal to stderr. Do not let the
    # parent script's Stop preference turn that expected output into a throw.
    $ErrorActionPreference = 'Continue'
    $output = @(& powershell.exe -NoProfile -ExecutionPolicy Bypass -File $launcherPath `
        -PreflightOnly -OfficialRoot $OfficialRoot -HostsPath $HostsPath 2>&1)
    $exitCode = $LASTEXITCODE
    return [pscustomobject]@{
        ExitCode = $exitCode
        Output = ($output | Out-String)
    }
}

function Assert-PreflightPass {
    param(
        [string]$Name,
        [string]$HostsPath
    )

    $result = Invoke-DirectPreflight -HostsPath $HostsPath
    if ($result.ExitCode -ne 0) {
        throw "FAIL: $Name`n$($result.Output)"
    }
    if ($result.Output -notmatch 'preflight passed') {
        throw "FAIL: $Name did not report a successful preflight`n$($result.Output)"
    }
    Write-Host "PASS: $Name"
}

function Assert-PreflightBlocked {
    param(
        [string]$Name,
        [string]$HostsPath
    )

    $result = Invoke-DirectPreflight -HostsPath $HostsPath
    if ($result.ExitCode -eq 0 -or $result.Output -notmatch 'Refusing direct launch') {
        throw "FAIL: $Name was not blocked`n$($result.Output)"
    }
    Write-Host "PASS: $Name"
}

try {
    $clean = New-HostsFixture @(
        '127.0.0.1 localhost',
        '127.0.0.2 game-ous.habbo.com'
    )
    $fixtures += $clean
    Assert-PreflightPass -Name 'clean hosts file allows The Den and ignores other realms' -HostsPath $clean

    $commented = New-HostsFixture @(
        '# 127.0.0.2 game-od.habbo.com',
        '127.0.0.1 localhost # game-od.habbo.com'
    )
    $fixtures += $commented
    Assert-PreflightPass -Name 'commented game-od entries are ignored' -HostsPath $commented

    $redirected = New-HostsFixture @(
        '127.0.0.1 localhost',
        '127.0.0.2 game-od.habbo.com'
    )
    $fixtures += $redirected
    Assert-PreflightBlocked -Name 'active game-od redirect blocks launch' -HostsPath $redirected

    $redirectedInline = New-HostsFixture @(
        '127.0.0.10 GAME-OD.HABBO.COM # old gateway'
    )
    $fixtures += $redirectedInline
    Assert-PreflightBlocked -Name 'case-insensitive inline-comment redirect blocks launch' -HostsPath $redirectedInline

    # Exercise the real process-start path against a mock retail directory.
    # The mock exits before its unreachable client line, so no network is used.
    foreach ($name in $environmentNames) {
        $oldEnvironment[$name] = [System.Environment]::GetEnvironmentVariable($name)
        [System.Environment]::SetEnvironmentVariable($name, 'sentinel')
    }

    $mockRoot = Join-Path ([System.IO.Path]::GetTempPath()) (
        'the-den-direct-' + [System.Guid]::NewGuid().ToString('N'))
    [void](New-Item -ItemType Directory -Path $mockRoot)
    $mockLauncher = Join-Path $mockRoot 'Habbo Origins.cmd'
    $mockClient = Join-Path $mockRoot 'habbo_client.exe'
    $mockCapture = Join-Path $mockRoot 'launch-capture.txt'

    @'
@echo off
setlocal
> "%~dp0launch-capture.txt" (
    echo ARGS=%*
    echo DEV_SERVER_ENABLED=%DEV_SERVER_ENABLED%
    echo HABBO_REMOTE_TLS=%HABBO_REMOTE_TLS%
    echo HABBO_FURNITURE_CONTENT_BASE=%HABBO_FURNITURE_CONTENT_BASE%
    echo KEYSTONE_LOCAL_ENABLED=%KEYSTONE_LOCAL_ENABLED%
    echo HABBO_KEYSTONE_CA=%HABBO_KEYSTONE_CA%
    echo HABBO_KEYSTONE_PORT=%HABBO_KEYSTONE_PORT%
    echo HABBO_SERVER_ROOT=%HABBO_SERVER_ROOT%
    echo HABBO_DATA_ROOT=%HABBO_DATA_ROOT%
    echo HABBO_RUNTIME_PACK=%HABBO_RUNTIME_PACK%
    echo HABBO_SCRIPT_BUNDLE=%HABBO_SCRIPT_BUNDLE%
    echo HABBO_ASSET_BUNDLE_KEY=%HABBO_ASSET_BUNDLE_KEY%
)
exit /b 0
habbo_client.exe --real-boot --window %*
'@ | Set-Content -LiteralPath $mockLauncher -Encoding ASCII
    Set-Content -LiteralPath $mockClient -Value 'not executed' -Encoding ASCII

    $output = @(& powershell.exe -NoProfile -ExecutionPolicy Bypass -File $launcherPath `
        -OfficialRoot $mockRoot 2>&1)
    $exitCode = $LASTEXITCODE
    if ($exitCode -ne 0) {
        throw "FAIL: mock retail launch exited $exitCode`n$($output | Out-String)"
    }
    if (-not (Test-Path -LiteralPath $mockCapture -PathType Leaf)) {
        throw 'FAIL: mock retail launcher did not run'
    }

    $captureLines = @(Get-Content -LiteralPath $mockCapture)
    $expectedCapture = @(
        'ARGS=--realm od',
        'DEV_SERVER_ENABLED=1',
        'HABBO_REMOTE_TLS=1',
        'HABBO_FURNITURE_CONTENT_BASE=https://images.habbo.com/habbo-origins/keystone/',
        'KEYSTONE_LOCAL_ENABLED=',
        'HABBO_KEYSTONE_CA=',
        'HABBO_KEYSTONE_PORT=',
        'HABBO_SERVER_ROOT=',
        'HABBO_DATA_ROOT=',
        'HABBO_RUNTIME_PACK=',
        'HABBO_SCRIPT_BUNDLE=',
        'HABBO_ASSET_BUNDLE_KEY='
    )
    foreach ($expected in $expectedCapture) {
        if ($captureLines -notcontains $expected) {
            throw "FAIL: mock launch missing '$expected'`n$($captureLines | Out-String)"
        }
    }
    Write-Host 'PASS: mock retail launch forwards --realm od and sanitizes the child environment'

    Write-Host 'All The Den direct-launch tests passed. No network connections were attempted.'
} finally {
    foreach ($name in $environmentNames) {
        if ($oldEnvironment.ContainsKey($name)) {
            [System.Environment]::SetEnvironmentVariable($name, $oldEnvironment[$name])
        }
    }
    foreach ($path in $fixtures) {
        Remove-Item -LiteralPath $path -Force -ErrorAction SilentlyContinue
    }
    if ($null -ne $mockRoot -and (Test-Path -LiteralPath $mockRoot -PathType Container)) {
        Get-ChildItem -LiteralPath $mockRoot -File | ForEach-Object {
            Remove-Item -LiteralPath $_.FullName -Force -ErrorAction SilentlyContinue
        }
        Remove-Item -LiteralPath $mockRoot -Force -ErrorAction SilentlyContinue
    }
}
