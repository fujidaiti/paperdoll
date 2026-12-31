# Development Infrastructure

The development infrastructure is defined in `docker-compose.yml`. Run all
commands in this document in the root of the repository.

Create `server/.env` from the example. The example values are configured for the
services in `docker-compose.yml`:

```sh
cp server/.env.example server/.env
```

Start all services:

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

| Infrastructure variable | Default | Server variable  |
| ----------------------- | ------- | ---------------- |
| `DEV_POSTGRES_PORT`     | 5432    | `DB_DSN`         |
| `DEV_SMTP_PORT`         | 1025    | `APP_SMTP_PORT`  |
| `DEV_MAILPIT_PORT`      | 8025    | None             |
| `DEV_WWW_STUB_PORT`     | 8081    | `APP_HTTP_PROXY` |

Each worktree also needs its own port for the API server. Set it as `APP_PORT`,
and use the same port in `API_BASE_URL` in `client/.env.dev.json`.

## Mailpit

Sent emails are visible at http://localhost:8025, or at the port set in
`DEV_MAILPIT_PORT`.

## Postgres

To open a SQL shell:

```sh
make dev-infra C="exec postgres psql -U app -d app"
```

Data is stored in a named volume and is kept across `make dev-infra C=down`. To
delete all data, run `make dev-infra C="down -v"`.

## External pages

With `APP_HTTP_PROXY` set to the address of the `www-stub` service, such as
`http://127.0.0.1:8081`, the server fetches external pages and feeds from local
files instead of the real web. The files are in `www`, which has one directory
per host. For example, `daily.example/feed.xml` answers
`http://daily.example/feed.xml`, and `daily.example/index.html` answers
`http://daily.example/` too. Requests for URLs without a matching file fail, and
so do all requests to `https://` URLs, because `www-stub` supports only
`http://`.

To fetch from the real web instead, set `APP_HTTP_PROXY` to an empty value.

To add a page, save it in `www` under its host and path. To see what `www-stub`
answers, use it as a proxy:

```sh
curl -x http://127.0.0.1:8081 http://daily.example/feed.xml
```
