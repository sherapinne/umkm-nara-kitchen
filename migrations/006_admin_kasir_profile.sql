-- Migration 006: identitas tambahan untuk master admin kasir.
-- Seluruh kolom bersifat nullable agar data petugas lama tetap valid.
BEGIN;

ALTER TABLE admin_kasir
    ADD COLUMN IF NOT EXISTS tanggal_lahir DATE,
    ADD COLUMN IF NOT EXISTS alamat VARCHAR(500),
    ADD COLUMN IF NOT EXISTS no_hp VARCHAR(30),
    ADD COLUMN IF NOT EXISTS email VARCHAR(150);

COMMIT;
