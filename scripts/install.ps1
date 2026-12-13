# Install ghp from a checksummed Windows GitHub Release archive.
$ErrorActionPreference = 'Stop'
$repo = 'Bedatty-Engineering/ghp'
$version = if ($env:GHP_VERSION) { $env:GHP_VERSION } else { 'latest' }
$installDir = if ($env:GHP_INSTALL_DIR) { $env:GHP_INSTALL_DIR } else { Join-Path $HOME '.local/bin' }
$arch = switch ($env:PROCESSOR_ARCHITECTURE) {
    'AMD64' { 'amd64' }
    'ARM64' { 'arm64' }
    default { throw "Unsupported Windows architecture: $env:PROCESSOR_ARCHITECTURE" }
}
if ($version -ne 'latest' -and $version -notmatch '^v\d+\.\d+\.\d+$') { throw 'GHP_VERSION must be latest or a stable tag such as v1.2.3.' }
$asset = "ghp_windows_$arch.zip"
$base = if ($version -eq 'latest') { "https://github.com/$repo/releases/latest/download" } else { "https://github.com/$repo/releases/download/$version" }
$temp = Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString())
New-Item -ItemType Directory -Path $temp | Out-Null
try {
    Invoke-WebRequest -Uri "$base/$asset" -OutFile (Join-Path $temp $asset)
    Invoke-WebRequest -Uri "$base/checksums.txt" -OutFile (Join-Path $temp 'checksums.txt')
    $line = Get-Content (Join-Path $temp 'checksums.txt') | Where-Object { $_ -match "\s+$([regex]::Escape($asset))$" } | Select-Object -First 1
    if (-not $line) { throw "Checksum for $asset is missing." }
    $expected = ($line -split '\s+')[0].ToLowerInvariant()
    $actual = (Get-FileHash (Join-Path $temp $asset) -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actual -ne $expected) { throw "Checksum verification failed for $asset." }
    Expand-Archive -Path (Join-Path $temp $asset) -DestinationPath (Join-Path $temp 'package')
    New-Item -ItemType Directory -Path $installDir -Force | Out-Null
    Copy-Item (Join-Path $temp 'package/ghp.exe') (Join-Path $installDir 'ghp.exe') -Force
    Copy-Item (Join-Path $temp 'package/ghp.ps1') (Join-Path $installDir 'ghp.ps1') -Force
    Write-Host "Installed ghp to $(Join-Path $installDir 'ghp.exe')"
    $wrapperPath = Join-Path $installDir 'ghp.ps1'
    $profileDirectory = Split-Path -Parent $PROFILE
    New-Item -ItemType Directory -Path $profileDirectory -Force | Out-Null
    if (-not (Test-Path $PROFILE)) { New-Item -ItemType File -Path $PROFILE | Out-Null }
    $profileLine = ". `"$wrapperPath`""
    if (-not (Select-String -Path $PROFILE -SimpleMatch -Quiet -Pattern $profileLine)) {
        Add-Content -Path $PROFILE -Value $profileLine
    }
    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    if (($userPath -split ';') -notcontains $installDir) {
        [Environment]::SetEnvironmentVariable('Path', (@($userPath, $installDir) -join ';').Trim(';'), 'User')
    }
    if (($env:PATH -split ';') -notcontains $installDir) { $env:PATH = "$installDir;$env:PATH" }
    $agents = @('codex', 'claude') | Where-Object { Get-Command $_ -ErrorAction SilentlyContinue }
    if ($agents.Count -gt 0) {
        & (Join-Path $installDir 'ghp.exe') agent setup
        if ($LASTEXITCODE -ne 0) { throw 'ghp agent setup failed.' }
    } else {
        Write-Host "No Codex or Claude Code CLI found. Install one, then run: `"$(Join-Path $installDir 'ghp.exe')`" agent setup"
    }
    Write-Host "Configured PowerShell profile: $PROFILE"
    Write-Host 'Restart the terminal and agent client to load ghp.'
} finally {
    Remove-Item $temp -Recurse -Force -ErrorAction SilentlyContinue
}
