# Sistem Nara's Kitchen Database Specification

This is the authoritative database specification for Nara's Kitchen Management Information System, referenced as a strict rule by [PRD.MD](PRD.MD). It defines the PostgreSQL schema, constraints, relationships, and data-integrity rules used by SQL migrations.

Feature scope, user roles, and business workflows are defined in [PRD.MD](PRD.MD).

Configuration and Principles
- DBMS: PostgreSQL 17
- Driver: github.com/jackc/pgx/v5 (pgxpool)
- Business time zone: Asia/Jakarta
- Number of tables: 12
- Currency: INT in whole Indonesian rupiah
- Material quantities: NUMERIC(12,3) in the material's unit
- Timestamps: TIMESTAMPTZ
- All foreign keys use ON DELETE RESTRICT, unless the final migration explicitly defines another policy.
- Writes involving multiple tables must run in a single database transaction.
- Historical order data and inventory ledger entries are not permanently deleted.

## Table List

No.	Table	Purpose
1	users	Customer and internal user accounts
2	sessions	Login sessions
3	kategori_menu	Menu categories
4	menu	Menu records
5	saluran_pemesanan	Transaction channels
6	pesanan	Order/transaction header
7	detail_pesanan	Items within an order
8	bahan_baku	Raw-material master data
9	batch_bahan	Material purchase/receipt batches
10	stok_masuk_keluar	Inventory movement ledger
11	resep	Planned material requirements per menu; not used for automatic deduction
12	pengeluaran	Expense data for a future phase


The ten core entities in the initial design report are retained. sessions is added for authentication, and batch_bahan is added to record receipt dates and expiry dates for each purchase batch.

## Table Definitions

## users

Column	Type	Constraint	Description
id_user	SERIAL	PK	User ID
username	VARCHAR(50)	UNIQUE, NOT NULL	Login username
email	VARCHAR(150)	UNIQUE, NULL	Required for customers by service validation
no_hp	VARCHAR(20)	NULL	Required for customers by service validation
password	VARCHAR(255)	NOT NULL	bcrypt hash
role	VARCHAR(20)	NOT NULL, CHECK	pelanggan, kasir, owner, produksi
created_at	TIMESTAMPTZ	NOT NULL DEFAULT NOW()	Creation time


The produksi role is stored for possible future development but has no application access in this version.

## sessions

Column	Type	Constraint	Description
id_session	SERIAL	PK	Session ID
id_user	INT	NOT NULL, FK → users	Session owner
token_hash	VARCHAR(64)	UNIQUE, NOT NULL	SHA-256 hash of cookie token
expires_at	TIMESTAMPTZ	NOT NULL	Session expiry
created_at	TIMESTAMPTZ	NOT NULL DEFAULT NOW()	Session creation time


Expired sessions must be rejected. Logout deletes the relevant session row. The raw token is never stored in the database.

## kategori_menu

Column	Type	Constraint	Description
id_kategori	SERIAL	PK	Category ID
nama_kategori	VARCHAR(50)	UNIQUE, NOT NULL	Category name


## menu

Column	Type	Constraint	Description
id_menu	SERIAL	PK	Menu ID
id_kategori	INT	NOT NULL, FK → kategori_menu	Category
nama_menu	VARCHAR(150)	UNIQUE, NOT NULL	Food/beverage name
deskripsi	TEXT	NULL	Description
harga	INT	NOT NULL, CHECK harga >= 0	Price in IDR
foto_menu	VARCHAR(255)	NULL	Photo path
status_menu	VARCHAR(20)	NOT NULL DEFAULT TERSEDIA, CHECK	TERSEDIA or TIDAK_TERSEDIA


Unavailable menu items cannot be ordered. Menu items are not permanently deleted; availability status is used to disable ordering.

## saluran_pemesanan

Column	Type	Constraint	Description
id_saluran	SERIAL	PK	Channel ID
nama_saluran	VARCHAR(30)	UNIQUE, NOT NULL	WhatsApp, ShopeeFood, Outlet


Seed values must match the names used by the application. The application should look up channel IDs by name rather than assuming a particular ID order.

## pesanan

Column	Type	Constraint	Description
id_pesanan	SERIAL	PK	Internal ID
nomor_pesanan	VARCHAR(30)	UNIQUE, NOT NULL	Displayed order number
idempotency_key	UUID	UNIQUE, NOT NULL	Duplicate-order protection
id_user	INT	NULL, FK → users	Customer account; NULL for cashier transactions
id_user_admin	INT	NULL, FK → users	Internal user recording/handling the order
id_saluran	INT	NOT NULL, FK → saluran_pemesanan	Source channel
tanggal_pesanan	TIMESTAMPTZ	NOT NULL DEFAULT NOW()	Order timestamp
nama_pemesan	VARCHAR(100)	NULL	Required for web orders by service validation
no_hp	VARCHAR(20)	NULL	Required for web orders by service validation
jenis_pengambilan	VARCHAR(20)	NOT NULL DEFAULT AMBIL, CHECK	AMBIL or DIANTAR
alamat_pengiriman	TEXT	NULL	Required for web delivery orders by service validation
catatan	TEXT	NULL	Order notes
subtotal	INT	NOT NULL, CHECK subtotal >= 0	Sum of order-detail subtotals
total_harga	INT	NOT NULL, CHECK total_harga >= subtotal	Equal to subtotal in this version
metode_pembayaran	VARCHAR(20)	NULL, CHECK	TUNAI, QRIS, TRANSFER, SHOPEEFOOD
status_pembayaran	VARCHAR(20)	NOT NULL DEFAULT BELUM_BAYAR, CHECK	BELUM_BAYAR or LUNAS
status_pesanan	VARCHAR(30)	NOT NULL DEFAULT MENUNGGU_KONFIRMASI, CHECK	Order workflow status
alasan_batal	TEXT	NULL	Required if order is cancelled


Additional constraints:
- status_pembayaran = 'LUNAS' requires metode_pembayaran IS NOT NULL.
- status_pesanan = 'SELESAI' requires status_pembayaran = 'LUNAS'.
- status_pesanan = 'DIBATALKAN' requires alasan_batal IS NOT NULL.
- For web orders, jenis_pengambilan = 'DIANTAR' requires an address through service validation.
- Index: (tanggal_pesanan, status_pesanan).
Cross-column validation that depends on channel type or user role must be enforced in the service layer when it cannot be safely represented by a simple CHECK constraint.

## detail_pesanan

Column	Type	Constraint	Description
id_detail	SERIAL	PK	Detail ID
id_pesanan	INT	NOT NULL, FK → pesanan	Parent order
id_menu	INT	NOT NULL, FK → menu	Menu item
jumlah	INT	NOT NULL, CHECK jumlah > 0	Quantity
harga_satuan	INT	NOT NULL, CHECK harga_satuan >= 0	Price snapshot at transaction time
subtotal	INT	NOT NULL, CHECK subtotal = jumlah * harga_satuan	Item subtotal


Unique constraint: UNIQUE (id_pesanan, id_menu). Each order has at most one row per menu item; its quantity is updated on that row.

Detail rows may only be changed while the order is MENUNGGU_KONFIRMASI, with a row lock on the parent order. Deleting a detail row in this state is the only permitted exception to transaction-data deletion restrictions.

## bahan_baku

Column	Type	Constraint	Description
id_bahan	SERIAL	PK	Material ID
nama_bahan	VARCHAR(100)	UNIQUE, NOT NULL	Material name
jumlah_stok	NUMERIC(12,3)	NOT NULL DEFAULT 0, CHECK >= 0	Total remaining quantity across all batches, including expired stock not yet removed
satuan	VARCHAR(20)	NOT NULL	For example kg, gram, liter, pcs, pack, piece
stok_minimum	NUMERIC(12,3)	NOT NULL DEFAULT 0, CHECK >= 0	Alert threshold
status_bahan	VARCHAR(20)	NOT NULL DEFAULT HABIS, CHECK	TERSEDIA, MENIPIS, HABIS
aktif	BOOLEAN	NOT NULL DEFAULT TRUE	Soft-delete flag


Status rules:
- HABIS when jumlah_stok = 0.
- MENIPIS when jumlah_stok > 0 and jumlah_stok <= stok_minimum.
- TERSEDIA when jumlah_stok > stok_minimum.
Materials that have batches or stock movements must not be permanently deleted; use aktif = FALSE.

## batch_bahan

Column	Type	Constraint	Description
id_batch	SERIAL	PK	Batch ID
id_bahan	INT	NOT NULL, FK → bahan_baku	Material
tanggal_masuk	TIMESTAMPTZ	NOT NULL DEFAULT NOW()	Receipt timestamp
tanggal_kedaluwarsa	TIMESTAMPTZ	NULL, CHECK greater than receipt date	Expiry date
jumlah_masuk	NUMERIC(12,3)	NOT NULL, CHECK > 0	Received quantity
sisa_stok	NUMERIC(12,3)	NOT NULL, CHECK >= 0	Remaining quantity


Unique constraint: UNIQUE (id_batch, id_bahan). Index: (id_bahan, tanggal_kedaluwarsa).

Expiry indicators are calculated when data is read:
- Expired after the expiry date.
- Near expiry within the three days before the expiry date.
- No indicator is shown when the expiry date is NULL.

## stok_masuk_keluar

Column	Type	Constraint	Description
id_stok	SERIAL	PK	Ledger ID
id_bahan	INT	NOT NULL, FK → bahan_baku	Material
id_batch	INT	NOT NULL	Related batch
id_user	INT	NOT NULL, FK → users	User recording movement
jenis_transaksi	VARCHAR(20)	NOT NULL, CHECK	MASUK, KELUAR, PENYESUAIAN
jumlah	NUMERIC(12,3)	NOT NULL, CHECK <> 0	Signed quantity change
tanggal_transaksi	TIMESTAMPTZ	NOT NULL DEFAULT NOW()	Movement timestamp
keterangan	TEXT	NULL	Required for PENYESUAIAN through service validation


Composite foreign key:
(id_batch, id_bahan) REFERENCES batch_bahan(id_batch, id_bahan).

Value rules:
- MASUK requires jumlah > 0.
- KELUAR requires jumlah < 0.
- PENYESUAIAN may be positive or negative.
- The ledger is append-only; corrections are recorded as new adjustment rows, not by editing history.
Every stock movement must:
1. begin a database transaction;
2. lock bahan_baku using SELECT ... FOR UPDATE;
3. lock batch_bahan using SELECT ... FOR UPDATE;
4. ensure the change does not make batch or total material stock negative;
5. update sisa_stok, jumlah_stok, and status_bahan;
6. insert the ledger row; and
7. commit.
For a new purchase batch, create the batch and its MASUK ledger row in the same transaction. Ensure the initial sisa_stok and ledger quantity are not counted twice.

## resep (Reserved for a Future Phase)

Column	Type	Constraint	Description
id_resep	SERIAL	PK	Recipe row ID
id_menu	INT	NOT NULL, FK → menu	Menu item
id_bahan	INT	NOT NULL, FK → bahan_baku	Material
jumlah_kebutuhan	NUMERIC(12,3)	NOT NULL, CHECK > 0	Required quantity per serving
satuan	VARCHAR(20)	NOT NULL	Must match the material unit


Unique constraint: UNIQUE (id_menu, id_bahan). In this version, the table is not used to automatically deduct inventory when a sale occurs.

## pengeluaran (Reserved for a Future Phase)

Column	Type	Constraint	Description
id_pengeluaran	SERIAL	PK	Expense ID
id_user	INT	NOT NULL, FK → users	User recording the expense
tanggal_pengeluaran	DATE	NOT NULL DEFAULT CURRENT_DATE	Expense date
kategori_pengeluaran	VARCHAR(50)	NOT NULL	Expense category
keterangan	TEXT	NULL	Description
jumlah_pengeluaran	INT	NOT NULL, CHECK > 0	Amount in IDR


This table is not used to generate profit/loss reports in the current version.

## Relationships and Cardinalities

Relationship	Cardinality	Description
users — sessions	1:N	One user may have multiple sessions
users — pesanan as customer	1:N, optional on order	Cashier transactions may not have a customer account
users — pesanan as admin	1:N, optional on order	An internal user handles multiple orders
users — stok_masuk_keluar	1:N	One user records many stock movements
users — pengeluaran	1:N	One user records many expenses
kategori_menu — menu	1:N	One category contains many menu items
saluran_pemesanan — pesanan	1:N	One channel is the source of many orders
pesanan — detail_pesanan	1:N	One order has one or more details (enforced by service logic)
menu — detail_pesanan	1:N	One menu item may appear in many order details
menu — resep	1:N	One menu item may require multiple materials
bahan_baku — resep	1:N	One material may be used by multiple menu items
bahan_baku — batch_bahan	1:N	One material may have multiple batches
bahan_baku — stok_masuk_keluar	1:N	One material has many stock records
batch_bahan — stok_masuk_keluar	1:N	One batch has many stock movements

## ERD Mermaid
erDiagram
    users ||--o{ sessions : authenticates
    users |o--o{ pesanan : places
    users |o--o{ pesanan : handles
    users ||--o{ stok_masuk_keluar : records
    users ||--o{ pengeluaran : records
    kategori_menu ||--o{ menu : groups
    saluran_pemesanan ||--o{ pesanan : sources
    pesanan ||--|{ detail_pesanan : contains
    menu ||--o{ detail_pesanan : ordered_as
    menu ||--o{ resep : requires
    bahan_baku ||--o{ resep : used_in
    bahan_baku ||--o{ batch_bahan : received_as
    bahan_baku ||--o{ stok_masuk_keluar : tracked_in
    batch_bahan ||--o{ stok_masuk_keluar : changed_by

Required Indexes
In addition to primary-key and unique indexes:
- pesanan (tanggal_pesanan, status_pesanan)
- batch_bahan (id_bahan, tanggal_kedaluwarsa)
Additional indexes may be added after measuring actual query performance, without changing business rules.
Seed Data
Suggested initial seed data:
Table	Data
saluran_pemesanan	WhatsApp, ShopeeFood, Outlet
kategori_menu	Rice Bowl, Add-ons, Beverages
menu	Ayam Geprek Rice Bowl (12000), Ayam Karaage Rice Bowl (15000), Ayam Katsu Rice Bowl (17000), Chicken Skin (10000)
users	One demo Owner account and one demo Cashier account with bcrypt hashes for local development only


Demo credentials are for local development only and must be changed or disabled before deployment.
Integrity Rules Enforced by the Service Layer
1. Prices and totals are always calculated server-side using the menu price at transaction time.
2. harga_satuan in order details is a snapshot and does not change when the menu price is updated.
3. One cart submission uses one idempotency_key; the same key must never create two orders.
4. Order details may only be changed while the order is MENUNGGU_KONFIRMASI.
5. Order status transitions must follow the PRD.
6. SELESAI orders must be LUNAS; DIBATALKAN orders must have a cancellation reason.
7. LUNAS payments must have a payment method.
8. Stock changes must be atomic, use row-level locking, and must not result in negative stock.
9. bahan_baku.jumlah_stok must remain consistent with the sum of remaining quantities across all batches.
10. Stock ledger entries must not be edited or deleted for corrections; use adjustment transactions.
11. Sales do not automatically deduct raw-material stock in this version.
12. Expense and recipe data are reserved for future phases and are not used by active reporting in this version.

### Cardinality summary

1. One user has many sessions, stock movements, and expenses.
2. One user can place or handle many orders; both links are optional on an order.
3. One category has many menu items.
4. One channel has many orders.
5. One order has one or more lines (enforced by the service); one menu item appears in many lines.
6. `menu` and `bahan_baku` are many-to-many through `resep`.
7. One material has many batches and movements; one batch has many movements.

## Differences from the Design Report's Initial Database Model

The initial database design in the SIM Design Report describes ten entities. This implementation schema retains those ten entities and adds:
- sessions, to manage login sessions securely; and
- batch_bahan, to record receipt batches and expiry dates.
Additional attributes such as idempotency_key, nomor_pesanan, alasan_batal, aktif, and id_batch support the operational rules described in the PRD. Therefore, the ERD in the initial design report should be updated or explicitly identified as a conceptual design preceding the implementation schema.

## Schema change policy

- Update this document whenever a migration changes a table, column, constraint, index, or relationship.
- Keep the ERD and cardinality summary synchronized with the actual schema.
- Do not silently rename enum values or status strings; update application code and PRD.MD together.
- Preserve historical transaction and stock-movement records. Use status fields or soft-deactivation where specified rather than hard deletion.
