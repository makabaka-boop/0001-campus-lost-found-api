# syntax=docker/dockerfile:1
# Multi-stage build producing a static binary for arm64 and amd64.
FROM --platform=$BUILDPLATFORM golang:1.22-alpine AS build

WORKDIR /src

# Cache module downloads.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM --platform=$TARGETPLATFORM alpine:3.19

RUN addgroup -S app && adduser -S app -G app
WORKDIR /app

COPY --from=build /out/server /app/server
COPY web/static /app/web/static

RUN mkdir -p /app/data && chown -R app:app /app
USER app

EXPOSE 8080

ENV PORT=8080 DB_PATH=/app/data/lostfound.db STATIC_DIR=/app/web/static
ENTRYPOINT ["/app/server"]
