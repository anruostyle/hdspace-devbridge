# cli (devbridge-cli)

Command-line client for hdspace-devbridge.

## Responsibility

- Connect to a devbridged server
- Create, list, and delete tunnels
- Forward local ports through tunnels to remote devices

## Binary

```
devbridge-cli
```

## Usage

```bash
# Connect a local port to a remote tunnel
devbridge-cli connect --server ws://localhost:13000 --port 8080

# List active tunnels
devbridge-cli list --server ws://localhost:13000

# Print version
devbridge-cli version
```

## Build

```bash
make build          # → bin/devbridge-cli
make test           # unit tests
make lint           # golangci-lint
make image          # Docker image
```
