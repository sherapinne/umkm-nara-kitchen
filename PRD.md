# Sistem Nara's Kitchen PRD

Sistem Nara's Kitchen is a single-binary web application for customer self-ordering with WhatsApp handoff, in-store cashier transactions, menu management, order history, daily sales reporting, and raw-material stock control. It replaces the paid cashier app **Maju** with a subscription-free prototype. ShopeeFood remains an order channel and its orders are recorded manually.

## Strict project specifications

All implementation, UI templates, interface copy, and database migrations MUST follow these project documents:
- [DESIGN.MD] — Shared layout, visual system, responsive behavior, and component rules.
- [WEBSITE-GUIDELINES.md] — Interface copy, validation, working controls, demo-data transparency, and code hygiene.
- [DATABASE.MD] — Authoritative PostgreSQL schema, constraints, relationships, and integrity rules.
If a technical detail conflicts between documents, this PRD defines business behavior and access control; DATABASE.MD defines schema and data integrity; DESIGN.MD defines visual presentation; WEBSITE-GUIDELINES.md defines interface copy and quality standards.

## Background

Nara's Kitchen is an MSME in the culinary sector, specializing in rice bowls. According to the analysis report, the business has used Maju to record transactions and generate sales reports, and ShopeeFood as one of its online ordering channels. Raw-material inventory is planned based on estimated daily needs, with additional purchases made when stock is insufficient.

The system aims to:
1. provide a business-owned channel for business information and menu presentation;
2. make it easier for customers to prepare orders and forward them to WhatsApp;
3. provide a single system for recording in-store transactions;
4. reduce the risk of duplicate transaction records;
5. provide order history and daily sales reports; and
6. help the owner monitor raw-material inventory through manual recording of stock receipts, usage, and adjustments.

## Scope

3.1 Included in This Version
- Login and logout for customers and internal users.
- Self-service registration for customers only.
- Business profile, location, menu categories, menu list, photos, prices, and availability.
- Customer cart and order summary.
- Saving web orders and opening WhatsApp with a prefilled order message.
- Recording transactions from the Outlet, WhatsApp, and ShopeeFood channels by the cashier.
- Order history and status updates according to the defined workflow.
- Menu management by the Owner.
- Raw-material management, purchase batches, and manual stock movements by the Owner.
- Low-stock and expiry indicators.
- Daily sales reports and CSV downloads.

3.2 Excluded from This Version
- ShopeeFood API integration or automatic synchronization.
- Online payments/payment gateway.
- Delivery tracking.
- WhatsApp Business API integration or confirmation that a WhatsApp message was actually sent.
- Automatic raw-material deduction based on recipes or sales.
- Expense recording and profit/loss reports.
- Application account or dashboard for production staff.
- Permanent deletion of orders, menu items, or raw materials.
- Hosting and domain costs (not yet determined).
The resep and pengeluaran tables are reserved for future development and are not operational features in this version.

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
| Rendering | `html/template` + `embed.FS` | Server-rendered pages HTML |
| Database | PostgreSQL 17 | ACID transactions and row locks |
| Driver | `github.com/jackc/pgx/v5` (`pgxpool`) | Pooling Database connections and transaction control |
| Passwords | `golang.org/x/crypto/bcrypt` | Hashing and verification |
| CSS | Bootstrap 5.3 + `style.css` | Layout and components |
| Client scripting | Vanilla JavaScript | Cart, totals, form interactions |
| WhatsApp | `https://wa.me/<number>?text=...` | Prefilled order message, no paid API |
| Export | `encoding/csv` | Report download |
| Configuration | `.env` | `DB_DSN`, `PORT`, `WA_NUMBER`, `APP_ENV` |
| Containers | Docker Compose | Local app and database environment |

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
- Inventory changes use row-level locking to prevent race conditions.
- Prices and totals are recalculated by the server.
- The database is backed up periodically.
- The application does not require a subscription fee, but hosting and domain services may still incur costs.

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
├── static/
│   ├── css/
│   ├── js/
│   └── vendor/
│ 
├── migrations/
│   ├── 001_init_schema.sql
│   └── 002_seed_data.sql
│ 
├── internal/
│   ├── db/
│   │   └── postgres.go
│   │
│   ├── middleware/
│   │   └── auth.go
│   ├── view/
│   │   └── renderer.go
│   │
│   ├── auth/
│   │   ├── handler.go
│   │   ├── service.go
│   │   └── repository.go
│   │
│   ├── menu/
│   ├── pesanan/        # Customer cart, WhatsApp handoff, history
│   ├── kasir/
│   ├── stok/
│   └── laporan/
│ 
templates/
├── component/
│   ├── header.html
│   ├── sidebar.html
│   └── footer.html
│
├── layout.html
├── home.html
├── profil.html
│
├── auth/
│   ├── landing.html
│   ├── login.html
│   ├── register.html
│   ├── lupa_password.html
│   └── verifikasi_otp.html
│
├── menu/
│   ├── list.html
│   ├── detail.html
│   └── form.html
│
├── stok/
│   ├── list.html
│   ├── detail.html
│   ├── form.html
│   └── pemakaian.html
│
├── kasir/
│   ├── transaksi.html
│   ├── konfirmasi.html
│   └── riwayat.html
│
├── pesanan/
│   ├── list.html
│   ├── detail.html
│   └── form.html
│
├── laporan/
│   └── index.html
│
├── assets/
├── .agents/
└── docs/
```

## Team module ownership (proposed)

| Team member | Module | Packages |
| :--- | :--- | :--- |
| Nisa Azza Salamah | Authentication, roles, project setup | `db`, `middleware`, `view`, `auth` |
| Adinda Anisa Rizkyani Santoso | Menu and customer ordering | `menu`, `pesanan` |
| Nadya Kamiila Rahmadiansyah | Cashier and order history | `kasir`, `pesanan` |
| Muhammad Gibran Ali Hasballah | Raw-material stock and reports | `stok`, `laporan` |

## Documentation maintenance

When a feature, role permission, status, workflow, or database field changes, update the relevant authoritative document in the same change. Do not leave conflicting rules in separate files. Keep user-facing labels consistent with the terminology in this PRD and WEBSITE-GUIDELINES.md.
