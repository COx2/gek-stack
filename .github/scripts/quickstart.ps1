# Runs a code block from quickstart.sh as if it were pasted into a newly opened window.
param(
  [Parameter(Mandatory)] [ValidateSet("cmd", "powershell")] [string] $Shell,
  [Parameter(Mandatory)] [string] $Block,
  [switch] $First,   # the PC must not have Go or Kompou yet
  [switch] $HideGit  # act like a PC without Git
)
$ErrorActionPreference = "Stop"

# A new window reads PATH from the registry. Without GITHUB_PATH, Kompou's script adds itself there, as on any PC.
# The Go that comes with the runner is in the tool cache, so we leave that out.
$env:GITHUB_PATH = $null
$path = "Machine", "User" | ForEach-Object { [Environment]::GetEnvironmentVariable("Path", $_) -split ";" } |
  Where-Object { $_ -and $_ -notmatch "hostedtoolcache" }
if ($HideGit) { $path = $path | Where-Object { $_ -notmatch "\\Git\\" } }
$env:Path = (@($path) + "$env:LOCALAPPDATA\Microsoft\WindowsApps") -join ";"

$hidden = @()
if ($First) { $hidden += "go", "kompou" }
if ($HideGit) { $hidden += "git" }
foreach ($tool in $hidden) {
  $found = Get-Command $tool -ErrorAction SilentlyContinue
  if ($found) { throw "$tool is already there: $($found.Source)" }
}

# These two codes of winget mean that the package is already there, as Git is on the runner.
$lines = Get-Content $Block | Where-Object { $_ }
if ($Shell -eq "cmd") {
  $script = "$Block.cmd"
  $lines | ForEach-Object {
    $_ -replace "^scripts\\", "call scripts\"
    'if not "%errorlevel%"=="0" if not "%errorlevel%"=="-1978335189" if not "%errorlevel%"=="-1978335135" exit /b 1'
  } | Set-Content $script -Encoding Ascii
  cmd /d /c $script
} else {
  $script = "$Block.ps1"
  $lines | ForEach-Object {
    "Write-Host '> $($_ -replace "'", "''")'"
    $_ -replace "^msiexec .*", '$& | Out-Host'  # PowerShell doesn't wait for a program with a window
    'if ($LASTEXITCODE -and $LASTEXITCODE -notin -1978335189, -1978335135) { exit 1 }'
  } | Set-Content $script -Encoding Ascii
  powershell -NoProfile -ExecutionPolicy Bypass -File $script
}
if ($LASTEXITCODE -ne 0) { exit 1 }
exit 0
