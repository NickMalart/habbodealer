[CmdletBinding()]
param(
    [string]$OfficialRoot,
    [string]$HostsPath,
    [switch]$PreflightOnly
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

if ([string]::IsNullOrWhiteSpace($OfficialRoot)) {
    if (-not [string]::IsNullOrWhiteSpace($env:HABBO_OFFICIAL_ROOT)) {
        $OfficialRoot = $env:HABBO_OFFICIAL_ROOT
    } else {
        $OfficialRoot = 'D:\SteamLibrary\steamapps\common\Habbo Hotel Origins\habbo-origins-windows-x86_64'
    }
}

# An alternate hosts file is a test hook for offline preflight checks only.
# Real launches always inspect the active Windows hosts file.
if (-not [string]::IsNullOrWhiteSpace($HostsPath) -and -not $PreflightOnly) {
    throw '-HostsPath can only be used together with -PreflightOnly.'
}
if ([string]::IsNullOrWhiteSpace($HostsPath)) {
    $HostsPath = Join-Path $env:windir 'System32\drivers\etc\hosts'
}

$OfficialRoot = [System.IO.Path]::GetFullPath($OfficialRoot)
$HostsPath = [System.IO.Path]::GetFullPath($HostsPath)
$launcher = Join-Path $OfficialRoot 'Habbo Origins.cmd'
$client = Join-Path $OfficialRoot 'habbo_client.exe'

foreach ($path in @($launcher, $client)) {
    if (-not (Test-Path -LiteralPath $path -PathType Leaf)) {
        throw "Retail file not found: $path. Set HABBO_OFFICIAL_ROOT to the unmodified Habbo Origins installation directory."
    }
}

$devRoot = [System.IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..\Studio'))
if ($OfficialRoot.TrimEnd('\').Equals($devRoot.TrimEnd('\'), [System.StringComparison]::OrdinalIgnoreCase)) {
    throw 'The patched studio directory cannot be used for a direct retail launch.'
}

$launcherText = Get-Content -LiteralPath $launcher -Raw
if ($launcherText -match 'habbo_client_dev\.exe' -or
    $launcherText -notmatch '(?im)^\s*habbo_client\.exe\s+--real-boot\s+--window\s+%\*\s*$') {
    throw "Unexpected launcher content in $launcher. Expected the retail habbo_client.exe --real-boot --window %* command."
}

# Refuse the known patched dev runtime even if it was copied and renamed.
$devClient = Join-Path $PSScriptRoot '..\Studio\habbo_client_dev.exe'
if (Test-Path -LiteralPath $devClient -PathType Leaf) {
    $clientHash = (Get-FileHash -LiteralPath $client -Algorithm SHA256).Hash
    $devHash = (Get-FileHash -LiteralPath $devClient -Algorithm SHA256).Hash
    if ($clientHash -eq $devHash) {
        throw 'The selected habbo_client.exe is the patched dev binary. Choose the unmodified retail installation.'
    }
}

function Get-ActiveHostEntry {
    param(
        [string]$Path,
        [string]$Hostname
    )

    if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) {
        throw "Hosts file not found: $Path"
    }

    $lineNumber = 0
    foreach ($rawLine in Get-Content -LiteralPath $Path) {
        $lineNumber++
        $line = ($rawLine -split '#', 2)[0].Trim()
        if (-not $line) {
            continue
        }

        $fields = $line -split '\s+'
        for ($index = 1; $index -lt $fields.Count; $index++) {
            if ($fields[$index] -ieq $Hostname) {
                return [pscustomobject]@{
                    LineNumber = $lineNumber
                    Text = $rawLine
                }
            }
        }
    }
    return $null
}

$redirect = Get-ActiveHostEntry -Path $HostsPath -Hostname 'game-od.habbo.com'
if ($null -ne $redirect) {
    throw "Refusing direct launch: $HostsPath line $($redirect.LineNumber) actively maps game-od.habbo.com ($($redirect.Text)). Remove that override before launching; no files were changed."
}

Write-Host 'The Den direct-launch preflight passed (no network connection attempted).'
Write-Host "  Retail root: $OfficialRoot"
Write-Host "  Retail client: $client"
Write-Host '  Command: Habbo Origins.cmd --realm od'
Write-Host '  Realm: The Den (od) -> game-od.habbo.com'
Write-Host "  Hosts file: $HostsPath (no active game-od.habbo.com entry)"

if ($PreflightOnly) {
    return
}

$clearedEnvironment = @(
    'KEYSTONE_LOCAL_ENABLED',
    'HABBO_KEYSTONE_CA',
    'HABBO_KEYSTONE_PORT',
    'HABBO_SERVER_ROOT',
    'HABBO_DATA_ROOT',
    'HABBO_RUNTIME_PACK',
    'HABBO_SCRIPT_BUNDLE',
    'HABBO_ASSET_BUNDLE_KEY'
)

$startInfo = New-Object System.Diagnostics.ProcessStartInfo
$startInfo.FileName = $env:ComSpec
$startInfo.Arguments = '/d /s /c ""{0}" --realm od"' -f $launcher
$startInfo.WorkingDirectory = $OfficialRoot
$startInfo.UseShellExecute = $false
foreach ($name in $clearedEnvironment) {
    [void]$startInfo.Environment.Remove($name)
}
$startInfo.Environment['DEV_SERVER_ENABLED'] = '1'
$startInfo.Environment['HABBO_REMOTE_TLS'] = '1'
$startInfo.Environment['HABBO_FURNITURE_CONTENT_BASE'] = 'https://images.habbo.com/habbo-origins/keystone/'

Write-Host 'Starting the unmodified retail client for The Den (game-od.habbo.com).'
Write-Host 'Direct connection only; no proxy or packet interception is configured.'
$process = [System.Diagnostics.Process]::Start($startInfo)
if ($null -eq $process) {
    throw 'Windows could not start the retail Habbo Origins launcher.'
}
$process.WaitForExit()
exit $process.ExitCode
