# Habbo-GEarth preflight check. Run via CHECK.cmd (double-click).
$ErrorActionPreference = 'SilentlyContinue'
$hub = $PSScriptRoot
if (-not $hub) { $hub = (Get-Location).Path }

$problems = New-Object System.Collections.ArrayList
function Line($status,$name,$detail){
  $color = 'Gray'
  if ($status -eq 'OK')   { $color = 'Green' }
  if ($status -eq 'FAIL') { $color = 'Red' }
  if ($status -eq 'WARN') { $color = 'Yellow' }
  $tag = "[ $status ]".PadRight(9)
  Write-Host $tag -ForegroundColor $color -NoNewline
  Write-Host (" " + $name)
  if ($detail) { Write-Host ("            " + $detail) -ForegroundColor DarkGray }
}
function Problem($what){ [void]$problems.Add($what) }

function Find-Python {
  foreach ($c in @("$env:LOCALAPPDATA\Microsoft\WindowsApps\python.exe","$env:LOCALAPPDATA\Microsoft\WindowsApps\pythonw.exe")) {
    if (Test-Path $c) { return $c }
  }
  $p=(Get-Command python.exe -EA SilentlyContinue).Source;  if ($p){return $p}
  $p=(Get-Command pythonw.exe -EA SilentlyContinue).Source; if ($p){return $p}
  return $null
}

Write-Host ""
Write-Host "==================================================" -ForegroundColor Cyan
Write-Host "   Habbo-GEarth  -  system check" -ForegroundColor Cyan
Write-Host "   Folder: $hub" -ForegroundColor DarkGray
Write-Host "==================================================" -ForegroundColor Cyan
Write-Host ""

# 1. Bundle files present
$need = @('RUN.cmd','control-panel.ps1','_admin.cmd','mux_dynamic.py','G-Earth-multi.jar')
foreach ($f in $need) {
  if (Test-Path (Join-Path $hub $f)) { Line 'OK' "Bundle file: $f" }
  else { Line 'FAIL' "Bundle file MISSING: $f"; Problem "Missing file '$f' - the folder is incomplete. Re-copy the whole Habbo-GEarth folder." }
}

# 2. Bundled Java
$javaw = Join-Path $hub 'jre\bin\javaw.exe'
$javaexe = Join-Path $hub 'jre\bin\java.exe'
if (Test-Path $javaw) {
  $v = (& $javaexe -version 2>&1 | Select-Object -First 1)
  Line 'OK' "Bundled Java present" "$v"
} else {
  Line 'FAIL' "Bundled Java MISSING (jre\bin\javaw.exe)"; Problem "The bundled 'jre' folder is missing or incomplete. Re-copy the Habbo-GEarth folder."
}

# 3. Certificates
$certs = @('localdev_ca.pem','localdev_ca_key.pem','game_cert.pem','game_key.pem','client_cert.pem','client_key.pem')
$missingCerts = @()
foreach ($c in $certs) { if (-not (Test-Path (Join-Path $hub "certs\$c"))) { $missingCerts += $c } }
if ($missingCerts.Count -eq 0) { Line 'OK' "Certificates present (6 files in certs\)" }
else { Line 'FAIL' ("Missing certs: " + ($missingCerts -join ', ')); Problem ("Missing certificate files in certs\: " + ($missingCerts -join ', ') + ". Re-copy the folder; without these the proxy cannot do TLS/mTLS.") }

# 4. Python
$py = Find-Python
if ($py) {
  $pv = (& $py --version 2>&1)
  Line 'OK' "Python 3 found" "$py  ($pv)"
} else {
  Line 'FAIL' "Python 3 NOT found"; Problem "Python 3 is not installed. The proxy (mux_dynamic.py) needs it. Install Python 3 from https://www.python.org/downloads/ (tick 'Add python.exe to PATH'), then re-run this check."
}

# 5. Habbo Origins installed
$habbo = @(
  'C:\Program Files (x86)\Steam\steamapps\common\Habbo Hotel Origins\habbo-origins-windows-x86_64\habbo_client.exe'
)
$habboFound = $false
foreach ($h in $habbo) { if (Test-Path $h) { $habboFound = $true; Line 'OK' "Habbo Origins (Keystone) client found" "$h"; break } }
if (-not $habboFound) {
  # try to locate it anywhere under common Steam libs
  $alt = Get-ChildItem -Path 'C:\','D:\','E:\' -Filter 'habbo_client.exe' -Recurse -ErrorAction SilentlyContinue -Depth 6 | Select-Object -First 1
  if ($alt) { Line 'OK' "Habbo Origins client found (non-default path)" "$($alt.FullName)" }
  else { Line 'WARN' "Habbo Origins client not found at the usual Steam path"; Problem "Could not find habbo_client.exe. Make sure Habbo Origins is installed via Steam (app id 3809900). If it's on another drive this check may just not see it." }
}

# 6. CA trusted in Windows Root store
$caOut = (certutil -store ROOT 2>&1 | Out-String)
if ($caOut -match 'GEarth Local Dev CA') { Line 'OK' "Our CA is trusted in Windows Root store" }
else { Line 'WARN' "Our CA not yet in the Windows Trusted Root store" ; Problem "The local CA isn't trusted yet. This is set up automatically the first time you run RUN.cmd and approve the admin (UAC) prompt." }

# 7. hosts file entry
$hosts = "$env:windir\System32\drivers\etc\hosts"
$hostsTxt = (Get-Content $hosts -ErrorAction SilentlyContinue | Out-String)
if ($hostsTxt -match 'game-ous\.habbo\.com') { Line 'OK' "hosts file redirect is in place (game-ous.habbo.com)" }
else { Line 'WARN' "hosts file redirect not set yet" ; Problem "The hosts redirect isn't set. It's added automatically the first time you run RUN.cmd and approve the admin (UAC) prompt." }

# 8. Internet reachability to packet-name API (needed so injection names like WAVE resolve)
$net = $false
try {
  $r = Invoke-WebRequest -Uri 'https://api.sulek.dev/releases?variant=shockwave-windows' -UseBasicParsing -TimeoutSec 12
  if ($r.StatusCode -eq 200) { $net = $true }
} catch {}
if ($net) { Line 'OK' "Packet-name service reachable (api.sulek.dev)" "needed so G-Earth can resolve names like WAVE" }
else { Line 'WARN' "Could not reach api.sulek.dev" ; Problem "The packet-name service wasn't reachable. Check your internet/firewall. Without it, G-Earth can't map names (e.g. WAVE) to packet ids, so injection by name won't work." }

# 9. instances folder writable
$inst = Join-Path $hub 'instances'
try {
  if (-not (Test-Path $inst)) { New-Item -ItemType Directory -Path $inst -Force | Out-Null }
  $t = Join-Path $inst '.writetest'; 'x' | Out-File $t -Force; Remove-Item $t -Force
  Line 'OK' "instances\ folder is writable"
} catch { Line 'WARN' "instances\ folder not writable" ; Problem "Can't write to the instances\ folder. Move the bundle somewhere your user can write (e.g. under C:\Users\$env:USERNAME\)." }

Write-Host ""
Write-Host "==================================================" -ForegroundColor Cyan
if ($problems.Count -eq 0) {
  Write-Host "  RESULT: ALL GOOD - you're ready to run RUN.cmd" -ForegroundColor Green
} else {
  Write-Host ("  RESULT: " + $problems.Count + " thing(s) to look at:") -ForegroundColor Yellow
  Write-Host ""
  $i = 1
  foreach ($p in $problems) { Write-Host ("  $i. $p") -ForegroundColor White; $i++ }
}
Write-Host "==================================================" -ForegroundColor Cyan
Write-Host ""
Read-Host "Press Enter to close"
