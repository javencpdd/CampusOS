#requires -Version 7.4
# Parse all scripts. Exercise pure functions on synthetic data only. No AppX
# registration, actual provider, user profile or Windows trust changes.
$ErrorActionPreference = "Stop"
Set-StrictMode -Version Latest
$deploy = Join-Path $PSScriptRoot "../../deploy/windows"
foreach ($file in Get-ChildItem -LiteralPath $deploy, $PSScriptRoot -Filter "*.ps1") {
    $problems = $null
    $ast = [Management.Automation.Language.Parser]::ParseFile($file.FullName, [ref]$null, [ref]$problems)
    if ($problems.Count -gt 0) { throw "Parsing $($file.Name) failed. $problems" }
    if ($file.Name -in @("Desktop.ps1", "release.ps1", "lifecycle.ps1")) {
        foreach ($node in $ast.EndBlock.Statements) {
            if ($node -is [Management.Automation.Language.FunctionDefinitionAst]) {
                if ($file.Name -eq "lifecycle.ps1" -and $node.Name -ne "Assert-CampusLifecycle") { continue }
                . ([scriptblock]::Create($node.Extent.Text))
            }
        }
    }
}

function Assert-Rejected {
    param([ScriptBlock]$Test)
    try { & $Test | Out-Null } catch { return }
    throw "Expected rejection."
}

$now = Get-Date
$ids = [Security.Cryptography.OidCollection]::new()
[void]$ids.Add([Security.Cryptography.Oid]::new("1.3.6.1.5.5.7.3.1"))
$identity = [PSCustomObject]@{
    HasPrivateKey = $true
    NotBefore = $now.AddDays(-1)
    NotAfter = $now.AddDays(1)
    Extensions = @()
}
Assert-Rejected { Assert-CampusSigningIdentity $identity $now }
$identity.Extensions = @([Security.Cryptography.X509Certificates.X509EnhancedKeyUsageExtension]::new($ids, $false))
Assert-Rejected { Assert-CampusSigningIdentity $identity $now }
[void]$ids.Add([Security.Cryptography.Oid]::new("1.3.6.1.5.5.7.3.3"))
$identity.Extensions = @([Security.Cryptography.X509Certificates.X509EnhancedKeyUsageExtension]::new($ids, $false))
Assert-CampusSigningIdentity $identity $now
Assert-Rejected { Assert-CampusSigningIdentity $identity $now.AddDays(1) }
Assert-Rejected { Assert-CampusSigningIdentity $identity $now.AddDays(-2) }
$identity.HasPrivateKey = $false
Assert-Rejected { Assert-CampusSigningIdentity $identity $now }

Assert-CampusTransition Install $null "1.0.0.0"
Assert-CampusTransition Upgrade "1.0.0.0" "1.1.0.0"
Assert-CampusTransition Rollback "1.1.0.0" "1.0.0.0"
Assert-Rejected { Assert-CampusTransition Install "1.0.0.0" "2.0.0.0" }
Assert-Rejected { Assert-CampusTransition Upgrade "1.0.0.0" "1.0.0.0" }
Assert-Rejected { Assert-CampusTransition Upgrade "2.0.0.0" "1.0.0.0" }
Assert-Rejected { Assert-CampusTransition Rollback $null "1.0.0.0" }
Assert-Rejected { Assert-CampusTransition Rollback "1.0.0.0" "1.1.0.0" }

$cycle = @(
    foreach ($v in @("1.0.0.0", "1.1.0.0", "1.0.0.0", "1.1.0.0")) {
        [ordered]@{ version = $v; isolation = "passed"; peakDesktopBytes = 1024L; startupAndProbeMs = 123L }
    }
)
Assert-CampusLifecycle $cycle
Assert-Rejected { Assert-CampusLifecycle $cycle[0..2] }
Assert-Rejected { Assert-CampusLifecycle $cycle[1,0,3,2] }
Assert-Rejected { Assert-CampusLifecycle $cycle[0,1,1,1] }
Assert-Rejected { Assert-CampusLifecycle $cycle[0,1,0,0] }
$cycle[3].isolation = "failed"
Assert-Rejected { Assert-CampusLifecycle $cycle }
$cycle[3].isolation = "passed"
$cycle[0].peakDesktopBytes = 0
Assert-Rejected { Assert-CampusLifecycle $cycle }

function Get-AuthenticodeSignature {
    param([string]$LiteralPath)
    return [PSCustomObject]@{
        Status = $LiteralPath
        SignerCertificate = [PSCustomObject]@{ Subject = "CN=Test"; RawData = [byte[]](1,2,3) }
    }
}
$pin = [Convert]::ToHexString([Security.Cryptography.SHA256]::HashData([byte[]](1,2,3)))
if ((Get-CampusSigner "Valid" $pin) -ne "CN=Test") { throw "Lost issuer." }
Assert-Rejected { Get-CampusSigner "Valid" ("0" * 64) }
Assert-Rejected { Get-CampusSigner "NotSigned" $pin }
Assert-Rejected { Get-CampusSigner "HashMismatch" $pin }

$xml = [IO.File]::ReadAllText((Join-Path $deploy "AppxManifest.xml")).Replace("@VERSION@", "1.2.3.0").Replace("@PUBLISHER@", "CN=Test")
function Read-SyntheticManifest {
    param([string]$Content, [string]$Owner = "CN=Test")
    $buffer = [IO.MemoryStream]::new()
    try {
        $archive = [IO.Compression.ZipArchive]::new($buffer, "Create", $true)
        $body = $archive.CreateEntry("AppxManifest.xml").Open()
        $data = [Text.Encoding]::UTF8.GetBytes($Content)
        $body.Write($data, 0, $data.Length)
        $body.Dispose()
        $archive.Dispose()
        $buffer.Position = 0
        return Read-CampusIdentity $buffer $Owner
    } finally { $buffer.Dispose() }
}

if ((Read-SyntheticManifest $xml) -ne [version]"1.2.3.0") { throw "Wrong release identity." }
Assert-Rejected { Read-SyntheticManifest $xml "CN=Other" }
Assert-Rejected { Read-SyntheticManifest ($xml.Replace("x64", "arm64")) }
Assert-Rejected { Read-SyntheticManifest ($xml.Replace("CampusOS.Desktop", "CampusOS.Server")) }
Assert-Rejected { Read-SyntheticManifest ($xml.Replace("1.2.3.0", "1.2.3.1")) }

$temp = [IO.Directory]::CreateTempSubdirectory("campusos-msix-check-")
try {
    $dir = $temp.CreateSubdirectory("profiles")
    $site = $dir.CreateSubdirectory("a" * 64)
    $client = $site.CreateSubdirectory("1" * 32)
    $vault = $client.CreateSubdirectory("vault").CreateSubdirectory("Device")
    $credential = Join-Path $vault.FullName (("a" * 32) + ".bin")
    [IO.File]::WriteAllText($credential, "test")
    $metadata = $client.CreateSubdirectory("DraftOwner")
    [IO.File]::WriteAllText((Join-Path $metadata.FullName (("1" * 32) + ".bin")), "draft-label")
    $unknown = Join-Path $dir.FullName "unrecognized.txt"
    [IO.File]::WriteAllText($unknown, "keep")
    Assert-Rejected { Get-CampusProfileEntries $dir }
    if (-not (Test-Path -LiteralPath $credential)) { throw "Failed preflight deleted data." }
    [IO.File]::Delete($unknown)
    $extra = $client.CreateSubdirectory("unrecognized")
    Assert-Rejected { Get-CampusProfileEntries $dir }
    $extra.Delete()
    $deep = $client.CreateSubdirectory("plugins").CreateSubdirectory("c" * 32).CreateSubdirectory("d" * 64)
    [IO.File]::WriteAllText((Join-Path $deep.FullName (("e" * 32) + ".new")), "pending")
    $outside = $temp.CreateSubdirectory("untouched")
    $link = Join-Path $client.FullName "link"
    if ($IsWindows) { New-Item -ItemType Junction -Path $link -Target $outside.FullName | Out-Null }
    else { New-Item -ItemType SymbolicLink -Path $link -Target $outside.FullName | Out-Null }
    Assert-Rejected { Get-CampusProfileEntries $dir }
    Remove-Item -LiteralPath $link
    $entries = @(Get-CampusProfileEntries $dir)
    $saved = $vault.FullName + ".before"
    $original = $vault.FullName
    [IO.Directory]::Move($original, $saved)
    if ($IsWindows) { New-Item -ItemType Junction -Path $original -Target $outside.FullName | Out-Null }
    else { New-Item -ItemType SymbolicLink -Path $original -Target $outside.FullName | Out-Null }
    $decoy = Join-Path $outside.FullName ([IO.Path]::GetFileName($credential))
    [IO.File]::WriteAllText($decoy, "keep")
    $object = @($entries | Where-Object { $_.FullName -eq $credential })
    if ($object.Count -ne 1) { throw "Device is missing from the profile." }
    Assert-Rejected { Remove-CampusProfileEntries $temp $object }
    if (-not [IO.File]::Exists($decoy)) { throw "Deleted outside the profile." }
    [IO.File]::Delete($decoy)
    Remove-Item -LiteralPath $original
    [IO.Directory]::Move($saved, $original)
    Remove-CampusProfileEntries $temp $entries
    if ((Test-Path -LiteralPath $dir.FullName) -or -not (Test-Path -LiteralPath $outside.FullName)) {
        throw "Invalid cleanup result."
    }
} finally { $temp.Delete($true) }
Write-Output "Maintenance policy passed using temporary profiles and test signature metadata."
