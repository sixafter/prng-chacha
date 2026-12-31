#!/bin/bash
# Copyright (c) 2024-2026 Six After, Inc.
#
# This source code is licensed under the Apache 2.0 License found in the
# LICENSE file in the root directory of this source tree.

# Verify the Cosign signatures and checksums of a published release.
# Works on macOS and Linux.
#
# Usage:
#   sbin/verify-sig.sh               # latest release
#   TAG=v1.24.0 sbin/verify-sig.sh   # specific release

set -euo pipefail

__dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "${__dir}"/os-type.sh

# Windows
if is_windows; then
    echo "[ERROR] Windows is not currently supported." >&2
    exit 1
fi

for cmd in cosign curl jq; do
    if ! command -v "${cmd}" >/dev/null 2>&1; then
        echo "[ERROR] '${cmd}' is required but was not found." >&2
        exit 1
    fi
done

PROJECT="prng-chacha"
REPO="sixafter/${PROJECT}"
PUBLIC_KEY="${__dir}/../cosign.pub"

# Retry transient network errors. Don't use curl's --retry here: with it, some
# versions (e.g., 8.14.1) exit 0 even though the server returned an error such as 404.
fetch() {
    local attempt
    for attempt in 1 2 3; do
        if curl -sSfL "$@"; then
            return 0
        fi
        if [ "${attempt}" -lt 3 ]; then
            sleep 2
        fi
    done
    return 1
}

# ---------------------------------------------------------------------------
# Select TAG
#   If TAG env var is provided, use it.
#   Otherwise detect latest release from GitHub.
# ---------------------------------------------------------------------------
if [ -z "${TAG:-}" ]; then
    echo "No TAG provided. Detecting latest GitHub release..."
    TAG=$(fetch "https://api.github.com/repos/${REPO}/releases/latest" | jq -r '.tag_name // empty') || TAG=""

    if [ -z "${TAG}" ]; then
        echo "[ERROR] Could not detect latest release tag from GitHub." >&2
        exit 1
    fi
fi

VERSION=${TAG#v}
TARBALL="${PROJECT}-${VERSION}.tar.gz"
echo "Verifying release: ${REPO} ${TAG}"

# ---------------------------------------------------------------------------
# Download into a new directory, so that stale files are never verified
# ---------------------------------------------------------------------------
WORK_DIR=$(mktemp -d) || exit 1
trap 'rm -rf "${WORK_DIR}"' EXIT

echo
echo "Downloading release artifacts..."

# checksums.txt also covers the SBOM.
for file in \
    "${TARBALL}" \
    "${TARBALL}.sigstore.json" \
    "${TARBALL}.sbom.json" \
    checksums.txt \
    checksums.txt.sigstore.json; do
    echo "  ${file}"
    if ! fetch -o "${WORK_DIR}/${file}" "https://github.com/${REPO}/releases/download/${TAG}/${file}"; then
        echo "[ERROR] Could not download ${file} for release ${TAG}." >&2
        exit 1
    fi
done

# ---------------------------------------------------------------------------
# Verify signatures with the public key from this repository
# ---------------------------------------------------------------------------
for file in "${TARBALL}" checksums.txt; do
    echo
    echo "Verifying signature: ${file}"
    if ! cosign verify-blob \
        --key "${PUBLIC_KEY}" \
        --bundle "${WORK_DIR}/${file}.sigstore.json" \
        "${WORK_DIR}/${file}"; then
        echo "[ERROR] ❌ Signature verification FAILED: ${file}" >&2
        exit 1
    fi
done

# ---------------------------------------------------------------------------
# Verify checksums
# ---------------------------------------------------------------------------
if command -v sha256sum >/dev/null 2>&1; then
    SHA256="sha256sum"
else
    SHA256="shasum -a 256"
fi

echo
echo "Verifying checksums..."
if ! (cd "${WORK_DIR}" && ${SHA256} -c checksums.txt); then
    echo "[ERROR] ❌ Checksum verification FAILED." >&2
    exit 1
fi

echo
echo "✔ Release ${TAG}: signatures and checksums verified."
