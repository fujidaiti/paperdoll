# Server

## Development Infrastructure

The `localenv` command runs Postgres, [Mailpit] and a stub HTTP server, which
answers the server's requests to external pages from local files. Docker must be
running.

[Mailpit]: https://mailpit.axllent.org/

Create `server/.env` from the example:

```sh
cp server/.env.example server/.env
```

Launch the infrastructure in its own terminal, with the ports in `server/.env`.
It runs until you press Ctrl-C:

```sh
go run ./server/cmd/localenv --db-port 5432 --smtp-port 1025 --stub-port 8081
```

Then start the API server in another terminal:

```sh
make dev-server
```

`localenv` applies the database migrations at every launch. To apply a new one
without relaunching, run `make db-migrate`.

### Ports

`localenv` prints the ports it uses, under the variable names of `server/.env`.
A port that is left out is picked automatically:

| Option        | Service                  | Variable in `server/.env` |
| ------------- | ------------------------ | ------------------------- |
| `--db-port`   | Postgres                 | `DB_DSN`                  |
| `--smtp-port` | Mailpit, SMTP            | `APP_SMTP_PORT`           |
| `--mail-port` | Mailpit, UI and HTTP API | None                      |
| `--stub-port` | Stub HTTP server         | `APP_HTTP_PROXY`          |

Each worktree can run its own infrastructure and its own API server. In a second
worktree, set other ports in `server/.env`, including `APP_PORT`, and launch
`localenv` with the same numbers. Set `API_BASE_URL` in `client/.env.dev.json`
to the new `APP_PORT`.

### Mailpit

Sent emails are visible in Mailpit's UI. `localenv` prints its URL. The mailbox
is empty after every launch.

### Postgres

Connect with any tool, using the `DB_DSN` that `localenv` prints:

```sh
psql "postgres://app:app@127.0.0.1:5432/app"
```

Data is stored in a Docker volume, one for each worktree, and is kept across
launches. To delete it and start with an empty database, launch `localenv` with
`--fresh`.

To replace the data with a snapshot of another database, restore the snapshot
while `localenv` is running, and then relaunch it to apply the newer migrations:

```sh
pg_restore --clean --if-exists --no-owner --no-privileges -d "<DB_DSN>" snapshot.dump
```

### External pages

With `APP_HTTP_PROXY` set, the server fetches external pages and feeds from the
stub HTTP server instead of the real web. The stub answers from the files in
`server/cmd/localenv/testdata/www`, which has one directory per host. For
example, `daily.example/feed.xml` answers `http://daily.example/feed.xml`, and
`daily.example/index.html` answers `http://daily.example/` too. Any other URL is
a 404.

To add a page, save it there under its host and path, and relaunch `localenv`.
Edits to an existing page show up without a relaunch. To see what the stub
answers, use it as a proxy:

```sh
curl -x http://127.0.0.1:8081 http://daily.example/feed.xml
```

The stub supports only `http://` URLs, so requests to `https://` URLs fail. To
fetch from the real web, set `APP_HTTP_PROXY` to an empty value.
