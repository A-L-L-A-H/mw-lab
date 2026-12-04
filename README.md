# mw-lab — Sovereign Git server and artifact forge.

**Repository:** [`A-L-L-A-H/mw-lab`](https://github.com/A-L-L-A-H/mw-lab) · **Stack:** Go 1.26.11 · Echo · SQLite

## What it does

Implements Git Smart HTTP, Git LFS batch storage, upstream mirrors, signed push webhooks, a local CI runner, a `.plan` reader (`/api/plans` + Plans dashboard), and the RIOT forge dashboard.

## Quick start

```bash
CGO_ENABLED=0 go run ./cmd/mw-lab
```

## Verify

```bash
CGO_ENABLED=0 go build ./...
CGO_ENABLED=0 go test ./...
```

## Configuration

- **Port:** 8090
- **Key configuration:** MW_LAB_ADDR · MW_LAB_DATA_DIR · MW_LAB_TOKEN · MW_LAB_PLAN_DIR
- **Plan reader:** set `MW_LAB_PLAN_DIR` to a workspace `.plan` directory (default `../.plan`); browse plans at `/` (Plans tab) or via `GET /api/plans`

```bash
docker build -t mw-lab .
docker run -p 8090:8090 -v mw-lab-data:/data mw-lab
```

## Notes

- **Workspace API:** set `MW_LAB_WORKSPACE_API_URL` to an HTTP(S) origin of a workspace API (root URL only); the dashboard hides the Workspace tab when unset or unsafe.

