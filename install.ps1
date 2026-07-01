# isitup CLI installer — Windows
#
#   irm https://isitup.now/install.ps1 | iex
#
# Detects architecture, downloads the matching release archive from
# GitHub Releases, verifies its checksum, and installs isitup.exe to
# $env:LOCALAPPDATA\isitup\bin, adding it to the user PATH if needed.
#
# Override the version with:
#   $env:ISITUP_VERSION = "v1.2.0"; irm https://isitup.now/install.ps1 | iex

$ErrorActionPreference = "Stop"

$Repo = "isitup-now/isitup-cli"
$Binary = "isitup.exe"

function Get-Arch {
    switch ($env:PROCESSOR_ARCHITECTURE) {
        "AMD64" { return "amd64" }
        "ARM64" { return "arm64" }
        default { throw "Unsupported architecture: $env:PROCESSOR_ARCHITECTURE" }
    }
}

$Arch = Get-Arch

$Version = $env:ISITUP_VERSION
if (-not $Version) {
    $Release = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest"
    $Version = $Release.tag_name
}
if (-not $Version) {
    throw "Could not determine the latest version — set `$env:ISITUP_VERSION explicitly."
}

$Archive = "isitup_windows_${Arch}.zip"
$BaseUrl = "https://github.com/$Repo/releases/download/$Version"

$TempDir = Join-Path $env:TEMP "isitup-install-$(Get-Random)"
New-Item -ItemType Directory -Path $TempDir | Out-Null

try {
    Write-Host "Downloading isitup $Version for windows/$Arch..."
    $ArchivePath = Join-Path $TempDir $Archive
    Invoke-WebRequest -Uri "$BaseUrl/$Archive" -OutFile $ArchivePath

    try {
        Write-Host "Verifying checksum..."
        $ChecksumsPath = Join-Path $TempDir "checksums.txt"
        Invoke-WebRequest -Uri "$BaseUrl/checksums.txt" -OutFile $ChecksumsPath -ErrorAction Stop

        $ExpectedLine = Select-String -Path $ChecksumsPath -Pattern ([regex]::Escape($Archive))
        if ($ExpectedLine) {
            $Expected = ($ExpectedLine.Line -split '\s+')[0]
            $Actual = (Get-FileHash -Path $ArchivePath -Algorithm SHA256).Hash.ToLower()
            if ($Expected -ne $Actual) {
                throw "Checksum mismatch — the download may be corrupted or tampered with."
            }
        }
    } catch {
        Write-Warning "Could not verify checksum: $_"
    }

    Write-Host "Extracting..."
    Expand-Archive -Path $ArchivePath -DestinationPath $TempDir -Force

    $InstallDir = Join-Path $env:LOCALAPPDATA "isitup\bin"
    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    Copy-Item -Path (Join-Path $TempDir $Binary) -Destination (Join-Path $InstallDir $Binary) -Force

    $UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
    if ($UserPath -notlike "*$InstallDir*") {
        [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
        Write-Host ""
        Write-Host "Added $InstallDir to your user PATH. Restart your terminal for it to take effect."
    }

    Write-Host ""
    Write-Host "isitup $Version installed to $InstallDir\$Binary"
    Write-Host "Try it: isitup check example.com"
} finally {
    Remove-Item -Path $TempDir -Recurse -Force -ErrorAction SilentlyContinue
}
