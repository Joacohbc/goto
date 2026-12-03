#!/bin/bash

set -euo pipefail

VERSION="${1:-unknown}"

if [[ -n "${XDG_CONFIG_HOME:-}" ]]; then
    CONFIG_DIR="${XDG_CONFIG_HOME}/goto"
elif [[ "$(uname -s)" == "Darwin" ]]; then
    CONFIG_DIR="${HOME}/Library/Application Support/goto"
else
    CONFIG_DIR="${HOME}/.config/goto"
fi

mkdir -p "${CONFIG_DIR}"
go build -ldflags="-X 'goto/src/cmd.VersionGoto=${VERSION}'" -o "${CONFIG_DIR}/goto.bin" src/main.go
chmod 700 "${CONFIG_DIR}/goto.bin"
