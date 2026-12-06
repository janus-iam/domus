# Janus Domus — Laravel for Go

The Go port of Domus v3 has two executables: the Laravel/Inertia web app at the module root, and the standalone JetStream consumer in `cmd/nats-event-handler/`. Both use `app/models` and the same Domus database. Keycloak handles sign-in; ClickHouse is a separate, read-only source for the signed-in user's Events page.

## Run locally

Use Go 1.27+, Bun 1.4.5, and PostgreSQL (or SQLite). From this directory:

```sh
bun install --frozen-lockfile
# On a new installation only:
cp -n .env.example .env
go run . key:generate
docker compose up -d postgres
go run . migrate
bun run dev
```

Open [localhost:8000](http://localhost:8000). For SQLite, skip Compose and set `DATABASE_URL=sqlite:storage/app/domus.sqlite` in `.env`. Use a file, not `:memory:`, when the worker and server run separately.

Set `APP_URL` to the external app URL. Register its `/auth/keycloak/callback` in Keycloak. Configure `KEYCLOAK_ISSUER`, `KEYCLOAK_CLIENT_ID`, and optionally `KEYCLOAK_CLIENT_SECRET`; both public and confidential clients use PKCE. The `CLICKHOUSE_*` settings in `.env.example` select the event source. Users without a linked Keycloak subject do not query ClickHouse.

## Existing databases

- **Domus v3 (Rust):** reuse the same `DATABASE_URL` and run `go run . migrate`. Go recognizes the three Rust migration names; it does not recreate users, sessions, cache or jobs. Existing profile data, Keycloak IDs and signature hashes stay in place. Keep your existing `APP_KEY` at cutover.
- **Unmodified Laravel Go starter:** the forward migration adds the Domus fields, preserves existing accounts, and makes passwords nullable for OIDC users.

Identity is Laravel `users` with `keycloak_id`. This port does not adopt Better Auth’s `user` / `account` / `session` / `verification` tables.

## NATS worker

```sh
KIND=ALERTS_EVENT go run ./cmd/nats-event-handler
# Run a second process for the other stream:
KIND=ALERTS_ADMIN go run ./cmd/nats-event-handler
```

The streams must already exist. The worker reuses the Rust durable names and starts *new* consumers at new messages. `NATS_URL`, `NATS_STREAM`, `NATS_FILTER` and `NATS_CONSUMER` override the defaults. Supply at most one authentication method: `NATS_TOKEN`, `NATS_USER` plus `NATS_PASS`, or `NATS_CREDS`.

The default handler logs and acknowledges alerts; it does not insert them into PostgreSQL or ClickHouse. Each message handler receives a Laravel database context. For example, `model.Query[models.User]().Where("keycloak_id", "=", subject).First(ctx)` reads the same `users` table the web app writes. Only the web app runs migrations. A handler should return its database error so failed work is not acknowledged.

## Frontend packages

The app is a private Bun workspace. `@janus-iam/ui` and `@janus-iam/config` are versioned separately in `packages/`. The app uses workspace dependencies; registry consumers use normal package versions. To check the actual publication artifacts without publishing:

```sh
bun run check:packages
```

When ready to release, choose unused versions and run `bun publish` from each package directory (config first). The UI package builds JavaScript and declarations before packing. No publication is part of app builds or deployment.

## Verify and deploy

```sh
go test ./...
go vet ./...
bun run check
bun run build
```

The Go tests use isolated SQLite databases. Tests exercise separate app and worker pools, authentication, user-scoped events, profiles, and consumer delivery handling.

For containers, provide a persistent `APP_KEY` in `.env`, then run `docker compose up -d --build` or `docker compose --profile events up -d --build` for NATS, stream setup, Keycloak/KETE, and both workers. The Compose project and volume names match the Rust stack so the same data can be used at cutover. The `web` image target migrates before serving; the `worker` target needs no frontend assets. Health endpoints: `/up` and `/api/health`.
