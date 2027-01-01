#requires -Version 7.4
[CmdletBinding()]
param(
    [string]$Stage,
    [string]$DesktopVersion
)
$ErrorActionPreference = "Stop"
Set-StrictMode -Version Latest
if (-not $IsWindows -or [Environment]::OSVersion.Version.Build -lt 22000 -or
    [Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString() -ne "X64" -or
    [Runtime.InteropServices.RuntimeInformation]::ProcessArchitecture.ToString() -ne "X64" -or
    -not [Environment]::UserInteractive) {
    throw "Use a Windows 11 x64 interactive session."
}
$identity = [Security.Principal.WindowsIdentity]::GetCurrent()
$principal = [Security.Principal.WindowsPrincipal]::new($identity)
if ($principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    throw "Use a standard user session without elevation."
}
$identity.Dispose()
$root = (Resolve-Path (Join-Path $PSScriptRoot "../..")).Path
$run = if ($Stage) { [IO.Path]::GetFullPath($Stage) } else {
    Join-Path $root ("build/windows/acceptance-" + [Guid]::NewGuid().ToString("N"))
}
$extra = if ($DesktopVersion) { @("--version", $DesktopVersion) } else { @() }
& python -B (Join-Path $PSScriptRoot "check.py") --out $run --acceptance @extra
if ($LASTEXITCODE -ne 0) { throw "Desktop staging failed." }
$evidence = Join-Path $run "evidence"
New-Item -ItemType Directory -Path $evidence | Out-Null
$worker = Join-Path $run "isolation/worker"
Copy-Item -LiteralPath (Join-Path $run "app/worker") -Destination $worker -Recurse
# Only public runtime files. Never change permissions on the profile or vault.
& icacls.exe $worker /grant '*S-1-15-2-1:(OI)(CI)(RX)' /T /Q
if ($LASTEXITCODE -ne 0) { throw "Worker read and execute ACL failed." }
$inputs = Join-Path $run "tested-inputs.json"
$inputHash = (Get-FileHash -LiteralPath $inputs -Algorithm SHA256).Hash
& python -B (Join-Path $PSScriptRoot "staged.py") $run
if ($LASTEXITCODE -ne 0) { throw "Native test inputs do not match the staged application." }
$id = [Guid]::NewGuid().ToString("N")
$isolation = Join-Path $run "isolation/CampusOS.Isolation.exe"
$report = & $isolation --native-isolation $id
if ($LASTEXITCODE -ne 0) { throw "Native worker checks failed." }
$report | Set-Content -LiteralPath (Join-Path $evidence "isolation.json") -Encoding utf8
& python -B (Join-Path $PSScriptRoot "plugin_flow.py") $isolation $evidence $id
if ($LASTEXITCODE -ne 0) { throw "Signed plugin scenario failed." }
& python -B (Join-Path $PSScriptRoot "reading.py") (Join-Path $run "window/CampusOS.WindowChecks.exe") $evidence $id
if ($LASTEXITCODE -ne 0) { throw "Window rendering or linked reading scenario failed." }
& python -B (Join-Path $PSScriptRoot "staged.py") $run
if ($LASTEXITCODE -ne 0 -or (Get-FileHash -LiteralPath $inputs -Algorithm SHA256).Hash -ne $inputHash) {
    throw "Native test inputs changed during acceptance."
}
$index = & python -B (Join-Path $PSScriptRoot "native_report.py") $evidence $id (Join-Path $run "isolation/sample.cosuser")
if ($LASTEXITCODE -ne 0 -or -not $index) { throw "Incomplete or inconsistent Windows test output." }
$index | Set-Content -LiteralPath (Join-Path $run "native-summary.json") -Encoding utf8
if (($index | ConvertFrom-Json).highContrast) {
    Write-Warning "System high contrast took priority. Repeat under normal colors for the palette screenshots."
}
Write-Output "Native evidence saved to $evidence"
