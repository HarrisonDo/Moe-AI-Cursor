#!/bin/zsh
# Builds "Moe AI Cursor.app", zips it, and installs it in ~/Applications (skip with --no-install).
# Completely isolated from original "Cat Cursor.app" (separate bundle ID, executable, hotkey, and data folder).
set -euo pipefail
cd "$(dirname "$0")"
APP="build/Moe AI Cursor.app"
rm -rf build
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources" build/Moe.iconset

# Universal macOS 14+ binary (Apple Silicon + Intel)
pids=()
for arch in arm64 x86_64; do
  swiftc -O -wmo -target $arch-apple-macos14.0 -o build/MoeAICursor-$arch Sources/*.swift & pids+=($!)
done
for p in $pids; do wait $p; done
lipo -create build/MoeAICursor-arm64 build/MoeAICursor-x86_64 -output "$APP/Contents/MacOS/MoeAICursor"

cp -R Sounds "$APP/Contents/Resources/"
cp -R Pets "$APP/Contents/Resources/"
cp CREDITS.md "$APP/Contents/Resources/"
cp -R ThirdPartyNotices "$APP/Contents/Resources/"

for s in 16 32 128 256 512; do
  "$APP/Contents/MacOS/MoeAICursor" --icon $s build/Moe.iconset/icon_${s}x${s}.png &
  "$APP/Contents/MacOS/MoeAICursor" --icon $((s*2)) build/Moe.iconset/icon_${s}x${s}@2x.png &
done
wait
iconutil -c icns -o "$APP/Contents/Resources/Moe.icns" build/Moe.iconset

cat > "$APP/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>CFBundleName</key><string>Moe AI Cursor</string>
    <key>CFBundleDisplayName</key><string>Moe AI Cursor</string>
    <key>CFBundleIdentifier</key><string>local.moeaicursor</string>
    <key>CFBundleExecutable</key><string>MoeAICursor</string>
    <key>CFBundleIconFile</key><string>Moe</string>
    <key>CFBundlePackageType</key><string>APPL</string>
    <key>CFBundleShortVersionString</key><string>1.0</string>
    <key>CFBundleVersion</key><string>1</string>
    <key>LSMinimumSystemVersion</key><string>14.0</string>
    <key>LSUIElement</key><true/>
    <key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
PLIST

codesign --force --deep --sign - -r='designated => identifier "local.moeaicursor"' "$APP"
ditto -c -k --keepParent "$APP" build/Moe-AI-Cursor.zip
[[ "${1:-}" == "--no-install" ]] && { echo "Built: build/Moe-AI-Cursor.zip"; exit 0; }
mkdir -p ~/Applications
pkill -x MoeAICursor 2>/dev/null || true
rm -rf ~/Applications/"Moe AI Cursor.app"
cp -R "$APP" ~/Applications/
echo "Installed: ~/Applications/Moe AI Cursor.app"
