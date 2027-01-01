#requires -Version 5.1
# Destructive only in a fresh, disposable local Windows account. The installed
# app, MSIX deployment engine, real signatures and Windows UI Automation are used.
[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$Previous,
    [Parameter(Mandatory)][ValidatePattern("^[a-fA-F0-9]{64}$")][string]$PreviousSha256,
    [Parameter(Mandatory)][string]$Candidate,
    [Parameter(Mandatory)][ValidatePattern("^[a-fA-F0-9]{64}$")][string]$CandidateSha256,
    [Parameter(Mandatory)][ValidatePattern("^[a-fA-F0-9]{64}$")][string]$SignerSha256
)
$ErrorActionPreference = "Stop"
Set-StrictMode -Version Latest
if ([Environment]::OSVersion.Platform -ne "Win32NT" -or [Environment]::OSVersion.Version.Build -lt 22000 -or
    $env:PROCESSOR_ARCHITECTURE -ne "AMD64" -or -not [Environment]::UserInteractive) {
    throw "Requires an interactive Windows 11 x64 environment."
}
$identity = [Security.Principal.WindowsIdentity]::GetCurrent()
try {
    if ([Security.Principal.WindowsPrincipal]::new($identity).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
        throw "Run in a standard-user account."
    }
} finally { $identity.Dispose() }

if ($PSVersionTable.PSEdition -eq "Core") { Import-Module Appx -UseWindowsPowerShell -WarningAction SilentlyContinue }
else { Import-Module Appx }
Add-Type -AssemblyName UIAutomationClient, UIAutomationTypes
$profiles = Join-Path ([Environment]::GetFolderPath("LocalApplicationData")) "CampusOS\profiles"
if ((Get-AppxPackage -Name "CampusOS.Desktop") -or (Test-Path -LiteralPath (Split-Path $profiles)) -or
    (Get-Process -Name "CampusOS.Desktop" -ErrorAction SilentlyContinue)) {
    throw "Use a clean account. Existing installations, profiles and running clients are not allowed."
}

$Candidate = (Resolve-Path -LiteralPath $Candidate).Path
$Previous = (Resolve-Path -LiteralPath $Previous).Path
$helper = Join-Path (Split-Path $Candidate) "Desktop.ps1"
foreach ($file in @($helper, $Candidate, $Previous)) {
    $proof = Get-AuthenticodeSignature -LiteralPath $file
    if ($proof.Status -ne "Valid") { throw "Invalid Authenticode signature." }
    $hash = [Security.Cryptography.SHA256]::Create()
    try { $pin = [BitConverter]::ToString($hash.ComputeHash($proof.SignerCertificate.RawData)).Replace("-", "") }
    finally { $hash.Dispose() }
    if ($pin -ne $SignerSha256) { throw "Unrecognized certificate." }
}
if ((Get-FileHash -LiteralPath $Previous).Hash -ne $PreviousSha256 -or
    (Get-FileHash -LiteralPath $Candidate).Hash -ne $CandidateSha256 -or $CandidateSha256 -eq $PreviousSha256) {
    throw "Need two distinct verified packages."
}

function Wait-CampusCondition {
    param([ScriptBlock]$Condition)
    $deadline = [Diagnostics.Stopwatch]::StartNew()
    while ($deadline.Elapsed.TotalSeconds -lt 45) {
        $value = & $Condition
        if ($value) { return $value }
        Start-Sleep -Milliseconds 250
    }
    throw "Timed out waiting for the installed client."
}

function Find-CampusControl {
    param([Windows.Automation.AutomationElement]$Window, [string]$Id)
    $test = [Windows.Automation.PropertyCondition]::new([Windows.Automation.AutomationElement]::AutomationIdProperty, $Id)
    return Wait-CampusCondition { $Window.FindFirst([Windows.Automation.TreeScope]::Descendants, $test) }
}

function Assert-CampusLifecycle {
    param([object[]]$Checks)
    if ($Checks.Count -ne 4) { throw "Incomplete installation cycle." }
    foreach ($result in $Checks) {
        if ($result.isolation -cne "passed" -or $result.peakDesktopBytes -le 0 -or $result.startupAndProbeMs -le 0) {
            throw "Missing installed application measurements."
        }
    }
    $old = [version]$Checks[0].version
    $new = [version]$Checks[1].version
    if ($old -ge $new -or $old -ne [version]$Checks[2].version -or $new -ne [version]$Checks[3].version) {
        throw "The expected upgrade, rollback and reinstall sequence was not observed."
    }
}

function Test-CampusInstalled {
    $active = Get-AppxPackage -Name "CampusOS.Desktop"
    $timer = [Diagnostics.Stopwatch]::StartNew()
    Start-Process explorer.exe -ArgumentList ("shell:AppsFolder\" + $active.PackageFamilyName + "!Desktop")
    $process = Wait-CampusCondition {
        Get-Process -Name "CampusOS.Desktop" -ErrorAction SilentlyContinue | Where-Object {
            $_.MainWindowHandle -ne 0 -and $_.Path -eq (Join-Path $active.InstallLocation "CampusOS.Desktop.exe")
        } | Select-Object -First 1
    }
    try {
        $window = [Windows.Automation.AutomationElement]::FromHandle($process.MainWindowHandle)
        $expander = Find-CampusControl $window "Diagnostics"
        $expander.GetCurrentPattern([Windows.Automation.ExpandCollapsePattern]::Pattern).Expand()
        $button = Find-CampusControl $window "CheckIsolation"
        $result = Find-CampusControl $window "IsolationResult"
        $button.GetCurrentPattern([Windows.Automation.InvokePattern]::Pattern).Invoke()
        $state = Wait-CampusCondition {
            if ($result.Current.ItemStatus -in @("passed", "failed")) { $result.Current.ItemStatus }
        }
        if ($state -ne "passed") { throw "Installed worker isolation failed." }
        $process.Refresh()
        [ordered]@{
            version = $active.Version.ToString()
            isolation = $state
            peakDesktopBytes = $process.PeakWorkingSet64
            startupAndProbeMs = $timer.ElapsedMilliseconds
        }
    } finally {
        if (-not $process.HasExited) {
            if (-not $process.CloseMainWindow() -or -not $process.WaitForExit(10000)) {
                throw "Close the client manually and inspect the test environment."
            }
        }
        $process.Dispose()
    }
}

$work = Join-Path (Resolve-Path (Join-Path $PSScriptRoot "../..")).Path ("build/windows/lifecycle-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $work | Out-Null
$damaged = Join-Path $work "damaged.msix"
Copy-Item -LiteralPath $Candidate -Destination $damaged
$stream = [IO.File]::Open($damaged, "Open", "ReadWrite", "None")
try {
    $stream.Position = [int64]($stream.Length / 2)
    $byte = $stream.ReadByte()
    $stream.Position--
    $stream.WriteByte($byte -bxor 1)
} finally { $stream.Dispose() }
$rejected = $false
try {
    & $helper -Action Install -Package $damaged -Sha256 $CandidateSha256 -SignerSha256 $SignerSha256
} catch { $rejected = $_.Exception.Message -match "hash mismatch" }
if (-not $rejected -or (Get-AppxPackage -Name "CampusOS.Desktop") -or
    (Get-AuthenticodeSignature -LiteralPath $damaged).Status -eq "Valid") {
    throw "Corrupted package was not rejected."
}
Remove-Item -LiteralPath $damaged
$checks = @()
& $helper -Action Install -Package $Previous -Sha256 $PreviousSha256 -SignerSha256 $SignerSha256
$checks += Test-CampusInstalled
$relative = ("a" * 64) + "\" + ("1" * 32) + "\Preferences"
$parent = Join-Path $profiles $relative
New-Item -ItemType Directory -Path $parent -Force | Out-Null
$marker = Join-Path $parent (([guid]::NewGuid().ToString("N")) + ".bin")
[IO.File]::WriteAllText($marker, "install-fixture")
& $helper -Action Upgrade -Package $Candidate -Sha256 $CandidateSha256 -SignerSha256 $SignerSha256
$checks += Test-CampusInstalled
if ([IO.File]::ReadAllText($marker) -cne "install-fixture") { throw "Upgrade lost retained data." }
& $helper -Action Rollback -Package $Previous -Sha256 $PreviousSha256 -SignerSha256 $SignerSha256
$checks += Test-CampusInstalled
if ([IO.File]::ReadAllText($marker) -cne "install-fixture") { throw "Rollback lost retained data." }
& $helper -Action Uninstall -SignerSha256 $SignerSha256
if ([IO.File]::ReadAllText($marker) -cne "install-fixture") { throw "Uninstall lost retained data." }
& $helper -Action Install -Package $Candidate -Sha256 $CandidateSha256 -SignerSha256 $SignerSha256
$checks += Test-CampusInstalled
if ([IO.File]::ReadAllText($marker) -cne "install-fixture") { throw "Reinstall lost retained data." }
Assert-CampusLifecycle $checks
& $helper -Action Uninstall -SignerSha256 $SignerSha256 -ClearLocalData
if ((Test-Path -LiteralPath $profiles) -or (Get-AppxPackage -Name "CampusOS.Desktop")) {
    throw "Cleanup incomplete."
}
[ordered]@{
    os = [Environment]::OSVersion.Version.ToString()
    standardUser = $true
    previousSha256 = $PreviousSha256
    candidateSha256 = $CandidateSha256
    signerSha256 = $SignerSha256
    damageDenied = $true
    retained = $true
    removed = $true
    checks = $checks
} | ConvertTo-Json -Depth 5 | Set-Content -LiteralPath (Join-Path $work "lifecycle.json") -Encoding UTF8
Write-Output "Lifecycle evidence saved to $work"
