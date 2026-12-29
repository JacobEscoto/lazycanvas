#!/usr/bin/env bash
# Copyright (c) 2018-Present Lea Anthony
# SPDX-License-Identifier: MIT

# Fail script on any error
set -euxo pipefail

# Define variables
APP_DIR="${APP_NAME}.AppDir"
OUT_APPIMAGE="${APP_NAME}.AppImage"

# Clean previous AppDir and intermediate AppImages to avoid mv collisions
rm -rf "${APP_DIR}"
rm -f "${APP_NAME}"-*.AppImage

# Create AppDir structure
mkdir -p "${APP_DIR}/usr/bin"
cp -r "${APP_BINARY}" "${APP_DIR}/usr/bin/"
cp "${ICON_PATH}" "${APP_DIR}/"
cp "${DESKTOP_FILE}" "${APP_DIR}/"

# Download linuxdeploy matching the current architecture
ARCH="$(uname -m)"
if [[ "${ARCH}" == *x86_64* ]]; then
  TOOL="linuxdeploy-x86_64.AppImage"
else
  TOOL="linuxdeploy-aarch64.AppImage"
fi

wget -q -4 -N "https://github.com/linuxdeploy/linuxdeploy/releases/download/continuous/${TOOL}"
chmod +x "${TOOL}"

# Run linuxdeploy (fallback to extract-and-run when FUSE is unavailable in CI)
if ! "./${TOOL}" --appdir "${APP_DIR}" --output appimage; then
  APPIMAGE_EXTRACT_AND_RUN=1 "./${TOOL}" --appdir "${APP_DIR}" --output appimage
fi

# Remove core system libraries if linuxdeploy accidentally bundled them
rm -f "${APP_DIR}/usr/lib/libc.so"* \
  "${APP_DIR}/usr/lib/libm.so"* \
  "${APP_DIR}/usr/lib/libpthread.so"* \
  "${APP_DIR}/usr/lib/libdl.so"* \
  "${APP_DIR}/usr/lib/librt.so"* \
  "${APP_DIR}/usr/lib/libgcc_s.so"* \
  "${APP_DIR}/usr/lib/libstdc++.so"* \
  "${APP_DIR}/usr/lib/ld-linux"*.so* || true

# Verify that the bundled binaries do not require a newer GLIBC than Debian 13 (2.41)
MAX_GLIBC="$(
  find "${APP_DIR}" -type f \( -name "$(basename "${APP_BINARY}")" -o -name "*.so*" \) -exec sh -c \
    'objdump -T "$1" 2>/dev/null | grep -oE "GLIBC_[0-9.]+"' _ {} \; |
    sed 's/GLIBC_//' | sort -Vu | tail -n 1 || true
)"
if [[ -n "${MAX_GLIBC}" ]]; then
  echo "Max required GLIBC version: ${MAX_GLIBC}"
  if printf '%s\n%s\n' "2.41" "${MAX_GLIBC}" | sort -V -C && [[ "${MAX_GLIBC}" != "2.41" ]]; then
    echo "ERROR: AppDir requires GLIBC_${MAX_GLIBC}, which exceeds Debian 13 (2.41)." >&2
    exit 1
  fi
fi

# Pick the newly generated AppImage (excluding the final target name) and rename it
GENERATED="$(ls -1t "${APP_NAME}"*.AppImage 2>/dev/null | grep -v "^${OUT_APPIMAGE}$" | head -n 1)"
test -n "${GENERATED}"
mv -f "${GENERATED}" "${OUT_APPIMAGE}"
chmod +x "${OUT_APPIMAGE}"
