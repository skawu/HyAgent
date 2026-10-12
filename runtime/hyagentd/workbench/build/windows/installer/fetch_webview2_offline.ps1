<#
Fetches the Microsoft WebView2 Evergreen **Standalone** installer that the offline Workbench installer bundles.

The Wails template bundles MicrosoftEdgeWebview2Setup.exe, the *bootstrapper*, which downloads the runtime from the
internet during installation. The standalone installer is the complete offline package, so the Workbench installer
also works on a machine that has no WebView2 and no network.

The payload is about 204 MB, so it is NOT committed to the repository. Fetch it before building:

    powershell -ExecutionPolicy Bypass -File build/windows/installer/fetch_webview2_offline.ps1

The pinned Microsoft link, the exact byte size, the SHA-256 and a valid Microsoft signature are all required; a
mismatch deletes the download and fails, so an unverified payload can never end up inside a shipped installer.

Then build the installer with makensis directly, which project.nsi documents as a supported path:

    makensis -DARG_WAILS_AMD64_BINARY="..\..\bin\HyAgent Workbench.exe" project.nsi
#>
param(
    [string]$Destination = (Join-Path $PSScriptRoot 'webview2\MicrosoftEdgeWebView2RuntimeInstallerX64.exe')
)

$ErrorActionPreference = 'Stop'

# Evergreen Standalone Installer, x64 (the bootstrapper is linkid=2124703; that one needs the network).
$uri = 'https://go.microsoft.com/fwlink/?linkid=2124701'
$expectedSha256 = '2A6ADD76C37BFA872EB8C2B22D45B3216B8E2A1F193E0774006340FF62AC5FA0'
$expectedSize = 214090448
$expectedSigner = 'CN=Microsoft Corporation'

function Test-Payload([string]$path) {
    if (-not (Test-Path $path)) { return $false }
    $item = Get-Item $path
    if ($item.Length -ne $expectedSize) { return $false }
    $hash = (Get-FileHash $path -Algorithm SHA256).Hash
    if ($hash -ne $expectedSha256) { return $false }
    $signature = Get-AuthenticodeSignature $path
    return ($signature.Status -eq 'Valid' -and $signature.SignerCertificate.Subject -like ('*' + $expectedSigner + '*'))
}

New-Item -ItemType Directory -Force (Split-Path $Destination) | Out-Null

if (Test-Payload $Destination) {
    Write-Host "verified payload already present: $Destination"
    Write-Host ("sha256=" + $expectedSha256 + " bytes=" + $expectedSize)
    exit 0
}

Write-Host "downloading the WebView2 Evergreen Standalone installer from $uri"
& curl.exe -L --retry 3 --max-time 1800 -o $Destination $uri
if ($LASTEXITCODE -ne 0) { throw "the download failed with exit code $LASTEXITCODE" }

if (-not (Test-Payload $Destination)) {
    $hash = if (Test-Path $Destination) { (Get-FileHash $Destination -Algorithm SHA256).Hash } else { '(absent)' }
    $size = if (Test-Path $Destination) { (Get-Item $Destination).Length } else { 0 }
    Remove-Item -Force $Destination -ErrorAction SilentlyContinue
    throw ("the downloaded payload is not the pinned Microsoft package: bytes=$size sha256=$hash" +
        " (expected bytes=$expectedSize sha256=$expectedSha256 with a valid Microsoft signature)")
}

Write-Host "verified payload: $Destination"
Write-Host ("sha256=" + $expectedSha256 + " bytes=" + $expectedSize)
