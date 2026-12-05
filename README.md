# @janus-iam/domus (v3 — Laravel Rust)

Domus v3 migrates the web application and backend server to [Laravel for Rust](https://github.com/laravel/rust) (`laravel-rust` 0.2) with Inertia + React 19, while preserving the shared `@janus-iam/ui` Europe theme package and the standalone `crates/nats-event-handler` worker.

## Architecture

- **Root** — Full-stack Laravel Rust + Inertia React 19 application
  - Rust backend (`laravel-rust` 0.2, Axum/Tokio, SQLx PostgreSQL)
  - Keycloak OIDC + PKCE (`S256`) supporting both public (`domus-web`) and confidential PKCE clients
  - Parameterized ClickHouse HTTP query client strictly scoped to the signed-in user's `keycloak_id`
  - Inertia React 19 pages (`Home`, `Dashboard`, `Events`, `Signature`, `Profile`, `Error`) using `@janus-iam/ui` and `Allo`
  - Embedded database migrations (`database/migrations/`) and v2 backfill SQL (`database/v2-to-v3-backfill.sql`)
- **`crates/nats-event-handler/`** — NATS JetStream alert log-sink worker (`KIND=ALERTS_EVENT|ALERTS_ADMIN`)
- **`packages/ui/`** — Shared shadcn/ui primitives and Europe theme CSS
- **`packages/config/`** — Shared TypeScript configuration

## Prerequisites

- Rust `>= 1.99` (tested with `1.100.1`)
- Bun `>= 1.4`
- PostgreSQL 19 (or `bun run db:start` via Podman Compose)

## Getting Started

1. Install JavaScript dependencies:

```bash
bun install
```

2. Copy the environment template and generate an application key:

```bash
cp .env.example .env
cargo run -p domus -- key:generate
```

3. Start PostgreSQL and run migrations:

```bash
bun run db:start
bun run db:migrate
```

4. Run the Laravel Rust server and Vite dev server:

```bash
bun run dev
```

Open [http://localhost:8000](http://localhost:8000).

## Key Environment Variables (`.env`)

- `APP_URL`, `APP_KEY` — Application URL and Laravel encryption key
- `DATABASE_URL` — PostgreSQL connection string (`DB_CONNECTION=postgres`)
- `KEYCLOAK_ISSUER` — Realm issuer URL (default `https://auth.getjanus.eu/realms/dev`)
- `KEYCLOAK_CLIENT_ID` — OIDC client ID (default `domus-web`)
- `KEYCLOAK_CLIENT_SECRET` — Optional; leave blank for a public PKCE client, or set for a confidential PKCE client
- `KEYCLOAK_REDIRECT_URI` — Callback path or absolute URL (default `/auth/keycloak/callback`)
- `CLICKHOUSE_URL`, `CLICKHOUSE_USER`, `CLICKHOUSE_PASSWORD`, `CLICKHOUSE_DATABASE`, `CLICKHOUSE_EVENTS_TABLE`

## Testing & Checks

Tests use an isolated in-memory SQLite database and `laravel::http::client::fake()` so no external Postgres, Keycloak, or ClickHouse instance is required:

```bash
bun run test
bun run check-types
bun run check
cargo check -p nats-event-handler
```

## Migrating Data from Domus v2

After running `./domus migrate --force` against a copy of a v2 PostgreSQL database, run [`database/v2-to-v3-backfill.sql`](database/v2-to-v3-backfill.sql) to backfill `users` (including `keycloak_id`, `plain_email`, `hash`, and `image`) from the v2 Better Auth `"user"` and `account` tables. Active v2 sessions are not migrated; users sign in again via Keycloak.

## Deployment

### Podman Compose

- Start Domus + Postgres: `bun run podman:up` (served on `http://localhost:8000`, healthcheck at `/up`)
- Start with NATS + Keycloak/KETE + alert handlers: `bun run podman:up:events`
- Logs: `bun run podman:logs` / `bun run podman:logs:events`
- Stop: `bun run podman:down`

`Containerfile` builds both Vite assets and the release Rust binary into a single image and runs `./domus migrate --force` before starting the server.

`crates/nats-event-handler/Containerfile` builds the alert log-sink binary. See [`crates/nats-event-handler/README.md`](crates/nats-event-handler/README.md).
