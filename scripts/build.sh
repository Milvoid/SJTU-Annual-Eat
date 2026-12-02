#!/bin/bash
# Do not enable shell tracing: linker arguments contain local credentials.
set +x
set -euo pipefail
cd "$(dirname "$0")/.."
GO="${GO:-/usr/local/go/bin/go}"
[[ -x "$GO" ]] || GO=go
if [[ -f credentials.local ]]; then
  source credentials.local
else
  echo '缺少 credentials.local；可参考 README 创建。' >&2
  exit 1
fi
: "${CLIENT_ID:?credentials.local 缺少 CLIENT_ID}"
: "${CLIENT_SECRET:?credentials.local 缺少 CLIENT_SECRET}"
# Go's linker flag parser supports quoted values, but not embedded single quotes.
case "$CLIENT_ID$CLIENT_SECRET" in *\'*|*$'\n'*|*$'\r'*) echo '凭据包含不支持的引号或换行。' >&2; exit 1;; esac
mkdir -p build
flags="-s -w -X 'SJTU-Annual-Eat/getdata.clientID=$CLIENT_ID' -X 'SJTU-Annual-Eat/getdata.clientSecret=$CLIENT_SECRET'"
for target in darwin/arm64 darwin/amd64 windows/amd64 linux/amd64; do
  os="${target%/*}"; arch="${target#*/}"
  name="SJTU-Annual-Eat-${os}-${arch}"; extra=""
  if [[ "$os" == windows ]]; then name="$name.exe"; extra="-H windowsgui"; fi
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" "$GO" build -trimpath -ldflags "$flags $extra" -o "build/$name" .
  echo "已构建 $name"
done
if [[ "$(uname -s)" == Darwin ]]; then
  iconset="build/AppIcon.iconset"; mkdir -p "$iconset"
  for size in 16 32 128 256 512; do
    sips -z "$size" "$size" assets/Icon.png --out "$iconset/icon_${size}x${size}.png" >/dev/null
    double=$((size * 2))
    sips -z "$double" "$double" assets/Icon.png --out "$iconset/icon_${size}x${size}@2x.png" >/dev/null
  done
  iconutil -c icns "$iconset" -o build/AppIcon.icns
  for arch in arm64 amd64; do
    app="build/SJTU-Annual-Eat-macOS-$arch.app"
    mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
    cp "build/SJTU-Annual-Eat-darwin-$arch" "$app/Contents/MacOS/SJTU-Annual-Eat"
    cp build/AppIcon.icns "$app/Contents/Resources/AppIcon.icns"
    cat > "$app/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>io.github.milvoid.sjtu-annual-eat</string>
<key>CFBundleName</key><string>思源码年度回顾</string>
<key>CFBundleDisplayName</key><string>思源码年度回顾</string>
<key>CFBundleExecutable</key><string>SJTU-Annual-Eat</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleIconFile</key><string>AppIcon</string>
<key>CFBundleShortVersionString</key><string>2.1.0</string>
<key>CFBundleVersion</key><string>2026</string>
<key>LSMinimumSystemVersion</key><string>12.0</string>
<key>LSUIElement</key><true/>
<key>NSHighResolutionCapable</key><true/>
</dict></plist>
PLIST
    if [[ -n "${DEVELOPER_ID:-}" ]]; then
      : "${NOTARY_PROFILE:?设置 DEVELOPER_ID 时也需设置 NOTARY_PROFILE}"
      codesign --force --options runtime --timestamp --sign "$DEVELOPER_ID" "$app"
      ditto -c -k --keepParent "$app" "build/notarize-$arch.zip"
      xcrun notarytool submit "build/notarize-$arch.zip" --keychain-profile "$NOTARY_PROFILE" --wait
      xcrun stapler staple "$app"
      rm "build/notarize-$arch.zip"
    else
      # An ad-hoc signature keeps locally built arm64 apps runnable. Not notarized.
      codesign --force --sign - "$app"
    fi
    ditto -c -k --keepParent "$app" "build/SJTU-Annual-Eat-macOS-$arch.zip"
    echo "已打包 macOS $arch .app / .zip"
  done
else
  echo '四平台可执行文件已生成；.app 图标及签名请在 macOS 上构建。'
fi
