# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

# Static binaries: the runtime image needs no libc. Migrations are embedded in the migrate binary.
ENV CGO_ENABLED=0 GOOS=linux
RUN go build -trimpath -ldflags="-s -w" -o /out/api     ./cmd/api \
 && go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate \
 && go build -trimpath -ldflags="-s -w" -o /out/seed    ./cmd/seed

FROM alpine:3.22
# The base image ships CA certificates (needed for SMTP STARTTLS); tzdata is embedded in the binaries.
RUN adduser -D -u 10001 app && mkdir -p /data/uploads && chown app:app /data/uploads

COPY --from=build /out/ /app/

USER app
ENV PORT=8080 UPLOAD_DIR=/data/uploads
EXPOSE 8080

HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO /dev/null "http://127.0.0.1:${PORT}/api/health" || exit 1

ENTRYPOINT ["/app/api"]
