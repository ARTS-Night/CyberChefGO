# Builds the GUI. Windows cross-compiles from anywhere; Linux needs cgo, so build it on Linux.
param(
    [ValidateSet('windows', 'linux')]
    [string]$Target = 'windows',
    [ValidateSet('amd64', 'arm64')]
    [string]$Arch = 'amd64'
)

$ErrorActionPreference = 'Stop'
if ($Target -eq 'linux' -and -not $IsLinux) {
    throw 'The Linux GUI needs cgo and system libraries: run ./build.sh on Linux.'
}
$oldEnv = @{}
foreach ($name in 'GOOS', 'GOARCH', 'CGO_ENABLED') {
    $oldEnv[$name] = [Environment]::GetEnvironmentVariable($name, 'Process')
}
try {
    $env:GOOS = $Target
    $env:GOARCH = $Arch
    $env:CGO_ENABLED = if ($Target -eq 'windows') { '0' } else { '1' }
    $flags = '-s -w'
    $output = Join-Path $PSScriptRoot "dist/cyberchefgo-$Target-$Arch"
    if ($Target -eq 'windows') { $flags += ' -H=windowsgui'; $output += '.exe' }
    Push-Location $PSScriptRoot
    try {
        & go build -trimpath "-ldflags=$flags" -o $output ./cmd/cyberchefgo
        if ($LASTEXITCODE -ne 0) { throw "go build failed (exit code $LASTEXITCODE)." }
    } finally {
        Pop-Location
    }
    Write-Host "Built: $output"
} finally {
    foreach ($name in $oldEnv.Keys) {
        [Environment]::SetEnvironmentVariable($name, $oldEnv[$name], 'Process')
    }
}
