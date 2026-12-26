#!/bin/bash
set -euo pipefail
if [[ -z "${DEVELOPER_DIR:-}" && -d /Applications/Xcode.app/Contents/Developer ]]; then
    export DEVELOPER_DIR=/Applications/Xcode.app/Contents/Developer
fi
cd "$(dirname "$0")/.."
build="$PWD/.build"
app="$build/GlowTime.app/Contents"
mkdir -p "$build/core" "$app/MacOS" "$app/Resources"
# Compile only shared Blood logic and the app exports. The CLI's mac.m is excluded.
cp config.blood mood.blood wiz.blood Mac/Core/*.blood "$build/core/"
(
    cd "$build/core"
    blood build glowtime --emit staticlib --emit-header ../Glow.h -o ../libGlow.a
)
cp Mac/Info.plist "$app/"
swiftc -parse-as-library -O -target arm64-apple-macosx15.0 -import-objc-header "$build/Glow.h" \
    Mac/*.swift "$build/libGlow.a" -o "$app/MacOS/GlowTime"
codesign --force --sign - "$build/GlowTime.app"
codesign --verify --strict "$build/GlowTime.app"
