# dashboard

Web console for hdspace-devbridge tunnel management.

## Responsibility

- Display active tunnels and their status
- Create / delete tunnels via UI
- View tunnel traffic statistics

## Tech Stack

- TypeScript (strict mode)
- Vite for build tooling
- pnpm for package management

## Development

```bash
pnpm install
pnpm dev          # start dev server
pnpm build        # production build
pnpm test         # run tests
pnpm lint         # eslint
```

## Build

```bash
make build          # → dist/
make test           # vitest
make lint           # eslint
make image          # Docker image
```
