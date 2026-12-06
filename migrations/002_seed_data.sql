-- Data awal. Akun di bawah hanya untuk demo lokal:
--   owner / owner123
--   kasir / kasir123
BEGIN;

INSERT INTO saluran_pemesanan (nama_saluran) VALUES ('WhatsApp'), ('ShopeeFood'), ('Outlet');

INSERT INTO kategori_menu (nama_kategori) VALUES ('Rice Bowl'), ('Tambahan'), ('Minuman');

INSERT INTO menu (id_kategori, nama_menu, deskripsi, harga)
SELECT k.id_kategori, v.nama, v.deskripsi, v.harga
FROM (VALUES
    (1, 'Rice Bowl', 'Rice Bowl Ayam Geprek',  'Ayam crispy geprek dengan varian sambal khas Indonesia', 12000),
    (2, 'Rice Bowl', 'Rice Bowl Ayam Karaage', 'Ayam goreng tepung gaya karaage dengan bumbu khas',      15000),
    (3, 'Rice Bowl', 'Rice Bowl Ayam Katsu',   'Ayam goreng tepung yang crispy dengan varian saus',      17000),
    (4, 'Tambahan',  'Kulit Ayam',             'Kulit ayam goreng tepung yang crispy',                   10000)
) AS v(urutan, kategori, nama, deskripsi, harga)
JOIN kategori_menu k ON k.nama_kategori = v.kategori
ORDER BY v.urutan;

INSERT INTO users (username, password, role) VALUES
    ('owner', '$2a$10$ob06/2iKjpph7hi6B/lAwualjkebxaVamIJy36cOWzhqyzxs3YTV.', 'owner'),
    ('kasir', '$2a$10$yM6KEotjQYXBbOWeGGqvfeq.5wP5TmVQr44aQCHueVJFd1i2a15M2', 'kasir');

COMMIT;