# syntax=docker/dockerfile:1

# Build: a static binary. The SQLite driver (modernc.org/sqlite) is pure Go, so
# no cgo and no C library is needed.
FROM golang:1.27.4-alpine3.24@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build
WORKDIR /src
ENV GOWORK=off CGO_ENABLED=0
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS=linux
ARG TARGETARCH=amd64
RUN GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/app/ozsuite-go-demo . \
    && cp -R public /out/app/public \
    && mkdir -p /out/app/storage/app/private /out/app/storage/app/public /out/app/storage/logs \
        /out/app/storage/framework/sessions /out/app/storage/framework/tmp

# Run: distroless, no shell, user nonroot (65532). Only /app/storage is
# written: the SQLite database, the temporary files of uploads and the
# embedded GeoIP and GraphQL files the packages read from a path.
FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
WORKDIR /app
COPY --from=build --chown=0:0 /out/app/ozsuite-go-demo /app/ozsuite-go-demo
COPY --from=build --chown=0:0 /out/app/public /app/public
COPY --from=build --chown=65532:65532 /out/app/storage /app/storage
ENV APP_ENV=production \
    APP_DEBUG=false \
    DEMO_PUBLIC=true \
    APP_BASE_PATH=/app \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8080 \
    DATABASE_URL=sqlite:storage/app/demo.sqlite \
    SESSION_DRIVER=database \
    SESSION_LIFETIME=60 \
    CACHE_STORE=database \
    QUEUE_CONNECTION=sync \
    BROADCAST_CONNECTION=log \
    LOG_CHANNEL=stderr \
    MAIL_MAILER=log \
    TMPDIR=/app/storage/framework/tmp
USER 65532:65532
EXPOSE 8080
# APP_KEY comes from the environment (fly secrets), never from the image.
# demo:start creates the database, migrates it fresh, seeds it and serves.
ENTRYPOINT ["/app/ozsuite-go-demo"]
CMD ["demo:start"]
