$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location $Root

if ($env:SKIP_WEB -ne "1") {
  Push-Location web
  try {
    npm ci
    npm run build
  } finally {
    Pop-Location
  }
}

New-Item -ItemType Directory -Force -Path bin | Out-Null
$env:CGO_ENABLED = "0"
go build -trimpath -o bin/wiretwin.exe ./cmd/wiretwin
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
go build -trimpath -o bin/testbed.exe ./testbed/cmd/testbed
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
go build -trimpath -o bin/loadgen.exe ./testbed/loadgen
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Write-Host "built bin/wiretwin.exe, bin/testbed.exe, bin/loadgen.exe"
