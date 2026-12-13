# WK-03 Windows machine evidence runner. Does not approve a PR or unlock G5.
# Run from a trusted Windows PowerShell 5.1+ host:
#   powershell -NoProfile -ExecutionPolicy Bypass -File scripts/verify-windows.ps1
param([string]$EvidenceDir = $env:WK03_EVIDENCE_DIR)
Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$crate = Split-Path -Parent $PSScriptRoot
# Select-Object -First 1 closes the native git pipe early on PowerShell 5.1,
# which sets $LASTEXITCODE to -1 and falsely blocks every Windows run.
# Out-String consumes the full stream so the exit code remains truthful.
$root = (& git -C $crate rev-parse --show-toplevel | Out-String).Trim()
if ($LASTEXITCODE -ne 0) { throw 'WK03 source is not in a Git checkout' }
if ([string]::IsNullOrWhiteSpace($EvidenceDir)) {
    $EvidenceDir = Join-Path $env:TEMP ('hyagent-wk03-windows-' + [guid]::NewGuid().ToString('N'))
}
# A prior run's evidence must NEVER be overwritten or blended with this
# commit's logs, even when an operator supplies WK03_EVIDENCE_DIR explicitly.
# The path must be new; use a different one for each run.
if (Test-Path -LiteralPath $EvidenceDir) {
    throw ('WK03 refuses to reuse evidence directory: ' + $EvidenceDir)
}
New-Item -ItemType Directory -Path $EvidenceDir -ErrorAction Stop | Out-Null
$resultPath = Join-Path $EvidenceDir 'results.tsv'
'step' + "`t" + 'exit_code' + "`t" + 'stdout' + "`t" + 'stderr' | Set-Content -Path $resultPath
$sourceSha = (& git -C $root rev-parse HEAD | Out-String).Trim()
$status = 'NOT_RUN'
$lockStatus = 'UNDETERMINED'
$exitCode = 0
$script:failedSteps = @()

function Run-WK03Step {
    param([string]$Name, [string[]]$Arguments, [switch]$CollectFailure)
    $out = Join-Path $EvidenceDir ($Name + '.stdout.log')
    $err = Join-Path $EvidenceDir ($Name + '.stderr.log')
    $proc = Start-Process -FilePath $script:cargoPath -ArgumentList $Arguments -Wait -PassThru -NoNewWindow -RedirectStandardOutput $out -RedirectStandardError $err
    $code = [int]$proc.ExitCode
    Add-Content -Path $resultPath -Value ($Name + "`t" + $code + "`t" + (Split-Path -Leaf $out) + "`t" + (Split-Path -Leaf $err))
    if ($code -ne 0) {
        if ($CollectFailure) {
            $script:failedSteps += ($Name + ':' + $code)
            return
        }
        $script:status = 'FAILED_' + $Name
        $script:exitCode = $code
        throw ('WK03 step failed: ' + $Name + ' exit=' + $code)
    }
}

try {
    $osInfo = [System.Environment]::OSVersion.VersionString
    $envReport = @(
        ('utc_start=' + (Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ')),
        ('source_sha=' + $sourceSha),
        ('os=' + $osInfo),
        ('powershell=' + $PSVersionTable.PSVersion.ToString())
    )
    foreach ($tool in @('git', 'cargo', 'rustc')) {
        $cmd = Get-Command $tool -ErrorAction SilentlyContinue
        if ($null -eq $cmd) {
            $envReport += ($tool + '=ABSENT')
        } else {
            $versionOutput = (& $tool --version 2>&1 | Out-String).Trim()
            $envReport += ($tool + '=' + $versionOutput)
        }
    }
    $envReport | Set-Content -Path (Join-Path $EvidenceDir 'environment.txt')

    $cargoCommand = Get-Command cargo -ErrorAction SilentlyContinue
    $rustCommand = Get-Command rustc -ErrorAction SilentlyContinue
    if (($null -eq $cargoCommand) -or ($null -eq $rustCommand)) {
        $status = 'BLOCKED_TOOLCHAIN_ABSENT'
        $exitCode = 21
        throw 'Cargo or rustc is unavailable'
    }
    $script:cargoPath = $cargoCommand.Source

    $dirty = & git -C $root status --porcelain --untracked-files=all -- crates/hyagent-wk03
    if ($LASTEXITCODE -ne 0 -or $dirty) {
        $status = 'BLOCKED_DIRTY_WK03_SOURCE'
        $exitCode = 22
        throw 'WK03 worktree is not clean before validation'
    }
    Push-Location $crate
    try {
        if (-not (Test-Path -LiteralPath 'Cargo.lock')) {
            $lockStatus = 'PROVISIONAL_NOT_COMMITTED'
            Run-WK03Step -Name 'generate_lockfile' -Arguments @('generate-lockfile')
        } else {
            $lockStatus = 'PRESENT'
        }
        # The non-failing form of ls-files is required on PowerShell 5.1:
        # --error-unmatch writes to stderr for an absent lockfile and can
        # throw under ErrorActionPreference=Stop before we label the outcome.
        $trackedLock = @(& git -C $root ls-files -- crates/hyagent-wk03/Cargo.lock)
        if ($LASTEXITCODE -ne 0) {
            $status = 'BLOCKED_SOURCE_STATUS_UNAVAILABLE'
            $exitCode = 26
            throw 'Unable to inspect tracked Cargo.lock status'
        }
        if ($trackedLock.Count -ne 1) {
            $lockStatus = 'PROVISIONAL_NOT_COMMITTED'
        }

        # The complete Cargo dependency graph is captured for subsequent
        # independent SBOM and licensing review. This does not approve licenses.
        Run-WK03Step -Name 'metadata' -Arguments @('metadata', '--locked', '--format-version', '1')
        # Once dependencies are resolved, do not waste a full Windows
        # machine run by stopping at the first formatting failure. Capture
        # exit codes and logs for all four checks, then fail closed.
        Run-WK03Step -Name 'format' -Arguments @('fmt', '--all', '--', '--check') -CollectFailure
        Run-WK03Step -Name 'compile' -Arguments @('check', '--all-targets', '--locked') -CollectFailure
        Run-WK03Step -Name 'tests' -Arguments @('test', '--all-targets', '--locked') -CollectFailure
        Run-WK03Step -Name 'clippy' -Arguments @('clippy', '--all-targets', '--locked', '--', '-D', 'warnings') -CollectFailure
    } finally {
        Pop-Location
    }

    if ($script:failedSteps.Count -ne 0) {
        $script:failedSteps | Set-Content -Path (Join-Path $EvidenceDir 'failed_steps.txt')
        $status = 'FAILED_MACHINE_COMMANDS'
        $exitCode = 28
        throw ('WK03 machine commands failed: ' + ($script:failedSteps -join ', '))
    }
    $headAfter = (& git -C $root rev-parse HEAD | Out-String).Trim()
    if ($headAfter -ne $sourceSha) {
        $status = 'BLOCKED_SHA_CHANGED_DURING_RUN'
        $exitCode = 23
        throw 'Source SHA changed during validation'
    }
    if ($lockStatus -ne 'PRESENT') {
        $status = 'PROVISIONAL_PASS_LOCKFILE_NOT_COMMITTED_NOT_ACCEPTED'
        $exitCode = 24
        throw 'Generated lockfile requires independent review and commit before acceptance'
    }
    $dirtyAfter = & git -C $root status --porcelain --untracked-files=all -- crates/hyagent-wk03
    if ($LASTEXITCODE -ne 0 -or $dirtyAfter) {
        $status = 'PROVISIONAL_PASS_SOURCE_DIRTY_NOT_ACCEPTED'
        $exitCode = 25
        throw 'WK03 worktree changed during verification'
    }
    $status = 'MACHINE_COMMANDS_EXIT_ZERO_PENDING_INDEPENDENT_REVIEW'
} catch {
    if ($exitCode -eq 0) { $exitCode = 1; $status = 'RUNNER_ERROR' }
    $_.Exception.Message | Set-Content -Path (Join-Path $EvidenceDir 'error.txt')
} finally {
    $endSha = (& git -C $root rev-parse HEAD | Out-String).Trim()
    @(
        ('source_sha=' + $sourceSha),
        ('end_sha=' + $endSha),
        ('status=' + $status),
        ('lockfile_status=' + $lockStatus),
        ('exit_code=' + $exitCode),
        ('evidence_directory=' + $EvidenceDir)
    ) | Set-Content -Path (Join-Path $EvidenceDir 'summary.txt')
    Write-Output ('WK03 status=' + $status + ' exit=' + $exitCode + ' evidence=' + $EvidenceDir)
}
exit $exitCode
