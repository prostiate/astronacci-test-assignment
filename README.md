# SkyVoucher — Airline Voucher Seat Assignment

A full-stack web app for an airline promotional campaign. A crew member enters
flight and crew details, and the app assigns **3 random, unique seats** valid
for the selected aircraft, preventing duplicate voucher batches for the same
flight on the same date.

- **Frontend:** React 19 + TypeScript, Vite, Material UI, Tailwind CSS
  (React Hook Form + Zod validation, TanStack Query for typed API calls,
  date-fns). Skeuomorphic "boarding pass" design.
- **Backend:** Go (`net/http`) with a modular handler / store / seat-generator
  layout.
- **Database:** SQLite (`vouchers.db`) via the pure-Go `modernc.org/sqlite`
  driver (no CGO), using **parameterized queries**. Schema is applied at
  startup by embedded **goose** migrations.

## Architecture

```
astronacci-test-assignment/
├── backend/                 # Go net/http REST API + SQLite
│   ├── main.go              # Server bootstrap + graceful shutdown
│   └── internal/
│       ├── handlers/        # HTTP route handlers + request validation
│       ├── utils/           # Reusable transport helpers (JSON, errors, CORS)
│       ├── repository/      # Storage-agnostic VoucherRepository contract
│       ├── database/        # SQLite impl + goose migrations (embedded)
│       └── seats/           # Aircraft layouts + random seat generation
├── frontend/                # React + Vite SPA
│   ├── nginx/               # nginx.conf (SPA + /api proxy)
│   └── src/
│       ├── api/             # http (transport), apiError, types, vouchers
│       ├── components/      # VoucherForm, BoardingPass, SeatBadge
│       ├── constants/       # Shared constants (aircraft types)
│       ├── hooks/           # useVoucherGeneration (TanStack Query mutation)
│       ├── providers/       # AppProviders + queryClient
│       ├── schemas/         # Zod form schema
│       └── utils/           # getErrorMessage (shared error normalizer)
├── Makefile                 # Common dev/test/docker commands
├── docker-compose.yml
└── README.md
```

## Quick start with Docker (recommended)

Prerequisites: Docker Desktop.

```bash
docker compose up --build   # or: make up
```

A `Makefile` wraps the common tasks — run `make help` to list them.

Then open **http://localhost:3000**. The frontend (nginx) proxies `/api/*` to
the backend, and `vouchers.db` is persisted in the `voucher-data` volume.

Stop with `docker compose down` (add `-v` to also remove the database volume).

## Running locally without Docker

Prerequisites: **Go 1.25+**, **Node.js 22+**, **pnpm 10+**.

Each app reads config from a `.env` file (with sensible built-in defaults, so
it also runs without one). Copy the examples first:

```bash
make setup                # creates both .env files, then installs deps
# — or without make —
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env
```

### 1. Backend

With make:

```bash
make backend              # go run . in ./backend
```

Without make:

```bash
cd backend
go mod download
go run .                  # listens on :8080, creates vouchers.db in the cwd
```

Config (`backend/.env`): `ADDR` (default `:8080`), `DB_PATH`
(default `vouchers.db`).

### 2. Frontend

With make:

```bash
make frontend             # pnpm dev in ./frontend
```

Without make:

```bash
cd frontend
pnpm install
pnpm dev                  # http://localhost:5173, proxies /api to :8080
```

Config (`frontend/.env`): `VITE_API_PROXY_TARGET` (default
`http://localhost:8080`) — the backend the dev server proxies `/api` to.

## API

### `POST /api/check`

Request: `{ "flightNumber": "GA102", "date": "2025-07-12" }`
Response: `{ "exists": true }`

### `POST /api/generate`

Request:

```json
{ "name": "Sarah", "id": "98123", "flightNumber": "ID102",
  "date": "2025-07-12", "aircraft": "Airbus 320" }
```

Response: `{ "success": true, "seats": ["3B", "7C", "14D"] }`

Errors are returned as `{ "error": "message" }` with an appropriate HTTP
status (`400` invalid input, `409` duplicate, `500` server error).

### Seat layouts

| Aircraft       | Rows | Columns          |
| -------------- | ---- | ---------------- |
| ATR            | 1–18 | A, C, D, F       |
| Airbus 320     | 1–32 | A, B, C, D, E, F |
| Boeing 737 Max | 1–32 | A, B, C, D, E, F |

## Testing

```bash
# Backend unit tests (seat generation + API handlers)
cd backend && go test ./...

# Frontend end-to-end tests (Playwright: happy path, duplicate, validation)
cd frontend && pnpm exec playwright install chromium && pnpm test:e2e
```

## Quality checks (frontend)

```bash
cd frontend
pnpm typecheck      # tsc, strict, no `any`
pnpm lint           # ESLint
pnpm format:check   # Prettier
pnpm build          # production build
```
