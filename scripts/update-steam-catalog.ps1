[CmdletBinding()]
param([switch]$RequireCompleteLibrary)
$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$root = Join-Path $env:LOCALAPPDATA 'Marchine-dev'
$hostExe = Join-Path $root 'host\WindowsTerminal.exe'
if (Get-Process -Name 'marchine','Marchine-dev' -ErrorAction SilentlyContinue) {
    throw 'Close Marchine before updating the development catalogue and binaries.'
}
if (Get-Process -Name WindowsTerminal -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $hostExe }) {
    throw 'Close the Marchine private Terminal host before updating.'
}
$previousStrict = $env:MARCHINE_METADATA_AUDIT_REQUIRE_COMPLETE
try {
    if ($RequireCompleteLibrary) { $env:MARCHINE_METADATA_AUDIT_REQUIRE_COMPLETE = '1' }
    else { $env:MARCHINE_METADATA_AUDIT_REQUIRE_COMPLETE = '' }
    # Reuse the pinned, SHA-256-checked local snapshots. No download when cached.
    & powershell.exe -NoProfile -ExecutionPolicy Bypass -File (Join-Path $PSScriptRoot 'prepare-steam-catalog.ps1')
    if ($LASTEXITCODE -ne 0) { throw 'Candidate preparation failed.' }
    & powershell.exe -NoProfile -ExecutionPolicy Bypass -File (Join-Path $PSScriptRoot 'activate-steam-candidate.ps1')
    if ($LASTEXITCODE -ne 0) { throw 'Candidate activation or library benchmark failed. No binaries installed.' }
    & powershell.exe -NoProfile -ExecutionPolicy Bypass -File (Join-Path $repo 'packaging\windows\Install-MarchineDev.ps1') -Build
    if ($LASTEXITCODE -ne 0) { throw 'Catalogue activated in source, but development installation failed. Resolve the installer error before testing the app.' }
    $python = Get-Command py.exe -ErrorAction SilentlyContinue
    $prefix = @()
    if ($python) { $prefix = @('-3') }
    else { $python = Get-Command python.exe -ErrorAction Stop }
    $pack = Join-Path $repo 'internal\gamemetadata\catalog.jsonl.gz'
    $exe = Join-Path $root 'bin\marchine.exe'
    # Go embeds the exact compressed byte slice in the executable. This checks
    # the installed binary, not just the source pack or the result of go test.
    & $python.Source @prefix -c 'import pathlib,sys; pack=pathlib.Path(sys.argv[1]).read_bytes(); exe=pathlib.Path(sys.argv[2]).read_bytes(); sys.exit(0 if pack in exe else 1)' $pack $exe
    if ($LASTEXITCODE -ne 0) { throw 'Installed executable does not contain the current catalogue. Do not treat this as a successful update.' }
    Write-Host 'SUCCESS: installed Marchine executable contains the exact updated offline catalogue.'
} finally {
    $env:MARCHINE_METADATA_AUDIT_REQUIRE_COMPLETE = $previousStrict
}
