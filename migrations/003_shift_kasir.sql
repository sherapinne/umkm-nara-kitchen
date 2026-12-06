
-- Migration 003: Shift Kasir
-- Nara's Kitchen
-- Menambahkan pencatatan shift kasir dan relasi transaksi POS.

BEGIN;

-- 1. Tabel shift kasir
CREATE TABLE IF NOT EXISTS shift_kasir (
    id_shift SERIAL PRIMARY KEY,

    id_user INT NOT NULL
        REFERENCES users(id_user) ON DELETE RESTRICT,

    waktu_mulai TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modal_awal INT NOT NULL CHECK (modal_awal >= 0),

    waktu_selesai TIMESTAMPTZ,
    uang_akhir_fisik INT,
    kas_seharusnya INT,
    selisih_kas INT,

    status VARCHAR(20) NOT NULL DEFAULT 'AKTIF'
        CHECK (status IN ('AKTIF', 'SELESAI')),

    catatan_tutup TEXT,

    CHECK (
        (status = 'AKTIF'
            AND waktu_selesai IS NULL
            AND uang_akhir_fisik IS NULL
            AND kas_seharusnya IS NULL
            AND selisih_kas IS NULL)
        OR
        (status = 'SELESAI'
            AND waktu_selesai IS NOT NULL
            AND uang_akhir_fisik IS NOT NULL
            AND kas_seharusnya IS NOT NULL
            AND selisih_kas IS NOT NULL)
    )
);

-- 2. Satu kasir hanya boleh memiliki satu shift aktif.
CREATE UNIQUE INDEX IF NOT EXISTS uq_shift_kasir_aktif
ON shift_kasir (id_user)
WHERE status = 'AKTIF';

-- 3. Hubungkan transaksi dengan shift.
-- NULL berarti pesanan bukan transaksi POS yang terikat shift.
ALTER TABLE pesanan
ADD COLUMN IF NOT EXISTS id_shift INT;

-- 4. Relasi transaksi ke shift.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'fk_pesanan_shift_kasir'
    ) THEN
        ALTER TABLE pesanan
        ADD CONSTRAINT fk_pesanan_shift_kasir
        FOREIGN KEY (id_shift)
        REFERENCES shift_kasir(id_shift)
        ON DELETE RESTRICT;
    END IF;
END $$;

-- 5. Mempercepat pencarian transaksi berdasarkan shift.
CREATE INDEX IF NOT EXISTS idx_pesanan_id_shift
ON pesanan (id_shift)
WHERE id_shift IS NOT NULL;

COMMIT;
