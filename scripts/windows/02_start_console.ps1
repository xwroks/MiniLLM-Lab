param(
    [ValidateRange(0, 65535)][int]$Port = 0,
    [switch]$NoOpen
)

. (Join-Path $PSScriptRoot "_common.ps1")

Invoke-LlmLab doctor
$arguments = @("console", "--host", "127.0.0.1", "--port", [string]$Port)
if ($NoOpen) { $arguments += "--no-open" }
Invoke-LlmLab @arguments
