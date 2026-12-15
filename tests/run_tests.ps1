# Runs every test of tigr_cookie from the repository root. Needs the tigr_url module:
# a checkout at ..\tigr_url, one passed with -UrlPath, or `daomai install tigr_url` here.
param([string]$Daomai = $(if ($env:DAOMAI) { $env:DAOMAI } else { 'daomai' }), [string]$UrlPath = '')
Set-Location (Join-Path $PSScriptRoot '..')
if ($UrlPath -eq '') { $UrlPath = if (Test-Path '..\tigr_url') { '..\tigr_url' } else { 'modules' } }
& $Daomai run --strict --path . --path $UrlPath tests/cookie_probe.tg
if ($LASTEXITCODE -ne 0) { Write-Host 'FAILED cookie_probe'; exit 1 }
Write-Host 'all tigr_cookie tests passed'
