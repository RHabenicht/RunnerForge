$ErrorActionPreference = 'Stop'
$root = Join-Path $env:RUNNER_TEMP 'RunnerForge install test'
$setup = Join-Path $PSScriptRoot '..\dist\RunnerForge-Setup-0.2.0.exe'
$p = Start-Process $setup -ArgumentList @('/VERYSILENT', '/SUPPRESSMSGBOXES', '/NORESTART', ('/DIR="' + $root + '"')) -Wait -PassThru
if ($p.ExitCode -ne 0) { throw "Installer failed: $($p.ExitCode)" }
$exe = Join-Path $root 'RunnerForge.exe'
if (!(Test-Path $exe)) { throw 'Installed executable missing' }
foreach ($relative in @('LICENSE', 'README.md', 'DEVELOPMENT_STATUS.txt', 'race-packs\NightLife-Rebuilt-Races.dat', 'race-packs\README.md')) {
  $installed = Join-Path $root $relative
  $source = Join-Path (Split-Path $PSScriptRoot -Parent) $relative
  if (!(Test-Path $installed)) { throw "Installed file missing: $relative" }
  if ((Get-FileHash $installed -Algorithm SHA256).Hash -ne (Get-FileHash $source -Algorithm SHA256).Hash) {
    throw "Installed file differs from source: $relative"
  }
}
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class RunnerForgeSplashWindow {
  [DllImport("user32.dll", CharSet = CharSet.Unicode)]
  public static extern IntPtr FindWindow(string className, string windowName);
}
'@
$p = Start-Process $exe -PassThru
try {
  $splashSeen = $false
  for ($i=0; $i -lt 20; $i++) {
    Start-Sleep -Milliseconds 100
    $p.Refresh()
    if ($p.HasExited) { throw 'Installed application exited before its splash opened' }
    if ([RunnerForgeSplashWindow]::FindWindow('RunnerForgeSplash', 'Starting') -ne [IntPtr]::Zero) {
      $splashSeen = $true
      break
    }
  }
  if (!$splashSeen) { throw 'Embedded RunnerForge splash did not open' }
  $splashClock = [Diagnostics.Stopwatch]::StartNew()
  while ([RunnerForgeSplashWindow]::FindWindow('RunnerForgeSplash', 'Starting') -ne [IntPtr]::Zero -and $splashClock.Elapsed.TotalSeconds -lt 12) {
    Start-Sleep -Milliseconds 100
  }
  if ($splashClock.Elapsed.TotalSeconds -lt 5.3) { throw 'RunnerForge splash closed before six seconds' }
  if ([RunnerForgeSplashWindow]::FindWindow('RunnerForgeSplash', 'Starting') -ne [IntPtr]::Zero) { throw 'RunnerForge splash did not close' }
  for ($i=0; $i -lt 80; $i++) {
    Start-Sleep -Milliseconds 250
    $p.Refresh()
    if ($p.HasExited) { throw 'Installed application exited early' }
    if ($p.MainWindowHandle -ne 0 -and $p.MainWindowTitle -match '^RunnerForge') { break }
  }
  if ($p.MainWindowHandle -eq 0 -or $p.MainWindowTitle -notmatch '^RunnerForge') { throw 'Installed application has no main window' }
  if (!$p.CloseMainWindow() -or !$p.WaitForExit(10000)) { throw 'Installed application did not close normally' }
} finally { if (!$p.HasExited) { Stop-Process -Id $p.Id -Force } }
# A save created by the user must survive uninstallation, even in the app folder.
$save = Join-Path $root 'preserve-character.json'
Set-Content $save '{"name":"Preserve me"}'
$uninstall = Join-Path $root 'unins000.exe'
$p = Start-Process $uninstall -ArgumentList @('/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART') -Wait -PassThru
if ($p.ExitCode -ne 0) { throw "Uninstaller failed: $($p.ExitCode)" }
if (Test-Path $exe) { throw 'Executable left behind after uninstall' }
if (!(Test-Path $save)) { throw 'Uninstall deleted a user save' }
