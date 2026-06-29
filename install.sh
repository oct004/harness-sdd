#!/usr/bin/env bash
# flow installer — Linux / macOS
#
# One-liner:
#   curl -fsSL https://raw.githubusercontent.com/oct004/harness-sdd/main/install.sh | bash
#
# Installs the flow CLI via `go install` and ensures $GOPATH/bin is in PATH.
# Requires Go 1.21+ already installed.
set -euo pipefail

MODULE="github.com/oct004/harness-sdd/cmd/flow@latest"

echo ""
echo -e "\033[36m══ flow installer ══\033[0m"
echo ""

# 1. Check Go
if ! command -v go &>/dev/null; then
    echo -e "\033[31m[FAIL] Go is not installed.\033[0m"
    echo "       Install Go from https://go.dev/dl/ and try again."
    exit 1
fi
echo -e "\033[32m[OK]   $(go version)\033[0m"

# 2. go install
echo -e "\033[33m[...]  go install $MODULE\033[0m"
if ! go install "$MODULE" 2>&1; then
    echo -e "\033[31m[FAIL] go install failed\033[0m"
    exit 1
fi
echo -e "\033[32m[OK]   go install completed\033[0m"

# 3. Ensure $GOPATH/bin is in PATH
GOPATH="$(go env GOPATH)"
BIN_PATH="$GOPATH/bin"
if [[ ":$PATH:" != *":$BIN_PATH:"* ]]; then
    echo -e "\033[33m[...]  adding $BIN_PATH to PATH\033[0m"
    SHELL_RC=""
    case "$SHELL" in
        */zsh) SHELL_RC="$HOME/.zshrc" ;;
        */bash) SHELL_RC="$HOME/.bashrc" ;;
        *) SHELL_RC="$HOME/.profile" ;;
    esac
    echo "export PATH=\"\$PATH:$BIN_PATH\"" >> "$SHELL_RC"
    export PATH="$PATH:$BIN_PATH"
    echo -e "\033[32m[OK]   added to $SHELL_RC\033[0m"
else
    echo -e "\033[32m[OK]   $BIN_PATH already in PATH\033[0m"
fi

# 4. Verify
if command -v flow &>/dev/null; then
    echo -e "\033[32m[OK]   flow installed at $(command -v flow)\033[0m"
    flow --version 2>&1 | while read -r line; do
        echo "       $line"
    done
else
    echo -e "\033[33m[WARN] flow not found in PATH — restart your terminal\033[0m"
fi

echo ""
echo -e "\033[36m══ done — run 'flow --help' to start ══\033[0m"
echo ""
