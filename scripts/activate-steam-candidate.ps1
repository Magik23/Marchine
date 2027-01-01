[CmdletBinding()]
param(
    [string]$DataDirectory = (Join-Path $env:LOCALAPPDATA 'Marchine-dev\metadata'),
    [string]$ConfigPath = (Join-Path $env:LOCALAPPDATA 'Marchine-dev\config\config.toml')
)
$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$candidate = Join-Path $DataDirectory 'steam-candidate.jsonl'
$auditFile = Join-Path $DataDirectory 'steam-candidate.audit.json'
$embedded = Join-Path $repo 'internal\gamemetadata\catalog.jsonl.gz'
$go = Join-Path $env:LOCALAPPDATA 'Marchine-dev\build-tools\go1.26.0\go\bin\go.exe'
if (-not (Test-Path -LiteralPath $go -PathType Leaf)) {
    $go = (Get-Command go.exe -ErrorAction Stop).Source
}
if (-not (Test-Path -LiteralPath $ConfigPath -PathType Leaf)) { throw 'Selected GAMES configuration does not exist.' }
$audit = Get-Content -LiteralPath $auditFile -Raw -Encoding UTF8 | ConvertFrom-Json
if ($audit.status -ne 'pilot' -or $audit.reviewed_store_links -lt 1 -or $audit.reviewed_demos -lt 1 -or $audit.reviewed_gameplay -lt 1) {
    throw 'Candidate must be regenerated using the updated catalogue pipeline.'
}
if ((Get-FileHash -LiteralPath $candidate -Algorithm SHA256).Hash.ToLowerInvariant() -ne $audit.output_sha256) {
    throw 'Candidate and audit SHA-256 do not agree.'
}
if ((Get-FileHash -LiteralPath (Join-Path $repo 'internal\gamemetadata\reviewed-store-links.jsonl') -Algorithm SHA256).Hash.ToLowerInvariant() -ne $audit.store_links_sha256 -or
    (Get-FileHash -LiteralPath (Join-Path $repo 'internal\gamemetadata\reviewed-steam-demos.jsonl') -Algorithm SHA256).Hash.ToLowerInvariant() -ne $audit.demos_sha256 -or
    (Get-FileHash -LiteralPath (Join-Path $repo 'internal\gamemetadata\reviewed-gameplay.jsonl') -Algorithm SHA256).Hash.ToLowerInvariant() -ne $audit.gameplay_sha256) {
    throw 'Reviewed identities changed since candidate generation.'
}
$oldHash = (Get-FileHash -LiteralPath $embedded -Algorithm SHA256).Hash.ToLowerInvariant()
if ($audit.baseline.sha256 -ne $oldHash -or $audit.baseline.removed_ids -ne 0) {
    throw 'The candidate does not match the current embedded baseline or drops catalogue IDs.'
}
$stage = Join-Path $DataDirectory ('steam-candidate-' + [guid]::NewGuid().ToString('N') + '.jsonl.gz')
$backup = Join-Path $DataDirectory ('catalog-backup-' + $oldHash + '.jsonl.gz')
$previousAudit = $env:MARCHINE_METADATA_AUDIT_CONFIG
$replaceAttempted = $false
Push-Location $repo
try {
    # The candidate remains a development pilot, not rights-qualified for release.
    & $go run -mod=vendor ./cmd/marchine-metadata -input $candidate -out $stage -source 'Fronkon Games Steam CSV 2026-12-27 and 2025-04-26; Wikidata pilot; reviewed store links, demos and gameplay facts' -status pilot
    if ($LASTEXITCODE -ne 0) { throw 'Candidate pack generation failed.' }
    if (-not (Test-Path -LiteralPath $backup)) {
        Copy-Item -LiteralPath $embedded -Destination $backup
    }
    if ((Get-FileHash -LiteralPath $backup -Algorithm SHA256).Hash.ToLowerInvariant() -ne $oldHash) {
        throw 'Embedded catalogue backup verification failed.'
    }
    $replaceAttempted = $true
    Copy-Item -LiteralPath $stage -Destination $embedded -Force
    if ((Get-FileHash -LiteralPath $embedded -Algorithm SHA256).Hash -ne (Get-FileHash -LiteralPath $stage -Algorithm SHA256).Hash) {
        throw 'Copied candidate pack hash mismatch.'
    }
    $env:MARCHINE_METADATA_AUDIT_CONFIG = ''
    & $go test -mod=vendor ./...
    if ($LASTEXITCODE -ne 0) { throw 'Regression tests failed.' }
    $env:MARCHINE_METADATA_AUDIT_CONFIG = $ConfigPath
    & $go test -mod=vendor ./internal/ui -run '^TestDevGameMetadataLibrary$' -count=1 -v
    if ($LASTEXITCODE -ne 0) { throw 'Real-library metadata audit failed.' }
    Write-Host 'Embedded development catalogue updated. No installed binaries, configuration or Git history were changed.'
    Write-Host "Previous catalogue backup: $backup"
} catch {
    if ($replaceAttempted) {
        Copy-Item -LiteralPath $backup -Destination $embedded -Force
        if ((Get-FileHash -LiteralPath $embedded -Algorithm SHA256).Hash.ToLowerInvariant() -ne $oldHash) {
            throw 'Candidate activation failed AND backup restoration could not be verified.'
        }
        Write-Host 'Previous embedded catalogue restored.'
    }
    throw
} finally {
    $env:MARCHINE_METADATA_AUDIT_CONFIG = $previousAudit
    Pop-Location
    if (Test-Path -LiteralPath $stage) { Remove-Item -LiteralPath $stage -Force }
}
