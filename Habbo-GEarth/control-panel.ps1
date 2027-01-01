# Habbo G-Earth - single self-contained app. Admin setup, runs the multiplexer (hidden),
# opens patched G-Earth instances on demand, tracks them by process (reliable), and does
# NOT tear down running sessions when you just close the window. Portable (own folder).
$ErrorActionPreference = 'SilentlyContinue'
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing

$HUB   = $PSScriptRoot
$CFG   = Join-Path $HUB 'config.txt'
$MUXPY = Join-Path $HUB 'mux_dynamic.py'
$MAX   = 8
$script:slots = @{}   # slot(int) -> G-Earth process id we launched

function Find-Python {
    foreach ($name in @('pythonw.exe','python.exe')) {
        $p = (Get-Command $name -All -EA SilentlyContinue | Where-Object { $_.Source -and $_.Source -notlike '*\WindowsApps\*' } | Select-Object -First 1).Source
        if ($p) { return $p }
    }
    foreach ($c in @("$env:LOCALAPPDATA\Microsoft\WindowsApps\pythonw.exe","$env:LOCALAPPDATA\Microsoft\WindowsApps\python.exe")) { if (Test-Path $c) { return $c } }
    return 'python'
}
function Find-Java {
    foreach ($c in @((Join-Path $HUB 'jre\bin\javaw.exe'),(Join-Path $HUB 'jre\bin\java.exe'))) { if (Test-Path $c) { return $c } }
    $p=(Get-Command javaw.exe -EA SilentlyContinue).Source; if ($p){return $p}
    return 'java'
}
$PY   = Find-Python
$JAVA = Find-Java

function Load-Jar { if (Test-Path $CFG) { $v=(Get-Content $CFG -Raw).Trim(); if ($v -and (Test-Path $v)) { return $v } }; return (Join-Path $HUB 'G-Earth-multi.jar') }
function Save-Jar($p) { Set-Content -Path $CFG -Value $p -Encoding UTF8 }
$script:JAR = Load-Jar

function Base($i)        { "127.0.0.$(21 + 4*($i-1))" }
function Listen($i)      { "127.0.0.$(22 + 4*($i-1))" }
function IsListening($i) { [bool](Get-NetTCPConnection -State Listen -LocalAddress (Listen $i) -LocalPort 40001 -EA SilentlyContinue) }
function MuxUp           { [bool](Get-NetTCPConnection -State Listen -LocalAddress '127.0.0.2' -LocalPort 40003 -EA SilentlyContinue) }

function Prune { foreach ($k in @($script:slots.Keys)) { if (-not (Get-Process -Id $script:slots[$k] -EA SilentlyContinue)) { $script:slots.Remove($k) } } }
function NextFreeSlot { Prune; for ($i=1;$i -le $MAX;$i++){ if (-not $script:slots.ContainsKey($i)){ return $i } }; return 0 }

function Setup-Needed {
    $caOk=[bool](Get-ChildItem Cert:\LocalMachine\Root -EA SilentlyContinue | Where-Object { $_.Subject -like '*GEarth Local Dev CA*' })
    $hostsOk=$false
    try { $h=Get-Content "$env:windir\System32\drivers\etc\hosts" -Raw -EA Stop; $hostsOk=($h -match '127\.0\.0\.2\s+game-ous\.habbo\.com') } catch {}
    return (-not ($caOk -and $hostsOk))
}
function Ensure-Setup { if (Setup-Needed) { Start-Process -Verb RunAs -Wait -FilePath cmd -ArgumentList '/c',(Join-Path $HUB '_admin.cmd') | Out-Null; Start-Sleep -Milliseconds 300 } }

function Start-Mux {
    foreach ($b in @(@('127.0.0.2',40003),@('127.0.0.10',40003))) { Get-NetTCPConnection -State Listen -LocalAddress $b[0] -LocalPort $b[1] -EA SilentlyContinue | ForEach-Object { Stop-Process -Id $_.OwningProcess -Force -EA SilentlyContinue } }
    Start-Sleep -Milliseconds 300
    Start-Process -FilePath $PY -ArgumentList $MUXPY -WorkingDirectory $HUB -WindowStyle Hidden | Out-Null
}
function Stop-All {
    foreach ($k in @($script:slots.Keys)) { Stop-Process -Id $script:slots[$k] -Force -EA SilentlyContinue }
    $script:slots.Clear()
    # also catch any stray G-Earth we may not be tracking
    Get-CimInstance Win32_Process -Filter "Name='javaw.exe' OR Name='java.exe'" -EA SilentlyContinue | Where-Object { $_.CommandLine -like '*--origins-bind-base*' } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -EA SilentlyContinue }
    Get-NetTCPConnection -State Listen -LocalAddress '127.0.0.2' -LocalPort 40003 -EA SilentlyContinue | ForEach-Object { Stop-Process -Id $_.OwningProcess -Force -EA SilentlyContinue }
}

# ========================= UI =========================
$form=New-Object System.Windows.Forms.Form
$form.Text='Habbo G-Earth'; $form.Size=New-Object System.Drawing.Size(500,480)
$form.StartPosition='CenterScreen'; $form.FormBorderStyle='FixedSingle'; $form.MaximizeBox=$false

$lblMux=New-Object System.Windows.Forms.Label
$lblMux.Location='15,12'; $lblMux.Size='460,22'; $lblMux.Font=New-Object System.Drawing.Font('Segoe UI',10,[System.Drawing.FontStyle]::Bold)
$form.Controls.Add($lblMux)

$lblJarCap=New-Object System.Windows.Forms.Label
$lblJarCap.Location='15,40'; $lblJarCap.Size='460,18'; $lblJarCap.Text='G-Earth to open (use the patched G-Earth-multi.jar):'
$form.Controls.Add($lblJarCap)

$txtJar=New-Object System.Windows.Forms.TextBox
$txtJar.Location='15,60'; $txtJar.Size='360,24'; $txtJar.Text=$script:JAR; $txtJar.ReadOnly=$true
$form.Controls.Add($txtJar)

$btnBrowse=New-Object System.Windows.Forms.Button
$btnBrowse.Location='385,59'; $btnBrowse.Size='90,26'; $btnBrowse.Text='Browse...'
$form.Controls.Add($btnBrowse)

$lblHelp=New-Object System.Windows.Forms.Label
$lblHelp.Location='15,92'; $lblHelp.Size='460,34'
$lblHelp.Text='Click "Open a new G-Earth" once per client. Then open that many Habbo clients and log in - each lands on its own G-Earth.'
$form.Controls.Add($lblHelp)

$list=New-Object System.Windows.Forms.ListBox
$list.Location='15,132'; $list.Size='460,208'; $list.Font=New-Object System.Drawing.Font('Consolas',10)
$form.Controls.Add($list)

$btnOpen=New-Object System.Windows.Forms.Button
$btnOpen.Location='15,350'; $btnOpen.Size='220,48'; $btnOpen.Text='Open a new G-Earth'; $btnOpen.Font=New-Object System.Drawing.Font('Segoe UI',11,[System.Drawing.FontStyle]::Bold)
$form.Controls.Add($btnOpen)

$btnRefresh=New-Object System.Windows.Forms.Button
$btnRefresh.Location='245,350'; $btnRefresh.Size='110,48'; $btnRefresh.Text='Refresh'
$form.Controls.Add($btnRefresh)

$btnStop=New-Object System.Windows.Forms.Button
$btnStop.Location='365,350'; $btnStop.Size='110,48'; $btnStop.Text='Stop all'
$form.Controls.Add($btnStop)

$lblFoot=New-Object System.Windows.Forms.Label
$lblFoot.Location='15,408'; $lblFoot.Size='460,34'; $lblFoot.ForeColor=[System.Drawing.Color]::DimGray
$lblFoot.Text='Ready.'
$form.Controls.Add($lblFoot)

function Redraw {
    Prune
    if (MuxUp) { $lblMux.Text='Engine: RUNNING'; $lblMux.ForeColor=[System.Drawing.Color]::ForestGreen } else { $lblMux.Text='Engine: NOT RUNNING'; $lblMux.ForeColor=[System.Drawing.Color]::Firebrick }
    $list.Items.Clear()
    foreach ($i in ($script:slots.Keys | Sort-Object)) {
        if (IsListening $i) { $st='waiting for a client' } else { $st='in use (client connected)' }
        $list.Items.Add(("G-Earth {0}  -  {1}" -f $i,$st)) | Out-Null
    }
    if ($list.Items.Count -eq 0) { $list.Items.Add('(none open - click "Open a new G-Earth")') | Out-Null }
}

$btnBrowse.Add_Click({
    $dlg=New-Object System.Windows.Forms.OpenFileDialog
    $dlg.Filter='G-Earth jar (*.jar)|*.jar|All files (*.*)|*.*'; $dlg.Title='Select the G-Earth jar to open'
    if (Test-Path $script:JAR) { $dlg.InitialDirectory=(Split-Path $script:JAR) } else { $dlg.InitialDirectory=$HUB }
    if ($dlg.ShowDialog() -eq [System.Windows.Forms.DialogResult]::OK) { $script:JAR=$dlg.FileName; $txtJar.Text=$script:JAR; Save-Jar $script:JAR; $lblFoot.Text='G-Earth jar set.' }
})

$btnOpen.Add_Click({
    if (-not (Test-Path $script:JAR)) { [System.Windows.Forms.MessageBox]::Show("Can't find the G-Earth jar. Click Browse and pick it.",'G-Earth not found')|Out-Null; return }
    if (-not (MuxUp)) { $lblFoot.Text='Starting engine...'; $form.Refresh(); Start-Mux; Start-Sleep -Milliseconds 1200 }
    $slot=NextFreeSlot
    if ($slot -eq 0) { [System.Windows.Forms.MessageBox]::Show("All $MAX instances are open.",'Limit reached')|Out-Null; return }
    $data=Join-Path $HUB "instances\inst$slot"; New-Item -ItemType Directory -Force -Path $data|Out-Null
    $argline=@("-Dgearth.data.dir=$data","-jar",$script:JAR,'--connect','origins','--origins-bind-base',(Base $slot),'--origins-port','40001','--origins-upstream',"127.0.2.$slot`:40001",'--origins-no-hosts')
    $p=Start-Process -FilePath $JAVA -ArgumentList $argline -WorkingDirectory $HUB -PassThru
    if ($p) { $script:slots[$slot]=$p.Id }
    $lblFoot.Text="Opening G-Earth $slot ... it auto-connects on Origins in a few seconds."
    Redraw
})

$btnRefresh.Add_Click({ Redraw })

$btnStop.Add_Click({
    if ([System.Windows.Forms.MessageBox]::Show('Close all G-Earths and stop the engine?','Stop all',[System.Windows.Forms.MessageBoxButtons]::YesNo) -eq [System.Windows.Forms.DialogResult]::Yes) {
        Stop-All; $lblFoot.Text='Stopped. Click "Open a new G-Earth" to start again.'; Start-Sleep -Milliseconds 400; if (-not (MuxUp)) { Start-Mux }; Redraw
    }
})

# Closing the panel does NOT kill sessions. Offer it, default keep-running.
$form.Add_FormClosing({
    $r=[System.Windows.Forms.MessageBox]::Show("Also stop all G-Earths and the engine?`n`nYes = shut everything down`nNo = just close this panel (keep playing)`nCancel = stay open",'Close panel',[System.Windows.Forms.MessageBoxButtons]::YesNoCancel)
    if ($r -eq [System.Windows.Forms.DialogResult]::Cancel) { $_.Cancel=$true }
    elseif ($r -eq [System.Windows.Forms.DialogResult]::Yes) { Stop-All }
})

$timer=New-Object System.Windows.Forms.Timer
$timer.Interval=3000
$timer.Add_Tick({ Redraw })

$form.Add_Shown({
    $lblFoot.Text='Checking setup (approve the admin popup if it appears)...'; $form.Refresh()
    Ensure-Setup
    if (-not (MuxUp)) { $lblFoot.Text='Starting engine...'; $form.Refresh(); Start-Mux; Start-Sleep -Milliseconds 1200 }
    $lblFoot.Text='Ready. Click "Open a new G-Earth" for each client.'
    Redraw; $timer.Start()
})

Redraw
[void]$form.ShowDialog()
