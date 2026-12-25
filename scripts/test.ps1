$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath (Split-Path -Parent $PSScriptRoot)
$null = New-Item -ItemType Directory -Path build -Force
$testApp = 'build/Mestor_T_FocusIsland.test.exe'
go test -p 1 -trimpath -tags 'desktop,production' -vet=off -c -o $testApp .
if ($LASTEXITCODE) { throw 'Test compilation failed' }
& $testApp '-test.v'
if ($LASTEXITCODE) { throw 'Tracker tests failed' }
node --experimental-strip-types --test tests/model.test.mjs
if ($LASTEXITCODE) { throw 'UI logic tests failed' }
