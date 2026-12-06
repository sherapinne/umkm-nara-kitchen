-- Revisi kategori menu menjadi: Makanan, Minuman, Snack, Lainnya
INSERT INTO kategori_menu (nama_kategori)
SELECT v.nama
FROM (VALUES ('Makanan'), ('Minuman'), ('Snack'), ('Lainnya')) AS v(nama)
WHERE NOT EXISTS (
    SELECT 1 FROM kategori_menu k WHERE LOWER(k.nama_kategori) = LOWER(v.nama)
);

-- Pindahkan menu dari kategori lama 'Rice Bowl' ke 'Makanan' jika ada
UPDATE menu
SET id_kategori = (SELECT id_kategori FROM kategori_menu WHERE LOWER(nama_kategori) = 'makanan' LIMIT 1)
WHERE id_kategori IN (SELECT id_kategori FROM kategori_menu WHERE LOWER(nama_kategori) = 'rice bowl');

-- Pindahkan menu dari kategori lama 'Tambahan' ke 'Snack' jika ada
UPDATE menu
SET id_kategori = (SELECT id_kategori FROM kategori_menu WHERE LOWER(nama_kategori) = 'snack' LIMIT 1)
WHERE id_kategori IN (SELECT id_kategori FROM kategori_menu WHERE LOWER(nama_kategori) = 'tambahan');

-- Hapus kategori lama yang sudah tidak dipakai
DELETE FROM kategori_menu
WHERE LOWER(nama_kategori) IN ('rice bowl', 'tambahan')
  AND NOT EXISTS (SELECT 1 FROM menu m WHERE m.id_kategori = kategori_menu.id_kategori);
