FROM golang:1.26.11-alpine AS builder

WORKDIR /src/mw-lab

RUN apk add --no-cache git ca-certificates

# The build context is the parent of mw-lab and mw-gdrive.  The sibling
# mw-gdrive directory is checked out at a pinned commit in CI/release and is
# copied here instead of generated or stubbed.
COPY mw-lab/go.mod mw-lab/go.sum ./
COPY mw-gdrive /src/mw-gdrive
COPY mw-lab/ ./

RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/mw-lab ./cmd/mw-lab

FROM alpine:3.21

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

COPY --from=builder /out/mw-lab /app/mw-lab

ENV MW_LAB_ADDR=:8090
ENV MW_LAB_DATA_DIR=/data

VOLUME ["/data"]
EXPOSE 8090
ENTRYPOINT ["/app/mw-lab"]
