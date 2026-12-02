#!/bin/bash
set -euo pipefail
[[ $# == 1 && -d "$1/Contents/MacOS" ]] || { echo 'Usage: sign-macos.sh <path/to/.app>' >&2; exit 2; }
: "${BUNDLE_ID:?Set BUNDLE_ID}" "${TEAM_ID:?Set TEAM_ID}" "${SIGN_IDENTITY:?Set SIGN_IDENTITY}" "${NOTARY_PROFILE:?Set NOTARY_PROFILE}"
app="$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"
[[ $BUNDLE_ID =~ ^[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+$ ]] || { echo 'Invalid BUNDLE_ID' >&2; exit 2; }
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
/usr/bin/plutil -replace CFBundleIdentifier -string "$BUNDLE_ID" "$app/Contents/Info.plist"
/usr/bin/codesign --force --options runtime --timestamp --sign "$SIGN_IDENTITY" "$app"
/usr/bin/codesign --verify --strict --verbose=2 "$app"
actual=$(/usr/bin/codesign -dv --verbose=4 "$app" 2>&1 | sed -n 's/^TeamIdentifier=//p')
[[ "$actual" == "$TEAM_ID" ]] || { echo 'Certificate team differs from TEAM_ID' >&2; exit 1; }
/usr/bin/ditto -c -k --keepParent "$app" "$work/submit.zip"
xcrun notarytool submit "$work/submit.zip" --keychain-profile "$NOTARY_PROFILE" --wait --output-format plist > "$work/result.plist"
status=$(/usr/bin/plutil -extract status raw "$work/result.plist")
[[ "$status" == Accepted ]] || { cat "$work/result.plist" >&2; exit 1; }
xcrun stapler staple "$app"
xcrun stapler validate "$app"
/usr/sbin/spctl --assess --type execute --verbose=4 "$app"
