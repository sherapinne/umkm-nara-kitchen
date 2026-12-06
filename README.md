# 🍽️ Sistem Informasi Manajemen - Nara's Kitchen (POS & Ordering System)

A web-based Management Information System (MIS) prototype for Nara's Kitchen, an MSME. The application supports the business profile, customer ordering through WhatsApp, cashier transactions (POS), order history, daily sales reports, and manual raw-material inventory recording.

---

System Overview
The initial analysis report proposed a business-information and self-service ordering website that would complement Maju and ShopeeFood. During the design phase, the project scope was expanded into an integrated MIS prototype that also includes POS and sales reporting. Within the project scope, it can serve as an alternative/replacement for Maju's cashier-recording function.

ShopeeFood remains an external channel. ShopeeFood orders are entered manually by the cashier; there is no automatic API integration.
Features

## Customer

- Login and self-registration.
- View business profile, location, categories, menu items, photos, prices, and availability.
- Select menu items and quantities.
- View order summary.
- Save an order and open WhatsApp with its details prefilled.

## Cashier

- Record Outlet, WhatsApp, and ShopeeFood transactions.
- Automatically calculate transaction totals.
- View order history and update order status.
- View and download daily sales reports.

## Owner

- Manage menus, prices, photos, and availability.
- Manage raw-material records and purchase batches.
- Record stock receipts, usage, and adjustments.
- Monitor minimum-stock and expiry indicators.
- View and download daily sales reports.

The produksi role is reserved in the database for possible future development but has no application access in this version.

## Version Limitations

- No payment gateway.
- No automatic ShopeeFood integration.
- No WhatsApp Business API; the system cannot confirm that a WhatsApp message was sent.
- Raw-material stock is not automatically deducted based on sales/recipes.
- No expense recording or profit/loss reports yet.
- Hosting and domain decisions are outside the current project scope.

# Technology Stack

## Layer	Technology

- Backend	Go (`net/http` `ServeMux`, `html/template`, `embed.FS`)
- Database	PostgreSQL 17 `github.com/jackc/pgx/v5` (`pgxpool`)
- Frontend: Bootstrap 5.3, custom CSS (`DESIGN.MD`), Phosphor Bold icons, plain Vanilla JS
- Containers: Docker and Docker Compose (`Dockerfile`, `compose.yaml`)

---

📁 Directory Structure
sistem-nara-kitchen/
├── main.go
├── go.mod
├── go.sum
├── Dockerfile
├── compose.yaml
├── .env.example
├── internal/
│   ├── db/
│   ├── middleware/
│   ├── view/
│   ├── auth/
│   ├── menu/
│   ├── pesanan/
│   ├── kasir/
│   ├── stok/
│   └── laporan/
├── templates/
├── static/
│   ├── css/
│   ├── js/
│   ├── view/
│   ├── auth/
└── migrations/
    ├── 001_init_schema.sql
    └── 002_seed_data.sql

---

## Configuration
Copy .env.example to .env, then configure:
DB_DSN=postgres://user:password@localhost:5432/nara_kitchen?sslmode=disable
PORT=8000
WA_NUMBER=62xxxxxxxxxxx
APP_ENV=development

WA_NUMBER must use international format without +, spaces, or punctuation. Use Nara's Kitchen's official WhatsApp number only after confirming it with the business. Do not commit production secrets or passwords to the repository.

# Running Locally

The exact commands depend on the committed compose.yaml and available migrations. General workflow:
1. Create and configure .env.

2. Start the database and application using Docker Compose:
docker compose up --build

3. Open http://localhost:8080 (or the port configured in .env).
To run the Go binary directly after PostgreSQL is running and migrations have been applied:
go run .
Do not use Live Server to run this application because pages are rendered by the Go server.

## Database

The database uses PostgreSQL 17 and contains 12 tables:
users, sessions, kategori_menu, menu, saluran_pemesanan, pesanan, detail_pesanan, bahan_baku, batch_bahan, stok_masuk_keluar, resep, and pengeluaran.

See [DATABASE.MD](DATABASE.MD) for column definitions, constraints, relationships, ERD, seed data, and integrity rules.

## Project documentation

- [PRD.MD](PRD.MD): scope, actors, access control, business workflows, functional requirements, and acceptance criteria.
- [DATABASE.MD](DATABASE.MD): database schema and integrity rules.
- [DESIGN.MD](DESIGN.MD): shared visual design and responsive layout rules.
- [WEBSITE-GUIDELINES.md](WEBSITE-GUIDELINES.md): interface copy, validation, and implementation quality rules.

If documents conflict, business requirements and workflows follow the PRD; table structures and constraints follow DATABASE.md. Design documents must not override the business rules or access control defined in the PRD.

## Development Team

Management Information Systems course project, Informatics Engineering, Universitas Negeri Semarang.
- Nisa Azza Salamah
- Adinda Anisa Rizkyani Santoso
- Nadya Kamiila Rahmadiansyah
- Muhammad Gibran Ali Hasballah