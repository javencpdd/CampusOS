#requires -Version 7.4
# Produce a local release candidate. This does not publish, deploy, create a
# certificate, import a root or change system policy.
[CmdletBinding()]
param(
    [Parameter(Mandatory)][ValidatePattern('^[1-9]\d{0,4}\.\d{1,5}\.\d{1,5}\.0$')][string]$DesktopVersion,
    [Parameter(Mandatory)][ValidatePattern('^[a-fA-F0-9]{40}$')][string]$CertificateThumbprint,
    [Parameter(Mandatory)][Uri]$TimestampServer,
    [Parameter(Mandatory)][string]$SdkBin
)
Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"
if (-not $IsWindows -or [Environment]::OSVersion.Version.Build -lt 22000 -or
    [Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString() -ne "X64") {
    throw "Use an interactive Windows 11 x64 signing workstation."
}
if (-not $TimestampServer.IsAbsoluteUri -or $TimestampServer.Scheme -ne "https" -or $TimestampServer.UserInfo) {
    throw "Supply a trusted HTTPS RFC 3161 timestamp service."
}
$cert = Get-Item -LiteralPath ("Cert:\CurrentUser\My\" + $CertificateThumbprint)
function Assert-CampusSigningIdentity {
    param($Certificate, [datetime]$Now)
    $purposes = @(
        foreach ($extension in $Certificate.Extensions) {
            if ($extension -is [Security.Cryptography.X509Certificates.X509EnhancedKeyUsageExtension]) {
                foreach ($usage in $extension.EnhancedKeyUsages) { $usage.Value }
            }
        }
    )
    if (-not $Certificate.HasPrivateKey -or $Certificate.NotBefore -gt $Now -or $Certificate.NotAfter -le $Now -or
        "1.3.6.1.5.5.7.3.3" -notin $purposes) {
        throw "A current code-signing identity with a private key is required."
    }
}
Assert-CampusSigningIdentity $cert (Get-Date)
$pin = $cert.GetCertHashString([Security.Cryptography.HashAlgorithmName]::SHA256)
$sign = (Get-Item -LiteralPath (Join-Path $SdkBin "signtool.exe")).FullName
$pack = (Get-Item -LiteralPath (Join-Path $SdkBin "makeappx.exe")).FullName
foreach ($tool in @($sign, $pack)) {
    if ((Get-AuthenticodeSignature -LiteralPath $tool).Status -ne "Valid") { throw "Invalid Windows SDK tool." }
}

function Set-CampusSignature {
    param([string]$File)
    & $sign sign /v /s My /sha1 $CertificateThumbprint /fd SHA256 /tr $TimestampServer.AbsoluteUri /td SHA256 $File
    if ($LASTEXITCODE -ne 0) { throw "Signing failed." }
    & $sign verify /pa /all /tw /v $File
    if ($LASTEXITCODE -ne 0) { throw "Signature or timestamp verification failed." }
    $sig = Get-AuthenticodeSignature -LiteralPath $File
    if ($sig.Status -ne "Valid" -or $sig.SignerCertificate.GetCertHashString([Security.Cryptography.HashAlgorithmName]::SHA256) -ne $pin -or
        $sig.SignerCertificate.Subject -cne $cert.Subject) { throw "Invalid signed output." }
}

$root = (Resolve-Path (Join-Path $PSScriptRoot "../..")).Path
$work = Join-Path $root ("build/windows/candidate-" + [Guid]::NewGuid().ToString("N"))
$staged = Join-Path $work "staged"
$layout = Join-Path $work "layout"
$draft = Join-Path $work "pending"
$inventory = Join-Path $work "inventory.json"
$tests = Join-Path $root "tests/windows"
$bundle = Join-Path $PSScriptRoot "bundle.py"
& (Join-Path $tests "maintenance.ps1")
& (Join-Path $tests "accept.ps1") -Stage $staged -DesktopVersion $DesktopVersion
$summary = Join-Path $staged "native-summary.json"
$summaryHash = (Get-FileHash -LiteralPath $summary -Algorithm SHA256).Hash
$runId = (Get-Content -Raw -LiteralPath $summary | ConvertFrom-Json).run

# Sign the exact tested executables. Framework and engine files are checked
# against the locked runtime packs, not re-signed as CampusOS components.
$app = Join-Path $work "signing-copy"
Copy-Item -LiteralPath (Join-Path $staged "app") -Destination $app -Recurse
& python -B (Join-Path $tests "staged.py") $staged --unsigned $app
if ($LASTEXITCODE -ne 0) { throw "Signing copy differs from the tested program." }
foreach ($name in @("CampusOS.Desktop.exe", "worker/CampusOS.PluginWorker.exe")) {
    $binary = Get-Item -LiteralPath (Join-Path $app $name)
    if ([Version]$binary.VersionInfo.FileVersion -ne [Version]$DesktopVersion) { throw "Wrong program version." }
    Set-CampusSignature $binary.FullName
}
& python -B $bundle prepare --app $app --layout $layout --inventory $inventory --version $DesktopVersion --publisher $cert.Subject
if ($LASTEXITCODE -ne 0) { throw "Desktop inventory failed." }
New-Item -ItemType Directory -Path $draft | Out-Null
$msix = Join-Path $draft "CampusOS-Desktop-$DesktopVersion-x64.msix"
& $pack pack /d $layout /p $msix /h SHA256 /no
if ($LASTEXITCODE -ne 0) { throw "MakeAppx failed." }
& python -B $bundle verify --inventory $inventory --msix $msix
if ($LASTEXITCODE -ne 0) { throw "Unsigned package changed during packing." }
Set-CampusSignature $msix
& python -B $bundle verify --inventory $inventory --msix $msix --signed
if ($LASTEXITCODE -ne 0) { throw "Signed package does not match the build inventory." }
$helper = Join-Path $draft "Desktop.ps1"
Copy-Item -LiteralPath (Join-Path $PSScriptRoot "Desktop.ps1") -Destination $helper
Set-CampusSignature $helper
& python -B (Join-Path $tests "staged.py") $staged --inventory $inventory
if ($LASTEXITCODE -ne 0) { throw "Packaged files differ from the tested program." }
& python -B (Join-Path $tests "native_report.py") (Join-Path $staged "evidence") $runId (Join-Path $staged "isolation/sample.cosuser") --against $summary
if ($LASTEXITCODE -ne 0 -or (Get-FileHash -LiteralPath $summary -Algorithm SHA256).Hash -ne $summaryHash) {
    throw "Native acceptance data changed while preparing this candidate."
}
$details = [ordered]@{
    nativeSummarySha256 = $summaryHash
    identity = "CampusOS.Desktop"
    version = $DesktopVersion
    arch = "x64"
    signerSha256 = $pin
    package = [IO.Path]::GetFileName($msix)
    packageSha256 = (Get-FileHash -LiteralPath $msix -Algorithm SHA256).Hash
    helperSha256 = (Get-FileHash -LiteralPath $helper -Algorithm SHA256).Hash
    inventorySha256 = (Get-FileHash -LiteralPath $inventory -Algorithm SHA256).Hash
}
$details | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $draft "release.json") -Encoding utf8
Rename-Item -LiteralPath $draft -NewName "candidate"
Write-Output "Signed local candidate $work\candidate"
Write-Output "Before distribution, run tests/windows/lifecycle.ps1 on a disposable Windows 11 x64 standard account."
