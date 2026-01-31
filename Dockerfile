# Multi-stage build for optimal image size

# Stage 1: Build Go binaries
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git make

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binaries
RUN go build -o /app/bin/server ./cmd/server
RUN go build -o /app/bin/cli ./cmd/cli

# Stage 2: Runtime image
FROM python:3.11-slim

WORKDIR /app

# Install runtime dependencies for all languages
RUN apt-get update && apt-get install -y \
    g++ \
    golang \
    default-jdk \
    && rm -rf /var/lib/apt/lists/*

# Copy binaries from builder
COPY --from=builder /app/bin/server /app/server
COPY --from=builder /app/bin/cli /app/cli

# Copy application files
COPY problems /app/problems
COPY web /app/web

# Set environment variables
ENV PORT=8080
ENV PROBLEMS_DIR=/app/problems

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the server
CMD ["/app/server"]