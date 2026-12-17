# Use a local ZIP and intercept both downloads, including the checksum manifest.
$ErrorActionPreference = 'Stop'
$fixtures = Join-Path ([IO.Path]::GetTempPath()) ([IO.Path]::GetRandomFileName())
$env:WIREGUM_INSTALL_DIR = Join-Path $fixtures 'test bin'
$target = Join-Path $env:WIREGUM_INSTALL_DIR 'wiregum.exe'
$source = Join-Path $fixtures 'wiregum.exe'
$asset = "wiregum_0.1.0_windows_$(go env GOARCH).zip"
$archive = Join-Path $fixtures $asset
$manifest = Join-Path $fixtures 'checksums.txt'
function Invoke-WebRequest {
    param([switch]$UseBasicParsing, $Uri, $OutFile, $TimeoutSec)
    $prefix = 'https://github.com/getwiregum/wiregum-cli/releases'
    if ($Uri -ceq "$prefix/latest/download/checksums.txt") {
        Copy-Item (Join-Path $fixtures 'checksums.txt') -Destination $OutFile
    } elseif ($Uri -ceq "$prefix/download/v0.1.0/$asset") {
        Copy-Item (Join-Path $fixtures $asset) -Destination $OutFile
    } else {
        throw "Unexpected URL $Uri"
    }
}
[void][IO.Directory]::CreateDirectory($fixtures)
try {
    go build -o $source ./cmd/wiregum
    if ($LASTEXITCODE) { throw 'Build failed' }
    Compress-Archive -LiteralPath $source -DestinationPath $archive
    "$((Get-FileHash $archive).Hash)  $asset" | Set-Content $manifest -Encoding ASCII
    & ./install.ps1
    & $target version
    if ($LASTEXITCODE) { throw 'Installed binary failed' }
    Set-Content -LiteralPath $target -Value 'old version'
    & ./install.ps1
    Add-Content -LiteralPath $archive -Value 'corrupt'
    try {
        & ./install.ps1
        throw 'Corrupt archive accepted'
    } catch {
        if ($_ -notmatch 'checksum mismatch') { throw }
    }
    if ((Get-FileHash $target).Hash -ne (Get-FileHash $source).Hash) {
        throw 'Unexpected binary after update'
    }
} finally {
    Remove-Item -LiteralPath $fixtures -Recurse -Force
}
