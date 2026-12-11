# Remove the ghp Windows binary and PowerShell wrapper.
$installDir = if ($env:GHP_INSTALL_DIR) { $env:GHP_INSTALL_DIR } else { Join-Path $HOME '.local/bin' }
foreach ($file in @('ghp.exe', 'ghp.ps1')) {
    $target = Join-Path $installDir $file
    if (Test-Path $target) { Remove-Item $target -Force; Write-Host "Removed $target" }
    else { Write-Host "Not installed: $target" }
}
