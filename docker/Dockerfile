# Multi-stage build for MLB LED Scoreboard
# Stage 1: Build the application
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git make

# Set working directory
WORKDIR /build

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
ARG VERSION=dev
ARG COMMIT=unknown
ARG DATE=unknown

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w -X main.Version=${VERSION} -X main.Commit=${COMMIT} -X main.Date=${DATE}" \
    -o mlb-scoreboard \
    ./cmd/scoreboard

# Stage 2: Create minimal runtime image
FROM alpine:latest

# Install runtime dependencies
RUN apk add --no-cache \
    ca-certificates \
    tzdata

# Create non-root user
RUN addgroup -g 1000 scoreboard && \
    adduser -D -u 1000 -G scoreboard scoreboard

# Create directories
RUN mkdir -p /app/config /app/logs && \
    chown -R scoreboard:scoreboard /app

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/mlb-scoreboard /app/mlb-scoreboard

# Copy default configuration
COPY --chown=scoreboard:scoreboard configs/config.json /app/config/config.json

# Switch to non-root user
USER scoreboard

# Expose port (if web interface is added later)
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD ps aux | grep mlb-scoreboard | grep -v grep || exit 1

# Set environment variables
ENV CONFIG_PATH=/app/config/config.json
ENV LOG_LEVEL=info

# Run the application
CMD ["/app/mlb-scoreboard", "--config", "/app/config/config.json"]
