# Go Payment

Offline-first NFC card-based payment system for Nepal.

## Quick Start

### Prerequisites

- Go 1.26+
- Docker & Docker Compose
- Node.js 22+ & pnpm
- Android Studio (for POS app)

### Backend

```bash
# Start PostgreSQL + SoftHSM2
cd deployments && docker compose up -d postgres softhsm

# Run server locally (connects to local PostgreSQL)
go run ./cmd/server/
# → http://localhost:8080/health
```

### Admin Dashboard

```bash
cd web/admin
pnpm install
pnpm dev
# → http://localhost:3000
```

### Tests

```bash
go test ./... -race -v
```

## Project Structure

```
cmd/server/       — API server (single binary)
cmd/cardtool/     — Card provisioning CLI (HSM stations only)
internal/         — Business logic
pkg/desfire/      — DESFire protocol library
migrations/       — PostgreSQL migrations
deployments/      — Docker Compose + Nginx
web/admin/        — Next.js admin dashboard
pos/              — Android POS app (Kotlin)
app/              — React Native companion app (Phase 3)
scripts/          — Utility scripts
```

## Documentation

- [PLANNING.md](PLANNING.md) — Architecture, threat model, DB schema
- [IMPLEMENTATION.md](IMPLEMENTATION.md) — Sprint plan, milestones, acceptance criteria

## License

Proprietary — Doqett
