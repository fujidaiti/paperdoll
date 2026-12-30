# Server

## Development Infrastructure

The development infrastructure is defined in `docker-compose.yml`. Run this
command to start all services:

```sh
docker compose up -d --wait
```

Create `server/.env` from the example. The example values are configured for the
services above:

```sh
cp server/.env.example server/.env
```

Apply the database migrations:

```sh
make db-migrate
```

### Ports

To run the infrastructure of several worktrees at the same time, give each one
its own ports. Create `.env` in the root of the worktree, which Docker Compose
reads automatically:

```sh
POSTGRES_PORT=5433
SMTP_PORT=1026
MAILPIT_PORT=8026
STUB_PORT=8082
```

Then set the same ports in `server/.env`:

| Port            | Default | Variable in `server/.env` |
| --------------- | ------- | ------------------------- |
| `POSTGRES_PORT` | 5432    | `DB_DSN`                  |
| `SMTP_PORT`     | 1025    | `APP_SMTP_PORT`           |
| `MAILPIT_PORT`  | 8025    | None                      |
| `STUB_PORT`     | 8081    | `APP_HTTP_PROXY`          |

The API server listens on `APP_PORT`. If you change it, set `API_BASE_URL` of
the app to the same port.

Docker Compose names the containers and the volume after the directory of the
worktree. Therefore, worktrees need different directory names to have their own
database.

### Mailpit

Sent emails are visible at http://localhost:8025.

### Postgres

To open a SQL shell:

```sh
docker compose exec postgres psql -U app -d app
```

Data is stored in a named volume and is kept across `docker compose down`. To
delete all data, run `docker compose down -v`.

### External pages

With `APP_HTTP_PROXY` set to the address of the stub service, such as
`http://127.0.0.1:8081`, the server fetches external pages and feeds from local
files instead of the real web. The files are in `server/devstub/www`, which has
one directory per host. For example, `daily.example/feed.xml` answers
`http://daily.example/feed.xml`, and `daily.example/index.html` answers
`http://daily.example/` too. Any other URL is a 404.

To add a page, save it there under its host and path. To see what the stub
answers, use it as a proxy:

```sh
curl -x http://127.0.0.1:8081 http://daily.example/feed.xml
```

The stub supports only `http://` URLs, so requests to `https://` URLs fail. To
fetch from the real web, set `APP_HTTP_PROXY` to an empty value.
