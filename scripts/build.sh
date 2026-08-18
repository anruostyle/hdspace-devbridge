#!/usr/bin/env bash
# build.sh — build a specific component or all components
# Usage: ./scripts/build.sh <component-name>
#        ./scripts/build.sh all

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

COMPONENT="${1:-}"
if [ -z "$COMPONENT" ]; then
    echo "Usage: $0 <component-name|all>"
    echo "Components: server, cli, dashboard"
    exit 1
fi

cd "$REPO_ROOT"

if [ "$COMPONENT" = "all" ]; then
    make build-all
else
    make build COMPONENT="$COMPONENT"
fi
