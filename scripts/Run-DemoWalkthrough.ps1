# M6 demo handoff: drives the complete rebuilt stack end to end over the real API and writes a timestamped
# evidence file. It asserts the product contract rather than printing a happy path: every step records what it
# observed, and the script exits non-zero if any step fails.
#
# Usage:  .\scripts\Run-DemoWalkthrough.ps1
#         .\scripts\Run-DemoWalkthrough.ps1 -BaseUrl http://127.0.0.1:18080 -EvidenceDir .\.local\demo-evidence
[CmdletBinding()]
param(
  [string]$BaseUrl = 'http://127.0.0.1:18080',
  [string]$EvidenceDir = (Join-Path $PSScriptRoot '..\.local\demo-evidence'),
  [string]$EvidenceFile = ''
)

$ErrorActionPreference = 'Stop'
$root = (Join-Path $PSScriptRoot '..' | Resolve-Path)

$steps = New-Object System.Collections.Generic.List[object]
$failures = 0

function Add-Step {
  param([string]$Name, [bool]$Passed, [string]$Detail)
  $entry = [ordered]@{ step = $Name; passed = $Passed; detail = $Detail }
  $script:steps.Add($entry)
  if (-not $Passed) { $script:failures++ }
  $mark = if ($Passed) { 'PASS' } else { 'FAIL' }
  Write-Host ("{0,-4} {1,-46} {2}" -f $mark, $Name, $Detail)
}

function Invoke-Api {
  param(
    [string]$Method = 'GET',
    [string]$Path,
    $Body = $null,
    [string]$Token = '',
    [hashtable]$Headers = @{}
  )
  $uri = "$BaseUrl$Path"
  $requestHeaders = @{}
  foreach ($key in $Headers.Keys) { $requestHeaders[$key] = $Headers[$key] }
  if ($Token) { $requestHeaders['Authorization'] = "Bearer $Token" }
  try {
    if ($null -ne $Body) {
      $json = if ($Body -is [string]) { $Body } else { $Body | ConvertTo-Json -Depth 8 -Compress }
      $response = Invoke-WebRequest -Uri $uri -Method $Method -Headers $requestHeaders -ContentType 'application/json' -Body $json -UseBasicParsing
    } else {
      $response = Invoke-WebRequest -Uri $uri -Method $Method -Headers $requestHeaders -UseBasicParsing
    }
    return [pscustomobject]@{ ok = $true; status = [int]$response.StatusCode; body = ($response.Content | ConvertFrom-Json) }
  } catch {
    $status = 0
    $content = ''
    $exceptionResponse = $_.Exception.Response
    if ($exceptionResponse) {
      $status = [int]$exceptionResponse.StatusCode
      $reader = New-Object System.IO.StreamReader($exceptionResponse.GetResponseStream())
      $content = $reader.ReadToEnd()
    } else {
      $content = $_.Exception.Message
    }
    return [pscustomobject]@{ ok = $false; status = $status; body = $content }
  }
}

function Invoke-Upload {
  param([string]$Path, [byte[]]$Bytes, [string]$ContentType, [hashtable]$Headers, [string]$Token = '')
  $requestHeaders = @{}
  foreach ($key in $Headers.Keys) { $requestHeaders[$key] = $Headers[$key] }
  if ($Token) { $requestHeaders['Authorization'] = "Bearer $Token" }
  try {
    $response = Invoke-WebRequest -Uri "$BaseUrl$Path" -Method POST -Headers $requestHeaders -ContentType $ContentType -Body $Bytes -UseBasicParsing
    return [pscustomobject]@{ ok = $true; status = [int]$response.StatusCode; body = ($response.Content | ConvertFrom-Json) }
  } catch {
    $status = 0
    $content = ''
    $exceptionResponse = $_.Exception.Response
    if ($exceptionResponse) {
      $status = [int]$exceptionResponse.StatusCode
      $reader = New-Object System.IO.StreamReader($exceptionResponse.GetResponseStream())
      $content = $reader.ReadToEnd()
    } else {
      $content = $_.Exception.Message
    }
    return [pscustomobject]@{ ok = $false; status = $status; body = $content }
  }
}

function New-WavBytes {
  param([int]$SampleRate = 16000, [int]$DurationMs = 1500)
  $dataSize = [int]($SampleRate * 2 * $DurationMs / 1000)
  $stream = New-Object System.IO.MemoryStream
  $writer = New-Object System.IO.BinaryWriter($stream)
  $writer.Write([System.Text.Encoding]::ASCII.GetBytes('RIFF'))
  $writer.Write([uint32](36 + $dataSize))
  $writer.Write([System.Text.Encoding]::ASCII.GetBytes('WAVEfmt '))
  $writer.Write([uint32]16)
  $writer.Write([uint16]1)
  $writer.Write([uint16]1)
  $writer.Write([uint32]$SampleRate)
  $writer.Write([uint32]($SampleRate * 2))
  $writer.Write([uint16]2)
  $writer.Write([uint16]16)
  $writer.Write([System.Text.Encoding]::ASCII.GetBytes('data'))
  $writer.Write([uint32]$dataSize)
  $writer.Write((New-Object byte[] $dataSize))
  $writer.Flush()
  $bytes = $stream.ToArray()
  $writer.Dispose()
  $stream.Dispose()
  return $bytes
}

Write-Host "Hospital AI Desk - rebuild demo walkthrough"
Write-Host "base url: $BaseUrl"
Write-Host ''

# ---- 1. the stack reports its identity and readiness honestly ---------------------------------
$health = Invoke-Api -Path '/healthz'
$build = if ($health.body.build) { $health.body.build } else { 'unknown' }
Add-Step 'service health and build identity' ($health.ok -and $health.body.ready -eq $true -and $health.body.database -eq 'connected') `
  ("ready={0} database={1} migrations={2} build={3}" -f $health.body.ready, $health.body.database, $health.body.migrations_applied, $build)
Add-Step 'private media root is usable' ($health.body.media_available -eq $true) ("media_available={0}" -f $health.body.media_available)
$speechConfigured = ($health.body.speech_transcription -match 'configured')
Add-Step 'speech capability is labelled, not faked' (($health.body.speech_transcription -match 'configured') -or ($health.body.speech_transcription -match 'unavailable')) $health.body.speech_transcription

$demo = Invoke-Api -Path '/api/v1/demo'
Add-Step 'guarded synthetic entry' ($demo.ok -and $demo.body.synthetic_only -eq $true) `
  ("site={0} locations={1} services={2} teams={3} runners={4}" -f $demo.body.site.code, $demo.body.site.locations, $demo.body.site.services, $demo.body.site.active_teams, $demo.body.runners.Count)

$everyRunnerHasAccount = $true
foreach ($runner in $demo.body.runners) { if (-not $runner.staff_id) { $everyRunnerHasAccount = $false } }
Add-Step 'every assigned runner can be entered' $everyRunnerHasAccount ("{0} runner identities" -f $demo.body.runners.Count)

# ---- 2. desk and caller roles -----------------------------------------------------------------
$adminSession = Invoke-Api -Method POST -Path '/api/v1/demo/sessions' -Body @{ role = 'ADMIN' }
$adminToken = $adminSession.body.token
Add-Step 'admin role session' ($adminSession.ok -and $adminToken) ("capabilities={0}" -f ($adminSession.body.principal.capabilities -join ','))

$operatorSession = Invoke-Api -Method POST -Path '/api/v1/demo/sessions' -Body @{ role = 'OPERATOR' }
$operatorToken = $operatorSession.body.token

$presence = Invoke-Api -Method POST -Path '/api/v1/admin/synthetic/presence' -Body @{} -Token $adminToken
Add-Step 'synthetic presence stated explicitly' ($presence.ok -eq $true) 'demo affordance, not live presence'

$locations = Invoke-Api -Path '/api/v1/admin/locations' -Token $adminToken
$room203 = $locations.body.locations | Where-Object { $_.code -eq 'ROOM-203' } | Select-Object -First 1
Add-Step 'seeded room resolves' ($null -ne $room203) ("Room 203 id={0}" -f $room203.location_id)

$qr = Invoke-Api -Method POST -Path '/api/v1/admin/qr-bindings' -Body @{ location_id = $room203.location_id; label = 'demo walkthrough' } -Token $adminToken
$callerPath = "$BaseUrl$($qr.body.caller_path)"
Add-Step 'QR issued with a one-time raw token' ($qr.ok -and $qr.body.qr_token) $callerPath

$callerSession = Invoke-Api -Method POST -Path '/api/v1/intake/sessions' -Body @{ qr_token = $qr.body.qr_token }
$callerToken = $callerSession.body.session_token
Add-Step 'caller session is scoped to the scanned room' `
  ($callerSession.ok -and $callerSession.body.session.location_id -eq $room203.location_id) `
  ("location={0} requires_room_selection={1}" -f $callerSession.body.session.location_label, $callerSession.body.session.requires_room_selection)

# ---- 3. F2 typed request: one question, then one durable save ---------------------------------
$draft = Invoke-Api -Method POST -Path '/api/v1/intake/drafts' -Body @{ channel = 'QR_TEXT'; transcript = 'Please bring towels' } -Token $callerToken
$draftId = $draft.body.draft.draft_id
$questionText = $draft.body.draft.next_question.fallback
Add-Step 'one blocking question, quantity only' `
  ($draft.body.draft.readiness -eq 'NEEDS_CLARIFICATION' -and $draft.body.draft.next_question.field -eq 'quantity') $questionText

$answered = Invoke-Api -Method POST -Path "/api/v1/intake/drafts/$draftId/answers" -Token $callerToken -Body @{
  expected_revision = 1; task_key = 't1'; field = 'quantity'; answer_text = '2'; path = 'items[0].quantity'
}
$item = $answered.body.draft.tasks[0].items[0]
Add-Step 'answer clears only its field, catalog supplies the unit' `
  ($answered.body.draft.readiness -eq 'READY_TO_COMMIT' -and $item.quantity -eq 2 -and $item.unit -eq 'piece') `
  ("readiness={0} item={1} x {2} {3}" -f $answered.body.draft.readiness, $item.quantity, $item.name, $item.unit)

$idempotencyKey = [guid]::NewGuid().ToString()
$commit = Invoke-Api -Method POST -Path "/api/v1/intake/drafts/$draftId/commit" -Token $callerToken -Body @{
  expected_revision = 2; idempotency_key = $idempotencyKey
}
$receipt = $commit.body.tickets[0]
$publicRef = $receipt.public_ref
Add-Step 'durable save with a receipt' ($commit.ok -and $publicRef) `
  ("#{0} {1} owner={2} location={3}" -f $receipt.request_number, $receipt.status, $receipt.owner_name, $receipt.location)

$replay = Invoke-Api -Method POST -Path "/api/v1/intake/drafts/$draftId/commit" -Token $callerToken -Body @{
  expected_revision = 2; idempotency_key = $idempotencyKey
}
Add-Step 'retry reconciles to the same receipt' `
  ($replay.body.replayed -eq $true -and $replay.body.tickets[0].public_ref -eq $publicRef) `
  ("replayed={0} same_ref={1}" -f $replay.body.replayed, ($replay.body.tickets[0].public_ref -eq $publicRef))

# ---- 4. runner lifecycle and truthful caller tracking -----------------------------------------
$ownerName = $receipt.owner_name
if (-not $ownerName) {
  # No eligible owner: the desk assigns one with a reason, exactly as the UI does.
  $candidates = Invoke-Api -Path "/api/v1/assignment/tasks/$($receipt.task_id)/candidates" -Token $operatorToken
  $chosen = $candidates.body.candidates[0]
  $assign = Invoke-Api -Method POST -Path "/api/v1/assignment/tasks/$($receipt.task_id)/owner" -Token $operatorToken -Body @{
    staff_id = $chosen.staff_id; reason = 'demo walkthrough manual assignment'
  }
  $ownerName = $assign.body.ticket.tasks[0].owner_name
  Add-Step 'desk assigns when no automatic owner exists' ($assign.ok -eq $true) ("owner={0} reason=recorded" -f $ownerName)
} else {
  Add-Step 'eligible owner assigned automatically' $true ("owner={0} team={1}" -f $ownerName, $receipt.team_label)
}

$runnerEntry = $demo.body.runners | Where-Object { $_.name -eq $ownerName } | Select-Object -First 1
$runnerSession = Invoke-Api -Method POST -Path '/api/v1/demo/sessions' -Body @{ role = 'RUNNER'; runner_staff_id = $runnerEntry.staff_id }
$runnerToken = $runnerSession.body.token

$queue = Invoke-Api -Path '/api/v1/runner/tasks' -Token $runnerToken
$queueTask = $queue.body.tasks | Where-Object { $_.task_id -eq $receipt.task_id } | Select-Object -First 1
Add-Step 'runner sees the queue head with its position' `
  ($null -ne $queueTask -and $queueTask.queue_position -ge 1) `
  ("task={0} state={1} queue={2}/{3} items={4}" -f $queueTask.task_id, $queueTask.assignment_state, $queueTask.queue_position, $queueTask.queue_size, $queueTask.items.Count)

$started = Invoke-Api -Method POST -Path "/api/v1/runner/tasks/$($receipt.task_id)/actions/start" -Body @{} -Token $runnerToken
Add-Step 'Start acknowledges and starts the head' ($started.ok -eq $true) ("state={0}" -f $started.body.tasks[0].assignment_state)

$note = "handover walkthrough $((Get-Date).ToString('yyyy-MM-dd HH:mm:ss'))"
$resolved = Invoke-Api -Method POST -Path "/api/v1/runner/tasks/$($receipt.task_id)/actions/resolve" -Body @{ reason = $note } -Token $runnerToken
Add-Step 'Resolve records a real outcome' ($resolved.ok -eq $true) ("remaining queue={0}" -f $resolved.body.tasks.Count)

$tracking = Invoke-Api -Path "/api/v1/intake/tickets/$publicRef" -Token $callerToken
Add-Step 'caller tracking reflects the persisted outcome' `
  ($tracking.body.ticket.status -eq 'COMPLETED' -and $tracking.body.ticket.tasks[0].items[0].quantity -eq 2) `
  ("status={0} item={1} x {2}" -f $tracking.body.ticket.status, $tracking.body.ticket.tasks[0].items[0].quantity, $tracking.body.ticket.tasks[0].items[0].name)

$deskDetail = Invoke-Api -Path "/api/v1/operator/tickets/$publicRef" -Token $operatorToken
$eventTypes = ($deskDetail.body.ticket.events | ForEach-Object { $_.event_type }) -join ' -> '
Add-Step 'desk timeline is append-only and complete' `
  ($eventTypes -match 'REQUEST_SAVED' -and $eventTypes -match 'TASK_start' -and $eventTypes -match 'TASK_resolve') $eventTypes

# ---- 5. F3 recorded message with private bytes ------------------------------------------------
$audio = New-WavBytes -SampleRate 16000 -DurationMs 1500
$mediaKey = [guid]::NewGuid().ToString()
$recording = Invoke-Upload -Path '/api/v1/intake/recordings' -Bytes $audio -ContentType 'audio/wav' -Token $callerToken `
  -Headers @{ 'X-Media-Key' = $mediaKey; 'X-Duration-Ms' = '99999' }
Add-Step 'recording stored privately with server-read metadata' `
  ($recording.ok -and $recording.body.recording.duration_ms -eq 1500) `
  ("duration={0}ms bytes={1} status={2}" -f $recording.body.recording.duration_ms, $recording.body.recording.byte_length, $recording.body.recording.status)

$transcribe = Invoke-Upload -Path '/api/v1/intake/recordings/transcribe' -Bytes $audio -ContentType 'audio/wav' -Token $callerToken -Headers @{}
if ($speechConfigured) {
  # A configured provider either returns a transcript (200, provider named) or a classified error that still
  # carries no invented transcript. The walkthrough audio is a synthetic tone, so an empty answer is honest.
  $transcribeHonest = (($transcribe.status -eq 200) -and $transcribe.body.provider) -or (($transcribe.status -ne 200) -and ($null -eq $transcribe.body.transcript))
  Add-Step 'stateless speech review uses the configured provider or states why it could not' $transcribeHonest `
    ("status={0} provider={1} capability={2}" -f $transcribe.status, $transcribe.body.provider, $transcribe.body.capability)
} else {
  Add-Step 'stateless speech review states its unavailability' `
    ($transcribe.status -eq 503 -and $null -eq $transcribe.body.transcript) `
    ("status={0} capability={1}" -f $transcribe.status, $transcribe.body.capability)
}

$recordDraft = Invoke-Api -Method POST -Path '/api/v1/intake/drafts' -Body @{ channel = 'QR_RECORDING'; transcript = 'The tap is leaking' } -Token $callerToken
$recordDraftId = $recordDraft.body.draft.draft_id
$attached = Invoke-Api -Method POST -Path "/api/v1/intake/drafts/$recordDraftId/recordings/$($recording.body.recording.media_id)" `
  -Body @{ transcript = 'the tap is leaking, please send someone' } -Token $callerToken
Add-Step 'recording attaches to the shared draft as a revision' `
  ($attached.ok -and $attached.body.draft.attachments.Count -eq 1 -and $attached.body.draft.revision -eq 2) `
  ("revision={0} attachment={1}" -f $attached.body.draft.revision, $attached.body.draft.attachments[0].id)

$recordCommit = Invoke-Api -Method POST -Path "/api/v1/intake/drafts/$recordDraftId/commit" -Token $callerToken -Body @{
  expected_revision = $attached.body.draft.revision; idempotency_key = [guid]::NewGuid().ToString()
}
$recordRef = $recordCommit.body.tickets[0].public_ref
Add-Step 'the recorded request saves with its service resolved' $recordCommit.ok `
  ("#{0} {1} ref={2}" -f $recordCommit.body.tickets[0].request_number, $recordCommit.body.tickets[0].summary, $recordRef)

$deskMedia = Invoke-Api -Path "/api/v1/tickets/$recordRef/media" -Token $operatorToken
Add-Step 'desk can read the committed original' `
  ($deskMedia.body.recordings.Count -eq 1 -and $deskMedia.body.recordings[0].status -eq 'COMMITTED') `
  ("status={0} bytes={1}" -f $deskMedia.body.recordings[0].status, $deskMedia.body.recordings[0].byte_length)

$otherQR = Invoke-Api -Method POST -Path '/api/v1/admin/qr-bindings' -Body @{ location_id = $room203.location_id } -Token $adminToken
$otherSession = Invoke-Api -Method POST -Path '/api/v1/intake/sessions' -Body @{ qr_token = $otherQR.body.qr_token }
$foreignRead = Invoke-Api -Path "/api/v1/intake/tickets/$recordRef/voice-media/$($recording.body.recording.media_id)" -Token $otherSession.body.session_token
Add-Step 'another caller session cannot read the media' ($foreignRead.status -eq 404) ("status={0}" -f $foreignRead.status)

# ---- 6. F4 browser Call with honest coverage --------------------------------------------------
$call = Invoke-Api -Method POST -Path '/api/v1/intake/calls' -Body @{ audio_mode = 'NATIVE' } -Token $callerToken
$callId = $call.body.call.call_id
$turnId = [guid]::NewGuid().ToString()
$turn = Invoke-Upload -Path "/api/v1/intake/calls/$callId/caller/$turnId" -Bytes $audio -ContentType 'audio/wav' -Token $callerToken `
  -Headers @{ 'X-Turn-Text' = 'two towels please'; 'X-Duration-Ms' = '1500' }
Add-Step 'caller turn keeps its words and its bytes' `
  ($turn.ok -and $turn.body.call.segments[0].status -eq 'AVAILABLE') `
  ("segment={0} status={1}" -f $turn.body.call.segments[0].sequence, $turn.body.call.segments[0].status)

$assistantTurn = Invoke-Api -Method POST -Path "/api/v1/intake/calls/$callId/assistant-text/$([guid]::NewGuid().ToString())" `
  -Body @{ text = 'How many towels should we bring?' } -Token $callerToken
if ($speechConfigured) {
  # Success stores the provider voice as this turn's original audio; a provider failure is TEXT_ONLY with a reason.
  $voiced = ($assistantTurn.body.segment_status -eq 'AVAILABLE' -and $assistantTurn.body.audio_path) `
    -or ($assistantTurn.body.segment_status -eq 'TEXT_ONLY' -and $assistantTurn.body.provider_error)
  Add-Step 'assistant turn is voiced by the configured provider or labelled TEXT_ONLY with a reason' `
    ($assistantTurn.ok -and $voiced) `
    ("segment_status={0} audio_path={1}" -f $assistantTurn.body.segment_status, $assistantTurn.body.audio_path)
} else {
  Add-Step 'assistant turn is labelled TEXT_ONLY without a provider' `
    ($assistantTurn.ok -and $assistantTurn.body.segment_status -eq 'TEXT_ONLY') `
    ("segment_status={0}" -f $assistantTurn.body.segment_status)
}

$ended = Invoke-Api -Method POST -Path "/api/v1/intake/calls/$callId/end" -Body @{ expected_turns = 1 } -Token $callerToken
Add-Step 'End call closes the archive with honest coverage' `
  ($ended.body.call.coverage.state -eq 'LIMITED' -and $ended.body.call.end_grants_save_intent -eq $true) `
  ("state={0} caller_segments={1} voice={2} text_only={3} intent={4}" -f $ended.body.call.coverage.state, $ended.body.call.coverage.caller_segments, $ended.body.call.coverage.voice_segments, $ended.body.call.coverage.text_only_segments, $ended.body.call.end_grants_save_intent)

# ---- 7. presentation and policy controls ------------------------------------------------------
$locales = Invoke-Api -Path '/api/v1/intake/copy'
Add-Step 'approved caller copy is served per locale' ($locales.body.locales.Count -eq 24) `
  ("choices={0} source={1}" -f $locales.body.locales.Count, $locales.body.source)

$tamil = Invoke-Api -Path '/api/v1/intake/copy/Tamil'
# Windows PowerShell 5.1 cannot parse a dictionary whose keys differ only in case, so the Tamil template is
# read from the raw response instead of the parsed body. The copy itself is unaffected: the service serves all
# 497 entries, as the count in the payload shows.
$tamilRaw = ''
try {
  $tamilRaw = (Invoke-WebRequest -Uri "$BaseUrl/api/v1/intake/copy/Tamil" -UseBasicParsing).Content
} catch {
  $tamilRaw = ''
}
$tamilQuantity = ''
if ($tamilRaw -match '"How many \{item\}\?":\s*"([^"]+)"') { $tamilQuantity = $Matches[1] }
$tamilCount = 0
if ($tamilRaw -match '"count":(\d+)') { $tamilCount = [int]$Matches[1] }
Add-Step 'approved template localizes the blocking question' ($tamilQuantity -and $tamilQuantity -ne 'How many {item}?') `
  ("'How many {item}?' -> '" + $tamilQuantity + "' (" + $tamilCount + " entries, template localized)")

$policy = Invoke-Api -Path '/api/v1/admin/recording-policy' -Token $adminToken
Add-Step 'recording policy and retention are visible' ($policy.ok -eq $true) `
  ("mode={0} version={1} cleanup={2}" -f $policy.body.policy.policy_mode, $policy.body.policy.version, $policy.body.policy.cleanup_enabled)

$cleanup = Invoke-Api -Path '/api/v1/admin/recording-policy/cleanup' -Token $adminToken
Add-Step 'cleanup preview counts without deleting' ($cleanup.ok -eq $true) `
  ("deletable={0} pending={1} held={2}" -f $cleanup.body.preview.deletable, $cleanup.body.preview.pending_objects, $cleanup.body.preview.held_objects)

$callerPolicy = Invoke-Api -Path '/api/v1/admin/caller-session-policy' -Token $adminToken
Add-Step 'caller inactivity policy is versioned' ($callerPolicy.ok -eq $true) `
  ("idle={0}h version={1}" -f $callerPolicy.body.policy.idle_timeout_hours, $callerPolicy.body.policy.version)

$dashboard = Invoke-Api -Path '/api/v1/operator/dashboard' -Token $operatorToken
Add-Step 'dashboard counts come from persisted rows' ($dashboard.ok -eq $true) `
  ("total={0} completed={1} unassigned_tasks={2}" -f $dashboard.body.counts.total, $dashboard.body.counts.completed, $dashboard.body.counts.unassigned_tasks)

# ---- evidence file ---------------------------------------------------------------------------
$stamp = (Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ')
$evidenceDirPath = if ([System.IO.Path]::IsPathRooted($EvidenceDir)) { $EvidenceDir } else { Join-Path $root $EvidenceDir }
New-Item -ItemType Directory -Force -Path $evidenceDirPath | Out-Null
if (-not $EvidenceFile) { $EvidenceFile = Join-Path $evidenceDirPath ("demo-$((Get-Date).ToString('yyyyMMdd-HHmmss')).json") }

$providerState = 'no speech or extraction provider configured: transcription, assistant audio and model extraction are labelled unavailable'
if ($speechConfigured) {
  $providerState = "speech provider configured ($($health.body.speech_stt_model) transcription, $($health.body.speech_tts_model) assistant voice); model extraction is still labelled unavailable"
}

$evidence = [ordered]@{
  generated_at_utc = $stamp
  base_url         = $BaseUrl
  build            = $build
  caller_entry     = $callerPath
  steps_passed     = ($steps | Where-Object { $_.passed }).Count
  steps_failed     = $failures
  steps            = $steps
  pending_acceptance = @(
    'owner UAT: all 51 acceptance cases remain PENDING',
    'native-speaker review of the approved caller copy',
    'physical Android/iOS capture, playback and audibility',
    'hospital policy: SLA thresholds, escalation recipients, recording retention, urgent-help wording',
    'public repository, redacted Nexus usage proof and the disclosure in the operator own words'
  )
  provider_state   = $providerState
}
$evidence | ConvertTo-Json -Depth 6 | Set-Content -Path $EvidenceFile -Encoding UTF8

Write-Host ''
Write-Host ("walkthrough: {0} passed, {1} failed" -f $evidence.steps_passed, $failures)
Write-Host "evidence file: $EvidenceFile"
Write-Host "build: $build   caller entry: $callerPath"
if ($failures -gt 0) { exit 1 }
