# Build the current SourceForge source snapshot locally; no repository writes or uploads.
[CmdletBinding()]
param(
    [string]$Source = (Split-Path $PSScriptRoot -Parent),
    [string]$InnoCompiler = "${env:ProgramFiles(x86)}\Inno Setup 6\ISCC.exe",
    [switch]$IsolatedInstallTest
)
$ErrorActionPreference = 'Stop'
function Invoke-Checked([string]$Program, [string[]]$Arguments) {
    & $Program @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$Program failed with exit code $LASTEXITCODE" }
}
$root = (Resolve-Path -LiteralPath $Source).Path
$version = (Get-Content (Join-Path $root 'VERSION') -Raw).Trim()
foreach ($relative in @('README.md','LICENSE','go\go.mod','go\cmd\nsrcgii','installer\RunnerForge.iss')) {
    if (!(Test-Path -LiteralPath (Join-Path $root $relative))) { throw "Source tree missing $relative" }
}
if (!(Get-Command python -ErrorAction SilentlyContinue)) { throw 'Install Python 3 before running this script.' }
if (!(Get-Command go -ErrorAction SilentlyContinue)) { throw 'Install Go (version specified by go/go.mod) before running this script.' }
if (!(Test-Path -LiteralPath $InnoCompiler -PathType Leaf)) { throw 'Install Inno Setup 6 or specify -InnoCompiler.' }
Push-Location $root
try {
    Invoke-Checked 'python' @('tools/check_version.py')
    Invoke-Checked 'python' @('-m','unittest','discover','-s','.','-p','test_*.py')
    Push-Location (Join-Path $root 'go')
    try {
        Invoke-Checked 'go' @('test','-timeout','3m','-v','./...')
        Invoke-Checked 'go' @('vet','./...')
        Invoke-Checked 'go' @('build','-ldflags=-H windowsgui','-o','RunnerForge.exe','./cmd/nsrcgii')
        $p = Start-Process '.\RunnerForge.exe' -PassThru
        try {
            for ($i=0; $i -lt 40; $i++) {
                Start-Sleep -Milliseconds 500
                $p.Refresh()
                if ($p.HasExited) { throw 'RunnerForge exited before opening a window.' }
                if ($p.MainWindowHandle -ne 0 -and $p.MainWindowTitle -like "RunnerForge $version*") { break }
            }
            if ($p.MainWindowHandle -eq 0 -or $p.MainWindowTitle -notlike "RunnerForge $version*") { throw 'RunnerForge versioned main window not found.' }
            if (!$p.CloseMainWindow() -or !$p.WaitForExit(10000)) { throw 'RunnerForge did not close normally.' }
        } finally { if (!$p.HasExited) { Stop-Process -Id $p.Id -Force } }
    } finally { Pop-Location }
    # Match the output name in the installer project, not an unrelated older installer.
    $iss = Join-Path $root 'installer\RunnerForge.iss'
    $outputName = Select-String -LiteralPath $iss -Pattern '^OutputBaseFilename=(.+)$'
    if (!$outputName -or @($outputName).Count -ne 1) { throw 'Cannot determine installer output name.' }
    $setupPath = Join-Path (Join-Path $root 'dist') ($outputName.Matches[0].Groups[1].Value.Trim() + '.exe')
    $buildStarted = [DateTime]::UtcNow
    Invoke-Checked $InnoCompiler @($iss)
    $setup = Get-Item -LiteralPath $setupPath
    if ($setup.LastWriteTimeUtc -lt $buildStarted.AddSeconds(-2)) { throw 'Installer was not rebuilt.' }
    if ($IsolatedInstallTest) {
        if (!(Test-Path -LiteralPath (Join-Path $root 'installer\test-install.ps1'))) { throw 'Installation test script is missing.' }
        # This switch is ONLY for a disposable Windows VM or a fresh test account.
        $env:RUNNER_TEMP = Join-Path ([System.IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString())
        New-Item -ItemType Directory -Path $env:RUNNER_TEMP | Out-Null
        Push-Location (Join-Path $root 'go')
        try { & (Join-Path $root 'installer\test-install.ps1') } finally { Pop-Location }
        Write-Host 'Isolated installer acceptance completed.'
    } else { Write-Host 'Installer install/uninstall acceptance NOT run. Use a disposable Windows VM with -IsolatedInstallTest.' }
    $hashes = @(
        (Get-FileHash -Algorithm SHA256 -LiteralPath $setup.FullName)
        (Get-FileHash -Algorithm SHA256 -LiteralPath (Join-Path $root 'go\RunnerForge.exe'))
    )
    $hashes | ForEach-Object { "$($_.Hash.ToLowerInvariant())  $(Split-Path $_.Path -Leaf)" } | Set-Content -Encoding ascii -LiteralPath (Join-Path $root 'dist\SHA256SUMS.txt')
    $hashes | Format-Table -AutoSize
    Write-Host "Installer: $($setup.FullName)"
} finally { Pop-Location }
