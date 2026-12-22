# Rebuild the portable Windows x64 release using Go 1.23 or newer.
$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    go build -buildvcs=false -trimpath -ldflags '-s -w -H=windowsgui' -o Bin_Tag.exe .
    if ($LASTEXITCODE -ne 0) { throw 'Go build failed.' }
    Get-FileHash -Algorithm SHA256 Bin_Tag.exe
} finally {
    Pop-Location
}
