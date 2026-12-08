# Build stage
FROM golang:1.26-alpine AS builder

# Install timezone data (needed for scratch image)
RUN apk add --no-cache tzdata python3

WORKDIR /app

# Copy go mod files and local packages (needed for replace directives)
COPY go.mod go.sum ./
COPY pkg/ ./pkg/
RUN go mod download

# Copy source code
COPY . .

RUN mkdir -p report && python3 scripts/audit_collision_binary.py > report/binary.json && python3 scripts/generate_collision_catalog.py

# Build optimized static binary
# -s: omit symbol table, -w: omit DWARF debug info
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /gameserver ./cmd/gameserver

# Runtime stage - scratch is the smallest possible base (0 bytes)
FROM scratch

WORKDIR /app

# Copy CA certificates for HTTPS (if needed for outbound calls)
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy timezone data (Go uses embedded tzdata, but this ensures compatibility)
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

# Copy binary from builder
COPY --from=builder /gameserver /app/gameserver

# Serve the game client and its static assets over HTTP.
COPY --from=builder /app/frontend /app/frontend

COPY --from=builder /app/report/catalog.json /app/collision/catalog.json

# Expose RTMP port
EXPOSE 1935

# Run directly (no shell in scratch)
ENTRYPOINT ["/app/gameserver"]
