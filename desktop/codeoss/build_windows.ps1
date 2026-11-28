#Requires -Version 5.1
<#
  HyAgent standalone Code-OSS Windows desktop *candidate* build.
  Outputs a genuine Inno Setup .exe, never a VSIX or a renamed ZIP.
  Requires a Windows x64 build host and a clean, exact-SHA Code-OSS checkout.
  Does not use GitHub Actions CI or upload GitHub Releases.
  The produced executable is NOT a validated HyAgent product release.
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$CodeOssRoot,
    [Parameter(Mandatory = $true)][string]$HyAgentRoot,
    [Parameter(Mandatory = $true)][ValidatePattern('^[0-9a-f]{40}$')][string]$HyAgentCommit,
    [Parameter(Mandatory = $true)][string]$OutputDirectory
)
Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

if ([Environment]::OSVersion.Platform -ne [PlatformID]::Win32NT -or [Environment]::Is64BitOperatingSystem -ne $true) {
    throw 'Windows x64 build host is required; do not claim cross-platform host execution'
}
$scriptRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
$source = (Resolve-Path -LiteralPath $CodeOssRoot -ErrorAction Stop).Path
$hyagent = (Resolve-Path -LiteralPath $HyAgentRoot -ErrorAction Stop).Path
if (-not (Test-Path -LiteralPath (Join-Path $hyagent 'prototypes/workbench-interactive/index.html'))) {
    throw 'The HyAgent prototype source tree is missing'
}
if ($source -eq $hyagent) {throw 'Code-OSS source must not overwrite HyAgent repository'}

function Run-Checked([string]$name, [string[]]$arguments) {
    & $name @arguments
    if ($LASTEXITCODE -ne 0) {throw "$name exited $LASTEXITCODE"}
}
$pythonExe = (Get-Command python -ErrorAction Stop).Source
$pnpmExe = (Get-Command pnpm -ErrorAction Stop).Source
$gitExe = (Get-Command git -ErrorAction Stop).Source
$hyagentHead = (& $gitExe -C $hyagent rev-parse --verify HEAD).Trim()
if ($LASTEXITCODE -ne 0 -or $hyagentHead -cne $HyAgentCommit) {throw 'HyAgent source differs from the specified commit'}
$hyagentStatus = & $gitExe -C $hyagent status --porcelain --untracked-files=all
if ($LASTEXITCODE -ne 0 -or $hyagentStatus) {throw 'HyAgent source must be clean'}
$expectedScriptRoot = (Resolve-Path -LiteralPath (Join-Path $hyagent 'desktop/codeoss')).Path
if ($scriptRoot -ne $expectedScriptRoot) {throw 'Use the build script from the specified HyAgent checkout'}

$config = Get-Content -LiteralPath (Join-Path $scriptRoot 'desktop-config.json') -Raw -Encoding UTF8 | ConvertFrom-Json
$head = (& $gitExe -C $source rev-parse --verify HEAD).Trim()
if ($LASTEXITCODE -ne 0 -or $head -cne $config.upstream.commit) {throw 'Code-OSS HEAD differs from pinned upstream'}

if (-not (Test-Path -LiteralPath $OutputDirectory)) {New-Item -ItemType Directory -Path $OutputDirectory | Out-Null}
$output = (Resolve-Path -LiteralPath $OutputDirectory).Path
$appFolder = Join-Path (Split-Path -Parent $source) 'VSCode-win32-x64'
$setupDir = Join-Path $source '.build/win32-x64/user-setup'
foreach ($oldOutput in @($appFolder, $setupDir)) {
    if (Test-Path -LiteralPath $oldOutput) {throw "Use a fresh build directory; old build output exists: $oldOutput"}
}
if ((Get-ChildItem -LiteralPath $output -Force | Measure-Object).Count -ne 0) {throw 'Use a clean output directory'}
$receipt = Join-Path $output 'hyagent-codeoss-overlay-receipt.json'

Run-Checked $pythonExe @((Join-Path $scriptRoot 'prepare_codeoss.py'), '--codeoss-root', $source,
    '--hyagent-root', $hyagent, '--config', (Join-Path $scriptRoot 'desktop-config.json'),
    '--receipt', $receipt)
$proof = Get-Content -LiteralPath $receipt -Raw -Encoding UTF8 | ConvertFrom-Json
if ($proof.result -cne 'PREPARED_SOURCE_NOT_COMPILED_NOT_RELEASE') {throw 'Overlay provenance not accepted'}

Push-Location $source
try {
    Run-Checked $pnpmExe @('install', '--frozen-lockfile')
    Run-Checked $pnpmExe @('run', 'gulp', 'vscode-win32-x64')
    # Upstream Inno template has a mandatory Source: "tools\*" entry. The
    # inno_updater/vcruntime pair is emitted by a separate gulp task; without
    # it ISCC aborts with "No files found matching ...\tools\*".
    Run-Checked $pnpmExe @('run', 'gulp', 'vscode-win32-x64-inno-updater')
    $appExe = Join-Path $appFolder 'HyAgent.exe'
    $bundledManifest = Join-Path $appFolder 'resources/app/extensions/hyagent-workbench/package.json'
    $bundledPage = Join-Path $appFolder 'resources/app/extensions/hyagent-workbench/media/index.html'
    $product = Join-Path $appFolder 'resources/app/product.json'
    foreach ($required in @($appExe, $bundledManifest, $bundledPage, $product)) {
        if (-not (Test-Path -LiteralPath $required -PathType Leaf)) {throw "Code-OSS desktop build missing $required"}
    }
    $productData = Get-Content -LiteralPath $product -Raw -Encoding UTF8 | ConvertFrom-Json
    if ($productData.nameShort -cne 'HyAgent' -or $productData.applicationName -cne 'hyagent') {
        throw 'Desktop output product branding differs from HyAgent'
    }
    $builtIn = Get-Content -LiteralPath $bundledManifest -Raw -Encoding UTF8 | ConvertFrom-Json
    if ($builtIn.name -cne 'hyagent-workbench' -or $builtIn.main -cne './boot.js') {
        throw 'Built-in startup workbench is missing'
    }
    $payloadProof = & $pythonExe (Join-Path $scriptRoot 'verify_packaged_workbench.py') --source $source --app (Join-Path $appFolder 'resources/app') --receipt $receipt
    if ($LASTEXITCODE -ne 0) {throw 'Packaged HyAgent workbench payload verification failed'}
    $payload = $payloadProof | ConvertFrom-Json
    if ($payload.status -cne 'WORKBENCH_PAYLOAD_VERIFIED_NOT_LAUNCHED') {throw 'Invalid payload verification result'}
    $payloadProof | Set-Content -LiteralPath (Join-Path $output 'workbench-payload.json') -Encoding utf8
    Run-Checked $pnpmExe @('run', 'gulp', 'vscode-win32-x64-user-setup')
    $setup = Join-Path $source '.build/win32-x64/user-setup/VSCodeSetup.exe'
    if (-not (Test-Path -LiteralPath $setup -PathType Leaf)) {
        throw 'Official Inno Setup task has not emitted a Windows installer executable'
    }
    $setupItem = Get-Item -LiteralPath $setup
    if ($setupItem.Length -lt 1024 * 1024) {
        throw 'Installer is implausibly small and cannot be accepted'
    }
    # This is a BUILD CANDIDATE. Real installation / Rust linkage remain NOT_RUN.
    $target = Join-Path $output 'HyAgent-Windows-x64-Setup-UNTESTED.exe'
    if (Test-Path -LiteralPath $target) {throw 'Refusing to overwrite an existing candidate'}
    Copy-Item -LiteralPath $setup -Destination $target
    $digest = (Get-FileHash -LiteralPath $target -Algorithm SHA256).Hash.ToLowerInvariant()
    $report = [ordered]@{
        schema = 'hyagent.desktop.windows.build-candidate.v1'
        upstream_codeoss_sha = $head
        hyagent_source_sha = $hyagentHead
        workbench_payload_verified = $true
        stage = 'WINDOWS_INSTALLER_BUILT_REAL_INSTALLATION_NOT_RUN'
        artifact = 'HyAgent-Windows-x64-Setup-UNTESTED.exe'
        artifact_sha256 = $digest
        bytes = (Get-Item -LiteralPath $target).Length
        extension_host_installed = $false
        rust_core_machine_acceptance = $false
        user_e2e_acceptance = $false
        release_authorized = $false
        github_release_uploaded = $false
    }
    $report | ConvertTo-Json -Depth 8 | Set-Content -LiteralPath (Join-Path $output 'build-candidate.json') -Encoding utf8
    Write-Host "Candidate Windows installer built: $target"
    Write-Host "SHA256: $digest"
    Write-Warning 'NOT RELEASE READY: Code-OSS host, Rust core, Windows install/uninstall and E2E require independent testing'
} finally {
    Pop-Location
}
