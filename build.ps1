param(
    [ValidateSet('windows', 'linux')]
    [string]$Target,
    [ValidateSet('amd64', 'arm64')]
    [string]$Arch = 'amd64'
)

$ErrorActionPreference = 'Stop'
if (-not $Target) {
    Write-Host 'Build target: [1] Windows (.exe)  [2] Linux'
    switch (Read-Host 'Choose 1 or 2') {
        '1' { $Target = 'windows' }
        '2' { $Target = 'linux' }
        default { Write-Error 'Choose 1 (Windows) or 2 (Linux).'; exit 1 }
    }
}
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Error 'Go 1.26.12 or later is required and must be on PATH.'
    exit 1
}

$oldEnv = @{}
foreach ($name in @('GOOS', 'GOARCH', 'CGO_ENABLED')) {
    $oldEnv[$name] = [Environment]::GetEnvironmentVariable($name, 'Process')
}
try {
    $env:GOOS = $Target
    $env:GOARCH = $Arch
    $env:CGO_ENABLED = '0'
    $filename = "cyberchefgo-$Target-$Arch"
    if ($Target -eq 'windows') { $filename += '.exe' }
    $outputDir = Join-Path $PSScriptRoot 'dist'
    New-Item -ItemType Directory -Path $outputDir -Force | Out-Null
    $output = Join-Path $outputDir $filename
    Push-Location $PSScriptRoot
    try {
        Write-Host "Building GOOS=$Target GOARCH=$Arch CGO_ENABLED=0 ..."
        & go build -trimpath '-ldflags=-s -w' -o $output ./cmd/cyberchefgo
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
