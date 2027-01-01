param(
    [Parameter(Position=0)][string]$Command = 'up',
    [switch]$Start,
    [Parameter(ValueFromRemainingArguments=$true)][string[]]$Remaining
)
$ErrorActionPreference = 'Stop'
$arguments = @($Command)
if ($Start) { $arguments += '--start' }
if ($Remaining) { $arguments += $Remaining }
$entry = Join-Path $PSScriptRoot 'docker_dev.py'
if (Get-Command python -ErrorAction SilentlyContinue) {
    & python -B $entry @arguments
} else {
    & py -3 -B $entry @arguments
}
exit $LASTEXITCODE
