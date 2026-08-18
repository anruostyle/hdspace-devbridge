# Contributing to hdspace-devbridge

Thank you for your interest in contributing! This document covers local development setup and contribution guidelines.

## Development Environment

### Prerequisites

- Go 1.22+
- Node.js 20+ with pnpm 9+
- Docker 24+
- golangci-lint (for Go linting)
- pre-commit (optional, for git hooks)

### Setup

```bash
# Clone
git clone https://github.com/anruostyle/hdspace-devbridge.git
cd hdspace-devbridge

# Initialize Go workspace
go work sync

# Install dashboard dependencies
cd components/dashboard && pnpm install && cd ../..
```

## Workflow

We follow [Trunk-Based Development](docs/architecture/branching-strategy.md):

1. Create a feature branch: `feat/<issue-id>-<description>`
2. Make changes following the code style guidelines
3. Ensure all checks pass: `make test && make lint`
4. Submit a PR with a [Conventional Commit](https://www.conventionalcommits.org/) message
5. Squash merge after review approval

## Code Style

- **Go**: `gofmt` + `goimports`, linted with `golangci-lint`. Never ignore errors with `_`.
- **TypeScript**: `prettier` + `eslint`, strict mode, no `any`.
- Comments in English. TODOs must reference an issue: `// TODO(#123): description`

## Testing

```bash
# Test a specific component
make test COMPONENT=server

# Test all components
make test
```

- Unit test coverage for new code: ≥ 70%
- Integration tests: `*_integration_test.go`
- E2E tests in `e2e/` directory

## Commit Messages

Follow [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <subject>

[body]

[footer]
```

Types: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `chore`, `ci`

Example: `feat(server): add TLS support for tunnel connections (#42)`

## Review Process

- All PRs require at least one review
- `main` branch is protected — no direct pushes
- Squash merge only
