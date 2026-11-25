#Requires -Version 5.1
<#
  INTEGRATION SMOKE ONLY, run by the developer in an ephemeral Windows VM.
  Installs/uninstalls the real Inno Setup candidate and launches HyAgent.exe.
  No CI; this is NOT a Rust product acceptance or Release authorization.
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$Installer,
    [Parameter(Mandatory = $true)][string]$EvidenceDirectory
)
Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
if ([Environment]::OSVersion.Platform -ne [PlatformID]::Win32NT -or -not [Environment]::Is64BitOperatingSystem) {
    throw 'A Windows x64 machine is required'
}
if ($env:HYAGENT_EPHEMERAL_WINDOWS_VM -cne 'I_AM_A_DISPOSABLE_VM') {
    throw 'Refusing to change the host: only an explicit disposable Windows VM is permitted'
}
$setup = (Resolve-Path -LiteralPath $Installer -ErrorAction Stop).Path
if ([IO.Path]::GetExtension($setup).ToLowerInvariant() -cne '.exe') {
    throw 'Windows installer must be an actual executable, not a .vsix/.zip'
}
if ((Get-Item -LiteralPath $setup).Length -lt 1048576) {throw 'Installer too small'}
$evidence = $EvidenceDirectory
if (-not (Test-Path -LiteralPath $evidence)) {New-Item -ItemType Directory -Path $evidence | Out-Null}
$evidence = (Resolve-Path -LiteralPath $evidence).Path
if ((Get-ChildItem -LiteralPath $evidence -Force | Measure-Object).Count -ne 0) {
    throw 'Evidence directory must be empty to avoid overwriting prior proof'
}
# This GUID is fixed in desktop-config.json and intentionally differs from the Microsoft Code-OSS AppId.
$appUninstallKey = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\7E8C92D4-A992-5C45-A815-EC682BE74555_is1'
if (Test-Path -LiteralPath $appUninstallKey) {
    throw 'HyAgent already installed: never overwrite a user installation during a smoke test'
}
$runPath = Join-Path $env:TEMP ('HyAgent-Smoke-' + [guid]::NewGuid().ToString('N'))
$installPath = Join-Path $runPath 'install'
$userData = Join-Path $runPath 'userdata'
$extensionData = Join-Path $runPath 'extensions'
New-Item -ItemType Directory -Path $installPath, $userData, $extensionData -Force | Out-Null
$report = [ordered]@{
    schema = 'hyagent.desktop.win32.smoke.v1'
    status = 'RUNNING'
    machine = $env:COMPUTERNAME
    os_version = [Environment]::OSVersion.VersionString
    installer_sha256 = (Get-FileHash -Algorithm SHA256 -LiteralPath $setup).Hash.ToLowerInvariant()
    install_pass = $false
    executable_launch_pass = $false
    uninstall_pass = $false
    builtin_workbench_files_present = $false
    rust_core_machine_accepted = $false
    user_goal_e2e_accepted = $false
    authorized_for_release = $false
}
$program = Join-Path $installPath 'HyAgent.exe'
try {
    $arguments = @('/VERYSILENT', '/SUPPRESSMSGBOXES', '/NORESTART', '/SP-', ('/DIR="' + $installPath + '"'))
    $installerRun = Start-Process -FilePath $setup -ArgumentList $arguments -Wait -PassThru
    if ($installerRun.ExitCode -ne 0) {throw "Inno install failed $($installerRun.ExitCode)"}
    if (-not (Test-Path -LiteralPath $program -PathType Leaf)) {throw 'Installed HyAgent.exe was not found'}
    $manifest = Join-Path $installPath 'resources/app/extensions/hyagent-workbench/package.json'
    $page = Join-Path $installPath 'resources/app/extensions/hyagent-workbench/media/index.html'
    if (-not (Test-Path $manifest) -or -not (Test-Path $page)) {throw 'Built-in workbench missing from installation'}
    $meta = Get-Content -LiteralPath $manifest -Encoding UTF8 -Raw | ConvertFrom-Json
    if ($meta.main -cne './boot.js' -or $meta.name -cne 'hyagent-workbench') {
        throw 'Installed workbench manifest identity mismatch'
    }
    $report.install_pass = $true
    $report.builtin_workbench_files_present = $true
    $process = Start-Process -FilePath $program -ArgumentList @(
        ('--user-data-dir="' + $userData + '"'), ('--extensions-dir="' + $extensionData + '"')) -PassThru
    try {
        Start-Sleep -Seconds 12
        $process.Refresh()
        if ($process.HasExited) {throw "HyAgent exited during smoke launch: $($process.ExitCode)"}
        $report.executable_launch_pass = $true
    } finally {
        if (-not $process.HasExited) {
            Stop-Process -Id $process.Id -Force -ErrorAction SilentlyContinue
            $process.WaitForExit(5000) | Out-Null
        }
    }
    $uninstall = Join-Path $installPath 'unins000.exe'
    if (-not (Test-Path -LiteralPath $uninstall -PathType Leaf)) {throw 'Uninstaller absent'}
    $uninstallRun = Start-Process -FilePath $uninstall -ArgumentList @('/VERYSILENT','/NORESTART') -Wait -PassThru
    if ($uninstallRun.ExitCode -ne 0) {throw "Uninstall failed $($uninstallRun.ExitCode)"}
    if (Test-Path -LiteralPath $program -PathType Leaf) {throw 'Application executable remains after uninstall'}
    $report.uninstall_pass = $true
    $report.status = 'INSTALL_LAUNCH_UNINSTALL_PASS_PENDING_PRODUCT_E2E'
} catch {
    $report.status = 'FAILED'
    $report['error'] = $_.Exception.Message
    throw
} finally {
    $report | ConvertTo-Json -Depth 6 | Set-Content -LiteralPath (Join-Path $evidence 'smoke-report.json') -Encoding UTF8
    # Deliberately keep this VM-only test's temporary files if cleanup is uncertain.
    # The disposable VM is destroyed after evidence collection, not used by a human.
}
