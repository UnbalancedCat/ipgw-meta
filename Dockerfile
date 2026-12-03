# syntax=docker/dockerfile:1

FROM node:20-alpine AS web-builder
WORKDIR /src/web
COPY web/package.json web/package-lock.json* ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.25-alpine AS go-builder
WORKDIR /src
ARG VERSION=dev
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web-builder /src/internal/webui/dist ./internal/webui/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/ipgw-web ./cmd/ipgw-web

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S ipgw && adduser -S -G ipgw ipgw \
    && mkdir -p /data && chown ipgw:ipgw /data
COPY --from=go-builder /out/ipgw-web /usr/local/bin/ipgw-web

USER ipgw
WORKDIR /data
ENV IPGW_CONFIG=/data/config.yaml \
    IPGW_WEB_LISTEN=0.0.0.0:19234

EXPOSE 19234
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:19234/api/v1/health >/dev/null || exit 1

ENTRYPOINT ["/usr/local/bin/ipgw-web"]
