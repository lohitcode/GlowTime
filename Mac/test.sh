#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
bash Mac/build.sh
swiftc -parse-as-library -target arm64-apple-macosx15.0 -import-objc-header .build/Glow.h \
    Mac/{Focus,Lights,Transport}.swift tests/MacTests.swift .build/libGlow.a -o .build/MacTests
blood build -o ./glowtime
MAC_TEST_BIN="$PWD/.build/MacTests" python3 tests/smoke.py
if [[ -z "${DEVELOPER_DIR:-}" && -d /Applications/Xcode.app/Contents/Developer ]]; then
    export DEVELOPER_DIR=/Applications/Xcode.app/Contents/Developer
fi
swiftc -parse-as-library -DVIEW_TEST -target arm64-apple-macosx15.0 -import-objc-header .build/Glow.h \
    Mac/*.swift tests/Views.swift .build/libGlow.a -o .build/Views
.build/Views
