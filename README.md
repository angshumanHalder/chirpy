# Chirpy

A stripped-down Twitter clone built in Go. Post short messages ("chirps"), follow auth flows, manage tokens — all the fundamentals without the noise.

## Why bother?

Good learning project if you want to understand how REST APIs work in Go:

- Small enough to read the whole codebase in one sitting
- Covers all CRUD operations
- Real auth: password hashing (Argon2id), JWT access tokens, refresh token rotation
- Shows how to wire up a database with sqlc and goose migrations
- No frameworks — plain `net/http`

## What it does

### Auth
| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/users` | Register with email + password |
| `PUT` | `/api/users` | Update email/password (JWT required) |
| `POST` | `/api/login` | Login — returns JWT + refresh token |
| `POST` | `/api/refresh` | Exchange refresh token for new JWT |
| `POST` | `/api/revoke` | Revoke a refresh token |

### Chirps
| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/chirps` | Create a chirp (max 140 chars, JWT required) |
| `GET` | `/api/chirps` | Get all chirps. Filter by `?author_id=<uuid>` |
| `GET` | `/api/chirps/{chirpID}` | Get single chirp by ID |
| `DELETE` | `/api/chirps/{chirpID}` | Delete own chirp (JWT required) |

### Admin
| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/admin/metrics` | File server hit count |
| `POST` | `/admin/reset` | Reset hits + wipe users (dev only) |
| `GET` | `/api/healthz` | Health check |
| `POST` | `/api/polka/webhooks` | Upgrade user to Chirpy Red (API key required) |

Chirps are filtered for profanity before storing. Users can be upgraded to "Chirpy Red" status via the Polka webhook.

## Prerequisites

- Go 1.22+
- PostgreSQL
- [goose](https://github.com/pressly/goose) — migrations
- [sqlc](https://sqlc.dev) — query generation (only needed if modifying queries)

## Install & run

**1. Clone**
```bash
git clone https://github.com/angshumanHalder/chirpy
cd chirpy
```

**2. Set up environment**
```bash
cp .env.example .env
```

Edit `.env`:
```env
DB_URL=postgres://user:password@localhost:5432/chirpy?sslmode=disable
PLATFORM=dev
JWT_SECRET=your-secret-here
POLKA_KEY=your-polka-key-here
```

**3. Run migrations**
```bash
goose -dir sql/schema postgres "$DB_URL" up
```

**4. Run**
```bash
go run .
```

Server starts on `http://localhost:8080`.

## Example usage

```bash
# Register
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"email":"you@example.com","password":"secret"}'

# Login
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"email":"you@example.com","password":"secret"}'

# Post a chirp (use token from login response)
curl -X POST http://localhost:8080/api/chirps \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"body":"Hello, Chirpy!"}'

# Get all chirps
curl http://localhost:8080/api/chirps
```
