param([Parameter(Mandatory=$true)][string]$Image)
$ErrorActionPreference = "Stop"
$Root = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$BackupDir = Join-Path $Root "backups/database/deploy"
foreach ($Part in @((Join-Path $Root "backups"), (Join-Path $Root "backups/database"), $BackupDir)) {
    if ((Test-Path -LiteralPath $Part) -and (Get-Item -LiteralPath $Part -Force).LinkType) {
        throw "Database backup directory must not be a symlink."
    }
}
if (-not (Test-Path -LiteralPath $BackupDir)) { New-Item -ItemType Directory -Path $BackupDir -Force | Out-Null }
& docker run --rm --pull never --network none --read-only --user 0:0 --cap-drop ALL --cap-add CHOWN --cap-add FOWNER --security-opt no-new-privileges:true --mount "type=bind,source=$BackupDir,target=/backup" --entrypoint /bin/sh $Image -c 'chown 10001:10001 /backup && chmod 0700 /backup'
if ($LASTEXITCODE -ne 0) { throw "Cannot prepare the database backup bind directory." }
