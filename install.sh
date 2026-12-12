#!/usr/bin/env bash
set -euo pipefail

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TARGET_DIR="${HOME}/.gemini/config/plugins/docx-report"
BIN_PATH="${TARGET_DIR}/mcp/docx-report-mcp"

if ! command -v go >/dev/null 2>&1; then
  echo "Error: Go is required to build docx-report-mcp on Ubuntu."
  echo "Install Go from https://go.dev/dl/ or via: sudo apt install golang-go"
  exit 1
fi

rm -rf "${TARGET_DIR}/mcp"
mkdir -p "${TARGET_DIR}/mcp" "${TARGET_DIR}/skills/docx-report" "${TARGET_DIR}/rules"

cp "${REPO_DIR}/plugin.json" "${TARGET_DIR}/plugin.json"
cp "${REPO_DIR}/README.md" "${TARGET_DIR}/README.md"
cp "${REPO_DIR}/skills/docx-report/SKILL.md" "${TARGET_DIR}/skills/docx-report/SKILL.md"
cp "${REPO_DIR}/rules/AGENTS.md" "${TARGET_DIR}/rules/AGENTS.md"

echo "Building Go MCP server..."
(cd "${REPO_DIR}/mcp" && go build -ldflags="-s -w" -o "${BIN_PATH}" .)
chmod +x "${BIN_PATH}"

cat > "${TARGET_DIR}/mcp_config.json" <<EOF
{
  "mcpServers": {
    "docx-report": {
      "command": "${BIN_PATH}",
      "args": []
    }
  }
}
EOF

echo "Installed docx-report Go plugin to: ${TARGET_DIR}"
echo "Reload or restart Antigravity (or toggle the plugin in Customizations) to activate MCP tools."
