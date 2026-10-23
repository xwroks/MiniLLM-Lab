[CmdletBinding()]
param()

$ErrorActionPreference = "Stop"
$ProjectRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$ConsoleRoot = Join-Path $ProjectRoot "console"
$DistRoot = Join-Path $ConsoleRoot "dist"
$StaticRoot = Join-Path $ProjectRoot "llm_lab\console\static"
$ExpectedStatic = [System.IO.Path]::GetFullPath((Join-Path $ProjectRoot "llm_lab\console\static"))
$ResolvedStatic = [System.IO.Path]::GetFullPath($StaticRoot)
if ($ResolvedStatic -ne $ExpectedStatic) { throw "Static directory resolved unexpectedly; refusing to overwrite: $ResolvedStatic" }

Push-Location $ConsoleRoot
try {
    npm run test:run
    npm run typecheck
    npm run build
} finally { Pop-Location }

if (-not (Test-Path -LiteralPath (Join-Path $DistRoot "index.html"))) { throw "Frontend build is missing index.html" }
New-Item -ItemType Directory -Force -Path $StaticRoot | Out-Null
Get-ChildItem -LiteralPath $StaticRoot -Force | Remove-Item -Recurse -Force
Copy-Item -Path (Join-Path $DistRoot "*") -Destination $StaticRoot -Recurse -Force

$BuildStamp = Get-Date -Format "yyyyMMdd-HHmmssfff"
$WheelRoot = Join-Path $ProjectRoot ("dist\console-" + $BuildStamp)
New-Item -ItemType Directory -Force -Path $WheelRoot | Out-Null
$env:UV_CACHE_DIR = Join-Path $env:TEMP "LLM-Lab-uv-build-cache"
uv build --wheel --out-dir $WheelRoot
if ($LASTEXITCODE -ne 0) { throw "Wheel build failed with exit code $LASTEXITCODE" }
& (Join-Path $ProjectRoot ".venv\Scripts\python.exe") -m pytest tests\console\test_distribution.py tests\console\test_idle_resources.py -q
if ($LASTEXITCODE -ne 0) { throw "Release checks failed with exit code $LASTEXITCODE" }

foreach ($GeneratedPath in @((Join-Path $ProjectRoot "build"), (Join-Path $ProjectRoot "llm_lab.egg-info"))) {
    $ResolvedGenerated = [System.IO.Path]::GetFullPath($GeneratedPath)
    if (-not $ResolvedGenerated.StartsWith($ProjectRoot + [System.IO.Path]::DirectorySeparatorChar)) {
        throw "Refusing to clean a path outside the project root: $ResolvedGenerated"
    }
    if (Test-Path -LiteralPath $ResolvedGenerated) { Remove-Item -LiteralPath $ResolvedGenerated -Recurse -Force }
}
