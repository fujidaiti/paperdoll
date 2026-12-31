# Development Infrastructure

The development infrastructure is defined in `docker-compose.yml`. Create
`server/.env` from the example. The example values are configured for the
services in that file:

```sh
cp server/.env.example server/.env
```

Run this command in the root of the repository to start all services:

```sh
make dev-infra
```

Apply the database migrations:

```sh
make db-migrate
```

To run another Docker Compose command on the infrastructure, pass it as `C`. For
example, this stops all services:

```sh
make dev-infra C=down
```

Always use `make dev-infra` instead of running `docker compose` directly.
Otherwise, all worktrees share the same containers and database.

## Ports

To run several worktrees at the same time, give each one a different directory
name and its own ports. Set the ports of the infrastructure in `server/.env`,
and change the variables of the server to match:

| Port                | Default | Variable of the server |
| ------------------- | ------- | ---------------------- |
| `DEV_POSTGRES_PORT` | 5432    | `DB_DSN`               |
| `DEV_SMTP_PORT`     | 1025    | `APP_SMTP_PORT`        |
| `DEV_MAILPIT_PORT`  | 8025    | None                   |
| `DEV_STUB_PORT`     | 8081    | `APP_HTTP_PROXY`       |

Each worktree also needs its own port for the API server. Set it as `APP_PORT`,
and use the same port in `API_BASE_URL` in `client/.env.dev.json`.

## Mailpit

Sent emails are visible at http://localhost:8025.

## Postgres

To open a SQL shell:

```sh
make dev-infra C="exec postgres psql -U app -d app"
```

Data is stored in a named volume and is kept across `make dev-infra C=down`. To
delete all data, run `make dev-infra C="down -v"`.

## External pages

With `APP_HTTP_PROXY` set to the address of the stub server, such as
`http://127.0.0.1:8081`, the server fetches external pages and feeds from local
files instead of the real web. The files are in `www`, which has one directory
per host. For example, `daily.example/feed.xml` answers
`http://daily.example/feed.xml`, and `daily.example/index.html` answers
`http://daily.example/` too. Requests for URLs without a matching file fail and
are not sent to the real web.

To add a page, save it there under its host and path. To see what the stub
answers, use it as a proxy:

```sh
curl -x http://127.0.0.1:8081 http://daily.example/feed.xml
```

The stub supports only `http://` URLs, so requests to `https://` URLs fail. To
fetch from the real web, set `APP_HTTP_PROXY` to an empty value.
