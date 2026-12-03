[CmdletBinding()]
param(
    [ValidateSet('gui', 'web', 'all')]
    [string]$Component = 'gui',
    [string]$Version = $env:IPGW_UI_VERSION,
    [string]$InstallDir = $(if ($env:IPGW_UI_INSTALL_DIR) { $env:IPGW_UI_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'Programs\IPGW-Meta' }),
    [switch]$NoShortcut
)

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12

$Repo = 'UnbalancedCat/ipgw-meta'

if ([string]::IsNullOrWhiteSpace($Version)) {
    Write-Host 'Resolving latest IPGW-Meta UI release (ui-v*)...'
    $Releases = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases?per_page=30" `
        -Headers @{ Accept = 'application/vnd.github+json'; 'User-Agent' = 'IPGW-Meta-UI-Installer' }
    $Match = $Releases | Where-Object { -not $_.draft -and $_.tag_name -like 'ui-v*' } | Select-Object -First 1
    if (-not $Match) {
        throw 'No ui-v* release found on GitHub. Pass -Version explicitly.'
    }
    $Version = [string]$Match.tag_name
}

if ($Version -notmatch '^ui-v\d+\.\d+\.\d+([.-][0-9A-Za-z.]+)?$') {
    throw "Invalid UI release tag: $Version (expected ui-vX.Y.Z)"
}

$BaseUrl = "https://github.com/$Repo/releases/download/$Version"
$TempDir = Join-Path ([IO.Path]::GetTempPath()) ("ipgw-ui-install-" + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $TempDir -Force | Out-Null

try {
    $SumsPath = Join-Path $TempDir 'SHA256SUMS'
    Write-Host "Downloading SHA256SUMS for $Version..."
    Invoke-WebRequest -Uri "$BaseUrl/SHA256SUMS" -OutFile $SumsPath -UseBasicParsing

    $Checksums = @{}
    foreach ($Line in (Get-Content -Path $SumsPath)) {
        if ($Line -match '^\s*([0-9a-fA-F]{64})\s+\*?(.+?)\s*$') {
            $Checksums[$Matches[2]] = $Matches[1].ToLowerInvariant()
        }
    }

    function Install-Archive {
        param(
            [Parameter(Mandatory = $true)][string]$ArchiveName,
            [Parameter(Mandatory = $true)][string]$BinaryName
        )
        if (-not $Checksums.ContainsKey($ArchiveName)) {
            throw "Archive '$ArchiveName' not listed in SHA256SUMS for $Version"
        }
        $ZipPath = Join-Path $TempDir $ArchiveName
        Write-Host "Downloading $ArchiveName..."
        Invoke-WebRequest -Uri "$BaseUrl/$ArchiveName" -OutFile $ZipPath -UseBasicParsing

        $ActualHash = (Get-FileHash -Path $ZipPath -Algorithm SHA256).Hash.ToLowerInvariant()
        $ExpectedHash = $Checksums[$ArchiveName]
        if ($ActualHash -ne $ExpectedHash) {
            throw "SHA256 mismatch for ${ArchiveName}: expected $ExpectedHash, got $ActualHash"
        }
        Write-Host "Verified SHA256 for $ArchiveName."

        $ExtractDir = Join-Path $TempDir ([IO.Path]::GetFileNameWithoutExtension($ArchiveName))
        Expand-Archive -Path $ZipPath -DestinationPath $ExtractDir -Force

        New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
        $SrcBin = Join-Path $ExtractDir $BinaryName
        if (-not (Test-Path $SrcBin)) {
            throw "Expected binary '$BinaryName' not found inside $ArchiveName"
        }
        $DstBin = Join-Path $InstallDir $BinaryName
        Copy-Item -Path $SrcBin -Destination $DstBin -Force
        Write-Host "Installed $BinaryName to $DstBin"
        return $DstBin
    }

    if ($Component -eq 'gui' -or $Component -eq 'all') {
        $GuiExe = Install-Archive -ArchiveName 'ipgw-gui-windows-amd64.zip' -BinaryName 'ipgw-gui.exe'
        if (-not $NoShortcut) {
            $StartMenuDir = Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs'
            $ShortcutPath = Join-Path $StartMenuDir 'IPGW-Meta.lnk'
            $WshShell = New-Object -ComObject WScript.Shell
            $Shortcut = $WshShell.CreateShortcut($ShortcutPath)
            $Shortcut.TargetPath = $GuiExe
            $Shortcut.WorkingDirectory = $InstallDir
            $Shortcut.IconLocation = "$GuiExe,0"
            $Shortcut.Description = 'IPGW-Meta Desktop Client'
            $Shortcut.Save()
            Write-Host "Created Start Menu shortcut: $ShortcutPath"
        }
    }

    if ($Component -eq 'web' -or $Component -eq 'all') {
        $null = Install-Archive -ArchiveName 'ipgw-web-windows-amd64.zip' -BinaryName 'ipgw-web.exe'
        $UserPath = [Environment]::GetEnvironmentVariable('Path', 'User')
        $Entries = @()
        if ($UserPath) { $Entries = $UserPath -split ';' | Where-Object { $_ } }
        if ($Entries -notcontains $InstallDir) {
            $NewPath = (($Entries + $InstallDir) -join ';')
            [Environment]::SetEnvironmentVariable('Path', $NewPath, 'User')
            Write-Host "Added $InstallDir to user PATH (reopen terminal to take effect)."
        }
    }

    Write-Host ''
    Write-Host "IPGW-Meta ($Version) installation complete!"
} finally {
    Remove-Item -Path $TempDir -Recurse -Force -ErrorAction SilentlyContinue
}
