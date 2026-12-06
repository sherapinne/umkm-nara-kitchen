# Sistem Nara's Kitchen Database Specification

This is the authoritative database specification for **Sistem Nara's Kitchen**, referenced by [PRD.md](PRD.md).

- **Engine:** PostgreSQL 17
- **Driver:** `github.com/jackc/pgx/v5` (`pgxpool`)
- **Scope:** 12 tables: the 10 entities in the design report, plus `sessions` (login sessions) and `batch_bahan` (received and expiry dates per purchase)

Columns added to report entities: `users.created_at`, `bahan_baku.aktif`, `pesanan.nomor_pesanan`, `pesanan.idempotency_key`, `pesanan.alasan_batal`, and `stok_masuk_keluar.id_batch`.

## Global integrity rules

- All foreign keys use `ON DELETE RESTRICT`.
- Money is stored as whole rupiah in `INT`.
- Raw-material quantities use `NUMERIC(12,3)` in the material's own unit.
- Timestamps use `TIMESTAMPTZ`; business dates are evaluated in `Asia/Jakarta`.
- Multi-table writes run in one transaction.

## Database structure

### 1. Users and sessions

#### `users`

| Column | Type | Constraints | Description |
| :--- | :--- | :--- | :--- |
| `id_user` | `SERIAL` | `PRIMARY KEY` | User identifier |
| `username` | `VARCHAR(50)` | `UNIQUE NOT NULL` | Login name |
| `email` | `VARCHAR(150)` | `UNIQUE NULL` | Required by the service for `pelanggan` |
| `no_hp` | `VARCHAR(20)` | `NULL` | Required by the service for `pelanggan` |
| `password` | `VARCHAR(255)` | `NOT NULL` | Bcrypt hash |
| `role` | `VARCHAR(20)` | `NOT NULL CHECK (role IN ('pelanggan','kasir','owner','produksi'))` | Access role |
| `created_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Creation time |

#### `sessions`

| Column | Type | Constraints | Description |
| :--- | :--- | :--- | :--- |
| `id_session` | `SERIAL` | `PRIMARY KEY` | Session identifier |
| `id_user` | `INT` | `NOT NULL REFERENCES users(id_user)` | Signed-in user |
| `token_hash` | `VARCHAR(64)` | `UNIQUE NOT NULL` | SHA-256 of the cookie token |
| `expires_at` | `TIMESTAMPTZ` | `NOT NULL` | Expiry time |
| `created_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Start time |

Expired sessions are rejected. Logout deletes the session row.

### 2. Menu

#### `kategori_menu`

| Column | Type | Constraints | Description |
| :--- | :--- | :--- | :--- |
| `id_kategori` | `SERIAL` | `PRIMARY KEY` | Category identifier |
| `nama_kategori` | `VARCHAR(50)` | `UNIQUE NOT NULL` | Category name |

#### `menu`

| Column | Type | Constraints | Description |
| :--- | :--- | :--- | :--- |
| `id_menu` | `SERIAL` | `PRIMARY KEY` | Menu identifier |
| `id_kategori` | `INT` | `NOT NULL REFERENCES kategori_menu(id_kategori)` | Category |
| `nama_menu` | `VARCHAR(150)` | `UNIQUE NOT NULL` | Food or drink name |
| `deskripsi` | `TEXT` | `NULL` | Description |
| `harga` | `INT` | `NOT NULL CHECK (harga >= 0)` | Selling price |
| `foto_menu` | `VARCHAR(255)` | `NULL` | Image path |
| `status_menu` | `VARCHAR(20)` | `NOT NULL DEFAULT 'TERSEDIA' CHECK (status_menu IN ('TERSEDIA','TIDAK_TERSEDIA'))` | Availability |

### 3. Orders

#### `saluran_pemesanan`

| Column | Type | Constraints | Description |
| :--- | :--- | :--- | :--- |
| `id_saluran` | `SERIAL` | `PRIMARY KEY` | Channel identifier |
| `nama_saluran` | `VARCHAR(30)` | `UNIQUE NOT NULL` | `WhatsApp`, `ShopeeFood`, `Outlet` |

#### `pesanan`

| Column | Type | Constraints | Description |
| :--- | :--- | :--- | :--- |
| `id_pesanan` | `SERIAL` | `PRIMARY KEY` | Order identifier |
| `nomor_pesanan` | `VARCHAR(30)` | `UNIQUE NOT NULL` | Format `YYYYMMDD-NNN`, daily sequence in `Asia/Jakarta` |
| `idempotency_key` | `UUID` | `UNIQUE NOT NULL` | Prevents duplicate submission |
| `id_user` | `INT` | `NULL REFERENCES users(id_user)` | Customer account; empty for cashier entries |
| `id_user_admin` | `INT` | `NULL REFERENCES users(id_user)` | Internal user who recorded or last handled it |
| `id_saluran` | `INT` | `NOT NULL REFERENCES saluran_pemesanan(id_saluran)` | Order source |
| `tanggal_pesanan` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Order time |
| `nama_pemesan` | `VARCHAR(100)` | `NULL` | Required for web orders |
| `no_hp` | `VARCHAR(20)` | `NULL` | Required for web orders |
| `jenis_pengambilan` | `VARCHAR(20)` | `NOT NULL DEFAULT 'AMBIL' CHECK (jenis_pengambilan IN ('AMBIL','DIANTAR'))` | Pickup or delivery |
| `alamat_pengiriman` | `TEXT` | `NULL` | Required for web orders with `DIANTAR` |
| `catatan` | `TEXT` | `NULL` | Order note |
| `subtotal` | `INT` | `NOT NULL CHECK (subtotal >= 0)` | Sum of line subtotals |
| `total_harga` | `INT` | `NOT NULL CHECK (total_harga >= subtotal)` | Equals `subtotal` in this release |
| `metode_pembayaran` | `VARCHAR(20)` | `NULL CHECK (metode_pembayaran IN ('TUNAI','QRIS','TRANSFER','SHOPEEFOOD'))` | Set when paid |
| `status_pembayaran` | `VARCHAR(20)` | `NOT NULL DEFAULT 'BELUM_BAYAR' CHECK (status_pembayaran IN ('BELUM_BAYAR','LUNAS'))` | Payment state |
| `status_pesanan` | `VARCHAR(30)` | `NOT NULL DEFAULT 'MENUNGGU_KONFIRMASI' CHECK (status_pesanan IN ('MENUNGGU_KONFIRMASI','DIPROSES','SELESAI','DIBATALKAN'))` | Processing state |
| `alasan_batal` | `TEXT` | `NULL` | Required when cancelled |

Table checks:

- `CHECK (status_pembayaran <> 'LUNAS' OR metode_pembayaran IS NOT NULL)`
- `CHECK (status_pesanan <> 'SELESAI' OR status_pembayaran = 'LUNAS')`
- `CHECK (status_pesanan <> 'DIBATALKAN' OR alasan_batal IS NOT NULL)`

Index: `(tanggal_pesanan, status_pesanan)`.

#### `detail_pesanan`

| Column | Type | Constraints | Description |
| :--- | :--- | :--- | :--- |
| `id_detail` | `SERIAL` | `PRIMARY KEY` | Line identifier |
| `id_pesanan` | `INT` | `NOT NULL REFERENCES pesanan(id_pesanan)` | Parent order |
| `id_menu` | `INT` | `NOT NULL REFERENCES menu(id_menu)` | Menu item |
| `jumlah` | `INT` | `NOT NULL CHECK (jumlah BETWEEN 1 AND 99)` | Quantity |
| `harga_satuan` | `INT` | `NOT NULL CHECK (harga_satuan >= 0)` | Price snapshot |
| `subtotal` | `INT` | `NOT NULL CHECK (subtotal = jumlah * harga_satuan)` | Line total |

Unique constraint: `UNIQUE (id_pesanan, id_menu)`.

Lines may be replaced only while the order is `MENUNGGU_KONFIRMASI`, with the order row locked. This is the one case where line rows are deleted.

### 4. Raw materials and stock

#### `bahan_baku`

| Column | Type | Constraints | Description |
| :--- | :--- | :--- | :--- |
| `id_bahan` | `SERIAL` | `PRIMARY KEY` | Material identifier |
| `nama_bahan` | `VARCHAR(100)` | `UNIQUE NOT NULL` | Material name |
| `jumlah_stok` | `NUMERIC(12,3)` | `NOT NULL DEFAULT 0 CHECK (jumlah_stok >= 0)` | Total remaining across batches, including expired stock not yet removed |
| `satuan` | `VARCHAR(20)` | `NOT NULL` | `kg`, `gram`, `liter`, `pcs`, `pack`, `potong` |
| `stok_minimum` | `NUMERIC(12,3)` | `NOT NULL DEFAULT 0 CHECK (stok_minimum >= 0)` | Warning threshold |
| `status_bahan` | `VARCHAR(20)` | `NOT NULL DEFAULT 'HABIS' CHECK (status_bahan IN ('TERSEDIA','MENIPIS','HABIS'))` | Updated with stock |
| `aktif` | `BOOLEAN` | `NOT NULL DEFAULT TRUE` | Soft delete flag |

#### `batch_bahan`

| Column | Type | Constraints | Description |
| :--- | :--- | :--- | :--- |
| `id_batch` | `SERIAL` | `PRIMARY KEY` | Batch identifier |
| `id_bahan` | `INT` | `NOT NULL REFERENCES bahan_baku(id_bahan)` | Material |
| `tanggal_masuk` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Received time |
| `tanggal_kedaluwarsa` | `TIMESTAMPTZ` | `NULL CHECK (tanggal_kedaluwarsa > tanggal_masuk)` | Expiry time |
| `jumlah_masuk` | `NUMERIC(12,3)` | `NOT NULL CHECK (jumlah_masuk > 0)` | Received quantity |
| `sisa_stok` | `NUMERIC(12,3)` | `NOT NULL CHECK (sisa_stok >= 0)` | Remaining quantity |

Unique constraint: `UNIQUE (id_batch, id_bahan)`. Index: `(id_bahan, tanggal_kedaluwarsa)`.

The expiry indicator is calculated when read and is not stored. Used quantity is the sum of `KELUAR` movements.

#### `stok_masuk_keluar`

| Column | Type | Constraints | Description |
| :--- | :--- | :--- | :--- |
| `id_stok` | `SERIAL` | `PRIMARY KEY` | Ledger identifier |
| `id_bahan` | `INT` | `NOT NULL REFERENCES bahan_baku(id_bahan)` | Material |
| `id_batch` | `INT` | `NOT NULL` | Affected batch |
| `id_user` | `INT` | `NOT NULL REFERENCES users(id_user)` | Recorder |
| `jenis_transaksi` | `VARCHAR(20)` | `NOT NULL CHECK (jenis_transaksi IN ('MASUK','KELUAR','PENYESUAIAN'))` | Movement type |
| `jumlah` | `NUMERIC(12,3)` | `NOT NULL CHECK (jumlah <> 0)` | Signed change |
| `tanggal_transaksi` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Record time |
| `keterangan` | `TEXT` | `NULL` | Required by the service for `PENYESUAIAN` |

Foreign key: `(id_batch, id_bahan) REFERENCES batch_bahan(id_batch, id_bahan)`.

Table check: `MASUK` requires `jumlah > 0`; `KELUAR` requires `jumlah < 0`; `PENYESUAIAN` may be either.

The ledger is append-only. Each movement locks `bahan_baku` and then `batch_bahan` with `SELECT ... FOR UPDATE`, updates `sisa_stok`, `jumlah_stok`, and `status_bahan`, and inserts the ledger row in one transaction.

### 5. Prepared for a later phase

#### `resep`

| Column | Type | Constraints | Description |
| :--- | :--- | :--- | :--- |
| `id_resep` | `SERIAL` | `PRIMARY KEY` | Recipe line identifier |
| `id_menu` | `INT` | `NOT NULL REFERENCES menu(id_menu)` | Menu item |
| `id_bahan` | `INT` | `NOT NULL REFERENCES bahan_baku(id_bahan)` | Material |
| `jumlah_kebutuhan` | `NUMERIC(12,3)` | `NOT NULL CHECK (jumlah_kebutuhan > 0)` | Need per portion |
| `satuan` | `VARCHAR(20)` | `NOT NULL` | Must match the material unit |

Unique constraint: `UNIQUE (id_menu, id_bahan)`.

#### `pengeluaran`

| Column | Type | Constraints | Description |
| :--- | :--- | :--- | :--- |
| `id_pengeluaran` | `SERIAL` | `PRIMARY KEY` | Expense identifier |
| `id_user` | `INT` | `NOT NULL REFERENCES users(id_user)` | Recorder |
| `tanggal_pengeluaran` | `DATE` | `NOT NULL DEFAULT CURRENT_DATE` | Expense date |
| `kategori_pengeluaran` | `VARCHAR(50)` | `NOT NULL` | Expense type |
| `keterangan` | `TEXT` | `NULL` | Description |
| `jumlah_pengeluaran` | `INT` | `NOT NULL CHECK (jumlah_pengeluaran > 0)` | Amount |

## Seed data

| Table | Rows |
| :--- | :--- |
| `saluran_pemesanan` | WhatsApp, ShopeeFood, Outlet |
| `kategori_menu` | Rice Bowl, Tambahan, Minuman |
| `menu` | Rice Bowl Ayam Geprek (12000), Rice Bowl Ayam Karaage (15000), Rice Bowl Ayam Katsu (17000) in Rice Bowl; Kulit Ayam (10000) in Tambahan |
| `users` | One demo `owner` and one demo `kasir` with bcrypt hashes, for local use only |

## Migration files

| File | Content |
| :--- | :--- |
| `migrations/001_init_schema.sql` | Core 12 tables, constraints, and indexes |
| `migrations/002_seed_data.sql` | Channels, categories, menu, and demo accounts |
| `migrations/003_shift_kasir.sql` | Cashier shift tracking table (`shift_kasir`) |
| `migrations/004_kasir_admin.sql` | Cashier admin table (`admin_kasir`) |
| `migrations/005_owner_stok.sql` | Owner stock & menu-ingredient tables (`menu_bahan`, `perubahan_status_menu`, `notifikasi_owner`) |
| `migrations/006_admin_kasir_profile.sql` | Profile field updates for `admin_kasir` |

Create the database and run the migration files in order:

```bash
createdb -U postgres nara_kitchen
psql -U postgres -d nara_kitchen -v ON_ERROR_STOP=1 -f migrations/001_init_schema.sql
psql -U postgres -d nara_kitchen -v ON_ERROR_STOP=1 -f migrations/002_seed_data.sql
psql -U postgres -d nara_kitchen -v ON_ERROR_STOP=1 -f migrations/003_shift_kasir.sql
psql -U postgres -d nara_kitchen -v ON_ERROR_STOP=1 -f migrations/004_kasir_admin.sql
psql -U postgres -d nara_kitchen -v ON_ERROR_STOP=1 -f migrations/005_owner_stok.sql
psql -U postgres -d nara_kitchen -v ON_ERROR_STOP=1 -f migrations/006_admin_kasir_profile.sql
```

Demo accounts for local use only: `owner` / `owner123` and `kasir` / `kasir123`. Change them before any real use.

Rules that span several rows or tables (order totals, status transitions, the append-only ledger, role-dependent required fields) are enforced by the service, not by these scripts.

## Database relationships

```mermaid
erDiagram
    users ||--o{ sessions : authenticates
    users |o--o{ pesanan : places
    users |o--o{ pesanan : handles
    users ||--o{ stok_masuk_keluar : records
    users ||--o{ pengeluaran : records
    users ||--o{ shift_kasir : opens
    users ||--o{ perubahan_status_menu : changes
    users |o--o{ notifikasi_owner : notifies
    shift_kasir |o--o{ pesanan : includes
    admin_kasir |o--o{ pesanan : processes
    kategori_menu ||--o{ menu : groups
    saluran_pemesanan ||--o{ pesanan : sources
    pesanan ||--|{ detail_pesanan : contains
    menu ||--o{ detail_pesanan : ordered_as
    menu ||--o{ resep : requires
    menu ||--o{ menu_bahan : maps_to
    menu ||--o{ perubahan_status_menu : logs_status
    menu |o--o{ notifikasi_owner : triggers
    bahan_baku ||--o{ resep : used_in
    bahan_baku ||--o{ menu_bahan : used_in
    bahan_baku ||--o{ batch_bahan : received_as
    bahan_baku ||--o{ stok_masuk_keluar : tracked_in
    bahan_baku |o--o{ notifikasi_owner : triggers
    batch_bahan ||--o{ stok_masuk_keluar : changed_by
```

### Cardinality summary

1. One user has many sessions, stock movements, expenses, cashier shifts, and menu status changes.
2. One user can place or handle many orders; both links are optional on an order.
3. One cashier shift (`shift_kasir`) and one cashier admin (`admin_kasir`) can be linked to many orders (optional).
4. One category has many menu items.
5. One channel has many orders.
6. One order has one or more lines (enforced by the service); one menu item appears in many lines.
7. `menu` and `bahan_baku` are many-to-many through `resep` and `menu_bahan`.
8. One material has many batches and movements; one batch has many movements.
9. `notifikasi_owner` can optionally reference `bahan_baku`, `menu`, and `users`.
