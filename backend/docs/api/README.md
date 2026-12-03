# L2 Academy API

JSON API (Gin + GORM + PostgreSQL) for the L2 Academy web app, including a TOEFL ITP-style simulation.
This is **not** an official ETS product.

## Documentation

- [operasi.md](operasi.md): every User and Admin operation, access rules and status codes (Indonesian).
- [contoh.md](contoh.md): recorded requests and responses for the main flows and refusals.
- [../keputusan-produk.md](../keputusan-produk.md): open product decisions, upgrade effects, frontend changes.

## Running locally

```bash
cp .env.example .env            # optional, every setting has a development default
docker compose up -d postgres   # or use any PostgreSQL 17 reachable through DATABASE_URL
go run ./cmd/migrate            # create or update the schema (GORM AutoMigrate); the API also does this on start
go run ./cmd/seed               # development accounts and content (safe to repeat)
go run ./cmd/api
```

The schema is declared by the GORM tags in `internal/models`. AutoMigrate adds what is missing and never drops a
column or table, so removing a field from a model leaves its column behind until you drop it by hand.

Settings come from the environment, or from `.env` (read with Viper; the environment wins). Single-quote values that
contain `$` or `#`.

## Code layout

`internal/controllers` (HTTP) → `internal/services` (business rules, transactions) → `internal/repositories`
(every database operation) → `internal/models`.

## Attempt routes

A sitting lives under `/api/tryout_toefl_itp/:token` (`/answer`, `/next-section`, `/finish`, `/events`,
`/stimuli/:stimulus/audio`). These were `/api/exams/...` before; clients must update. The `redirect` values the API
returns (`/tryout/exam/{token}`, `/tryout/result/{token}`) are web page paths and did not change.

## Development accounts

**Development only.** `go run ./cmd/seed` creates these when `APP_ENV` is not `production`.
In production the seeder skips them; create an admin by registering normally and then
`UPDATE users SET role = 'admin' WHERE email = '…';`.

| Email | Password | Role |
|---|---|---|
| `admin@l2-academy.test` | `password123` | admin |
| `siswa1@l2-academy.test` | `password123` | user |
| `siswa2@l2-academy.test` | `password123` | user |
