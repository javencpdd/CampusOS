#requires -Version 7.4
# Compile the actual unsigned MSIX with the platform SDK. No signing identity,
# interactive session, installation or elevation is used on the build agent.
[CmdletBinding()]
param([string]$SdkBin)
$ErrorActionPreference = "Stop"
Set-StrictMode -Version Latest
if (-not $IsWindows) { throw "Use the x64 Windows SDK." }
if (-not $SdkBin) {
    $kits = Join-Path ${env:ProgramFiles(x86)} "Windows Kits\10\bin"
    $found = Get-ChildItem -LiteralPath $kits -Directory |
        Where-Object { $_.Name -match '^10\.0\.\d+\.0$' -and [version]$_.Name -ge [version]"10.0.22000.0" -and
            (Test-Path -LiteralPath (Join-Path $_.FullName "x64/makeappx.exe")) } |
        Sort-Object { [version]$_.Name } -Descending | Select-Object -First 1
    if (-not $found) { throw "No Windows 11 SDK was found." }
    $SdkBin = Join-Path $found.FullName "x64"
}
$tool = (Get-Item -LiteralPath (Join-Path $SdkBin "makeappx.exe")).FullName
$deploy = Join-Path $PSScriptRoot "../../deploy/windows/bundle.py"
$work = Join-Path $PSScriptRoot ("../../build/windows/pack-" + [guid]::NewGuid().ToString("N"))
$stage = Join-Path $work "test"
$layout = Join-Path $work "layout"
$inventory = Join-Path $work "inventory.json"
$msix = Join-Path $work "unsigned-test.msix"
& (Join-Path $PSScriptRoot "maintenance.ps1")
& python -B (Join-Path $PSScriptRoot "check.py") --out $stage --acceptance --version 1.0.0.0
if ($LASTEXITCODE -ne 0) { throw "Windows cross-check failed." }
& python -B $deploy prepare --app (Join-Path $stage "app") --layout $layout --inventory $inventory --version 1.0.0.0 --publisher "CN=CampusOS Offline Test"
if ($LASTEXITCODE -ne 0) { throw "Preparing desktop test files failed." }
& $tool pack /d $layout /p $msix /h SHA256 /no
if ($LASTEXITCODE -ne 0) { throw "Packing desktop test files failed." }
& python -B $deploy verify --inventory $inventory --msix $msix
if ($LASTEXITCODE -ne 0) { throw "Examining the test MSIX failed." }
Write-Output "Windows SDK accepted the unsigned test layout. Do not distribute or install this fixture."
