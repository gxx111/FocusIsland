param([switch]$DebugBuild)
$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath (Split-Path -Parent $PSScriptRoot)
$name = if ($DebugBuild) { 'Mestor_T_FocusIsland_Debug.exe' } else { 'Mestor_T_FocusIsland.exe' }
if (-not $name.StartsWith('Mestor_T_')) { throw 'Invalid executable name' }
$version = (Get-Content -Raw -LiteralPath 'package.json' | ConvertFrom-Json).version
if ($version -notmatch '^\d+\.\d+\.\d+$') { throw 'Invalid package version' }
$out = "build/release/$version"
$null = New-Item -ItemType Directory -Path $out -Force
$exe = Join-Path $out $name
$flags = if ($DebugBuild) { '-H windowsgui' } else { '-H windowsgui -s -w' }
npm.cmd run build
if ($LASTEXITCODE) { throw 'Frontend build failed' }
go build -p 1 -trimpath -tags 'desktop,production' -ldflags $flags -o $exe .
if ($LASTEXITCODE) { throw 'Desktop build failed' }
if (-not $DebugBuild) {
    $zip = Join-Path $out 'Mestor_T_FocusIsland-Portable.zip'
    Compress-Archive -LiteralPath $exe -DestinationPath $zip -Force
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    $archive = [IO.Compression.ZipFile]::OpenRead((Resolve-Path $zip).Path)
    try {
        if ($archive.Entries.Count -ne 1 -or $archive.Entries[0].FullName -cne $name) {
            throw 'Unexpected portable package contents'
        }
    } finally {
        $archive.Dispose()
    }
    $sha = [System.Security.Cryptography.SHA256]::Create()
    try {
        $lines = foreach ($file in @($exe,$zip)) {
            $stream = [IO.File]::OpenRead((Resolve-Path $file).Path)
            try {
                $hash = [BitConverter]::ToString($sha.ComputeHash($stream)).Replace('-', '').ToLowerInvariant()
                "$hash  $([IO.Path]::GetFileName($file))"
            } finally {
                $stream.Dispose()
            }
        }
        $lines | Set-Content -LiteralPath (Join-Path $out 'SHA256SUMS.txt') -Encoding ASCII
        $lines
    } finally {
        $sha.Dispose()
    }
}
