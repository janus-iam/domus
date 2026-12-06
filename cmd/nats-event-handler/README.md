# NATS alert worker

Run one process per `KIND` from the Go module root:

```sh
KIND=ALERTS_EVENT go run ./cmd/nats-event-handler
KIND=ALERTS_ADMIN go run ./cmd/nats-event-handler
```

`ALERTS_EVENT` reads `keycloak.alerts.event.>` on `KEYCLOAK_ALERTS_EVENTS` using durable `domus-nats-event-handler-alerts-event`.
`ALERTS_ADMIN` reads `keycloak.alerts.admin-event.>` on `KEYCLOAK_ALERTS_ADMIN_EVENTS` using durable `domus-nats-event-handler-alerts-admin`.

The stream must already exist. On first startup, the worker creates a pull consumer with explicit acknowledgements and **deliver new**; older messages are skipped. Subsequent startups reuse the durable, including its existing filter and checkpoint. Changing `NATS_FILTER` alone does not reconfigure an existing durable.

## Configuration

- `KIND` is required. `NATS_URL` defaults to `nats://127.0.0.1:4222`.
- Set at most one authentication method: `NATS_TOKEN`, the `NATS_USER`/`NATS_PASS` pair, or `NATS_CREDS` (the path to a user `.creds` file).
- `NATS_STREAM`, `NATS_FILTER` and `NATS_CONSUMER` override the defaults. Blank optional variables use their defaults.
- The worker uses the same database configuration as the web app (`DATABASE_URL`, `DB_CONNECTION`, etc.), with process variables overriding `.env`. Its pool connects on the first query, so the log-only handler doesn't depend on a database round trip. Run the application's migrations before using models; workers don't run migrations or maintain their own schema.

In the module's Compose stack, `docker compose --profile events up -d --build` provisions both streams and starts both workers. For the standalone image, `docker build -f Containerfile --target worker -t domus-nats-event-handler .`.

## Message handling

The default handler writes one `nats.event` JSON record to stdout, then ACKs. It includes the kind, stream, subject, stream sequence, redelivery flag, headers (multiple values joined with commas), and event (parsed JSON or lossy UTF-8 text). It neither edits the application database nor writes to ClickHouse. Processing or ACK errors produce `nats.event.process_failed` on stderr followed by a best-effort NAK. SIGINT/SIGTERM let the in-flight handler finish before draining NATS.

Handlers receive a Laravel DB-bound `context.Context`: use `model.Query[models.User]().Where("keycloak_id", "=", id).First(ctx)` or `db.From(ctx)` as in the web app. `TestHandlerQueriesSharedUserSchema` exercises this against the real application migrations and a second connection to the same SQLite database.

## Verification

```sh
go test -count=1 -v ./cmd/nats-event-handler
```

If `nats-server` is on `PATH`, this also starts an isolated local JetStream server and runs the worker twice to verify delivery, filtering, ACKs, durable restart and both shutdown signals. No existing NATS server or app database is used.
