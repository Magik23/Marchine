[CmdletBinding()]
param([string]$DataDirectory = (Join-Path $env:LOCALAPPDATA 'Marchine-dev\metadata'))
$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
New-Item -ItemType Directory -Force -Path $DataDirectory | Out-Null
$DataDirectory = (Resolve-Path $DataDirectory).Path
$base = 'https://huggingface.co/datasets/FronkonGames/steam-games-dataset/resolve'
# Public snapshot revisions and SHA-256 from the provider's file/commit pages.
# These bytes are development inputs, not licensed-for-publication claims.
$snapshots = @(
    @{ Name = 'steam-2026-12-27.csv'; Revision = 'c0d8e25'; Sha = 'ed7af9b3a8f73561fa327a03ba719abb165fe36dd920ed28a33e40ebc03d10c2' },
    @{ Name = 'steam-2025-04-26.csv'; Revision = '4e097c3a4fa5dbab56e1d2f24170a50160b8ef8c'; Sha = 'c621746e5c6d60bd193d7748ed4b32d06c6e25d1bad81fd4615d24f74b7a2ce5' }
)
$python = Get-Command py.exe -ErrorAction SilentlyContinue
$pythonPrefix = @()
if ($python) {
    $pythonPrefix = @('-3')
} else {
    $python = Get-Command python.exe -ErrorAction Stop
}
& $python.Source @pythonPrefix -c 'import sys; sys.exit(0 if sys.version_info >= (3,8) else 1)'
if ($LASTEXITCODE -ne 0) { throw 'Python 3.8 or newer is required for developer-only generation.' }
$curl = Get-Command curl.exe -ErrorAction Stop
foreach ($snapshot in $snapshots) {
    $file = Join-Path $DataDirectory $snapshot.Name
    if (-not (Test-Path -LiteralPath $file -PathType Leaf)) {
        $partial = "$file.partial"
        Write-Host "Downloading $($snapshot.Name)..."
        & $curl.Source --fail --location --retry 2 --output $partial "$base/$($snapshot.Revision)/games.csv"
        if ($LASTEXITCODE -ne 0) { throw "Dataset download failed: $($snapshot.Name)" }
        if ((Get-FileHash -LiteralPath $partial -Algorithm SHA256).Hash.ToLowerInvariant() -ne $snapshot.Sha) {
            throw "Downloaded dataset SHA-256 mismatch: $partial"
        }
        Move-Item -LiteralPath $partial -Destination $file
    }
    if ((Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash.ToLowerInvariant() -ne $snapshot.Sha) {
        throw "Cached dataset SHA-256 mismatch: $file. Review or remove the file before retrying."
    }
}
$out = Join-Path $DataDirectory 'steam-candidate.jsonl'
$audit = Join-Path $DataDirectory 'steam-candidate.audit.json'
$buildArgs = @(
    (Join-Path $repo 'scripts\build-steam-catalog.py'),
    (Join-Path $DataDirectory $snapshots[0].Name), $out,
    '--historical', (Join-Path $DataDirectory $snapshots[1].Name),
    '--baseline', (Join-Path $repo 'internal\gamemetadata\catalog.jsonl.gz'),
    '--audit', $audit
)
# Inspect both historical and current Psikyo AppIDs without changing identity rules.
foreach ($app in @('1261970','1279410','1261960','1279380','1279400','1279420','1342250','1279450',
                   '4123540','4123550','4123570','4123580','4123630','4123700','4123660','4123670',
                   '2237190','2235020','2400350','2431060','2023180','252010','2542120','1942010','2753970','1718460')) {
    $buildArgs += @('--watch-appid', $app)
}
& $python.Source @pythonPrefix @buildArgs
if ($LASTEXITCODE -ne 0) { throw 'Steam candidate generation failed. Embedded catalogue was not changed.' }
Write-Host "Candidate: $out"
Write-Host "Audit:     $audit"
Write-Host 'Review the audit before replacing the embedded catalogue. This script does not install, commit, or publish anything.'
