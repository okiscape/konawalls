param(
    [switch]$Install,
    [switch]$NoVersionInfo
)

$ErrorActionPreference = 'Stop'

$version = (git describe --tags --always --dirty 2>$null)
if (-not $version) { $version = 'dev' }
$buildTime = (Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ')
$commit = (git rev-parse --short HEAD 2>$null)
if (-not $commit) { $commit = 'unknown' }
$message = (git log -n 1 --format=%B 2>$null | Select-Object -First 1)
if (-not $message) { $message = 'unknown' }
# -ldflags is split on spaces by the Go linker; keep every value on one token.
$message = ($message -replace '\s+', '_') -replace '"', "'"

Write-Host '> Building...'
if ($NoVersionInfo) {
    go build -o konawalls.exe .
} else {
    $ldflags = @(
        "-X=okiscape/konawalls/utils.Version=$version"
        "-X=okiscape/konawalls/utils.BuildTime=$buildTime"
        "-X=okiscape/konawalls/utils.GitCommit=$commit"
        "-X=okiscape/konawalls/utils.GitCommitMessage=$message"
    ) -join ' '
    go build "-ldflags=$ldflags" -o konawalls.exe .
}
if ($LASTEXITCODE -ne 0) { throw "go build failed with exit code $LASTEXITCODE" }
Write-Host '> Build successful: konawalls.exe'

if ($Install) {
    $binDir = Join-Path $env:USERPROFILE '.local\bin'
    New-Item -ItemType Directory -Force -Path $binDir | Out-Null
    Copy-Item -Force konawalls.exe (Join-Path $binDir 'konawalls.exe')
    Write-Host "> Installed to $binDir\konawalls.exe"
    Write-Host '> Add %USERPROFILE%\.local\bin to PATH if it is not there yet'
}
