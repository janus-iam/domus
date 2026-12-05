# Domus v3 Project Rules

This is the `janus-iam/domus` monorepo (branch `v3`), combining a full-stack Laravel for Rust web application with TypeScript workspace packages.

## Project Structure

- **`apps/domus/`** — Full-stack Laravel Rust (`laravel-rust` 0.2) + Inertia React 19 application
  - `src/` — Rust backend (routes, handlers, models, services for Keycloak OIDC PKCE & ClickHouse)
  - `database/migrations/` — Embedded Laravel Rust migrations
  - `resources/js/` — Inertia React 19 frontend consuming `@janus-iam/ui`
  - `tests/` — Rust integration tests (`#[laravel::test]`)
- **`apps/nats-event-handler/`** — Standalone NATS JetStream worker (Bun/TypeScript)
- **`packages/ui/`** — Shared shadcn/ui components and Europe theme CSS
- **`packages/config/`** — Shared TypeScript configuration

## Available Scripts

- `bun run dev:domus` — Start Laravel Rust server + Vite dev server
- `bun run test:domus` — Run Laravel Rust integration tests (`cargo test`)
- `bun run build:domus` — Build Vite frontend assets + release Rust binary
- `bun run check-types` — Type-check TypeScript packages (`domus`, `nats-event-handler`, `@janus-iam/ui`)
- `bun run check` — Run Oxlint and Oxfmt
- `bun run db:migrate` — Run Laravel Rust database migrations
- `bun run dev:nats-event-handler` — Start NATS event handler in watch mode

## Security & Identity Invariants

- Keycloak OIDC uses Authorization Code + PKCE (`S256`) with constant-time state validation and supports both public (`KEYCLOAK_CLIENT_SECRET` unset) and confidential clients.
- ClickHouse `events` queries MUST validate the table name against the strict identifier allowlist and MUST NOT execute unfiltered queries when a user has no `keycloak_id`.
- Never log raw Keycloak profile payloads (PII).
