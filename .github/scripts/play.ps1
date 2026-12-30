# Starts the game on Windows, waits for its window, takes a picture of the screen and closes the window.
param(
  [Parameter(Mandatory)] [string] $Exe,
  [Parameter(Mandatory)] [string] $Picture
)
$ErrorActionPreference = "Stop"

function Fail([string] $message) {
  $log = Join-Path $env:APPDATA "$([IO.Path]::GetFileNameWithoutExtension($Exe))\error.log"
  if (Test-Path $log) { Get-Content $log | Write-Host }
  if (-not $game.HasExited) { $game.Kill() }
  throw $message
}

Write-Host "$(Get-Date -Format T) starting the game"
$game = Start-Process $Exe -PassThru
$null = $game.Handle  # without this, Windows PowerShell can't tell the exit code later

for ($i = 0; $i -lt 60; $i++) {
  $game.Refresh()
  if ($game.HasExited) { Fail "the game ended before it showed a window (exit code $($game.ExitCode))" }
  if ($game.MainWindowHandle -ne 0) { break }
  Start-Sleep 1
}
if ($game.MainWindowHandle -eq 0) { Fail "the game showed no window" }

Write-Host "$(Get-Date -Format T) the window is there"
Start-Sleep 5
if ($game.HasExited) { Fail "the game ended by itself (exit code $($game.ExitCode))" }
try {
  Add-Type -AssemblyName System.Windows.Forms, System.Drawing
  $screen = [Windows.Forms.Screen]::PrimaryScreen.Bounds
  $bitmap = New-Object Drawing.Bitmap $screen.Width, $screen.Height
  [Drawing.Graphics]::FromImage($bitmap).CopyFromScreen($screen.Location, [Drawing.Point]::Empty, $screen.Size)
  $bitmap.Save($Picture)
} catch {
  Write-Host "no picture this time: $_"
}

Write-Host "$(Get-Date -Format T) closing the window"
if (-not $game.CloseMainWindow()) { Fail "the window can't be closed" }
if (-not $game.WaitForExit(30000)) { Fail "the game didn't quit" }
if ($game.ExitCode -ne 0) { Fail "the game ended with exit code $($game.ExitCode)" }
Write-Host "$(Split-Path -Leaf $Exe) started, showed its window and quit"
