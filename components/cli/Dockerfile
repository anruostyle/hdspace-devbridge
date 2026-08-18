# Multi-stage build for devbridge-cli
# Stage 1: build
FROM golang:1.22-alpine AS builder

WORKDIR /workspace

COPY components/cli/go.mod ./
RUN go mod download

COPY components/cli/ ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /devbridge-cli ./cmd/...

# Stage 2: runtime
FROM alpine:3.20

RUN apk --no-cache add ca-certificates && \
    adduser -D -u 1000 devbridge

COPY --from=builder /devbridge-cli /usr/local/bin/devbridge-cli

USER 1000

ENTRYPOINT ["devbridge-cli"]
