FROM golang:1.25.8-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/medialog ./cmd \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/medialog-admin ./admin

FROM alpine:3.22

RUN apk add --no-cache ca-certificates \
 && adduser -D -H -u 10001 medialog

COPY --from=build /out/medialog /out/medialog-admin /usr/local/bin/

USER medialog

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD wget -q -O - "http://127.0.0.1:${HTTP_PORT:-8080}/api/v1/health" || exit 1

ENTRYPOINT ["medialog"]
