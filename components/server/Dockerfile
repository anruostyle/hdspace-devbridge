# Multi-stage build for devbridged
# Stage 1: build
FROM golang:1.22-alpine AS builder

WORKDIR /workspace

# Copy go.mod first for layer caching
COPY components/server/go.mod ./
RUN go mod download

# Copy source and build
COPY components/server/ ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /devbridged ./cmd/...

# Stage 2: runtime
FROM alpine:3.20

# Install ca-certificates for TLS
RUN apk --no-cache add ca-certificates && \
    adduser -D -u 1000 devbridge

COPY --from=builder /devbridged /usr/local/bin/devbridged

USER 1000

EXPOSE 13000

ENTRYPOINT ["devbridged"]
