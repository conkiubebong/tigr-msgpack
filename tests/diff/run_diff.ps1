# Differential test of tigr-msgpack against rmpv (Rust) and vmihailenco/msgpack (Go).
#
#   powershell -NoProfile -ExecutionPolicy Bypass -File tests\diff\run_diff.ps1
#
# Steps: gen.tg writes work\cases.txt, edge.txt, edge_utf8.txt; diff_rs and diff_go write their own
# output files and report their own mismatches; check.tg compares everything and exits 1 on a mismatch.
# Needs cargo (with a linker: MinGW gcc on Windows) and Go. Override the defaults below with
# the environment variables DAOMAI, RUSTUP_HOME, CARGO_HOME, MINGW_BIN, TIGR_BINFORMAT.
param([string]$Work = '')

$ErrorActionPreference = 'Continue'
$here = Split-Path -Parent $MyInvocation.MyCommand.Path
$module = Resolve-Path (Join-Path $here '..\..')
if (-not $Work) { $Work = Join-Path $here 'work' }
New-Item -ItemType Directory -Force $Work | Out-Null

function Get-Setting([string]$Name, [string]$Default) { $v = [Environment]::GetEnvironmentVariable($Name); if ($v) { return $v } else { return $Default } }
$daomai = Get-Setting 'DAOMAI' 'e:\github\Tigr\work\release\v0.2.4\payload\daomai.exe'
$binformat = Get-Setting 'TIGR_BINFORMAT' (Join-Path $module '..\tigr-binformat')
$env:RUSTUP_HOME = Get-Setting 'RUSTUP_HOME' 'e:\github\Tigr\work\rust\rustup'
$env:CARGO_HOME = Get-Setting 'CARGO_HOME' 'e:\github\Tigr\work\rust\cargo'
$mingw = Get-Setting 'MINGW_BIN' 'E:\github\stream_version_2_AI\.toolchain\mingw\bin'
$env:PATH = (Join-Path $env:CARGO_HOME 'bin') + ';' + $mingw + ';' + $env:PATH

function Invoke-Step([string]$Title, [scriptblock]$Body) {
    Write-Host "== $Title"
    & $Body
    if ($LASTEXITCODE -ne 0) { throw "$Title failed with exit code $LASTEXITCODE" }
}

$paths = @('--path', $module.Path, '--path', (Resolve-Path $binformat).Path)

Invoke-Step 'generate cases' { & $daomai run @paths (Join-Path $here 'gen.tg') $Work }

Invoke-Step 'build and run rmpv harness' {
    Push-Location (Join-Path $here 'rust')
    try {
        & cargo build --release --quiet
        if ($LASTEXITCODE -ne 0) { return }
        & (Join-Path $here 'rust\target\release\diff_rs.exe') $Work
    } finally { Pop-Location }
}

Invoke-Step 'build and run vmihailenco/msgpack harness' {
    Push-Location (Join-Path $here 'go')
    try {
        & go build -o diff_go.exe .
        if ($LASTEXITCODE -ne 0) { return }
        & (Join-Path $here 'go\diff_go.exe') $Work
    } finally { Pop-Location }
}

Invoke-Step 'compare (check.tg)' { & $daomai run @paths (Join-Path $here 'check.tg') $Work }
Write-Host 'differential test passed'
