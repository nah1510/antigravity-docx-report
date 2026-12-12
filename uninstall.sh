#!/usr/bin/env bash
set -euo pipefail

TARGET_DIR="${HOME}/.gemini/config/plugins/docx-report"

if [[ -d "${TARGET_DIR}" ]]; then
  rm -rf "${TARGET_DIR}"
  echo "Removed plugin from: ${TARGET_DIR}"
else
  echo "Plugin not found at: ${TARGET_DIR}"
fi
