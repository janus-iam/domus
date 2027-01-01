# Janus Domus

Domus is Janus's home app: a Go + Inertia (React/TypeScript/Tailwind) web application at the module root, plus a JetStream consumer in `cmd/nats-event-handler/`. Both use `app/models` and the same Domus database. Keycloak handles sign-in; ClickHouse is a separate, read-only source for the signed-in user's Events page.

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

Set `APP_URL` to the external app URL. Register its `/auth/keycloak/callback` in Keycloak. Configure `KEYCLOAK_ISSUER` and `KEYCLOAK_CLIENT_ID` for a public client (PKCE). Enable user registration in the realm for the home page's "Create a Janus account" button. Profile picture updates use a separate confidential service account (`KEYCLOAK_ADMIN_CLIENT_ID`, `KEYCLOAK_ADMIN_CLIENT_SECRET`, optional `KEYCLOAK_ADMIN_REALM` when it lives outside the issuer's realm). The `CLICKHOUSE_*` settings in `.env.example` select the event source. Users without a linked Keycloak subject do not query ClickHouse.

## Account & security

Register **`<APP_URL>/account/actions/callback`** as an additional exact redirect URI on the same public client. Keep the login callback above. Use HTTPS outside local development and a server-side session store. `/account` uses a separate, single-use, ten-minute PKCE challenge; starting a second action replaces the first.

The confidential client needs read access to users and their credentials (`view-users`) and required actions (`query-users` or `view-realm`). Changing the real mailbox also needs `manage-users`, because Janus stores that address in `plain_email` and the proxy `email` stays administrator-managed. To offer account deletion it must also be able to look up the `account` client and read the user's effective client roles. The **user** needs `account:delete-account`. Missing permissions or unavailable providers disable the affected controls. Account actions never write through the Admin API; the email form is the only Admin API write on this page.

Domus checks enabled provider IDs and aliases on display and again on submission. In Keycloak 26.8.3, `VERIFY_PROFILE`, `TERMS_AND_CONDITIONS` and `update_user_locale` do not support app initiation. Janus allows only English and user edits to first and last name. Review these restrictions when upgrading Keycloak or changing the realm.

Keycloak owns the forms and may ask for fresh authentication. Domus only reports observed changes to names, email verification or credential metadata after verifying the OIDC response and subject. Missing evidence, cancellations and skipped registrations are not proof of a change. Successful account deletion ends on Keycloak's own page, so Domus signs out this browser before handing off, even if the user cancels. It does not delete the local user row or claim deletion from a redirect.

## Existing databases

If you already have a Domus database, point `DATABASE_URL` at it and run `go run . migrate`. Migrations are additive: they preserve users, sessions, cache, and jobs, and only add missing Domus identity columns when needed. Keep a stable `APP_KEY` across deploys.

Identity lives on Laravel `users` with `keycloak_id` for the Keycloak subject.

## NATS worker

```sh
KIND=ALERTS_EVENT go run ./cmd/nats-event-handler
# Run a second process for the other stream:
KIND=ALERTS_ADMIN go run ./cmd/nats-event-handler
```

The streams must already exist. On first startup the worker creates durable pull consumers that deliver *new* messages; later startups reuse those durables and their checkpoints. `NATS_URL`, `NATS_STREAM`, `NATS_FILTER` and `NATS_CONSUMER` override the defaults. Supply at most one authentication method: `NATS_TOKEN`, `NATS_USER` plus `NATS_PASS`, or `NATS_CREDS`.

The default handler logs and acknowledges alerts; it does not insert them into PostgreSQL or ClickHouse. Each message handler receives a Laravel database context. For example, `model.Query[models.User]().Where("keycloak_id", "=", subject).First(ctx)` reads the same `users` table the web app writes. Only the web app runs migrations. A handler should return its database error so failed work is not acknowledged.

## Frontend packages

The app is a private Bun workspace. `@janus-iam/ui` and `@janus-iam/config` are versioned separately in `packages/`. The app uses workspace dependencies; registry consumers use normal package versions. To check the actual publication artifacts without publishing:

```sh
bun run check:packages
```

When ready to release, bump the unused version in the package `package.json` files and run the **Publish packages** workflow. Choose `both`, `config`, or `ui`, and enter the same semver that is already in those files. The workflow checks the tarballs, then publishes config before UI with npm trusted publishing. The UI package builds JavaScript and declarations before packing. No publication is part of app builds or deployment.

## Verify and deploy

```sh
go test ./...
go vet ./...
bun run check
bun run build
```

The Go tests use isolated SQLite databases. Tests exercise separate app and worker pools, authentication, user-scoped events, profiles, and consumer delivery handling.

For containers, provide a persistent `APP_KEY` in `.env`, then run `docker compose up -d --build` or `docker compose --profile events up -d --build` for NATS, stream setup, Keycloak/KETE, and both workers. The `web` image target migrates before serving; the `worker` target needs no frontend assets. Health endpoints: `/up` and `/api/health`.
