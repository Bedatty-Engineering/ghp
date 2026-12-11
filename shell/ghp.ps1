# Dot-source from your PowerShell profile for a consistent command wrapper.
function ghp {
    $executable = Get-Command ghp.exe -ErrorAction Stop
    & $executable.Source @args
    return $LASTEXITCODE
}
