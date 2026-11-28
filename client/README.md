# paperdoll

The Paperdoll mobile client — a daily-newspaper RSS reader.

## Setup

Uses [FVM](https://fvm.app/); run all tooling through `fvm flutter` /
`fvm dart`.

```sh
fvm flutter pub get
fvm dart run build_runner build          # generate *.freezed.dart / *.g.dart
```

Configuration (API base URL) is read from `.env.json`. The Dart side reads it
via `--dart-define-from-file`, the Android build reads it in
`android/app/build.gradle.kts`, and the iOS build converts it to an xcconfig
(see [ios/README.md](ios/README.md)). Copy the template and adjust if needed:

```sh
cp .env.example.json .env.json
```

On Android emulators, use `http://10.0.2.2:8080` instead of
`http://localhost:8080` as `API_BASE_URL`.

Release builds are signed with a keystore described by
`android/signing.properties`. Debug builds don't need it; a release build fails
without it.

```sh
cp android/signing.properties.example android/signing.properties
```

## Running

Find the target device's ID using `fvm flutter devices`, then:

```sh
fvm flutter run -d [device-id] --dart-define-from-file=.env.json
```

## Sharing to the reading list (Android)

Users can save a web page to the reading list directly from a browser's share
sheet, without opening the full app. The flow:

1. The user shares a page from a browser and picks "Save to Reading List".
2. The activity extracts the first `http(s)` URL from the shared text.
3. It fires a request to `POST /reading-list`.

See also:

- [Set up the Compose Compiler Gradle plugin](https://developer.android.com/develop/ui/compose/setup-compose-dependencies-and-compiler#setup-compose-compiler-without-version-catalog)
