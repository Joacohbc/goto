#!/bin/bash

set -euo pipefail

echo "Starting Goto uninstallation..."

INSTALL_DIR="${HOME}/.local/bin"
BINARY_PATH="${INSTALL_DIR}/goto"

if [[ -f "${BINARY_PATH}" ]]; then
    echo "Removing binary from ${BINARY_PATH}..."
    rm -f "${BINARY_PATH}"
else
    echo "Binary not found in ${BINARY_PATH}, skipping..."
fi

HOME_DIR="${HOME}"
CONFIG_FILES=()

for RC in \
    "${HOME_DIR}/.bashrc" \
    "${HOME_DIR}/.zshrc" \
    "${HOME_DIR}/.config/fish/config.fish" \
    "${HOME_DIR}/.profile" \
    "${HOME_DIR}/.tcshrc" \
    "${HOME_DIR}/.cshrc" \
    "${HOME_DIR}/.kshrc"; do
    if [[ -f "${RC}" ]]; then
        CONFIG_FILES+=("${RC}")
    fi
done

echo "Checking shell configurations for goto alias..."
for FILE in "${CONFIG_FILES[@]}"; do
    if grep -q "# >>> goto initialize >>>" "${FILE}"; then
        echo "Removing goto alias block from ${FILE}..."
        sed -i.bak '/# >>> goto initialize >>>/,/# <<< goto initialize <<</d' "${FILE}"
        rm -f "${FILE}.bak"
    fi
    if grep -qE "(goto/alias\.sh|#Aliases to use goto:)" "${FILE}"; then
        echo "Cleaning up legacy goto alias from ${FILE}..."
        sed -i.bak '/#Aliases to use goto:/d' "${FILE}"
        sed -i.bak '/goto\/alias\.sh/d' "${FILE}"
        rm -f "${FILE}.bak"
    fi
done

FISH_COMPLETION="${HOME_DIR}/.config/fish/completions/goto.fish"
if [[ -f "${FISH_COMPLETION}" ]]; then
    echo "Removing fish completion from ${FISH_COMPLETION}..."
    rm -f "${FISH_COMPLETION}"
fi

if [[ -n "${XDG_CONFIG_HOME:-}" ]]; then
    CONFIG_DIR="${XDG_CONFIG_HOME}/goto"
elif [[ "$(uname -s)" == "Darwin" ]]; then
    CONFIG_DIR="${HOME_DIR}/Library/Application Support/goto"
else
    CONFIG_DIR="${HOME_DIR}/.config/goto"
fi

if [[ -d "${CONFIG_DIR}" ]]; then
    echo ""
    choice="n"
    if [[ -t 0 ]]; then
        read -r -p "Do you want to completely remove your goto configuration and saved paths? (${CONFIG_DIR}) [y/N]: " choice || choice="n"
    fi
    case "${choice}" in
      y|Y )
        echo "Removing configuration directory..."
        rm -rf "${CONFIG_DIR}"
        ;;
      * )
        echo "Keeping configuration directory (removing installed binary if present)."
        rm -f "${CONFIG_DIR}/goto.bin"
        ;;
    esac
fi

echo ""
echo "Uninstallation complete!"
echo "Please restart your terminal or open a new session to fully apply the changes."
