#requires -Version 5.1
# Run the signed copy from a verified release under Windows PowerShell, as the
# current standard user. No downloads, policy overrides or certificate imports.
[CmdletBinding()]
param(
    [Parameter(Mandatory)][ValidateSet("Install", "Upgrade", "Rollback", "Uninstall")][string]$Action,
    [Parameter(Mandatory)][ValidatePattern("^[A-Fa-f0-9]{64}$")][string]$SignerSha256,
    [string]$Package,
    [ValidatePattern("^[A-Fa-f0-9]{64}$")][string]$Sha256,
    [switch]$ClearLocalData
)
Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

function Get-CampusSigner {
    param([string]$File, [string]$Pin)
    $signature = Get-AuthenticodeSignature -LiteralPath $File
    if ($signature.Status -ne "Valid" -or -not $signature.SignerCertificate) {
        throw "Windows rejected the signature."
    }
    $hash = [Security.Cryptography.SHA256]::Create()
    try { $bytes = $hash.ComputeHash($signature.SignerCertificate.RawData) }
    finally { $hash.Dispose() }
    if ([BitConverter]::ToString($bytes).Replace("-", "") -ne $Pin) {
        throw "Unexpected signing identity."
    }
    return $signature.SignerCertificate.Subject
}

function Read-CampusIdentity {
    param([IO.Stream]$Source, [string]$Publisher)
    $zip = [IO.Compression.ZipArchive]::new($Source, [IO.Compression.ZipArchiveMode]::Read, $true)
    try {
        $manifests = @($zip.Entries | Where-Object { $_.FullName -eq "AppxManifest.xml" })
        if ($manifests.Count -ne 1 -or $manifests[0].Length -gt 65536) { throw "Invalid manifest." }
        $settings = [Xml.XmlReaderSettings]::new()
        $settings.DtdProcessing = [Xml.DtdProcessing]::Prohibit
        $settings.XmlResolver = $null
        $settings.MaxCharactersInDocument = 65536
        $stream = $manifests[0].Open()
        try {
            $reader = [Xml.XmlReader]::Create($stream, $settings)
            try {
                $doc = [Xml.XmlDocument]::new()
                $doc.XmlResolver = $null
                $doc.Load($reader)
            } finally { $reader.Dispose() }
        } finally { $stream.Dispose() }
        $ns = "http://schemas.microsoft.com/appx/manifest/foundation/windows10"
        $identities = $doc.GetElementsByTagName("Identity", $ns)
        $applications = $doc.GetElementsByTagName("Application", $ns)
        if ($identities.Count -ne 1 -or $applications.Count -ne 1) { throw "Unexpected desktop package." }
        $id = $identities.Item(0)
        $app = $applications.Item(0)
        if ($id.GetAttribute("Name") -cne "CampusOS.Desktop" -or $id.GetAttribute("Publisher") -cne $Publisher -or
            $id.GetAttribute("ProcessorArchitecture") -cne "x64" -or $app.GetAttribute("Id") -cne "Desktop" -or
            $app.GetAttribute("Executable") -cne "CampusOS.Desktop.exe") { throw "Wrong desktop identity." }
        $v = [version]$id.GetAttribute("Version")
        if ($v.Major -lt 1 -or $v.Revision -ne 0) { throw "Invalid desktop version." }
        return $v
    } finally { $zip.Dispose() }
}

function Assert-CampusTransition {
    param([string]$Operation, [version]$Installed, [version]$Candidate)
    if ($Operation -eq "Install" -and $null -eq $Installed) { return }
    if ($Operation -eq "Upgrade" -and $null -ne $Installed -and $Candidate -gt $Installed) { return }
    if ($Operation -eq "Rollback" -and $null -ne $Installed -and $Candidate -lt $Installed) { return }
    throw "Action does not match the installed and requested versions."
}

function Assert-CampusPlain {
    param([IO.FileSystemInfo]$Entry)
    $Entry.Refresh()
    if (-not $Entry.Exists -or ($Entry.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
        throw "Missing entry or reparse point. Local data has been preserved."
    }
}

function Get-CampusProfileEntries {
    param([IO.DirectoryInfo]$Dir, [string]$Kind = "profiles")
    Assert-CampusPlain $Dir
    foreach ($entry in $Dir.GetFileSystemInfos()) {
        Assert-CampusPlain $entry
        if ($entry -is [IO.DirectoryInfo]) {
            $next = switch ($Kind) {
                "profiles" { if ($entry.Name -cmatch '^[0-9a-f]{64}$') { "site" } }
                "site" { if ($entry.Name -cmatch '^[0-9a-f]{32}$') { "member" } }
                "member" {
                    switch -CaseSensitive ($entry.Name) {
                        "vault" { "vault" }
                        { $_ -cin @("plugins", "state", "grants") } { "versioned" }
                        { $_ -cin @("Connection", "ModelSettings", "PostDraft", "DocumentDraft", "PluginRegistration",
                            "Revocation", "Publisher", "Preferences", "DraftOwner") } { "files" }
                    }
                }
                "vault" { if ($entry.Name -cin @("Device", "ModelSecret")) { "files" } }
                "versioned" { if ($entry.Name -cmatch '^[0-9a-f]{32}$') { "package" } }
                "package" { if ($entry.Name -cmatch '^[0-9a-f]{64}$') { "files" } }
            }
            if (-not $next) { throw "Unrecognized profile directory. No data removed." }
            Get-CampusProfileEntries $entry $next
        } elseif ($Kind -eq "files" -and $entry.Name -cmatch '^[0-9a-f]{32}\.(bin|new)$') {
            $entry
        } elseif ($Kind -eq "profiles" -and $entry.Name -cmatch '^\.[0-9a-f]{32}\.canary$') {
            $entry
        } else { throw "Unrecognized profile file. No data removed." }
    }
    $Dir
}

function Remove-CampusProfileEntries {
    param([IO.DirectoryInfo]$Root, [IO.FileSystemInfo[]]$Entries)
    foreach ($entry in $Entries) {
        # Check the parent chain again after AppX removal. A newly introduced
        # junction must never redirect a file operation outside the profile.
        $parent = if ($entry -is [IO.DirectoryInfo]) { $entry.Parent } else { $entry.Directory }
        while ($parent -and $parent.FullName -ne $Root.FullName) {
            Assert-CampusPlain $parent
            $parent = $parent.Parent
        }
        if (-not $parent) { throw "Entry outside the application directory." }
        Assert-CampusPlain $Root
        Assert-CampusPlain $entry
        $entry.Delete()
    }
}

function Get-CampusInstalled {
    param([string]$Publisher)
    $items = @(Get-AppxPackage -Name "CampusOS.Desktop")
    if ($items.Count -gt 1 -or ($items.Count -eq 1 -and ($items[0].Name -cne "CampusOS.Desktop" -or
        $items[0].Publisher -cne $Publisher -or $items[0].Architecture.ToString() -ne "X64"))) {
        throw "A different package family is registered. Refusing to operate."
    }
    if ($items.Count -eq 1) { return $items[0] }
}

if ([Environment]::OSVersion.Platform -ne "Win32NT" -or [Environment]::OSVersion.Version.Build -lt 22000 -or
    $env:PROCESSOR_ARCHITECTURE -ne "AMD64" -or $env:PROCESSOR_IDENTIFIER -match "ARM") {
    throw "Use Windows 11 x64."
}
$user = [Security.Principal.WindowsIdentity]::GetCurrent()
try {
    $principal = [Security.Principal.WindowsPrincipal]::new($user)
    if ($principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
        throw "Do not run as administrator."
    }
    $mutexName = "Local\CampusOS.Desktop." + $user.User.Value
} finally { $user.Dispose() }
$publisher = Get-CampusSigner $PSCommandPath $SignerSha256
if ($PSVersionTable.PSEdition -eq "Core") { Import-Module Appx -UseWindowsPowerShell -WarningAction SilentlyContinue }
else { Import-Module Appx }
Add-Type -AssemblyName System.IO.Compression
$first = $false
$guard = [Threading.Mutex]::new($false, $mutexName, [ref]$first)
try {
    if (-not $first) { throw "Close CampusOS before changing the installation." }
    $current = Get-CampusInstalled $publisher
    if ($Action -eq "Uninstall") {
        if (-not $current -or $Package -or $Sha256) { throw "Uninstall requires one existing installation." }
        $entries = @()
        if ($ClearLocalData) {
            $root = Join-Path ([Environment]::GetFolderPath("LocalApplicationData")) "CampusOS"
            $profiles = Join-Path $root "profiles"
            if (Test-Path -LiteralPath $profiles) {
                Assert-CampusPlain ([IO.DirectoryInfo]$root)
                $entries = @(Get-CampusProfileEntries ([IO.DirectoryInfo]$profiles))
            }
        }
        Remove-AppxPackage -Package $current.PackageFullName
        if (Get-CampusInstalled $publisher) { throw "Uninstall did not complete. Data preserved." }
        if ($entries.Count -gt 0) { Remove-CampusProfileEntries ([IO.DirectoryInfo]$root) $entries }
        Write-Output "Desktop uninstalled. Local profile cleanup requested = $ClearLocalData"
        return
    }
    if ($ClearLocalData -or -not $Package -or -not $Sha256) { throw "Specify the local MSIX and its SHA-256." }
    $file = Get-Item -LiteralPath $Package -Force
    Assert-CampusPlain $file
    if ($file.Extension -ne ".msix" -or $file.FullName -notmatch '^[a-zA-Z]:\\' -or $file.Length -gt 512MB) {
        throw "Use a local desktop MSIX."
    }
    $source = [IO.File]::Open($file.FullName, "Open", "Read", "Read")
    try {
        if ((Get-FileHash -LiteralPath $file.FullName -Algorithm SHA256).Hash -ne $Sha256) { throw "Package hash mismatch." }
        if ((Get-CampusSigner $file.FullName $SignerSha256) -cne $publisher) { throw "Wrong publisher." }
        $candidate = Read-CampusIdentity $source $publisher
        $previous = if ($current) { [version]$current.Version } else { $null }
        Assert-CampusTransition $Action $previous $candidate
        if ($Action -eq "Rollback") { Add-AppxPackage -Path $file.FullName -ForceUpdateFromAnyVersion }
        else { Add-AppxPackage -Path $file.FullName }
        $active = Get-CampusInstalled $publisher
        if (-not $active -or [version]$active.Version -ne $candidate -or $active.Status.ToString() -ne "Ok") {
            throw "Verify the resulting registration in Windows Settings."
        }
        Write-Output "Desktop ready $candidate"
    } finally { $source.Dispose() }
} finally { $guard.Dispose() }
