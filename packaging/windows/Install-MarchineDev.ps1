[CmdletBinding()]
param([string]$BinaryDirectory, [switch]$Build)
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
# Windows PowerShell 5.1: allow TLS 1.2 in this process only.
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
if (-not $env:LOCALAPPDATA) { throw 'LOCALAPPDATA is missing.' }
if (-not [Environment]::Is64BitOperatingSystem -or $env:PROCESSOR_ARCHITECTURE -eq 'ARM64' -or $env:PROCESSOR_ARCHITEW6432 -eq 'ARM64') { throw 'DEV01F is for Windows x64.' }
if (Get-Process -Name 'marchine','Marchine-dev' -ErrorAction SilentlyContinue) { throw 'Close Marchine before installing DEV01F.' }
$root = Join-Path $env:LOCALAPPDATA 'Marchine-dev'
$bin = Join-Path $root 'bin'
$hostDir = Join-Path $root 'host'
$hostExe = Join-Path $hostDir 'WindowsTerminal.exe'
$running = @(Get-Process -Name WindowsTerminal -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $hostExe })
if ($running.Count) { throw 'Close only the Marchine private Terminal host before updating. Leave ordinary Terminal open.' }
New-Item -ItemType Directory -Force -Path $root | Out-Null
$stage = Join-Path $root ('stage-dev01f-' + [guid]::NewGuid().ToString('N'))
$stageBin = Join-Path $stage 'bin'
New-Item -ItemType Directory -Force -Path $stageBin | Out-Null
function Get-DevelopmentGo {
    $go = Get-Command go.exe -ErrorAction SilentlyContinue
    if ($go) {
        $oldToolchain = $env:GOTOOLCHAIN
        try {
            $env:GOTOOLCHAIN = 'local'
            $ver = & $go.Source version
            $versionExitCode = $LASTEXITCODE
        } finally { $env:GOTOOLCHAIN=$oldToolchain }
        if ($versionExitCode -eq 0 -and $ver -match '^go version go1\.(\d+)\.' -and [int]$Matches[1] -ge 26) { return $go.Source }
    }
    # One-time, dev-only local compiler; exactly the toolchain used for DEV01D.
    $tools = Join-Path $root 'build-tools'
    $goHome = Join-Path $tools 'go1.26.0'
    $goExe = Join-Path $goHome 'go\bin\go.exe'
    if (Test-Path -LiteralPath $goExe -PathType Leaf) { return $goExe }
    New-Item -ItemType Directory -Force -Path $tools | Out-Null
    $zip = Join-Path $tools 'go1.26.0.windows-amd64.zip'
    $sha = '9bbe0fc64236b2b51f6255c05c4232532b8ecc0e6d2e00950bd3021d8a4d07d4'
    if (-not (Test-Path -LiteralPath $zip -PathType Leaf) -or (Get-FileHash -LiteralPath $zip -Algorithm SHA256).Hash.ToLowerInvariant() -ne $sha) {
        Write-Host 'Downloading official Go 1.26.0 development compiler (71 MB; no system installation)...'
        $partial = Join-Path $stage 'go1.26.0.windows-amd64.zip'
        Invoke-WebRequest -UseBasicParsing -Uri 'https://go.dev/dl/go1.26.0.windows-amd64.zip' -OutFile $partial
        if ((Get-FileHash -LiteralPath $partial -Algorithm SHA256).Hash.ToLowerInvariant() -ne $sha) { throw 'Go ZIP SHA256 mismatch.' }
        Copy-Item -LiteralPath $partial -Destination $zip -Force
    }
    $goStage = Join-Path $stage 'go-toolchain'
    Expand-Archive -LiteralPath $zip -DestinationPath $goStage
    if (-not (Test-Path -LiteralPath (Join-Path $goStage 'go\bin\go.exe') -PathType Leaf)) { throw 'Go archive missing compiler.' }
    if (Test-Path -LiteralPath $goHome) { throw "Incomplete previous Go folder: $goHome. Review it before retrying." }
    Move-Item -LiteralPath $goStage -Destination $goHome
    return $goExe
}
try {
    # Build and verify before replacing the installed DEV01D binaries.
    if ($Build) {
        $goExe = Get-DevelopmentGo
        Push-Location $repo
        $vars = @('GOOS','GOARCH','CGO_ENABLED','GOTOOLCHAIN','GOPROXY','GOSUMDB')
        $saved = @{}
        foreach ($v in $vars) { $saved[$v] = [Environment]::GetEnvironmentVariable($v,'Process') }
        try {
            $env:GOOS='windows'; $env:GOARCH='amd64'; $env:CGO_ENABLED='0'
            $env:GOTOOLCHAIN='local'; $env:GOPROXY='off'; $env:GOSUMDB='off'
            Write-Host 'Running native Windows host and geometry tests...'
            & $goExe test -mod=vendor ./internal/winhost
            if ($LASTEXITCODE -ne 0) { throw 'Windows host tests failed; installed build was not replaced.' }
            & $goExe test -mod=vendor ./internal/ui -run 'TestDedicatedWindowsFooterGeometry|TestDedicatedWindowsFullscreenHint'
            if ($LASTEXITCODE -ne 0) { throw 'Windows footer tests failed; installed build was not replaced.' }
            & $goExe build -mod=vendor -buildvcs=false -trimpath -ldflags '-s -w -X main.version=1.28.1-windows-dev01f' -o (Join-Path $stageBin 'marchine.exe') ./cmd/marchine
            if ($LASTEXITCODE -ne 0) { throw 'Marchine build failed.' }
            & $goExe build -mod=vendor -buildvcs=false -trimpath -ldflags '-s -w -H=windowsgui' -o (Join-Path $stageBin 'Marchine-dev.exe') ./cmd/marchine-launcher
            if ($LASTEXITCODE -ne 0) { throw 'GUI launcher build failed.' }
        } finally {
            foreach ($v in $vars) { [Environment]::SetEnvironmentVariable($v,$saved[$v],'Process') }
            Pop-Location
        }
    } else {
        if (-not $BinaryDirectory) { throw 'Provide -Build or an explicit binary directory.' }
        foreach ($name in @('marchine.exe','Marchine-dev.exe')) {
            Copy-Item -LiteralPath (Join-Path $BinaryDirectory $name) -Destination (Join-Path $stageBin $name)
        }
    }
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'marchine.ico') -Destination (Join-Path $stageBin 'marchine.ico')
    & (Join-Path $PSScriptRoot 'Prepare-MarchineHost.ps1') -Stage $stage -Bin $bin -Root $root

    # Preserve the previously working DEV01D binaries for a simple manual rollback.
    $backup = Join-Path $root 'rollback-dev01d-bin'
    if ((Test-Path -LiteralPath $bin -PathType Container) -and -not (Test-Path -LiteralPath $backup)) {
        Copy-Item -LiteralPath $bin -Destination $backup -Recurse
    }
    # Swap only the Marchine-owned host directory. Keep any prior private host
    # until the replacement is installed successfully. Never touch system WT.
    $oldHost = Join-Path $stage 'previous-host'
    $oldBin = Join-Path $stage 'previous-bin'
    $hostMoved = $false; $binMoved = $false; $hostInstalled = $false; $binInstalled = $false
    try {
        if (Test-Path -LiteralPath $hostDir) { Move-Item -LiteralPath $hostDir -Destination $oldHost; $hostMoved=$true }
        if (Test-Path -LiteralPath $bin) { Move-Item -LiteralPath $bin -Destination $oldBin; $binMoved=$true }
        Move-Item -LiteralPath (Join-Path $stage 'host') -Destination $hostDir; $hostInstalled=$true
        Move-Item -LiteralPath $stageBin -Destination $bin; $binInstalled=$true
    } catch {
        if ($binInstalled) { Move-Item -LiteralPath $bin -Destination (Join-Path $stage 'failed-bin') }
        if ($hostInstalled) { Move-Item -LiteralPath $hostDir -Destination (Join-Path $stage 'failed-host') }
        if ($binMoved) { Move-Item -LiteralPath $oldBin -Destination $bin }
        if ($hostMoved) { Move-Item -LiteralPath $oldHost -Destination $hostDir }
        throw
    }
    # Retain the exact same desktop shortcut and branded icon.
    $desktop = [Environment]::GetFolderPath('DesktopDirectory')
    if (-not (Test-Path -LiteralPath $desktop -PathType Container)) { throw 'Desktop directory unavailable.' }
    $shortcut = Join-Path $desktop 'Marchine DEV01.lnk'
    $wsh = New-Object -ComObject WScript.Shell
    $link = $wsh.CreateShortcut($shortcut)
    $link.TargetPath = Join-Path $bin 'Marchine-dev.exe'
    $link.WorkingDirectory = $bin
    $link.IconLocation = (Join-Path $bin 'marchine.ico') + ',0'
    $link.Description = 'Marchine Windows development build'
    $link.Save()
    Write-Host "Marchine DEV01F private host ready: $hostExe"
    Write-Host "Private configuration: $(Join-Path $hostDir 'settings\settings.json')"
    Write-Host 'Launch your existing Marchine DEV01 shortcut. Leave ordinary Terminal open.'
    # All staging contents are private, uniquely named and generated by this
    # invocation; source files, build cache and user config are outside it.
    Remove-Item -LiteralPath $stage -Recurse -Force
} catch {
    Write-Warning "DEV01F staging retained for diagnosis: $stage"
    throw
}
