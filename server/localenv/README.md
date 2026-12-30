# localenv

localenv launches the infrastructure that the server needs on a developer's
machine. Daily development, each integration test run and each E2E run launch
their own separate environment, built from the same images, versions and
credentials.

## Environments

The central concept is an **environment**, which consists of three services:

- A Postgres container.
- A [Mailpit] container, which receives the emails that the server sends.
- A stub HTTP server, which answers the server's requests to external sites from
  local files.

[Mailpit]: https://mailpit.axllent.org/

```mermaid
flowchart LR
  subgraph owner["Process that hosts a localenv"]
    Stub["Stub HTTP server"]
  end
  Server["API server"] -- stores data --> PG[("Postgres")]
  Server -- sends emails --> Mail["Mailpit"]
  Server -- fetches external pages --> Stub
  Browser["Browser on a device"] -- opens pages --> Stub
  Dev["Developer or E2E"] -- reads emails --> Mail
  owner -. launches .-> PG
  owner -. launches .-> Mail
```

Each environment is owned by one process. It starts and ends with that process,
and shares no state with other environments. Therefore, a development server, an
integration test run and an E2E run can work at the same time, in one Git
worktree or in several.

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

A normal shutdown stops the stub and removes the containers. Even if the owner
dies without shutting down, [Ryuk], the cleanup container of testcontainers,
notices that the connection to the owner is lost and removes the orphan
containers.

[Ryuk]: https://hub.docker.com/r/testcontainers/ryuk

### Reset between tests

localenv provides an easy way to reset the environment, which is much cheaper
than spawning a new instance. For example, a test program can take a single
snapshot of the migrated database and restore it between test cases, as well as
clearing the mailbox and HTTP stubs.

## Ports

Every service is published on `127.0.0.1` only. You can specify or omit the port
for each environment component:

- **Omitted:** A free port is picked at bind time, so no other process can take
  it in between.
- **Specified:** That exact port is used. If it is already in use, the launch
  fails with an error that includes the port number.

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

The stub looks up the host and the path of the request in the map. Both must
match exactly. The host includes the port if the URL has one, and the query
string is ignored. If no entry matches, or if the file no longer exists, the
response is a 404 that names the host and the path.

The file is read on every request, so edits to it show up immediately, but a new
file needs a new mount. The content type follows the extension for `.html`,
`.json` and `.xml` files. For any other file, it is detected from the content.

### Reaching the stub

The server uses the stub as its outbound HTTP proxy. A browser on a device
instead requests a page from the stub directly, through a host name that
resolves to the machine, such as `blog.localhost`. Both kinds of request match
the same entry, so the E2E tests can open a page in the browser and let the
server fetch the same URL.

Only plain HTTP is supported. A request for an `https://` URL fails, and the
stub never contacts the real web.
