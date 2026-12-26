#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
bash Mac/build.sh
blood build -o ./glowtime
mkdir -p "$HOME/Applications" "$HOME/.local/bin"
install -m 755 ./glowtime "$HOME/.local/bin/glowtime"
ditto .build/GlowTime.app "$HOME/Applications/GlowTime.app"
codesign --verify --strict "$HOME/Applications/GlowTime.app"

# Copy only the two known settings files on first install. Never print their contents.
umask 077
for path in ".config" "Library/Application Support"; do
    file=config.json
    if [[ $path == .config ]]; then file=jev.env; fi
    old="$HOME/$path/lumen/$file"
    new="$HOME/$path/glowtime/$file"
    if [[ -f "$old" && ! -e "$new" && ! -L "$new" ]]; then
        mkdir -p "$(dirname "$new")"
        install -m 600 "$old" "$new"
    fi
done
