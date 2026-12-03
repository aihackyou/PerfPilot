# Build PerfPilot for Windows x64 and ARM64.
# Usage:  .\scripts\build.ps1
$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot '..')
New-Item -ItemType Directory -Force -Path dist | Out-Null

$env:GOOS = 'windows'
foreach ($t in @(@{Arch='amd64'; Out='dist\PerfPilot.exe'}, @{Arch='arm64'; Out='dist\PerfPilot-ARM64.exe'})) {
    $env:GOARCH = $t.Arch
    go build -trimpath -ldflags '-s -w -H windowsgui' -o $t.Out .
    if ($LASTEXITCODE -ne 0) { throw "Build failed for $($t.Arch)" }
}
Remove-Item Env:GOOS, Env:GOARCH

$lines = Get-ChildItem dist\*.exe | ForEach-Object {
    '{0}  {1}' -f (Get-FileHash $_.FullName -Algorithm SHA256).Hash.ToLower(), $_.Name
}
$lines | Set-Content dist\SHA256SUMS.txt -Encoding ascii
$lines
Write-Host 'Built into .\dist' -ForegroundColor Green
