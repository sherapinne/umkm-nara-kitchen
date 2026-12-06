# 🍽️ Sistem Informasi Manajemen - Nara's Kitchen (POS & Ordering System)

A web-based Management Information System (MIS) prototype for **Nara's Kitchen**, an MSME. The application supports the business profile, customer ordering through WhatsApp, cashier transactions (POS), shift management, order history, daily sales reports, and manual raw-material inventory recording.

---

## System Overview

The initial analysis report proposed a business-information and self-service ordering website that would complement Maju and ShopeeFood. During the design phase, the project scope was expanded into an integrated MIS prototype that also includes POS, shift management, and sales reporting. Within the project scope, it can serve as an alternative/replacement for Maju's cashier-recording function.

ShopeeFood remains an external channel. ShopeeFood orders are entered manually by the cashier; there is no automatic API integration.

---

## Features

### Customer (`pelanggan`)
- Login, self-registration, and password recovery.
- View business profile, location, categories, menu items, photos, prices, and availability.
- Select menu items and quantities.
- View order summary and order history.
- Save an order and open WhatsApp with its details prefilled.

### Cashier (`kasir`)
- Manage cashier shifts.
- Record Outlet, WhatsApp, and ShopeeFood transactions.
- Automatically calculate transaction totals.
- View order history and update order status.
- View and download daily sales reports.

### Owner (`owner`)
- Access owner dashboard and business overview.
- Manage menus, prices, photos, and availability.
- Manage raw-material records and purchase batches.
- Record stock receipts, usage, and adjustments.
- Monitor minimum-stock and expiry indicators.
- View and download daily sales reports.

The `produksi` role is reserved in the database for possible future development but has no application access in this version.

### Version Limitations
- No payment gateway.
- No automatic ShopeeFood integration.
- No WhatsApp Business API; the system cannot confirm that a WhatsApp message was sent.
- Raw-material stock is not automatically deducted based on sales/recipes.
- No expense recording or profit/loss reports yet.
- Hosting and domain decisions are outside the current project scope.

---

## Technology Stack

| Layer | Technology |
| :--- | :--- |
| **Backend** | Go (`net/http` `ServeMux`, `html/template`, `embed.FS`) |
| **Database** | PostgreSQL 17, `github.com/jackc/pgx/v5` (`pgxpool`) |
| **Frontend** | Bootstrap 5.3, custom CSS ([DESIGN.md]), Phosphor Bold icons, Vanilla JS |
| **Containers** | Docker & Docker Compose (`dockerfile`, `compose.yaml`) |

---

## 📁 Directory Structure

```text
umkm-nara-kitchen/
├── main.go
├── go.mod
├── go.sum
├── dockerfile
├── compose.yaml
├── .env.example
├── cmd/
│   └── seedusers/          # User seeding utility
├── internal/
│   ├── auth/               # Authentication handler, repository, and service
│   ├── db/                 # PostgreSQL connection pool
│   ├── middleware/         # Auth and role-based access middleware
│   ├── owner/              # Owner dashboard & management handlers
│   ├── shift/              # Cashier shift management
│   └── view/               # HTML template renderer
├── migrations/
│   ├── 001_init_schema.sql
│   ├── 002_seed_data.sql
│   ├── 003_shift_kasir.sql
│   ├── 004_kasir_admin.sql
│   ├── 005_owner_stok.sql
│   └── 006_admin_kasir_profile.sql
├── static/
│   ├── assets/             # Logos, icons, menu images, QRIS dummy
│   ├── css/                # Custom stylesheets (style.css)
│   ├── js/                 # Client-side scripts (screens.js)
│   └── vendor/             # Local Bootstrap 5.3 CSS & JS
└── templates/
    ├── auth/               # Landing, login, register, OTP, forgot password
    ├── component/          # Shared layout, header, sidebar, footer
    ├── kasir/              # Cashier POS, transactions, confirmation, history
    ├── laporan/            # Daily sales reports
    ├── menu/               # Menu & ingredients management
    ├── owner/              # Owner dashboard
    ├── pembeli/            # Customer ordering, order detail, history
    ├── pesanan/            # Order list, detail, form
    ├── shift/              # Shift management views
    └── stok/               # Stock list, detail, usage, form
```

---

## Configuration

Copy `.env.example` to `.env`, then configure:

```env
DB_DSN=postgres://user:password@localhost:5432/nara_kitchen?sslmode=disable
PORT=8000
WA_NUMBER=62xxxxxxxxxxx
APP_ENV=development
```

`WA_NUMBER` must use international format without `+`, spaces, or punctuation. Use Nara's Kitchen's official WhatsApp number only after confirming it with the business. Do not commit production secrets or passwords to the repository.

---

## Running Locally

The exact commands depend on the committed `compose.yaml` and available migrations. General workflow:

1. Create and configure `.env`.
2. Start the database and application using Docker Compose:
   ```bash
   docker compose up --build
   ```
3. Open `http://localhost:8080` (or the port configured in `.env`).

To run the Go binary directly after PostgreSQL is running and migrations have been applied:
```bash
go run .
```

> Do not use Live Server to run this application because pages are rendered by the Go server.

---

## Database

The database uses PostgreSQL 17 and contains 12 core tables:
`users`, `sessions`, `kategori_menu`, `menu`, `saluran_pemesanan`, `pesanan`, `detail_pesanan`, `bahan_baku`, `batch_bahan`, `stok_masuk_keluar`, `resep`, and `pengeluaran`.

See [DATABASE.md](DATABASE.md) for column definitions, constraints, relationships, ERD, seed data, and integrity rules.

---

## Project Documentation

- [PRD.md](PRD.md): Scope, actors, access control, business workflows, functional requirements, and acceptance criteria.
- [DATABASE.md](DATABASE.md): Database schema and integrity rules.
- [DESIGN.md](DESIGN.md): Shared visual design and responsive layout rules.
- [WEBSITE-GUIDELINES.md](WEBSITE-GUIDELINES.md): Interface copy, validation, and implementation quality rules.

If documents conflict, business requirements and workflows follow `PRD.md`; table structures and constraints follow `DATABASE.md`. Design documents must not override the business rules or access control defined in `PRD.md`.

---

## Development Team

Management Information Systems course project, Informatics Engineering, Universitas Negeri Semarang.
- Nisa Azza Salamah
- Adinda Anisa Rizkyani Santoso
- Nadya Kamiila Rahmadiansyah
- Muhammad Gibran Ali Hasballah
