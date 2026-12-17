# Compares the live local schema against docs/SCHEMA.md (the table dictionary) column by column.
# Prints DIFF entries for anything that does not match; a clean run prints "schema matches dictionary".
[CmdletBinding()]
param(
  [string]$Container = 'deskfirework_postgres_local',
  [string]$Database  = 'deskfirework_demo',
  [string]$User      = 'deskfirework'
)

$ErrorActionPreference = 'Stop'
$schemaFile = (Join-Path $PSScriptRoot '..\docs\SCHEMA.md' | Resolve-Path)

# Columns the dictionary documents but this clean-room build deliberately does not carry over
# (legacy PBX/extension fields, per-ticket owner mirrors, model scoring leftovers). See BUILD-LOG.md.
$deliberateOmissions = @{
  'tickets' = @(
    'caller_extension', 'assigned_runner_id', 'assigned_runner_name', 'assigned_team',
    'suggested_runner_id', 'suggested_runner_name', 'suggested_team',
    'recording_url', 'audio_tts_prompt'
  )
  'staff' = @('team_id')
}

# Whole dictionary tables that are reference history rather than current runtime surfaces.
$deliberateTableOmissions = @('rl_decision_logs')

function ConvertTo-Canvas {
  param([string]$type)
  # The dictionary sometimes carries an inline CHECK inside the type cell; only the type matters here.
  $t = ($type -replace 'CHECK.*$', '').Trim().ToLowerInvariant()
  $t = $t -replace '\s+', ' '
  $t = $t -replace '\(.*\)', ''
  switch -Regex ($t) {
    '^serial$'        { return 'integer' }
    '^bigserial$'     { return 'bigint' }
    '^int$'           { return 'integer' }
    '^timestamptz$'   { return 'timestamp with time zone' }
    '^varchar$'       { return 'character varying' }
    '^char$'          { return 'character' }
    '^text\[\]$'      { return 'ARRAY' }
    '^text$|^uuid$|^jsonb$|^boolean$|^integer$|^bigint$|^numeric$|^bytea$' { return $t }
    default           { return 'USER-DEFINED' }
  }
}

# ---- parse the dictionary -------------------------------------------------------------------
$expected = @{}
$current = $null
foreach ($line in Get-Content $schemaFile) {
  if ($line -match '^## ([a-z_]+)$') {
    $name = $Matches[1]
    $current = if ($name -eq 'Enum_types') { $null } else { $name }
    if ($current) { if (-not $expected.ContainsKey($current)) { $expected[$current] = @{} } }
    continue
  }
  if ($line -match '^## Derived') { $current = $null; continue }
  if ($current -and $line -match '^\| `([a-z0-9_]+)` \| `([^`]+)` \|') {
    $expected[$current][$Matches[1]] = ConvertTo-Canvas $Matches[2]
  }
}

# ---- read the live schema -------------------------------------------------------------------
$query = @"
SELECT c.table_name || '|' || c.column_name || '|' || c.data_type
FROM information_schema.columns c
JOIN information_schema.tables t ON t.table_name = c.table_name AND t.table_schema = c.table_schema
WHERE c.table_schema = 'public' AND t.table_type = 'BASE TABLE'
"@
$rows = (& docker exec -i $Container psql -U $User -d $Database -t -A -c $query) 2>&1
if ($LASTEXITCODE -ne 0) { throw "psql failed: $rows" }

$actual = @{}
foreach ($row in ($rows | Where-Object { $_ -and $_.Trim() })) {
  $parts = $row.Trim() -split '\|'
  if (-not $actual.ContainsKey($parts[0])) { $actual[$parts[0]] = @{} }
  $actual[$parts[0]][$parts[1]] = $parts[2]
}

# ---- compare --------------------------------------------------------------------------------
$diffs = New-Object System.Collections.Generic.List[string]
$reportedOmissions = New-Object System.Collections.Generic.List[string]

foreach ($table in ($expected.Keys | Sort-Object)) {
  if ($deliberateTableOmissions -contains $table) {
    if ($actual.ContainsKey($table)) { $diffs.Add("UNEXPECTED TABLE  $table (listed as deliberately omitted but present)") }
    else { $reportedOmissions.Add("table $table") }
    continue
  }
  if (-not $actual.ContainsKey($table)) { $diffs.Add("MISSING TABLE  $table"); continue }
  foreach ($column in ($expected[$table].Keys | Sort-Object)) {
    if ($deliberateOmissions.ContainsKey($table) -and $deliberateOmissions[$table] -contains $column) {
      if ($actual[$table].ContainsKey($column)) { $diffs.Add("UNEXPECTED COLUMN  $table.$column (listed as deliberately omitted but present)") }
      else { $reportedOmissions.Add("$table.$column") }
      continue
    }
    if (-not $actual[$table].ContainsKey($column)) { $diffs.Add("MISSING COLUMN  $table.$column"); continue }
    if ($actual[$table][$column] -ne $expected[$table][$column]) {
      $diffs.Add("TYPE MISMATCH  $table.$column  dictionary=$($expected[$table][$column]) database=$($actual[$table][$column])")
    }
  }
  foreach ($column in ($actual[$table].Keys | Sort-Object)) {
    if (-not $expected[$table].ContainsKey($column) -and -not ($deliberateOmissions.ContainsKey($table) -and $deliberateOmissions[$table] -contains $column)) {
      $diffs.Add("EXTRA COLUMN  $table.$column")
    }
  }
}
foreach ($table in ($actual.Keys | Sort-Object)) {
  if (-not $expected.ContainsKey($table)) { $diffs.Add("EXTRA TABLE  $table") }
}

$tableCount = ($expected.Keys | Measure-Object).Count
$columnCount = ($expected.Values | ForEach-Object { $_.Keys.Count } | Measure-Object -Sum).Sum

if ($reportedOmissions.Count) {
  Write-Host "deliberate omissions from the dictionary ($($reportedOmissions.Count)):"
  $reportedOmissions | ForEach-Object { Write-Host "  - $_" }
}
if ($diffs.Count) {
  Write-Host "DIFFS ($($diffs.Count)):"
  $diffs | ForEach-Object { Write-Host "  $_" }
  exit 1
}
Write-Host "schema matches dictionary: $tableCount tables, $columnCount columns, 0 unexpected differences"
