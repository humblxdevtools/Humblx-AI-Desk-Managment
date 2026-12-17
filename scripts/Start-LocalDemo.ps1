# Builds and starts the isolated local demo stack for gate M0: browser bundle, Go service, smoke check.
# PostgreSQL must already be running (docker compose up -d) with migrations applied.
[CmdletBinding()]
param(
  [string]$ListenAddr = '127.0.0.1:18080',
  [string]$DatabaseUrl = 'postgres://deskfirework:deskfirework_local_only@127.0.0.1:25432/deskfirework_demo?sslmode=disable',
  [string]$SiteCode = 'p4-synthetic-demo',
  [switch]$SkipBrowserBuild
)

$ErrorActionPreference = 'Stop'
$root = (Join-Path $PSScriptRoot '..' | Resolve-Path)
$binDir = Join-Path $root '.local\bin'
$binPath = Join-Path $binDir 'deskfirework.exe'
$dist = Join-Path $root 'frontend\dist'

if (-not $SkipBrowserBuild) {
  Write-Host 'building browser bundle---'
  Push-Location (Join-Path $root 'frontend')
  try { & npm run build | Out-Null } finally { Pop-Location }
}
if (-not (Test-Path (Join-Path $dist 'index.html'))) { throw "Browser bundle missing at $dist" }

$commit = 'uncommitted'
try {
  $candidate = (& git -C $root rev-parse --short HEAD 2>$null)
  if ($LASTEXITCODE -eq 0 -and $candidate) { $commit = $candidate.Trim() }
} catch {
  # A brand-new repository with no commit yet is normal before the first gate entry.
}
$buildId = "$commit-$(Get-Date -Format 'yyyyMMddHHmmss')"

New-Item -ItemType Directory -Force -Path $binDir | Out-Null
Write-Host "building service (build $buildId)---"
Push-Location (Join-Path $root 'backend')
try {
  & go build -ldflags "-X main.buildID=$buildId" -o $binPath ./cmd/deskfirework
  if ($LASTEXITCODE -ne 0) { throw 'go build failed' }
} finally { Pop-Location }

$env:DESKFIREWORK_LISTEN = $ListenAddr
$env:DATABASE_URL = $DatabaseUrl
$env:DEMO_MODE = 'true'
$env:SYNTHETIC_SITE_CODE = $SiteCode
$env:BROWSER_DIST = $dist
$env:MEDIA_DIR = (Join-Path $root 'data-local\media')
$env:BROWSER_BASE_URL = "http://$ListenAddr"

Write-Host "starting http://$ListenAddr (demo mode, synthetic site $SiteCode)"
$process = Start-Process -FilePath $binPath -WorkingDirectory $root -PassThru -NoNewWindow

$deadline = (Get-Date).AddSeconds(30)
$health = $null
while ((Get-Date) -lt $deadline) {
  Start-Sleep -Milliseconds 400
  try {
    $health = Invoke-RestMethod -Uri "http://$ListenAddr/healthz" -TimeoutSec 2
    break
  } catch { }
}
if (-not $health) {
  Stop-Process -Id $process.Id -ErrorAction SilentlyContinue
  throw "Service did not become healthy within 30s; see its console output above."
}

Write-Host "health: ready=$($health.ready) database=$($health.database) migrations=$($health.migrations_applied) build=$($health.build) spa=$($health.spa_bundle)"
Write-Host "process id $($process.Id) --- stop with Stop-Process -Id $($process.Id)"
