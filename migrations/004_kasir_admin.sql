-- Migration 004: master nama petugas admin kasir.
-- Nama petugas berbeda dari akun login kasir yang digunakan bersama.
BEGIN;

CREATE TABLE IF NOT EXISTS admin_kasir (
    id_admin_kasir SERIAL PRIMARY KEY,
    nama_admin VARCHAR(100) NOT NULL,
    aktif BOOLEAN NOT NULL DEFAULT TRUE,
    dibuat_pada TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_admin_kasir_nama UNIQUE (nama_admin)
);

ALTER TABLE shift_kasir
    ADD COLUMN IF NOT EXISTS id_admin_kasir INT;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'fk_shift_admin_kasir'
    ) THEN
        ALTER TABLE shift_kasir
            ADD CONSTRAINT fk_shift_admin_kasir
            FOREIGN KEY (id_admin_kasir)
            REFERENCES admin_kasir(id_admin_kasir)
            ON DELETE RESTRICT;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_shift_admin_kasir
    ON shift_kasir (id_admin_kasir, waktu_mulai DESC);

COMMIT;
