# Runs every test of tigr-cookie from the repository root. Needs the tigr-url module
# (daomai install tigr-url, or a checkout passed with -UrlPath).
param([string]$Daomai = $(if ($env:DAOMAI) { $env:DAOMAI } else { 'daomai' }), [string]$UrlPath = 'modules')
Set-Location (Join-Path $PSScriptRoot '..')
& $Daomai run --strict --path . --path $UrlPath tests/cookie_probe.tg
if ($LASTEXITCODE -ne 0) { Write-Host 'FAILED cookie_probe'; exit 1 }
Write-Host 'all tigr-cookie tests passed'
