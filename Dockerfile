FROM golang:1.26-alpine AS builder

WORKDIR /src

RUN apk add --no-cache git ca-certificates

COPY mw-gdrive /mw-gdrive
COPY mw-lab/go.mod mw-lab/go.sum ./
RUN go mod download

COPY mw-lab/. .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/mw-lab ./cmd/mw-lab

FROM alpine:3.21

RUN apk add --no-cache git ca-certificates tzdata wget \
    && addgroup -S mwlab \
    && adduser -S -G mwlab -h /app mwlab \
    && mkdir -p /data /app \
    && chown -R mwlab:mwlab /data /app

WORKDIR /app

COPY --from=builder --chown=mwlab:mwlab /out/mw-lab /app/mw-lab

ENV MW_LAB_ADDR=:8090 \
    MW_LAB_DATA_DIR=/data

VOLUME ["/data"]
EXPOSE 8090

USER mwlab
HEALTHCHECK --interval=10s --timeout=5s --start-period=5s --retries=5 \
  CMD wget -qO- http://127.0.0.1:8090/health >/dev/null || exit 1

ENTRYPOINT ["/app/mw-lab"]
