# Sistem Nara's Kitchen PRD

Sistem Nara's Kitchen is a single-binary web application for customer self-ordering with WhatsApp handoff, in-store cashier transactions, menu management, order history, daily sales reporting, and raw-material stock control. It replaces the paid cashier app **Maju** with a subscription-free prototype. ShopeeFood remains an order channel and its orders are recorded manually.

## Strict project specifications

All implementation, UI, interface copy, and database migrations MUST follow this document, **[DESIGN.md](DESIGN.md)** (visual style and layout), **[WEBSITE-GUIDELINES.md](WEBSITE-GUIDELINES.md)** (copy, formats, behaviour), and **[DATABASE.md](DATABASE.md)**, the authoritative PostgreSQL 17 schema (12 tables, constraints, indexes, ERD, and cardinality). Where a detail conflicts with the design-stage report, these documents take precedence.

## Background

- Sales are currently recorded in Maju, which provides daily and per-menu sales recaps.
- A new cashier has previously recorded the same order more than once.
- Online sales rely on third-party platforms such as ShopeeFood.
- Raw materials are bought based on the estimated daily portions, with extra purchases when stock runs short.

## Roles and access rules

Roles are stored in `users.role`: `pelanggan`, `kasir`, `owner`, and `produksi`. The `produksi` role is reserved and has no application access in this release.

Every route except `/login` and `/register` requires an authenticated session. Static assets needed by those two pages are public. Role checks run in server-side middleware and return HTTP 403 (`Akses ditolak`).

- The first screen asks the visitor to choose **Pembeli** or **Admin**. This choice only changes the form shown; the stored role decides access.
- Sign-in uses username and password. Incorrect credentials show `Username atau password salah`.
- Only `pelanggan` can self-register (username, email, phone number, password). Internal accounts are created by the developer.
- The browser holds an opaque session token in an `HttpOnly` cookie; the database stores only its hash.
- `POST /logout` ends the session. A GET request never signs a user out.

| Feature | Pelanggan | Kasir | Owner |
| :--- | :--- | :--- | :--- |
| Login and logout | Yes | Yes | Yes |
| Self-registration | Yes | No | No |
| View business profile and menu | Yes | Yes | Yes |
| Cart, order summary, send order via WhatsApp | Yes | No | No |
| Record in-store transaction | No | Yes | No |
| View order history and update order status | No | Yes | Yes |
| View and download daily sales report | No | Yes | Yes |
| Add and edit menu, price, photo, availability | No | No | Yes |
| Manage raw materials and record stock movements | No | No | Yes |
| View low-stock and expiry indicators | No | No | Yes |
| Hard delete an order | No | No | No |

## Tech stack

The team has confirmed this stack.

| Layer | Technology | Purpose |
| :--- | :--- | :--- |
| Language and runtime | Go | Single-binary backend |
| HTTP router | `net/http` (`ServeMux`) | Routing, auth, and role middleware |
| Rendering | `html/template` + `embed.FS` | Server-rendered pages |
| Database | PostgreSQL 17 | ACID transactions and row locks |
| Driver | `github.com/jackc/pgx/v5` (`pgxpool`) | Pooling and transaction control |
| Passwords | `golang.org/x/crypto/bcrypt` | Hashing and verification |
| CSS | Bootstrap 5.3 + `custom.css` | Layout and components |
| Client scripting | Vanilla JavaScript | Cart, totals, form interactions |
| WhatsApp | `https://wa.me/<number>?text=...` | Prefilled order message, no paid API |
| Export | `encoding/csv` | Report download |
| Configuration | `.env` | `DB_DSN`, `PORT`, `WA_NUMBER`, `APP_ENV` |
| Containers | Docker Compose | Local app and database |

## Core business workflows

All money values are whole rupiah. All dates and daily reports use the `Asia/Jakarta` timezone.

### Customer online order

1. The customer signs in and sees the business profile, location (Gg. Cemp. Sari, Sekaran, Gunung Pati, Semarang), menu categories, and available menu items.
2. The customer adds items and adjusts quantities in the cart.
3. On **Ringkasan pesanan**, the customer enters name, phone number (prefilled from the account), pickup method (`Ambil di outlet` or `Diantar`), delivery address when delivered, and an optional note.
4. **Kirim pesanan lewat WhatsApp** saves the order as `MENUNGGU_KONFIRMASI` with channel `WhatsApp`.
5. A confirmation page previews the message. **Buka WhatsApp** opens the prefilled chat, and the customer presses send.
6. Staff confirm through WhatsApp, then set the order to `DIPROSES` or `DIBATALKAN`.
7. After handover and payment, staff record the payment method and set the order to `SELESAI`.

The server calculates prices and totals; values sent by the browser are never trusted. The system cannot detect whether the WhatsApp message was actually sent, so the owner's notification is the incoming WhatsApp message itself.

**Ubah pesanan** on the confirmation page updates the same unconfirmed order and does not create a second one.

### In-store cashier transaction

1. The cashier picks the source (`Outlet`, `WhatsApp`, or `ShopeeFood`).
2. The cashier selects menu items and quantities; the total updates automatically.
3. The cashier picks a payment method and presses **Konfirmasi Transaksi**.
4. The order and its lines are saved in one database transaction with status `DIPROSES` and payment `LUNAS`.

An order that already exists from the website is updated from order history. It MUST NOT be entered again in the cashier screen.

**Duplicate protection:** each cart carries a unique `idempotency_key`. Double clicks, refreshes, and network retries return the existing order. The confirm button is disabled while saving.

### Order status

| From | Allowed next status |
| :--- | :--- |
| `MENUNGGU_KONFIRMASI` | `DIPROSES`, `DIBATALKAN` |
| `DIPROSES` | `SELESAI`, `DIBATALKAN` |
| `SELESAI` | None |
| `DIBATALKAN` | None |

An order can become `SELESAI` only when payment is `LUNAS`. Cancelled orders stay in history with a reason.

### Menu management

The owner adds and edits name, category, description, price, photo, and availability. Unavailable items cannot be ordered. Menu items are never hard deleted. Price changes do not alter past orders because each line stores `harga_satuan`.

### Daily sales report

The report counts orders that are `LUNAS` and not `DIBATALKAN`, grouped by order date. It shows total sales, order count, best-selling menu, orders per channel, portions per menu, sales per payment method, and the transaction list. The user can change the date and download CSV.

### Raw-material stock

- The owner creates raw materials with a unit and minimum stock.
- Each purchase creates a batch with received date, optional expiry date, and quantity.
- Usage and corrections are recorded manually against a batch, with a ledger entry.
- Stock never becomes negative.
- A material is `HABIS` at zero, `MENIPIS` when stock is at or below the minimum, otherwise `TERSEDIA`.
- A batch with remaining stock is marked **Kedaluwarsa** after its expiry date, or **Hampir kedaluwarsa** within 3 days of it.
- Sales do **not** deduct raw materials automatically in this release.

## Functional requirements

| Code | Actor | Requirement | Priority |
| :--- | :--- | :--- | :---: |
| KF-01 | All | Login | P0 |
| KF-02 | Pelanggan | View business profile, menu, and prices | P0 |
| KF-03 | Pelanggan | Select menu and quantity | P0 |
| KF-04 | Pelanggan | Order summary with automatic total | P0 |
| KF-05 | Pelanggan | Forward order details to WhatsApp | P0 |
| KF-06 | Kasir | Select menu and quantity for in-store orders | P0 |
| KF-07 | Kasir | Automatic purchase total | P0 |
| KF-08 | Kasir | Record transaction on confirmation | P0 |
| KF-09 | Owner | Receive web order notification on WhatsApp | P0 |
| KF-10 | Owner | Manage menu and prices | P0 |
| KF-11 | Owner, Kasir | Daily sales report | P0 |
| KF-12 | Owner | Add, edit, and deactivate raw materials | P1 |
| KF-13 | Owner | Record stock additions | P1 |
| KF-14 | Owner | View available stock | P1 |
| KF-15 | Owner | Minimum-stock warning | P1 |

## User interface

| Page | Layout | Main content |
| :--- | :--- | :--- |
| Role choice, Sign In, Sign Up | Split panel | Brand panel and form |
| Customer home | Mobile first | Profile, location, categories, menu, cart bar |
| Ringkasan pesanan | Mobile first | Items, customer data, pickup, note, total |
| Konfirmasi WhatsApp | Mobile first | Message preview, Buka WhatsApp, Ubah pesanan |
| Kasir | Desktop with sidebar | Menu grid and current order panel |
| Riwayat Pesanan | Desktop with sidebar | Status filter, order table, actions |
| Laporan Harian | Desktop with sidebar | Summary cards, charts, transactions |
| Kelola Menu | Desktop with sidebar | Menu table and edit form |
| Stok Bahan | Desktop with sidebar | Summary cards, search, batch table |

Visual style, page contents, and deviations from the mockups are defined in [DESIGN.md](DESIGN.md).

## Acceptance scenarios

| Scenario | Expected result |
| :--- | :--- |
| Order 2 Ayam Geprek (Rp12.000) and 1 Ayam Karaage (Rp15.000). | Summary, saved order, and WhatsApp message all show Rp39.000. |
| The cashier presses confirm twice for one cart. | Exactly one order is saved. |
| The owner changes a price after an order was saved. | The old order keeps its original price. |
| A web order is still waiting for confirmation. | It appears in history but not in sales totals. |
| A paid order is cancelled. | It leaves sales totals and stays in history. Any refund is handled outside the system. |
| A stock usage exceeds the batch remainder. | The movement is rejected and stock is unchanged. |
| A customer opens `/kasir`. | HTTP 403 `Akses ditolak`. |

## Non-functional requirements

- Passwords are hashed; permissions are checked on the server.
- Customer pages are usable on a phone; internal pages target desktop.
- Multi-table writes are atomic.
- The database is backed up regularly.
- No application subscription fee. Hosting and domain costs are still to be decided.

## Out of scope

Online payment gateway, automatic ShopeeFood integration, delivery tracking, Google or phone-number sign-in, automatic recipe-based stock deduction, expense entry, and profit reports. Tables `resep` and `pengeluaran` are prepared in the schema for a later phase.

## Project directory structure

```text
sistem-nara-kitchen/
├── main.go
├── go.mod / go.sum
├── Dockerfile
├── compose.yaml
├── .env.example
├── internal/
│   ├── db/
│   ├── middleware/
│   ├── view/
│   ├── auth/
│   ├── menu/
│   ├── pesanan/        # Customer cart, WhatsApp handoff, history
│   ├── kasir/
│   ├── stok/
│   └── laporan/
├── templates/
├── static/
└── migrations/
    ├── 001_init_schema.sql
    └── 002_seed_data.sql
```

## Team module ownership (proposed)

| Team member | Module | Packages |
| :--- | :--- | :--- |
| Nisa Azza Salamah | Authentication, roles, project setup | `db`, `middleware`, `view`, `auth` |
| Adinda Anisa Rizkyani Santoso | Menu and customer ordering | `menu`, `pesanan` |
| Nadya Kamiila Rahmadiansyah | Cashier and order history | `kasir`, `pesanan` |
| Muhammad Gibran Ali Hasballah | Raw-material stock and reports | `stok`, `laporan` |

## Decisions to confirm

| Topic | Decision used here |
| :--- | :--- |
| The report both keeps and replaces Maju | Replace Maju |
| Raw-material manager is listed as Kasir and as Pemilik | Owner |
| Customer login is absent from the flowchart | Login required |
| Payment methods are not listed | `TUNAI`, `QRIS`, `TRANSFER`, `SHOPEEFOOD` |
| Expiry dates appear only in the mockup | Added table `batch_bahan` |
| Near-expiry window is not defined | 3 days |
| KF-12 and the menu mockup allow deletion | Deactivate raw materials; mark menu items unavailable |
| The order summary mockup has no phone or address field | Add both; address only for delivery |
