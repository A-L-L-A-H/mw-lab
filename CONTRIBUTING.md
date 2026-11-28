# Contributing to mw-lab

Thank you for considering contributing to this MoonWitness repository!

## Quick Start

1. Clone from the canonical local `mw-lab` forge.
2. Work on `dev` or a scoped feature branch; `main` is promotion-only.
3. Run verification: `go build ./...` and `go test ./...`.
4. Create one atomic Conventional Commit for the owned files.
5. Push non-force to the canonical forge; local CI must pass before fast-forward promotion.
6. GitHub receives the promoted `main` ref as an outbound mirror only.

## Commit Convention

We follow [Conventional Commits](https://www.conventionalcommits.org/):

- `feat:` — new feature
- `fix:` — bug fix
- `docs:` — documentation only
- `chore:` — maintenance, build, deps
- `refactor:` — code change without behavior change
- `test:` — adding or fixing tests

## Code Quality

All changes must pass the repository's verification commands (see README.md Quick start / Verify sections).

## Reporting Issues

Report issues through the local mw-lab forge or the workspace task ledger. GitHub is a read-only mirror during migration. Include:
- Steps to reproduce
- Expected vs actual behavior
- Environment details

## Security

For security issues, see [SECURITY.md](SECURITY.md) or email the maintainers directly.