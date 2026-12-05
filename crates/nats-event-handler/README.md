# nats-event-handler

Log-only NATS JetStream consumers for Keycloak **alert** streams. One binary; `KIND` selects which stream to sink to stdout as structured JSON.

| KIND           | Default stream                 | Default filter                  | Default durable                         |
| -------------- | ------------------------------ | ------------------------------- | --------------------------------------- |
| `ALERTS_EVENT` | `KEYCLOAK_ALERTS_EVENTS`       | `keycloak.alerts.event.>`       | `domus-nats-event-handler-alerts-event` |
| `ALERTS_ADMIN` | `KEYCLOAK_ALERTS_ADMIN_EVENTS` | `keycloak.alerts.admin-event.>` | `domus-nats-event-handler-alerts-admin` |

Defaults match [nats-clickhouse-ingestion](https://github.com/janus-iam/nats-clickhouse-ingestion) (KETE subjects). Override with `NATS_STREAM` / `NATS_FILTER` / `NATS_CONSUMER` if your cluster uses different names.

This worker does **not** write to ClickHouse — it only logs and ACKs.

## Run

```bash
# from repo root
KIND=ALERTS_EVENT cargo run -p nats-event-handler
KIND=ALERTS_ADMIN cargo run -p nats-event-handler
```

| Variable                                        | Required | Description                         |
| ----------------------------------------------- | -------- | ----------------------------------- |
| `KIND`                                          | yes      | `ALERTS_EVENT` or `ALERTS_ADMIN`    |
| `NATS_URL`                                      | no       | Default `nats://127.0.0.1:4222`     |
| `NATS_USER` / `NATS_PASS`                       | no       | Username/password (both or neither) |
| `NATS_TOKEN`                                    | no       | Token auth                          |
| `NATS_CREDS`                                    | no       | Path to a NATS `.creds` file        |
| `NATS_STREAM` / `NATS_FILTER` / `NATS_CONSUMER` | no       | Override JetStream defaults         |

## Container / Compose

Standalone image:

```bash
docker build -f crates/nats-event-handler/Containerfile -t domus-nats-event-handler .

docker run --rm \
  -e KIND=ALERTS_EVENT \
  -e NATS_URL=nats://nats:4222 \
  domus-nats-event-handler
```

Full local events stack (NATS JetStream + Keycloak/KETE + both handlers), from repo root:

```bash
bun run podman:up:events
bun run podman:logs:events
```

Keycloak publishes to the same subjects/streams as cloud-ops / nats-clickhouse-ingestion. This crate only consumes the **ALERTS\_*** streams.
