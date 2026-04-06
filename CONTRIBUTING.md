# Contributing to LOGOS

Thank you for your interest in contributing to LOGOS! This document provides
guidelines and instructions for contributing.

## Developer Certificate of Origin (DCO)

All contributions must be signed off per the [DCO](https://developercertificate.org/).
Add a `Signed-off-by` line to your commit messages:

```
git commit -s -m "feat: add new entity type validation"
```

## Commit Convention

We follow [Conventional Commits](https://www.conventionalcommits.org/):

- `feat:` New feature
- `fix:` Bug fix
- `docs:` Documentation only
- `test:` Adding or updating tests
- `refactor:` Code change that neither fixes a bug nor adds a feature
- `perf:` Performance improvement
- `ci:` CI/CD changes
- `chore:` Other changes

## Development Setup

```bash
# Prerequisites: Go 1.22+, Node.js 20+, Make
git clone https://github.com/logos-project/logos.git
cd logos
make build
make test
```

## Pull Request Process

1. Fork the repository and create a feature branch
2. Make your changes with tests
3. Ensure `make lint test` passes
4. Sign off all commits (DCO)
5. Submit a pull request against `main`
6. Wait for review from at least one maintainer

## Code Style

- Go: Follow `gofmt` and `golangci-lint` rules
- TypeScript/React: Follow ESLint + Prettier config
- Line length: 100 characters
- Tests required for all new functionality
