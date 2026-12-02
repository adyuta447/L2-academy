# L2 Academy API

JSON API (Gin + GORM + PostgreSQL) for the L2 Academy web app, including a TOEFL ITP-style simulation.
This is **not** an official ETS product.

## Running locally

```bash
cp .env.example .env            # optional, every setting has a development default
docker compose up -d postgres   # or use any PostgreSQL 17 reachable through DATABASE_URL
go run ./cmd/migrate up         # apply the versioned SQL migrations
go run ./cmd/seed               # development accounts and content (safe to repeat)
go run ./cmd/api                # refuses to start while migrations are pending
```

`go run ./cmd/migrate status` lists applied and pending migrations; `down` reverts exactly one.
**`down` drops tables.** Run it only against a database you can lose.

## Development accounts

**Development only.** `go run ./cmd/seed` creates these when `APP_ENV` is not `production`.
In production the seeder skips them; create an admin by registering normally and then
`UPDATE users SET role = 'admin' WHERE email = '…';`.

| Email | Password | Role |
|---|---|---|
| `admin@l2-academy.test` | `password123` | admin |
| `siswa1@l2-academy.test` | `password123` | user |
| `siswa2@l2-academy.test` | `password123` | user |
