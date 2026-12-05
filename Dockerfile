# syntax=docker/dockerfile:1

# The Go version of go.mod (go 1.27); the tag is published for linux/amd64 and linux/arm64.
FROM golang:1.27.1-bookworm AS build

WORKDIR /src

# Modules first, so the download layer is reused until go.mod or go.sum change.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

# The directories the application writes to at runtime. A distroless image has
# no shell, so they are created here and copied over with their owner.
RUN mkdir -p /out/storage/app/public /out/storage/app/private /out/storage/framework/sessions /out/storage/logs


# A static binary needs no libc, and this image has CA certificates and no shell.
# Time zone data is compiled into the framework, so tzdata is not needed.
FROM gcr.io/distroless/static-debian12:nonroot

# uid and gid 65532, the image's nonroot user, fixed so a volume can be chowned to it.
USER 65532:65532
WORKDIR /app

COPY --from=build --chown=65532:65532 /out/app ./app
# Views, the GraphQL schema, the GeoIP test database, the migrations and the schema
# dumps are embedded in the binary; only the public assets are read from disk.
COPY --chown=65532:65532 public ./public
COPY --from=build --chown=65532:65532 /out/storage ./storage

# The framework listens on 127.0.0.1:8000 and reads PORT only on Laravel Cloud,
# so the address and port are set with SERVER_HOST and SERVER_PORT.
ENV SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8080
EXPOSE 8080

# The demo has no shell to chain commands: demo:start migrates a fresh database,
# seeds it and serves. There is no HEALTHCHECK: the image has neither a shell nor
# curl, and the binary has no health subcommand. Probe /up from outside.
CMD ["./app", "demo:start"]
