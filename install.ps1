# The script block keeps installer variables and preferences local with Invoke-Expression.
& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'
    if ($env:OS -ne 'Windows_NT') { throw 'Use install.sh on macOS and Linux.' }

    $cpu = $env:PROCESSOR_ARCHITEW6432
    if (-not $cpu) { $cpu = $env:PROCESSOR_ARCHITECTURE }
    $arch = switch ($cpu) {
        'AMD64' { 'amd64' }
        'ARM64' { 'arm64' }
        default { throw 'Only AMD64 and ARM64 are supported.' }
    }

    $dir = $env:WIREGUM_INSTALL_DIR
    if (-not $dir) { $dir = Join-Path $env:LOCALAPPDATA 'WireGum\bin' }
    if (-not [IO.Path]::IsPathRooted($dir)) { throw 'WIREGUM_INSTALL_DIR must be an absolute path.' }
    $target = Join-Path $dir 'wiregum.exe'
    if (Test-Path -LiteralPath $target) {
        $item = Get-Item -LiteralPath $target -Force
        if ($item.PSIsContainer -or ($item.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
            throw "Refusing to replace a link or directory at $target."
        }
    }

    $base = 'https://github.com/getwiregum/wiregum-cli/releases'
    $tmp = Join-Path $dir ([IO.Path]::GetRandomFileName())
    [void][IO.Directory]::CreateDirectory($tmp)
    try {
        $manifest = Join-Path $tmp 'checksums.txt'
        $archive = Join-Path $tmp 'wiregum.zip'
        $binary = Join-Path $tmp 'wiregum.exe'
        Invoke-WebRequest -UseBasicParsing -Uri "$base/latest/download/checksums.txt" -OutFile $manifest -TimeoutSec 120
        $pattern = '^([a-fA-F0-9]{64})\s+wiregum_([0-9]+\.[0-9]+\.[0-9]+)_windows_' + $arch + '\.zip$'
        $entries = @(Select-String -LiteralPath $manifest -Pattern $pattern -CaseSensitive)
        if ($entries.Count -ne 1) { throw "Expected one checksum for windows/$arch." }
        $groups = $entries[0].Matches[0].Groups
        $expected = $groups[1].Value
        $version = $groups[2].Value
        $asset = "wiregum_${version}_windows_${arch}.zip"
        Write-Output "Downloading WireGum CLI $version for windows/$arch..."
        Invoke-WebRequest -UseBasicParsing -Uri "$base/download/v$version/$asset" -OutFile $archive -TimeoutSec 120
        if ((Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash -ne $expected) {
            throw 'SHA-256 checksum mismatch.'
        }

        Add-Type -AssemblyName System.IO.Compression.FileSystem
        $zip = [IO.Compression.ZipFile]::OpenRead($archive)
        try {
            $entry = $zip.GetEntry('wiregum.exe')
            if (-not $entry -or $entry.Length -eq 0) { throw 'Missing executable in archive.' }
            [IO.Compression.ZipFileExtensions]::ExtractToFile($entry, $binary)
        } finally {
            $zip.Dispose()
        }
        if ([IO.File]::Exists($target)) {
            [IO.File]::Replace($binary, $target, (Join-Path $tmp 'previous.exe'))
        } else {
            [IO.File]::Move($binary, $target)
        }
    } finally {
        Remove-Item -LiteralPath $tmp -Recurse -Force
    }
    Write-Output "Installed WireGum CLI $version at $target"
    $active = Get-Command wiregum -ErrorAction SilentlyContinue
    if ($active -and $active.Source -eq $target) {
        Write-Output 'Run wiregum --help to get started.'
    } else {
        Write-Output "Add $dir to the front of your user Path, then open a new terminal and run wiregum --help."
    }
}
