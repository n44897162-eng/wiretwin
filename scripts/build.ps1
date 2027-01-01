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

$Ver = if ($env:VERSION) { $env:VERSION } else { "1.0.0" }
$Commit = if ($env:COMMIT) { $env:COMMIT } else {
  $c = (git rev-parse --short HEAD 2>$null)
  if ($c) { $c.Trim() } else { "none" }
}
$BuildDate = if ($env:BUILD_DATE) { $env:BUILD_DATE } else { (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ") }
$Ldflags = "-s -w -X main.version=$Ver -X main.commit=$Commit -X main.buildDate=$BuildDate"

New-Item -ItemType Directory -Force -Path bin | Out-Null
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags="$Ldflags" -o bin/wiretwin.exe ./cmd/wiretwin
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
go build -trimpath -o bin/testbed.exe ./testbed/cmd/testbed
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
go build -trimpath -o bin/loadgen.exe ./testbed/loadgen
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Write-Host "built bin/wiretwin.exe, bin/testbed.exe, bin/loadgen.exe"
