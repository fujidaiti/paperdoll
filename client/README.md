# paperdoll

The Paperdoll mobile client — a daily-newspaper RSS reader.

## Setup

Uses [FVM](https://fvm.app/); run all tooling through `fvm flutter` /
`fvm dart`.

```sh
fvm flutter pub get
fvm dart run build_runner build          # generate *.freezed.dart / *.g.dart
```

The app has three flavors: `stg` (the staging server), `dev` (local development)
and `e2e` (the E2E tests). Each flavor reads its configuration from
`.env.<flavor>.json`, on both the Dart and native sides. These files are not
checked in.

For daily development, use the `dev` flavor. Create `.env.dev.json` from the
example, which holds the default values, and edit it as needed:

```sh
cp .env.example.json .env.dev.json
```

The E2E runner generates `.env.e2e.json`. To build the `stg` flavor, create
`.env.stg.json` with the same keys as `.env.example.json` and the staging
server's values.

Android release builds of the `stg` flavor are signed with a keystore described
by `android/signing.properties`, and fail without it. All other builds are
signed with the Android debug key, which needs no setup. To build `stg` in
release mode, create the file from the example and fill in your credentials:

```sh
cp android/signing.properties.example android/signing.properties
```

## Running

Find the target device's ID using `fvm flutter devices`, then:

```sh
make dev D=[device-id]          # dev flavor
```

To run another flavor, always pass `--flavor <flavor>` together with
`--dart-define-from-file=.env.<flavor>.json` of the same flavor. Otherwise the
Dart side and the native side read different files.

## Sharing to the reading list (Android)

Users can save a web page to the reading list directly from a browser's share
sheet, without opening the full app. The flow:

1. The user shares a page from a browser and picks "Save to Reading List".
2. The activity extracts the first `http(s)` URL from the shared text.
3. It fires a request to `POST /reading-list`.

See also:

- [Set up the Compose Compiler Gradle plugin](https://developer.android.com/develop/ui/compose/setup-compose-dependencies-and-compiler#setup-compose-compiler-without-version-catalog)
