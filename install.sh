#!/bin/bash

set -euo pipefail

echo "Starting Goto installation..."

OS="$(uname -s)"
case "${OS}" in
    Linux*)     OS_NAME=linux;;
    Darwin*)    OS_NAME=darwin;;
    *)          echo "Unsupported OS: ${OS}" >&2; exit 1;;
esac

ARCH="$(uname -m)"
case "${ARCH}" in
    x86_64)     ARCH_NAME=amd64;;
    aarch64)    ARCH_NAME=arm64;;
    arm64)      ARCH_NAME=arm64;;
    *)          echo "Unsupported architecture: ${ARCH}" >&2; exit 1;;
esac

INSTALL_DIR="${HOME}/.local/bin"
mkdir -p "${INSTALL_DIR}"

ASSET_NAME="goto-${OS_NAME}-${ARCH_NAME}"
echo "Fetching latest release information..."
RELEASE_JSON="$(curl --proto '=https' --tlsv1.2 -fsSL "https://api.github.com/repos/Joacohbc/goto/releases/latest")"

LATEST_URL="$(printf '%s\n' "${RELEASE_JSON}" | grep '"browser_download_url"' | grep "${ASSET_NAME}\"" | cut -d '"' -f 4 | head -n 1)"
if [[ -z "${LATEST_URL}" ]]; then
    echo "Error: Could not find a binary for ${OS_NAME}-${ARCH_NAME} in the latest release." >&2
    exit 1
fi

EXPECTED_SHA256="$(printf '%s\n' "${RELEASE_JSON}" | awk -v asset="\"name\": \"${ASSET_NAME}\"" '
    $0 ~ asset { found=1; next }
    found && /"digest"/ {
        if (match($0, /sha256:[0-9a-fA-F]+/)) {
            print substr($0, RSTART + 7, RLENGTH - 7)
            exit
        }
    }
    found && /"browser_download_url"/ { exit }
')"

TMP_BIN="$(mktemp "${INSTALL_DIR}/.goto-install.XXXXXX")"
cleanup() {
    rm -f "${TMP_BIN}"
}
trap cleanup EXIT

echo "Downloading Goto from ${LATEST_URL}..."
curl --proto '=https' --tlsv1.2 -fsSL -o "${TMP_BIN}" "${LATEST_URL}"

if [[ -n "${EXPECTED_SHA256}" ]]; then
    echo "Verifying SHA-256 checksum..."
    if command -v sha256sum >/dev/null 2>&1; then
        ACTUAL_SHA256="$(sha256sum "${TMP_BIN}" | awk '{print $1}')"
    elif command -v shasum >/dev/null 2>&1; then
        ACTUAL_SHA256="$(shasum -a 256 "${TMP_BIN}" | awk '{print $1}')"
    else
        echo "Warning: neither sha256sum nor shasum found; skipping checksum verification." >&2
        ACTUAL_SHA256="${EXPECTED_SHA256}"
    fi

    if [[ "${ACTUAL_SHA256}" != "${EXPECTED_SHA256}" ]]; then
        echo "Error: SHA-256 checksum mismatch (expected ${EXPECTED_SHA256}, got ${ACTUAL_SHA256})." >&2
        exit 1
    fi
    echo "Checksum verified."
else
    echo "Warning: Release metadata does not include a SHA-256 digest; skipping verification." >&2
fi

BINARY_PATH="${INSTALL_DIR}/goto"
chmod 700 "${TMP_BIN}"
mv -f "${TMP_BIN}" "${BINARY_PATH}"
echo "Goto successfully downloaded to ${BINARY_PATH}."

echo "Running goto init..."
"${BINARY_PATH}" init

echo ""
echo "Installation complete!"
echo "Please restart your terminal or source your shell configuration file to start using 'goto'."
