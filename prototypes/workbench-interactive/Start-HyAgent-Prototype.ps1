# Windows PowerShell 5.1+; launch the local offline prototype in Microsoft Edge app mode.
$ErrorActionPreference = 'Stop'
$index = Join-Path $PSScriptRoot 'index.html'
if (-not (Test-Path -LiteralPath $index -PathType Leaf)) { throw 'index.html not found' }
$edge = Get-Command msedge.exe -ErrorAction SilentlyContinue
$edgePath = if ($edge) { $edge.Source } else { $null }
if (-not $edgePath) {
    foreach ($candidate in @(
        (Join-Path ${env:ProgramFiles(x86)} 'Microsoft\Edge\Application\msedge.exe'),
        (Join-Path $env:ProgramFiles 'Microsoft\Edge\Application\msedge.exe'),
        (Join-Path $env:LOCALAPPDATA 'Microsoft\Edge\Application\msedge.exe')
    )) {
        if ($candidate -and (Test-Path -LiteralPath $candidate -PathType Leaf)) {
            $edgePath = $candidate
            break
        }
    }
}
if (-not $edgePath) {
    Write-Error 'Microsoft Edge not found. Open index.html manually in Edge or Chrome.'
    exit 2
}
$fullPath = [System.IO.Path]::GetFullPath($index)
$uri = [System.Uri]::new($fullPath).AbsoluteUri
# Use the system Edge profile; no privileged access, install or custom web service.
# This is browser app mode, NOT a native desktop executable.
Start-Process -FilePath $edgePath -ArgumentList @('--no-first-run', ('--app=' + $uri))
