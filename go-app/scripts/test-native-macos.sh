#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
work="$(mktemp -d "${TMPDIR:-/tmp}/fte-native-test.XXXXXX")"
trap 'rm -rf "$work"' EXIT
export MACOSX_DEPLOYMENT_TARGET="${MACOSX_DEPLOYMENT_TARGET:-13.0}"
if [[ ! -s build/icons/tray-template.png ]]; then go run ./cmd/genicons; fi
clang -mmacosx-version-min="$MACOSX_DEPLOYMENT_TARGET" -framework Cocoa scripts/test-native-macos.m -o "$work/test-native"
"$work/test-native"
python3 scripts/test-native-macos.py
