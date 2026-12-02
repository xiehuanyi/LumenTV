#!/usr/bin/env bash
set -euo pipefail

APP_NAME="LumenTV"
VERSION="${VERSION:-0.1.0}"
ARCH="${GOARCH:-$(go env GOARCH)}"
DIST_DIR="dist"
APP_DIR="${DIST_DIR}/${APP_NAME}.app"

rm -rf "${APP_DIR}" "${DIST_DIR}/${APP_NAME}.iconset" "${DIST_DIR}/icon_1024.png"
mkdir -p "${APP_DIR}/Contents/MacOS" "${APP_DIR}/Contents/Resources" "${DIST_DIR}/${APP_NAME}.iconset"

echo "Building ${APP_NAME} (${ARCH})..."
CGO_ENABLED=1 GOARCH="${ARCH}" go build -ldflags="-s -w" -o "${APP_DIR}/Contents/MacOS/${APP_NAME}" .

echo "Generating AppIcon.icns..."
go run scripts/gen_icon.go "${DIST_DIR}/icon_1024.png"
for s in 16 32 128 256 512; do
  sips -z $s $s "${DIST_DIR}/icon_1024.png" --out "${DIST_DIR}/${APP_NAME}.iconset/icon_${s}x${s}.png" >/dev/null
  s2=$((s * 2))
  sips -z $s2 $s2 "${DIST_DIR}/icon_1024.png" --out "${DIST_DIR}/${APP_NAME}.iconset/icon_${s}x${s}@2x.png" >/dev/null
done
iconutil -c icns "${DIST_DIR}/${APP_NAME}.iconset" -o "${APP_DIR}/Contents/Resources/AppIcon.icns"
rm -rf "${DIST_DIR}/${APP_NAME}.iconset" "${DIST_DIR}/icon_1024.png"

cat > "${APP_DIR}/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key>
  <string>${APP_NAME}</string>
  <key>CFBundleDisplayName</key>
  <string>${APP_NAME}</string>
  <key>CFBundleIdentifier</key>
  <string>com.xiehuanyi.lumentv</string>
  <key>CFBundleVersion</key>
  <string>${VERSION}</string>
  <key>CFBundleShortVersionString</key>
  <string>${VERSION}</string>
  <key>CFBundleExecutable</key>
  <string>${APP_NAME}</string>
  <key>CFBundleIconFile</key>
  <string>AppIcon</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>NSHighResolutionCapable</key>
  <true/>
</dict>
</plist>
EOF

codesign --force --deep --sign - "${APP_DIR}" 2>/dev/null || true

ZIP_PATH="${DIST_DIR}/${APP_NAME}-macOS-${ARCH}.zip"
rm -f "${ZIP_PATH}"
ditto -c -k --sequesterRsrc --keepParent "${APP_DIR}" "${ZIP_PATH}"

echo "Done: ${APP_DIR}"
echo "Archive: ${ZIP_PATH}"
