#!/bin/sh
#
# Verifies the archive Xcode Cloud just built, before it reaches App Store Connect.

set -e

if [ -z "$CI_ARCHIVE_PATH" ]; then
  echo "Not an archive action; nothing to verify."
  exit 0
fi

APP_PLIST="$CI_ARCHIVE_PATH/Products/Applications/Runner.app/Info.plist"
APPEX_PLIST="$CI_ARCHIVE_PATH/Products/Applications/Runner.app/PlugIns/ShareExtension.appex/Info.plist"

for PLIST in "$APP_PLIST" "$APPEX_PLIST"; do
  if [ ! -f "$PLIST" ]; then
    echo "Missing $PLIST." >&2
    exit 1
  fi
done

# plutil exits non-zero on a missing key, which set -e would turn into a bare
# failure; swallow it so the checks below can report what was wrong.
plist_value() {
  plutil -extract "$2" raw -o - "$1" 2>/dev/null || true
}

# API Endpoint Parity
#
# Check if the app and extention point the same API server.

# ci_post_clone.sh creates this file.
ENV_JSON="$CI_PRIMARY_REPOSITORY_PATH/client/.env.stg.json"

if ! API_BASE_URL=$(jq -er '.API_BASE_URL' "$ENV_JSON"); then
  echo "Could not read API_BASE_URL out of $ENV_JSON." >&2
  exit 1
fi

APPEX_API_BASE_URL=$(plist_value "$APPEX_PLIST" APIBaseURL)

if [ "$APPEX_API_BASE_URL" != "$API_BASE_URL" ]; then
  echo "ShareExtension APIBaseURL '$APPEX_API_BASE_URL' does not match the app's" >&2
  echo "API_BASE_URL '$API_BASE_URL'." >&2
  exit 1
fi

# App Version Source
#
# Version.xcconfig, which ci_post_clone.sh creates, sets the build number to
# CI_BUILD_NUMBER. If the build didn't load it, the archive has the version in
# pubspec.yaml instead of the one in version.json.

APP_BUILD_NUMBER=$(plist_value "$APP_PLIST" CFBundleVersion)

if [ "$APP_BUILD_NUMBER" != "$CI_BUILD_NUMBER" ]; then
  echo "Runner.app CFBundleVersion '$APP_BUILD_NUMBER' does not match" >&2
  echo "CI_BUILD_NUMBER '$CI_BUILD_NUMBER'." >&2
  exit 1
fi

# App Version Parity
#
# Check if the app and extension have the same version labels,
# otherwise App Store Connect rejects the upload.

for KEY in CFBundleShortVersionString CFBundleVersion; do
  APP_VALUE=$(plist_value "$APP_PLIST" "$KEY")
  APPEX_VALUE=$(plist_value "$APPEX_PLIST" "$KEY")
  if [ -z "$APP_VALUE" ]; then
    echo "Runner.app has no $KEY." >&2
    exit 1
  fi
  if [ "$APP_VALUE" != "$APPEX_VALUE" ]; then
    echo "$KEY differs: Runner.app '$APP_VALUE', ShareExtension.appex '$APPEX_VALUE'." >&2
    exit 1
  fi
done

exit 0
