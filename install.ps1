$ErrorActionPreference = "Stop"

$RepoDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$TargetDir = Join-Path $env:USERPROFILE ".gemini\config\plugins\docx-report"
$McpDir = Join-Path $TargetDir "mcp"
$BinPath = Join-Path $McpDir "docx-report-mcp.exe"

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Error "Go is required to build docx-report-mcp on Windows.`nInstall Go from https://go.dev/dl/ or via: winget install GoLang.Go"
    exit 1
}

if (Test-Path $McpDir) {
    Remove-Item -Recurse -Force $McpDir
}

$SkillsDir = Join-Path $TargetDir "skills\docx-report"
$RulesDir = Join-Path $TargetDir "rules"
New-Item -ItemType Directory -Force -Path $McpDir, $SkillsDir, $RulesDir | Out-Null

Copy-Item -Force (Join-Path $RepoDir "plugin.json") (Join-Path $TargetDir "plugin.json")
Copy-Item -Force (Join-Path $RepoDir "README.md") (Join-Path $TargetDir "README.md")
Copy-Item -Force (Join-Path $RepoDir "skills\docx-report\SKILL.md") (Join-Path $SkillsDir "SKILL.md")
Copy-Item -Force (Join-Path $RepoDir "rules\AGENTS.md") (Join-Path $RulesDir "AGENTS.md")

Write-Host "Building Go MCP server..."
Push-Location (Join-Path $RepoDir "mcp")
try {
    & go build -ldflags="-s -w" -o $BinPath .
    if ($LASTEXITCODE -ne 0) {
        throw "go build failed with exit code $LASTEXITCODE"
    }
} finally {
    Pop-Location
}

$Config = @{
    mcpServers = @{
        "docx-report" = @{
            command = $BinPath
            args    = @()
        }
    }
} | ConvertTo-Json -Depth 4

$ConfigPath = Join-Path $TargetDir "mcp_config.json"
$Utf8NoBom = New-Object System.Text.UTF8Encoding $false
[System.IO.File]::WriteAllText($ConfigPath, $Config + "`n", $Utf8NoBom)

Write-Host "Installed docx-report Go plugin to: $TargetDir"
Write-Host "Reload or restart Antigravity (or toggle the plugin in Customizations) to activate MCP tools."
