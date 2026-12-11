# Update ghp from the latest or a pinned stable release.
$ErrorActionPreference = 'Stop'
$installDir = if ($env:GHP_INSTALL_DIR) { $env:GHP_INSTALL_DIR } else { Join-Path $HOME '.local/bin' }
if (-not (Test-Path (Join-Path $installDir 'ghp.exe'))) { throw "ghp is not installed at $installDir; run scripts/install.ps1 first." }
$installer = Join-Path $PSScriptRoot 'install.ps1'
if (Test-Path $installer) { & $installer } else { Invoke-Expression (Invoke-RestMethod 'https://raw.githubusercontent.com/Bedatty-Engineering/ghp/main/scripts/install.ps1') }
