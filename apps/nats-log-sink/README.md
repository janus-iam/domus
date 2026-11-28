# nats-log-sink

Log-only NATS JetStream consumers for Keycloak **alert** streams. One binary; `KIND` selects which stream to sink to stdout as structured JSON.

| KIND | Default stream | Default filter | Default durable |
|------|----------------|----------------|-----------------|
| `ALERTS_EVENT` | `KEYCLOAK_ALERTS_EVENTS` | `keycloak.alerts.event.>` | `domus-log-sink-alerts-event` |
| `ALERTS_ADMIN` | `KEYCLOAK_ALERTS_ADMIN_EVENTS` | `keycloak.alerts.admin-event.>` | `domus-log-sink-alerts-admin` |

Defaults match [nats-clickhouse-ingestion](https://github.com/janus-iam/nats-clickhouse-ingestion) (KETE subjects). Override with `NATS_STREAM` / `NATS_FILTER` / `NATS_CONSUMER` if your cluster uses different names.

This worker does **not** write to ClickHouse — it only logs and ACKs.

## Local

```bash
# from monorepo root
bun install
cp apps/nats-log-sink/.env.example apps/nats-log-sink/.env

# user events (JA-22)
KIND=ALERTS_EVENT bun run --cwd apps/nats-log-sink start:alerts-event

# admin events (JA-23)
KIND=ALERTS_ADMIN bun run --cwd apps/nats-log-sink start:alerts-admin

# or via turbo
bun run dev:nats-log-sink
```

## Environment

| Variable | Required | Description |
|----------|----------|-------------|
| `KIND` | yes | `ALERTS_EVENT` or `ALERTS_ADMIN` |
| `NATS_URL` | no | NATS server URL (default `nats://127.0.0.1:4222`) |
| `NATS_USER` / `NATS_PASS` | no | Username/password auth (both or neither) |
| `NATS_TOKEN` | no | Token auth |
| `NATS_CREDS` | no | Path to a NATS `.creds` file |
| `NATS_STREAM` | no | Override JetStream stream name |
| `NATS_FILTER` | no | Override subject filter |
| `NATS_CONSUMER` | no | Override durable consumer name |

## Container

```bash
podman build -f apps/nats-log-sink/Containerfile -t domus-nats-log-sink .

podman run --rm \
  -e KIND=ALERTS_EVENT \
  -e NATS_URL=nats://nats:4222 \
  domus-nats-log-sink

podman run --rm \
  -e KIND=ALERTS_ADMIN \
  -e NATS_URL=nats://nats:4222 \
  domus-nats-log-sink
```

## Scripts

| Script | Purpose |
|--------|---------|
| `bun run dev` | Watch mode |
| `bun run build` | Emit `dist/index.mjs` |
| `bun run check-types` | `tsc --noEmit` |
| `bun run start` | Run built binary (needs `KIND`) |
| `bun run start:alerts-event` | `KIND=ALERTS_EVENT` |
| `bun run start:alerts-admin` | `KIND=ALERTS_ADMIN` |
