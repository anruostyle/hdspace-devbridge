# ADR 0001: Use WebSocket for Tunnel Communication

Date: 2026-08-18

## Status

Proposed

## Context

hdspace-devbridge needs a communication protocol between the CLI client and the
devbridged server for tunnel management and data relay.

Options considered:
1. **WebSocket** — bidirectional, works over HTTP infrastructure (proxies, LBs)
2. **gRPC** — efficient binary protocol, strong typing via proto
3. **Raw TCP** — simplest, but requires custom protocol framing

## Decision

Use WebSocket for the initial implementation.

Rationale:
- Tunnels are inherently bidirectional streams, which WebSocket models naturally
- WebSocket upgrades over standard HTTP, passing through existing infrastructure
- Lower implementation complexity for v0.1 compared to gRPC streaming
- The dashboard can use the same WebSocket endpoint for real-time updates

## Consequences

- We may revisit gRPC if we need stronger typing or multiplexing in the future
- Proto definitions (per spec section 9.1) will be added when gRPC is adopted
- WebSocket framing adds ~2-14 bytes overhead per message, acceptable for tunnels
