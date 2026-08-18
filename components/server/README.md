# server (devbridged)

The tunnel relay server for hdspace-devbridge.

## Responsibility

- Accept WebSocket connections from CLI clients
- Relay traffic between local development services and remote devices
- Manage tunnel lifecycle (create, list, delete)
- Health check endpoint at `/healthz`

## Binary

```
devbridged
```

## Configuration

| Flag | Default | Description |
|------|---------|-------------|
| `--port` | 13000 | Port to listen on |

## Build

```bash
make build          # → bin/devbridged
make test           # unit tests
make lint           # golangci-lint
make image          # Docker image
```

## Dependencies

- None (standard library only at this stage)
- TODO(#2): add `gorilla/websocket` for WebSocket support

## Health Check

```bash
curl http://localhost:13000/healthz
# → {"status":"ok"}
```
