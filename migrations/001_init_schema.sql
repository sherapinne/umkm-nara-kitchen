-- Sistem Nara's Kitchen, PostgreSQL schema (see DATABASE.md)
BEGIN;

CREATE TABLE users (
    id_user     SERIAL PRIMARY KEY,
    username    VARCHAR(50)  UNIQUE NOT NULL,
    email       VARCHAR(150) UNIQUE,
    no_hp       VARCHAR(20),
    password    VARCHAR(255) NOT NULL,
    role        VARCHAR(20)  NOT NULL CHECK (role IN ('pelanggan','kasir','owner','produksi')),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE sessions (
    id_session  SERIAL PRIMARY KEY,
    id_user     INT         NOT NULL REFERENCES users(id_user) ON DELETE RESTRICT,
    token_hash  VARCHAR(64) UNIQUE NOT NULL,
    expires_at  TIMESTAMPTZ NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE kategori_menu (
    id_kategori    SERIAL PRIMARY KEY,
    nama_kategori  VARCHAR(50) UNIQUE NOT NULL
);

CREATE TABLE menu (
    id_menu      SERIAL PRIMARY KEY,
    id_kategori  INT          NOT NULL REFERENCES kategori_menu(id_kategori) ON DELETE RESTRICT,
    nama_menu    VARCHAR(150) UNIQUE NOT NULL,
    deskripsi    TEXT,
    harga        INT          NOT NULL CHECK (harga >= 0),
    foto_menu    VARCHAR(255),
    status_menu  VARCHAR(20)  NOT NULL DEFAULT 'TERSEDIA'
                 CHECK (status_menu IN ('TERSEDIA','TIDAK_TERSEDIA'))
);

CREATE TABLE saluran_pemesanan (
    id_saluran    SERIAL PRIMARY KEY,
    nama_saluran  VARCHAR(30) UNIQUE NOT NULL
);

CREATE TABLE pesanan (
    id_pesanan         SERIAL PRIMARY KEY,
    nomor_pesanan      VARCHAR(30) UNIQUE NOT NULL,
    idempotency_key    UUID        UNIQUE NOT NULL,
    id_user            INT REFERENCES users(id_user) ON DELETE RESTRICT,
    id_user_admin      INT REFERENCES users(id_user) ON DELETE RESTRICT,
    id_saluran         INT         NOT NULL REFERENCES saluran_pemesanan(id_saluran) ON DELETE RESTRICT,
    tanggal_pesanan    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    nama_pemesan       VARCHAR(100),
    no_hp              VARCHAR(20),
    jenis_pengambilan  VARCHAR(20) NOT NULL DEFAULT 'AMBIL'
                       CHECK (jenis_pengambilan IN ('AMBIL','DIANTAR')),
    alamat_pengiriman  TEXT,
    catatan            TEXT,
    subtotal           INT         NOT NULL CHECK (subtotal >= 0),
    total_harga        INT         NOT NULL,
    metode_pembayaran  VARCHAR(20)
                       CHECK (metode_pembayaran IN ('TUNAI','QRIS','TRANSFER','SHOPEEFOOD')),
    status_pembayaran  VARCHAR(20) NOT NULL DEFAULT 'BELUM_BAYAR'
                       CHECK (status_pembayaran IN ('BELUM_BAYAR','LUNAS')),
    status_pesanan     VARCHAR(30) NOT NULL DEFAULT 'MENUNGGU_KONFIRMASI'
                       CHECK (status_pesanan IN ('MENUNGGU_KONFIRMASI','DIPROSES','SELESAI','DIBATALKAN')),
    alasan_batal       TEXT,
    CHECK (total_harga >= subtotal),
    CHECK (status_pembayaran <> 'LUNAS' OR metode_pembayaran IS NOT NULL),
    CHECK (status_pesanan <> 'SELESAI' OR status_pembayaran = 'LUNAS'),
    CHECK (status_pesanan <> 'DIBATALKAN' OR alasan_batal IS NOT NULL)
);
CREATE INDEX idx_pesanan_tanggal_status ON pesanan (tanggal_pesanan, status_pesanan);

CREATE TABLE detail_pesanan (
    id_detail     SERIAL PRIMARY KEY,
    id_pesanan    INT NOT NULL REFERENCES pesanan(id_pesanan) ON DELETE RESTRICT,
    id_menu       INT NOT NULL REFERENCES menu(id_menu) ON DELETE RESTRICT,
    jumlah        INT NOT NULL CHECK (jumlah BETWEEN 1 AND 99),
    harga_satuan  INT NOT NULL CHECK (harga_satuan >= 0),
    subtotal      INT NOT NULL,
    CHECK (subtotal = jumlah * harga_satuan),
    UNIQUE (id_pesanan, id_menu)
);

CREATE TABLE bahan_baku (
    id_bahan      SERIAL PRIMARY KEY,
    nama_bahan    VARCHAR(100)  UNIQUE NOT NULL,
    jumlah_stok   NUMERIC(12,3) NOT NULL DEFAULT 0 CHECK (jumlah_stok >= 0),
    satuan        VARCHAR(20)   NOT NULL,
    stok_minimum  NUMERIC(12,3) NOT NULL DEFAULT 0 CHECK (stok_minimum >= 0),
    status_bahan  VARCHAR(20)   NOT NULL DEFAULT 'HABIS'
                  CHECK (status_bahan IN ('TERSEDIA','MENIPIS','HABIS')),
    aktif         BOOLEAN       NOT NULL DEFAULT TRUE
);

CREATE TABLE batch_bahan (
    id_batch             SERIAL PRIMARY KEY,
    id_bahan             INT           NOT NULL REFERENCES bahan_baku(id_bahan) ON DELETE RESTRICT,
    tanggal_masuk        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    tanggal_kedaluwarsa  TIMESTAMPTZ,
    jumlah_masuk         NUMERIC(12,3) NOT NULL CHECK (jumlah_masuk > 0),
    sisa_stok            NUMERIC(12,3) NOT NULL CHECK (sisa_stok >= 0),
    CHECK (tanggal_kedaluwarsa > tanggal_masuk),
    UNIQUE (id_batch, id_bahan)
);
CREATE INDEX idx_batch_bahan_kedaluwarsa ON batch_bahan (id_bahan, tanggal_kedaluwarsa);

CREATE TABLE stok_masuk_keluar (
    id_stok            SERIAL PRIMARY KEY,
    id_bahan           INT           NOT NULL REFERENCES bahan_baku(id_bahan) ON DELETE RESTRICT,
    id_batch           INT           NOT NULL,
    id_user            INT           NOT NULL REFERENCES users(id_user) ON DELETE RESTRICT,
    jenis_transaksi    VARCHAR(20)   NOT NULL CHECK (jenis_transaksi IN ('MASUK','KELUAR','PENYESUAIAN')),
    jumlah             NUMERIC(12,3) NOT NULL CHECK (jumlah <> 0),
    tanggal_transaksi  TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    keterangan         TEXT,
    FOREIGN KEY (id_batch, id_bahan) REFERENCES batch_bahan(id_batch, id_bahan) ON DELETE RESTRICT,
    CHECK ((jenis_transaksi <> 'MASUK' OR jumlah > 0) AND (jenis_transaksi <> 'KELUAR' OR jumlah < 0))
);

CREATE TABLE resep (
    id_resep          SERIAL PRIMARY KEY,
    id_menu           INT           NOT NULL REFERENCES menu(id_menu) ON DELETE RESTRICT,
    id_bahan          INT           NOT NULL REFERENCES bahan_baku(id_bahan) ON DELETE RESTRICT,
    jumlah_kebutuhan  NUMERIC(12,3) NOT NULL CHECK (jumlah_kebutuhan > 0),
    satuan            VARCHAR(20)   NOT NULL,
    UNIQUE (id_menu, id_bahan)
);

CREATE TABLE pengeluaran (
    id_pengeluaran        SERIAL PRIMARY KEY,
    id_user               INT         NOT NULL REFERENCES users(id_user) ON DELETE RESTRICT,
    tanggal_pengeluaran   DATE        NOT NULL DEFAULT CURRENT_DATE,
    kategori_pengeluaran  VARCHAR(50) NOT NULL,
    keterangan            TEXT,
    jumlah_pengeluaran    INT         NOT NULL CHECK (jumlah_pengeluaran > 0)
);

COMMIT;