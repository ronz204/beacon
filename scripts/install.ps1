$ErrorActionPreference = 'Stop'

$repository = 'ronz204/beacon'

if ($env:BEACON_RELEASE_URL) {
    $base = $env:BEACON_RELEASE_URL
} elseif ($env:BEACON_VERSION) {
    $base = "https://github.com/$repository/releases/download/$($env:BEACON_VERSION)"
} else {
    $base = "https://github.com/$repository/releases/latest/download"
}

$machine = if ($env:PROCESSOR_ARCHITEW6432) {
    $env:PROCESSOR_ARCHITEW6432
} else {
    $env:PROCESSOR_ARCHITECTURE
}

switch ($machine) {
    'AMD64' { $arch = 'amd64' }
    'ARM64' { $arch = 'arm64' }
    default { throw "unsupported architecture: $machine" }
}

$asset = "beacon_windows_$arch.zip"
$target = if ($env:BEACON_INSTALL_DIR) {
    $env:BEACON_INSTALL_DIR
} else {
    Join-Path $env:LOCALAPPDATA 'Programs\beacon'
}

$work = Join-Path ([IO.Path]::GetTempPath()) "beacon-$([Guid]::NewGuid())"
New-Item -ItemType Directory -Path $work | Out-Null

try {
    $archive = Join-Path $work $asset
    $sums = Join-Path $work 'checksums.txt'

    Write-Host "downloading $asset"
    Invoke-WebRequest -UseBasicParsing -Uri "$base/$asset" -OutFile $archive
    Invoke-WebRequest -UseBasicParsing -Uri "$base/checksums.txt" -OutFile $sums

    $line = Get-Content $sums | Where-Object { $_ -match "\s$([regex]::Escape($asset))$" }
    if (-not $line) {
        throw "checksums.txt has no entry for $asset"
    }

    $expected = ($line -split '\s+')[0].ToLowerInvariant()
    $actual = (Get-FileHash -Algorithm SHA256 $archive).Hash.ToLowerInvariant()
    if ($expected -ne $actual) {
        throw "checksum mismatch for $asset"
    }

    Expand-Archive -Path $archive -DestinationPath $work -Force
    New-Item -ItemType Directory -Force -Path $target | Out-Null
    Copy-Item (Join-Path $work 'beacon.exe') (Join-Path $target 'beacon.exe') -Force
} finally {
    Remove-Item -Recurse -Force $work -ErrorAction SilentlyContinue
}

$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
$entries = if ($userPath) { $userPath -split ';' } else { @() }
if ($entries -notcontains $target) {
    $joined = (@($entries) + $target | Where-Object { $_ }) -join ';'
    [Environment]::SetEnvironmentVariable('Path', $joined, 'User')
    Write-Host "added $target to your user PATH: open a new terminal to use beacon"
}

& (Join-Path $target 'beacon.exe') --version
