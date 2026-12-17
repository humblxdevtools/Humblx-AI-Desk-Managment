# Applies db/migrations/*.sql in filename order against the isolated local PostgreSQL container.
# Each file records its version and SHA-256 checksum in app_schema_migrations; re-running a file whose
# checksum changed is refused so an applied migration is never silently edited.
[CmdletBinding()]
param(
  [string]$Container = 'deskfirework_postgres_local',
  [string]$Database  = 'deskfirework_demo',
  [string]$User      = 'deskfirework'
)

$ErrorActionPreference = 'Stop'
$migrationsDir = Join-Path $PSScriptRoot '..\db\migrations' | Resolve-Path

function Invoke-Psql([string]$sql, [switch]$TuplesOnly) {
  $psqlArgs = @('exec', '-i', $Container, 'psql', '-U', $User, '-d', $Database, '-v', 'ON_ERROR_STOP=1')
  if ($TuplesOnly) { $psqlArgs += @('-t', '-A') }
  $psqlArgs += @('-c', $sql)
  $out = & docker @psqlArgs 2>&1
  if ($LASTEXITCODE -ne 0) { throw "psql failed: $sql`n$out" }
  return $out
}

$tableExists = (Invoke-Psql "SELECT to_regclass('public.app_schema_migrations') IS NOT NULL" -TuplesOnly).Trim()
$applied = @{}
if ($tableExists -eq 't') {
  (Invoke-Psql 'SELECT version || ''|'' || checksum_sha256 FROM app_schema_migrations' -TuplesOnly) | ForEach-Object {
    if ($_ -and $_.Trim()) { $parts = $_.Trim() -split '\|'; $applied[$parts[0]] = $parts[1] }
  }
}

$files = Get-ChildItem -Path $migrationsDir -Filter '*.sql' | Sort-Object Name
if (-not $files) { throw "No migrations found in $migrationsDir" }

$ran = 0
foreach ($file in $files) {
  $version = [System.IO.Path]::GetFileNameWithoutExtension($file.Name)
  $checksum = (Get-FileHash -Path $file.FullName -Algorithm SHA256).Hash.ToLowerInvariant()

  if ($applied.ContainsKey($version)) {
    if ($applied[$version] -ne $checksum) {
      throw "Migration $version was already applied with a different checksum. Applied=$($applied[$version]) now=$checksum"
    }
    Write-Host "skip   $version (already applied)"
    continue
  }

  Write-Host "apply  $version"
  $sql = Get-Content -Path $file.FullName -Raw
  # psql reads the migration body from stdin so the file's own BEGIN/COMMIT governs the transaction.
  $out = $sql | & docker exec -i $Container psql -U $User -d $Database -v ON_ERROR_STOP=1 -f - 2>&1
  if ($LASTEXITCODE -ne 0) { throw "Migration $version failed:`n$out" }
  Invoke-Psql "INSERT INTO app_schema_migrations (version, checksum_sha256) VALUES ('$version', '$checksum')" | Out-Null
  $ran++
}

Write-Host "migrations applied: $ran; total files: $($files.Count)"
Invoke-Psql 'SELECT version, checksum_sha256, applied_at FROM app_schema_migrations ORDER BY version'
