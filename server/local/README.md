# Development Infrastructure

The development infrastructure is defined in `docker-compose.yml`. It and the
server read their settings from `server/.env`. Create the file from the example:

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
name and its own ports. Set the ports in `server/.env`:

| Variable            | Default          | Used for                                          |
| ------------------- | ---------------- | ------------------------------------------------- |
| `APP_PORT`          | None             | API server                                        |
| `APP_SMTP_PORT`     | `1025`           | SMTP server of Mailpit                            |
| `APP_HTTP_PROXY`    | `127.0.0.1:8081` | Stub server for [external pages](#external-pages) |
| `DEV_MAILPIT_PORT`  | `8025`           | Web page of Mailpit                               |
| `DEV_POSTGRES_PORT` | `5432`           | Postgres                                          |

The defaults apply only to the infrastructure. The server has no default ports.

Variables that start with `DEV_` are used only by the infrastructure. When you
change `DEV_POSTGRES_PORT`, change the port in `DB_DSN` too. When you change
`APP_PORT`, change the port of `API_BASE_URL` in `client/.env.dev.json` too.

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
`127.0.0.1:8081`, the server fetches external pages and feeds from local files
instead of the real web. Write the address without `http://`, because Docker
Compose uses the same value. The files are in `www`, which has one directory per
host. For example, `daily.example/feed.xml` answers
`http://daily.example/feed.xml`, and `daily.example/index.html` answers
`http://daily.example/` too. Requests for URLs without a matching file fail and
are not sent to the real web.

To add a page, save it there under its host and path. To see what the stub
answers, use it as a proxy:

```sh
curl -x http://127.0.0.1:8081 http://daily.example/feed.xml
```

The stub supports only `http://` URLs, so requests to `https://` URLs fail. To
fetch from the real web, set `APP_HTTP_PROXY` to an empty value. The stub then
listens on its default address.
