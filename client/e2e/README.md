# E2E tests

The real-backend E2E suite: Maestro flows that drive the installed app on an
Android emulator (or an iOS simulator) against a real API server and DB. Unlike
the widget tests in `client/test/`, nothing is stubbed inside the app.

- `runner/` is the Go runner, the suite's entry point. It owns the test DB, the
  mail server and w3stub (the HTTP server that answers requests to external
  sites from local files), builds and installs the app, and runs each flow in a
  fresh session (see the doc comment in `runner/main.go`).
- `flows/` holds the Maestro flows and the subflows they run. A subflow has
  `subflow: true` in its header's `properties`, can be in any directory, and is
  never run on its own. JavaScript that flows run with `runScript` is in a
  `scripts/` directory next to them.
- `main.dart` is the app's entry point in the e2e build. It writes the auth
  token a flow passes as a launch argument, then starts the app as
  `lib/main.dart` does.

## Requirements

Before running, check that:

- An Android emulator or an iOS simulator is running. `fvm flutter devices`
  lists the IDs to pass to `--device`.
- Docker is running (the test DB and a mail server run in containers via
  testcontainers): `docker info > /dev/null 2>&1 && echo "docker is running"`
- Maestro is installed: `maestro --version`. The runner is tested with Maestro
  **2.13.0**. It relies on `maestro test --no-reinstall-driver`, which is listed
  only in `maestro test --help`, so check that option after upgrading.
- On Android, Chrome has been opened once on the emulator, so it shows no
  first-run screens (needed by `reading_list/save_from_browser`).
- On iOS, `reading_list/save_from_browser` taps the app's cell at a fixed point
  in the share sheet, which is tested on an iPhone 18 Pro and an iPhone SE (3rd
  generation).

## Running

To run every flow with a fixed set of ports, run this command from the project
root:

```sh
make e2e D=<device-id>
```

To choose the ports or other options, call the runner directly from
`client/e2e`:

```sh
go run ./runner --device <id> --api-port 8084 \
    --db-port 5434 --smtp-port 1027 --mail-port 8027 --w3stub-port 8083
```

To run only some of the flows, add their paths after the options:

```sh
go run ./runner <options> flows/auth/sign_out.yaml       # one flow
go run ./runner <options> flows/reading_list             # every flow in a directory
go run ./runner <options> 'flows/**/read_*.yaml'         # a glob; ** also matches "/"
```

| Option                 | Default  | Meaning                                                                                                                                                                               |
| ---------------------- | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `--device <id>`        | Required | Android emulator or iOS simulator to install on and run flows on. The runner detects the platform from it.                                                                            |
| `--api-port <port>`    | Required | Host port of the API server. It is built into the app. Choose a number below 32768, because the OS hands out higher ones to other processes, which could take the port between flows. |
| `--db-port <port>`     | Required | Host port of Postgres.                                                                                                                                                                |
| `--smtp-port <port>`   | Required | Host port of the mail server's SMTP listener.                                                                                                                                         |
| `--mail-port <port>`   | Required | Host port of the mail server's HTTP API, which flow scripts read.                                                                                                                     |
| `--w3stub-port <port>` | Required | Host port of w3stub.                                                                                                                                                                  |
| `--profile`            | Off      | Builds the app in profile mode instead of debug mode. Android only, because the iOS simulator runs only debug builds.                                                                 |
| `--reuse-app`          | Off      | Skips the build and installs the app that an earlier run built for the same platform and build mode.                                                                                  |

Any free ports work. To run the suite from two worktrees at the same time, give
each run its own ports and its own device. Two runs from the same worktree at
the same time are not supported, because they would overwrite each other's
build.

Use `--reuse-app` when only flows, seeders or runner code changed since the last
build. The runner doesn't check that the app is up to date, so run without the
option after changing the app's code or `--api-port`.

A flow can't be run with `maestro test` directly: the runner seeds the DB,
starts the API server, and passes these variables to the flow:

- `E2E_AUTH_TOKEN`: the test account's token, or empty if the flow starts signed
  out.
- `MAIL_API`: the URL of the mail server, such as `http://127.0.0.1:8027`.
- `W3STUB_PORT`: the port of w3stub.

On both platforms, the app and the browser reach the API server and w3stub at
`localhost`. On Android, the runner forwards the ports given as `--api-port` and
`--w3stub-port` from the emulator to the host with `adb reverse`, and removes
the forwarding at the end. Pages that a flow opens in the browser use
`http://blog.localhost:${W3STUB_PORT}`, because the Android share screen ignores
a URL whose host has no dot.

At the end, the runner prints a summary with one line per flow (pass or fail,
the `name` in its header, duration, path), and exits non-zero if any flow
failed. A failed flow doesn't stop the run. Each flow's Maestro output
(`maestro.log`, plus screenshots of failures under `maestro/`) and the API
server's request log (`api.log`) are kept in a new directory for each run under
the system's temporary directory, one subdirectory per flow, named after the
flow file (for example, `flows/auth/sign_out.yaml/`). The summary prints its
path.

## Writing a flow

A flow declares its starting state in its header, and always starts with
`common/start.yaml`, which resets the app's storage and launches it:

```yaml
appId: dev.norelease.paperdoll
name: Sign out ends the session
properties:
  seeder: none # a key of `seeders` in runner/helper.go
  state: signedIn # fresh (signed out) or signedIn (the test account)
---
- runFlow: ../common/start.yaml
- extendedWaitUntil: { visible: { id: "TodayScreen:screen" }, timeout: 20000 }
- tapOn: { id: "TodayAppBar:settingsButton" }
```

The runner checks every selected flow's header before it starts anything, and
stops with an error if `seeder` or `state` is missing or unknown.

A subflow declares only that it is one, so that the runner leaves it out when it
selects flows by directory or glob:

```yaml
appId: dev.norelease.paperdoll
properties:
  subflow: true
---
```

- **Server data.** Write a seeder in `runner/*_seed.go`, register it in
  `seeders` (`runner/helper.go`), and put its files in `runner/testdata/`. The
  runner creates the test account before every seeder runs and passes its user
  ID, so a seeder can add data for it. `state` only decides whether the app
  starts signed in as that account.
- **Selectors.** Select widgets by semantics identifier (`id:`). Widget tests
  use the same identifiers; see "Defining identifiers" in
  `client/test/README.md`. To match an id together with state, such as
  `{id: ..., enabled: true}`, wrap the widget in `MergeSemantics` too. Escape
  regular expression characters in titles used in ids.
- **Waiting.** Use `extendedWaitUntil` with an explicit `timeout` for slow
  steps, such as the first screen after launch. Check the result of an action
  where it lands (a list after a refresh, a screen, an email), not a snackbar:
  snackbars can show before the request has finished.
- **Emails.** Read a verification code with
  `flows/auth/scripts/read_mail_otp.js` (see its header for the inputs).
- **Going back.** Use `tapOn: Back`, which taps the app bar's back button.
  Maestro's `back` works only on Android.
