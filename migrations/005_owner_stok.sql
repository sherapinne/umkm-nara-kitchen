-- Migration 005: Owner dashboard, menu-material links, restock metadata and stock notifications.
BEGIN;

CREATE TABLE IF NOT EXISTS menu_bahan (
    id_menu INT NOT NULL REFERENCES menu(id_menu) ON DELETE CASCADE,
    id_bahan INT NOT NULL REFERENCES bahan_baku(id_bahan) ON DELETE RESTRICT,
    PRIMARY KEY (id_menu, id_bahan)
);

ALTER TABLE batch_bahan
    ADD COLUMN IF NOT EXISTS harga_beli INT NOT NULL DEFAULT 0 CHECK (harga_beli >= 0),
    ADD COLUMN IF NOT EXISTS id_user_pencatat INT REFERENCES users(id_user) ON DELETE RESTRICT,
    ADD COLUMN IF NOT EXISTS catatan TEXT;

CREATE TABLE IF NOT EXISTS perubahan_status_menu (
    id_perubahan BIGSERIAL PRIMARY KEY,
    id_menu INT NOT NULL REFERENCES menu(id_menu) ON DELETE RESTRICT,
    id_user INT NOT NULL REFERENCES users(id_user) ON DELETE RESTRICT,
    status_sebelum VARCHAR(20) NOT NULL,
    status_sesudah VARCHAR(20) NOT NULL,
    alasan TEXT,
    dibuat_pada TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS notifikasi_owner (
    id_notifikasi BIGSERIAL PRIMARY KEY,
    jenis VARCHAR(40) NOT NULL,
    judul VARCHAR(180) NOT NULL,
    pesan TEXT NOT NULL,
    id_bahan INT REFERENCES bahan_baku(id_bahan) ON DELETE SET NULL,
    id_menu INT REFERENCES menu(id_menu) ON DELETE SET NULL,
    id_user INT REFERENCES users(id_user) ON DELETE SET NULL,
    dibuat_pada TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    dibaca_pada TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_notifikasi_owner_baru ON notifikasi_owner(dibaca_pada, dibuat_pada DESC);
CREATE INDEX IF NOT EXISTS idx_perubahan_menu_waktu ON perubahan_status_menu(dibuat_pada DESC);

COMMIT;
