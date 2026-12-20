# DEV01F: prepare an isolated, verified Microsoft Windows Terminal distribution.
# This script writes only the supplied staging directory. No global installation.
[CmdletBinding()]
param(
    [Parameter(Mandatory=$true)][string]$Stage,
    [Parameter(Mandatory=$true)][string]$Bin,
    [Parameter(Mandatory=$true)][string]$Root
)
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
# Windows PowerShell 5.1: allow TLS 1.2 in this process only.
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
$version = 'v1.25.3131.0'
$api = "https://api.github.com/repos/microsoft/terminal/releases/tags/$version"
$downloadPrefix = "https://github.com/microsoft/terminal/releases/download/$version/"
$hostStage = Join-Path $Stage 'host'
# Reuse the immutable verified ZIP on retry, not an unknown installed executable.
$cache = Join-Path $Root 'build-tools'
New-Item -ItemType Directory -Force -Path $cache | Out-Null
Write-Host "Resolving official Microsoft Windows Terminal $version x64 portable ZIP..."
$release = Invoke-RestMethod -Uri $api -UserAgent 'Albenoir-Marchine-DEV01F' -Headers @{Accept='application/vnd.github+json'}
if ($release.tag_name -ne $version -or $release.draft -or $release.prerelease) {
    throw 'Expected official stable Windows Terminal release was not returned.'
}
$assets = @($release.assets | Where-Object { $_.name -match '^Microsoft\.WindowsTerminal_.*(?:x64|amd64)\.zip$' })
if ($assets.Count -ne 1) {
    throw "Expected one Windows Terminal x64 portable ZIP, found $($assets.Count). No unverified download."
}
$asset = $assets[0]
if (-not $asset.browser_download_url.StartsWith($downloadPrefix,[StringComparison]::Ordinal) -or
    $asset.digest -notmatch '^sha256:([a-fA-F0-9]{64})$' -or
    $asset.name -notmatch '^[A-Za-z0-9_.-]+\.zip$') {
    throw 'Official release asset URL or SHA256 digest could not be verified.'
}
$expected = $asset.digest.Substring(7).ToLowerInvariant()
$archive = Join-Path $cache $asset.name
if (-not (Test-Path -LiteralPath $archive -PathType Leaf) -or
    (Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash.ToLowerInvariant() -ne $expected) {
    $partial = Join-Path $Stage $asset.name
    Write-Host "Downloading Microsoft Terminal portable host ($([math]::Round($asset.size / 1MB)) MB)..."
    Invoke-WebRequest -Uri $asset.browser_download_url -UseBasicParsing -OutFile $partial
    if ((Get-FileHash -LiteralPath $partial -Algorithm SHA256).Hash.ToLowerInvariant() -ne $expected) {
        throw 'Windows Terminal ZIP SHA256 mismatch.'
    }
    Copy-Item -LiteralPath $partial -Destination $archive -Force
}
$extract = Join-Path $Stage 'terminal-unpacked'
Expand-Archive -LiteralPath $archive -DestinationPath $extract
$executables = @(Get-ChildItem -LiteralPath $extract -Filter WindowsTerminal.exe -File -Recurse)
if ($executables.Count -ne 1) { throw 'Portable release does not contain a unique WindowsTerminal.exe.' }
$distribution = $executables[0].Directory.FullName
# Preserve the full executable distribution, DLLs, license/notice files and assets.
Move-Item -LiteralPath $distribution -Destination $hostStage
# Some archives put notices next to the distribution folder instead of inside.
if (Test-Path -LiteralPath $extract -PathType Container) {
    Get-ChildItem -LiteralPath $extract -File | Where-Object { $_.Name -match '(?i)license|notice|readme' } |
        ForEach-Object { Copy-Item -LiteralPath $_.FullName -Destination $hostStage -Force }
}
if (-not (Test-Path -LiteralPath (Join-Path $hostStage 'WindowsTerminal.exe') -PathType Leaf)) { throw 'Host extraction failed.' }
[IO.File]::WriteAllBytes((Join-Path $hostStage '.portable'),[byte[]]@())
$settingsDir = Join-Path $hostStage 'settings'
New-Item -ItemType Directory -Force -Path $settingsDir | Out-Null
$settings = Get-Content -Raw -LiteralPath (Join-Path $PSScriptRoot 'portable-terminal-settings.json') | ConvertFrom-Json
$catalog = Get-Content -Raw -LiteralPath (Join-Path $repo 'internal\winhost\launch_profiles.json') | ConvertFrom-Json
$settings.profiles.defaults.commandline = ('"' + (Join-Path $Bin 'marchine.exe') + '"')
$settings.profiles.defaults.startingDirectory = $Bin
$settings.profiles.defaults.icon = Join-Path $Bin 'marchine.ico'
$tiers = @(foreach ($tier in $catalog) {
    $size = [int]$tier.font
    @{
        guid = [string]$tier.id
        name = $(if ($size -eq 10) { 'Marchine Dev' } else { "Marchine Dev ($size pt automatic)" })
        hidden = $false
        font = @{face='Cascadia Mono';size=$size}
    }
})
$settings.profiles.list = @($settings.profiles.list) + $tiers
$privateSettings = ConvertTo-Json -InputObject $settings -Depth 15
[IO.File]::WriteAllText((Join-Path $hostStage 'marchine-settings-template.json'),$privateSettings,(New-Object System.Text.UTF8Encoding($false)))
[IO.File]::WriteAllText((Join-Path $settingsDir 'settings.json'),$privateSettings,(New-Object System.Text.UTF8Encoding($false)))
$receipt = @{release=$version;asset=$asset.name;archiveSHA256=$expected;source=$asset.browser_download_url}
[IO.File]::WriteAllText((Join-Path $hostStage 'marchine-host-receipt.json'),(ConvertTo-Json $receipt -Depth 3),(New-Object System.Text.UTF8Encoding($false)))
Write-Host "Prepared verified private Terminal $version; real fullscreen, compact native restore and app-specific appearance."
