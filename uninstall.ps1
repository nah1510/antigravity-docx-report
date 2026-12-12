$ErrorActionPreference = "Stop"

$TargetDir = Join-Path $env:USERPROFILE ".gemini\config\plugins\docx-report"

if (Test-Path $TargetDir) {
    Remove-Item -Recurse -Force $TargetDir
    Write-Host "Removed plugin from: $TargetDir"
} else {
    Write-Host "Plugin not found at: $TargetDir"
}
