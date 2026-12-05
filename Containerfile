# Single full-stack image for Domus v3 (Laravel Rust + Inertia React).
#
# Build (from repo root):
#   docker build -f Containerfile -t domus .
#
# Run:
#   docker run --rm -p 8000:8000 --env-file .env domus

FROM oven/bun:1 AS frontend-builder
WORKDIR /app

COPY package.json bun.lock bunfig.toml ./
COPY packages/config ./packages/config
COPY packages/ui ./packages/ui
COPY tsconfig.json vite.config.ts ./
COPY resources ./resources
COPY public ./public

RUN --mount=type=cache,target=/root/.bun/install/cache bun install --frozen-lockfile
RUN bun run build

FROM rust:1.100-slim-bookworm AS rust-builder
WORKDIR /app

RUN apt-get update \
    && apt-get install -y --no-install-recommends pkg-config libssl-dev ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY Cargo.toml build.rs ./
COPY Cargo.lock* ./
COPY src ./src
COPY database ./database
# Workspace member stub so Cargo can resolve without building the NATS worker.
COPY crates/nats-event-handler/Cargo.toml ./crates/nats-event-handler/Cargo.toml
RUN mkdir -p crates/nats-event-handler/src \
    && printf 'fn main() {}\n' > crates/nats-event-handler/src/main.rs

RUN cargo build --release -p domus

FROM debian:bookworm-slim AS runner
WORKDIR /app

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl \
    && rm -rf /var/lib/apt/lists/*

ENV APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000

COPY --from=rust-builder /app/target/release/domus /app/domus
COPY --from=frontend-builder /app/public /app/public
COPY resources/views /app/resources/views
RUN mkdir -p /app/storage/app /app/storage/logs /app/storage/framework

EXPOSE 8000

HEALTHCHECK --interval=10s --timeout=5s --start-period=10s --retries=5 \
    CMD curl -fsS http://127.0.0.1:8000/up || exit 1

CMD ["/bin/sh", "-c", "./domus migrate --force && exec ./domus"]
