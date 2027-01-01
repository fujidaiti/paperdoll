# iOS app

The iOS project ships two targets:

- `Runner` — the Flutter app.
- `ShareExtension` — share sheet entry point for saving a URL from other apps
  such as Safari to the reading list.

## Shared auth token

The extension is useful only when the user is already logged in, To ensure that
Flutter and native code agree on one physical Keychain item, the
[SecureStorage.swift] implements the vault and the Flutter app interacts with it
through a MethodChannel.

[SecureStorage.swift]: Shared/Sources/Shared/SecureStorage.swift

## Flavors

Each Flutter flavor maps to an Xcode scheme of the same name and to the build
configurations `Debug-<flavor>`, `Release-<flavor>` and `Profile-<flavor>`.

Before each build, a scheme pre-action runs [generate_env_xcconfig.sh], which
takes the flavor from the configuration name and converts
`client/.env.<flavor>.json` into `Config/Env.xcconfig`.

[generate_env_xcconfig.sh]: Config/generate_env_xcconfig.sh

## Versioning

App Store requires the share extension's version matches the Flutter app's
exactly. To ensure this, a scheme pre-action runs [generate_version_xcconfig.sh]
before each build, and both targets include the resulting
`Config/Version.xcconfig`:

- The version name comes from [version.json], not pubspec.yaml.
- The build number comes from `CI_BUILD_NUMBER`, a built-in incremental counter
  managed by Xcode Cloud. In local builds, it is always 1.

Therefore, the `--build-name` and `--build-number` options of `flutter build`
have no effect on iOS.

[generate_version_xcconfig.sh]: Config/generate_version_xcconfig.sh
[version.json]: version.json

## Deployment

An Xcode Cloud workflow builds and uploads the TestFlight release. See these
files for more details:

- [DEPLOY.md], which describes an overview of the release pipeline.
- [ci_post_clone.sh], which prepares Xcode Cloud machine to build the app.
- [ci_post_xcodebuild.sh], which validates the build archive.

[DEPLOY.md]: ../../DEPLOY.md
[ci_post_clone.sh]: ci_scripts/ci_post_clone.sh
[ci_post_xcodebuild.sh]: ci_scripts/ci_post_xcodebuild.sh
