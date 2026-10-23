[CmdletBinding()]
param()

$ErrorActionPreference = "Stop"
$ProjectRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$ConsoleRoot = Join-Path $ProjectRoot "console"
$DistRoot = Join-Path $ConsoleRoot "dist"
$StaticRoot = Join-Path $ProjectRoot "llm_lab\console\static"
$ExpectedStatic = [System.IO.Path]::GetFullPath((Join-Path $ProjectRoot "llm_lab\console\static"))
$ResolvedStatic = [System.IO.Path]::GetFullPath($StaticRoot)
if ($ResolvedStatic -ne $ExpectedStatic) { throw "静态目录解析不一致，拒绝覆盖: $ResolvedStatic" }

Push-Location $ConsoleRoot
try {
    npm run test:run
    npm run typecheck
    npm run build
} finally { Pop-Location }

if (-not (Test-Path -LiteralPath (Join-Path $DistRoot "index.html"))) { throw "前端构建缺少 index.html" }
New-Item -ItemType Directory -Force -Path $StaticRoot | Out-Null
Get-ChildItem -LiteralPath $StaticRoot -Force | Remove-Item -Recurse -Force
Copy-Item -Path (Join-Path $DistRoot "*") -Destination $StaticRoot -Recurse -Force

$BuildStamp = Get-Date -Format "yyyyMMdd-HHmmssfff"
$WheelRoot = Join-Path $ProjectRoot ("dist\console-" + $BuildStamp)
New-Item -ItemType Directory -Force -Path $WheelRoot | Out-Null
$env:UV_CACHE_DIR = Join-Path $env:TEMP "LLM-Lab-uv-build-cache"
uv build --wheel --out-dir $WheelRoot
if ($LASTEXITCODE -ne 0) { throw "wheel 构建失败，退出码: $LASTEXITCODE" }
& (Join-Path $ProjectRoot ".venv\Scripts\python.exe") -m pytest tests\console\test_distribution.py tests\console\test_idle_resources.py -q
if ($LASTEXITCODE -ne 0) { throw "发布验收失败，退出码: $LASTEXITCODE" }

foreach ($GeneratedPath in @((Join-Path $ProjectRoot "build"), (Join-Path $ProjectRoot "llm_lab.egg-info"))) {
    $ResolvedGenerated = [System.IO.Path]::GetFullPath($GeneratedPath)
    if (-not $ResolvedGenerated.StartsWith($ProjectRoot + [System.IO.Path]::DirectorySeparatorChar)) {
        throw "拒绝清理项目目录外路径: $ResolvedGenerated"
    }
    if (Test-Path -LiteralPath $ResolvedGenerated) { Remove-Item -LiteralPath $ResolvedGenerated -Recurse -Force }
}
