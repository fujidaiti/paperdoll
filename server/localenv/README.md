# localenv design

## Context

The server needs three things around it to run on a developer's machine: a
Postgres database, a mail server that receives the emails it sends, and
something that answers its requests to external sites. Daily development and the
E2E tests need all three. The integration tests need the database and the
answers to external requests.

They must not disturb each other. A developer can have several worktrees, each
with a development server, an integration test run and an E2E run at the same
time.

## Goal

localenv provides this infrastructure as an **environment**: one Postgres
container, one Mailpit container and one stub HTTP server. Development and tests
use the same images, versions and credentials. Environments run side by side on
one machine without sharing state: one development environment per worktree, and
any number of test environments.

## Acceptance criteria

- Test environments, and the development environments of different worktrees,
  run at the same time and don't affect each other, as long as they are not
  given the same ports.
- Every service is reachable from the host with standard tools: a Postgres
  client, a browser for Mailpit, and any HTTP client through the stub.
- A development database survives relaunches and crashes, and can be deleted at
  launch.
- Every test starts with a freshly migrated database, an empty mailbox and an
  empty stub.
- A normal shutdown removes the containers. After a crash, they are removed
  automatically within about 10 seconds.
- The server can load feeds and pages in development without fetching the real
  sites.

## Overview

One process owns one environment. The environment starts and ends with it.

```mermaid
flowchart LR
  subgraph owner["Owner: localenv command, integration tests or E2E runner"]
    Stub["Stub HTTP server"]
  end
  Server["API server"] -- stores data --> PG[("Postgres")]
  Server -- sends emails --> Mail["Mailpit"]
  Server -- fetches external pages --> Stub
  Browser["Browser on a device"] -- opens pages --> Stub
  Dev["Developer or E2E flow"] -- reads emails --> Mail
  owner -. launches .-> PG
  owner -. launches .-> Mail
```

localenv has two forms:

- **A library**, for tests. The test program launches the environment inside its
  own process and resets it between tests.
- **A command**, for daily development. It runs in its own terminal, so the
  environment outlives restarts of the API server.

The command is a thin layer over the library. They differ in what happens to the
data:

|                   | Development (command)                  | Tests (library)                     |
| ----------------- | -------------------------------------- | ----------------------------------- |
| Database          | Kept in a Docker volume                | Gone with the container             |
| Reset             | At launch, only when asked             | After each test                     |
| Mailbox at launch | Empty                                  | Empty                               |
| Stub at launch    | Serves the committed development pages | Empty. Each test adds what it needs |
| Ends              | On Ctrl-C or `SIGTERM`                 | When the test program shuts it down |

localenv runs only the infrastructure. The API server, the scheduler, the app
and the devices belong to whoever uses the environment.

## Lifecycle

### Launch

A launch starts the stub, then Postgres, then Mailpit, and applies the database
migrations. The environment is ready when all three services accept connections.
If any step fails, the launch fails, and the owner removes what has already
started.

### Shutdown and crashes

A normal shutdown stops the stub and removes the containers. If the owner dies
without shutting down, Ryuk, the cleanup container of testcontainers, notices
that the connection to the owner is lost and removes the containers about 10
seconds later.

### Reset between tests

After the launch, a test program takes one snapshot of the migrated database.
The reset after each test restores that snapshot, deletes all emails and clears
the stub. Restoring a snapshot is much faster than launching a new environment.

The snapshot is a separate step, because the development database never needs
one. Resetting without a snapshot is a programming error and stops the program
with a message that says so.

## Ports

Every service is published on `127.0.0.1` only. Each of the four ports
(Postgres, SMTP, Mailpit's UI and API, stub) can be given or left out:

- **Left out:** a free port is picked at the moment it is bound, so no other
  process can take it in between.
- **Given:** exactly that port is used. If it is taken, the launch fails with an
  error that contains the port.

The owner then reports the ports in use. The library returns the addresses. The
command prints them under the variable names that the server reads, so the lines
can be copied into its configuration.

The integration tests let every port be picked, because only the test program
itself needs them. The E2E runner requires every port, so that runs from
different worktrees can use different ones. In development, the ports are
usually given, because they must match the server's configuration.

## Development database

The command keeps the database in one Docker volume per worktree, named
`paperdoll-<worktree>-<hash>-pg`. `<worktree>` is the name of the worktree's
directory, reduced to lowercase letters, digits and hyphens. `<hash>` is the
first 4 hexadecimal digits of the SHA-256 of its absolute path. For example,
`/home/me/main` and `/home/you/main` get different volumes, although both
directories are called `main`.

- One launch per worktree. Two Postgres servers on the same data would corrupt
  it. Therefore, the command stops with an error if any container uses the
  volume. After a crash, this also applies until Ryuk has removed the old
  containers.
- The volume is not part of the testcontainers session. Ryuk removes everything
  that carries the session's label. The volume is attached without the label, so
  it survives.
- Writes are flushed to disk. Test databases turn this off for speed. The
  development database keeps it on, because it must survive a crash of Docker or
  the machine.
- Fresh start. On request, the command deletes the volume before the launch.

## Stub HTTP server

The stub answers requests from an in-memory map from host and path to a file.
Nothing else decides a response.

### Filling the map

There are two operations, and both only edit the map:

- Stub one URL. Sets one entry and replaces an earlier one. A test can therefore
  change a response partway through.
- Mount a directory. Sets one entry for each file, where the first directory
  level is the host and the rest is the path. A file named `index.html` also
  answers the path of its directory. Entries for other URLs are kept.

For example, mounting a directory with these files sets these entries:

```text
daily.example/index.html   ->  http://daily.example/index.html
                               http://daily.example/
daily.example/feed.xml     ->  http://daily.example/feed.xml
```

### Answering a request

- The host and the path must match exactly. The host includes the port if the
  URL has one. The query string is ignored.
- A request without a matching entry gets a 404 that names the host and the
  path. So does a request whose file no longer exists.
- The file is read on every request, so edits show up immediately. A new file
  needs a new mount.
- The content type follows the extension for `.html`, `.json` and `.xml`. For
  any other file, it is detected from the content.

### Reaching the stub

The server uses the stub as its outbound HTTP proxy. A browser on a device
instead requests a page from the stub directly, through a host name that
resolves to the machine, such as `blog.localhost`. Both kinds of request match
the same entry, so the E2E tests can open a page in the browser and let the
server fetch the same URL.

Only plain HTTP is supported. A request for an `https://` URL fails, and the
stub never contacts the real web.

## Testing

Unit tests, which don't need Docker, cover the rules of the stub and the name of
the volume.

The launch with automatically picked ports, the snapshot and the reset of the
database and the stub have no tests of their own. Every integration test uses
them, so most defects there make that suite fail. The reset itself only logs an
error, so a failed reset shows up only if a later test depends on it.

The integration tests don't cover the following:

- Given ports and the mailbox, including its reset. Only the E2E tests use them,
  and they don't run in CI.
- The development database: keeping the volume, deleting it at launch, its
  survival after a crash, and the check for one launch per worktree. No
  automated test covers these.

## Out of scope

- An environment that outlives its owner.
- Automatically picked ports that stay the same across launches.
- HTTPS in the stub, and recording real pages.

## See also

- [Development infrastructure](../README.md#development-infrastructure): how to
  use the command.
- [Integration tests](../itest/README.md)
- [E2E tests](../../client/e2e/README.md)
