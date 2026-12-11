# Lintas Eksekutif

Self-hosted web application for Indonesian inter-city shuttle and executive travel businesses. Combines a public route portal, real-time cabin seat reservation, and QR e-ticket verification with an admin backoffice for schedule & fleet management, trip manifests, corporate invoicing, operational expenses, financial reporting, and dedicated PDF exports.

The repository keeps `backend/` (Laravel for Go) and `frontend/` (Svelte 5) cleanly separated during development, and compiles them into **one self-contained binary** for production using `//go:embed`.

[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Laravel Go](https://img.shields.io/badge/Laravel_Go-v0.3.0-FF2D20?logo=laravel&logoColor=white)](https://github.com/laravel/go)
[![Svelte](https://img.shields.io/badge/Svelte-5-FF3E00?logo=svelte&logoColor=white)](https://svelte.dev)
[![Tailwind CSS](https://img.shields.io/badge/Tailwind_CSS-4-06B6D4?logo=tailwindcss&logoColor=white)](https://tailwindcss.com)
[![SQLite](https://img.shields.io/badge/SQLite-Pure_Go-003B57?logo=sqlite&logoColor=white)](https://sqlite.org)
[![CI](https://github.com/Solusi-Koding/lintas/actions/workflows/ci.yml/badge.svg)](https://github.com/Solusi-Koding/lintas/actions/workflows/ci.yml)
[![License: AGPL v3](https://img.shields.io/badge/License-AGPL_v3-blue.svg)](./LICENSE)

**Demo:** [https://lintas.solusikoding.com](https://lintas.solusikoding.com)

| Public Portal & Corridor Map | Interactive Cabin Seat Selection |
|---|---|
| ![Public landing page with Trans-Java corridor selector and instant schedule lookup](./docs/media/landing.png) | ![Online booking page with real-time executive cabin seat layout selection](./docs/media/booking.png) |

| Admin Dashboard | Financial Reports |
|---|---|
| ![Admin dashboard with revenue, net profit, occupancy rate, and daily trips](./docs/media/dashboard.png) | ![Financial report with corridor profit and loss, expenses, and PDF/CSV export](./docs/media/finance.png) |

Screenshots show the seeded demo dataset (`make setup`).

---

## Features

- **Public Passenger Portal**:
  - **Company Profile & Corridor Map** (`/`): interactive Trans-Java shuttle network map, cabin tier comparison, and quick schedule/e-ticket console.
  - **Schedule Lookup & Seat Selection** (`/pesan`): interactive 1-1 / 2-1 / 2-2 cabin seat picker with atomic locking, passenger details, and QRIS / bank transfer / pool checkout.
  - **QR E-Ticket Check** (`/cek-tiket`): live booking status stepper, payment proof upload, QR boarding pass, and PDF download.
- **Dispatch, Fleet & Pool Operations** (`/admin/schedules`, `/admin/bookings`, `/admin/fleet`):
  - Generate daily recurring trip schedules across routes, assign fleet units & drivers, manage walk-in counter tickets, and perform pool QR check-in & boarding updates.
- **Billing, Expenses & Finance** (`/admin/invoices`, `/admin/expenses`, `/admin/finance`):
  - Issue consolidated corporate invoices, record trip/fleet expenses (fuel, tolls, driver fees, maintenance), and generate financial P&L reports with UTF-8 BOM CSV export.
- **Dedicated PDF Engine** (server-side via `go-pdf/fpdf` with vector QR codes & barcodes):
  - **A5 Passenger Boarding Pass PDF** with QR code, seat assignment, and pool timings.
  - **A4 Trip Driver Manifest PDF** with full passenger roster and check-in checklist.
  - **A4 Corporate Invoice PDF** & **A4 Financial Report PDF**.
- **Master Data & RBAC**:
  - Manage shuttle pools/branches, routes & tariffs, fleet classes, corporate/retail passengers, company branding, and staff accounts (`admin`, `finance`, `operator`).

## Architecture & Stack

- **Backend (`backend/`)**: [Laravel for Go](https://github.com/laravel/go) (`go.laravel.com v0.3.0`), pure-Go SQLite (`go.laravel.com/db/sqlite`), session cookie authentication, declarative validation, and PDF/CSV generation.
- **Frontend (`frontend/`)**: Svelte 5 + Vite + Tailwind CSS v4 + `@lucide/svelte`.
- **Single-Binary Build**: `npm run build` outputs static assets into `backend/webdist/dist/`, which `backend/webdist/embed.go` embeds into the Go executable via `//go:embed all:dist` with SPA fallback routing.

```text
lintas/
├── backend/       # Laravel for Go API, migrations, seeders, PDF engine, embedded SPA server
├── frontend/      # Svelte 5 + Vite + Tailwind CSS v4 SPA
├── docs/media/    # README screenshots
└── Makefile       # Setup, dev, test, and single-binary build commands
```

## Quick Start (Single Binary)

Requires Go 1.27+ and Node.js 22+ to build from source:

```bash
git clone https://github.com/Solusi-Koding/lintas.git && cd lintas
cd frontend && npm ci && cd ..
make setup
make build
```

Run the compiled single binary (`dist/lintas`) from `backend/` (or any directory containing `.env`):

```bash
cd backend
cp .env.example .env
go run . key:generate   # or set a 32-byte base64 APP_KEY in .env
../dist/lintas migrate --force
../dist/lintas db:seed --force
../dist/lintas serve --host 0.0.0.0 --port 8000
```

Open `http://localhost:8000`.

## Local Development

Run backend and frontend in separate terminals with hot-module reload:

```bash
# Setup .env, run migrations, and seed sample data
make setup

# Terminal 1: Laravel Go API server (http://localhost:8000)
make dev-backend

# Terminal 2: Svelte 5 Vite dev server (http://localhost:5173, proxies /api to :8000)
make dev-frontend
```

### Seeded Demo Accounts

| Role | Email | Password | Access |
|---|---|---|---|
| Admin | `admin@lintas.id` | `password` | Full access (schedules, bookings, fleet, finance, settings, users) |
| Finance | `finance@lintas.id` | `password` | Bookings, invoices, expenses, financial reports, PDF/CSV |
| Operator | `ops.bdg@lintas.id` | `password` | Counter check-in, schedules, passenger manifest, customers |

### Checks before a pull request

```bash
make test && make build
```

## Security

Please report security issues privately following [SECURITY.md](./SECURITY.md).

## Contributing

Contributions are welcome! See [CONTRIBUTING.md](./CONTRIBUTING.md) for guidelines.

## License

[AGPL-3.0-or-later](./LICENSE). If you run a modified version as a service for others, you must offer them its source code.
