# testenv

testenv launches the infrastructure that the server needs in tests. Each
integration test run and each E2E run launch their own separate environment,
built from the same images, versions and credentials.

## Environments

The central concept is an _environment_, which consists of three services:

- A Postgres container.
- A [Mailpit] container, which receives the emails that the server sends.
- w3stub, an HTTP server that answers the server's requests to external sites
  from local files.

[Mailpit]: https://mailpit.axllent.org/

```mermaid
flowchart LR
  subgraph owner["Test program"]
    W3Stub["w3stub"]
  end
  Server["API server"] -- stores data --> PG[("Postgres")]
  Server -- sends emails --> Mail["Mailpit"]
  Server -- fetches external pages --> W3Stub
  Browser["Browser on a device"] -- opens pages --> W3Stub
  Flow["E2E flow"] -- reads emails --> Mail
  owner -. launches .-> PG
  owner -. launches .-> Mail
```

Each environment is owned by one process. It starts and ends with that process,
and shares no state with other environments. Therefore, any number of test runs
can work at the same time. E2E runs must additionally come from different Git
worktrees, because runs in one worktree would overwrite each other's build.

testenv is a library. The test program launches the environment inside its own
process and resets it between tests. testenv runs only the infrastructure: the
API server, the app and the devices belong to the test program.

## Lifecycle

### Launch

A launch starts w3stub, then Postgres, then Mailpit, and applies the database
migrations. It then takes a snapshot of the migrated database for later resets.
The environment is ready when all three services accept connections. If any step
fails, the launch fails, and the owner removes what has already started.

### Shutdown and crashes

A normal shutdown stops w3stub and removes the containers. Even if the owner
dies without shutting down, [Ryuk], the cleanup container of testcontainers,
notices that the connection to the owner is lost and removes the orphan
containers.

[Ryuk]: https://hub.docker.com/r/testcontainers/ryuk

### Reset between tests

testenv provides an easy way to reset the environment, which is much cheaper
than spawning a new instance. It restores the snapshot of the migrated database,
and clears the mailbox and the HTTP stubs. If the reset fails, the test or the
E2E flow that has just run is reported as failed.

## Ports

Every service is published on `127.0.0.1` only. You can specify or omit the port
for each environment component:

- **Omitted:** A free port is picked at bind time, so no other process can take
  it in between.
- **Specified:** That exact port is used. If it is already in use, the launch
  fails with an error that includes the port number.

## w3stub

w3stub answers requests from an in-memory map from host and path to a file.
Nothing else decides a response. The map is empty at launch, and each test adds
the entries that it needs. Stubbing a URL again replaces its entry, so a test
can change a response partway through.

### Answering a request

w3stub looks up the host and the path of the request in the map. Both must match
exactly. The host includes the port if the URL has one, and the query string is
ignored. If no entry matches, or if the file no longer exists, the response is a
404 that names the host and the path.

The content type follows the extension of the file, which must be `.html`,
`.json` or `.xml`.

### Reaching w3stub

The server uses w3stub as its outbound HTTP proxy. A browser on a device instead
requests a page from w3stub directly, through a host name that resolves to the
machine, such as `blog.localhost`. Both kinds of request match the same entry,
so the E2E tests can open a page in the browser and let the server fetch the
same URL.

Only plain HTTP is supported. A request for an `https://` URL fails, and w3stub
never contacts the real web.
