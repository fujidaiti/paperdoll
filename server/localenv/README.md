# localenv

localenv runs the infrastructure that the server needs on a developer's machine.
Daily development, the integration tests and the E2E tests all use it, with the
same images, versions and credentials.

This document describes its design. For how to use it, see
[Development infrastructure](../README.md#development-infrastructure),
[Integration tests](../itest/README.md) and
[E2E tests](../../client/e2e/README.md).

## Environments

The central concept is an **environment**, which consists of three services:

- A Postgres container.
- A [Mailpit](https://mailpit.axllent.org/) container, which receives the emails
  that the server sends.
- A stub HTTP server, which answers the server's requests to external sites from
  local files.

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

Each environment is owned by one process. It starts and ends with that process,
and shares no state with other environments. Therefore, a development server, an
integration test run and an E2E run can work at the same time, in one worktree
or in several.

localenv has two forms:

- **A library**, for tests. The test program launches the environment inside its
  own process and resets it between tests.
- **A command**, for daily development. It runs in its own terminal, so the
  environment outlives restarts of the API server.

The command is a thin layer over the library. The two differ in what happens to
the data:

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

Two Postgres servers on the same data would corrupt it. Therefore, only one
development environment can run per worktree: the command stops with an error if
any container uses the volume. After a crash, this also applies until Ryuk has
removed the old containers.

The data survives both a relaunch and a crash:

- Ryuk removes everything that carries the label of the testcontainers session.
  The volume is attached without that label, so Ryuk leaves it alone.
- Postgres flushes its writes to disk. Test databases turn this off for speed,
  but the development database must survive a crash of Docker or the machine.

On request, the command deletes the volume before the launch, which gives a
freshly migrated database.

## Stub HTTP server

The stub answers requests from an in-memory map from host and path to a file.
Nothing else decides a response.

### Filling the map

There are two operations, and both only edit the map:

- Stubbing one URL sets one entry and replaces an earlier one. A test can
  therefore change a response partway through.
- Mounting a directory sets one entry for each file, where the first directory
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
