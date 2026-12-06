FROM oven/bun:1.4.5 AS assets
WORKDIR /src
COPY . .
RUN bun install --frozen-lockfile && bun run build

FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ENV CGO_ENABLED=0

FROM build AS build-worker
RUN go build -trimpath -o /bin/nats-event-handler ./cmd/nats-event-handler

FROM build AS build-web
RUN go build -trimpath -o /bin/domus .

FROM alpine:3 AS runtime
RUN apk add --no-cache ca-certificates
WORKDIR /app

FROM runtime AS worker
COPY --from=build-worker /bin/nats-event-handler /app/nats-event-handler
ENTRYPOINT ["/app/nats-event-handler"]

FROM runtime AS web
ENV APP_ENV=production APP_DEBUG=false SERVER_HOST=0.0.0.0 SERVER_PORT=8000
COPY --from=build-web /bin/domus /app/domus
COPY --from=assets /src/public /app/public
COPY resources/views /app/resources/views
RUN mkdir -p storage/app storage/framework storage/logs
EXPOSE 8000
HEALTHCHECK CMD wget -q --spider http://127.0.0.1:8000/up || exit 1
CMD ["sh", "-c", "./domus migrate --force && exec ./domus"]
