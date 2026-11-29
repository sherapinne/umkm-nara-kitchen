# 🍽️ Sistem Informasi Manajemen - Nara's Kitchen (POS & Ordering System)

Proyek ini merupakan purwarupa Sistem Informasi Manajemen (SIM) berbasis web untuk UMKM **Nara's Kitchen**, dirancang untuk membantu digitalisasi operasional pemesanan, pencatatan transaksi kasir, manajemen stok menu, hingga pelaporan penjualan harian.

---

## 📌 Latar Belakang & Tujuan
UMKM kuliner sering menghadapi kendala pencatatan manual, risiko kesalahan pesanan, dan rekapitulasi penjualan harian yang memakan waktu. Aplikasi ini bertujuan untuk:
- Mempercepat proses transaksi kasir di outlet.
- Memberikan kemudahan bagi pelanggan dalam melihat menu dan memesan.
- Mempermudah pemilik/admin dalam memantau omzet, stok bahan, dan laporan penjualan secara *real-time*.

---

## ✨ Fitur Utama

### 1. 👥 Multi-Role Interface
- **Mode Pembeli**: Tampilan katalog menu untuk melihat daftar menu dan memesan.
- **Mode Admin / Kasir**: Autentikasi login untuk staf/kasir sebelum mengakses sistem operasional.

### 2. 💻 Sistem Kasir (Point of Sale)
- Pemilihan menu berbasis kategori (makanan, minuman, dll.).
- Keranjang belanja dinamis dan perhitungan otomatis total belanja.
- Deteksi status ketersediaan menu (tersedia / habis).

### 3. 📋 Manajemen Operasional
- **Pesanan Hari Ini & Riwayat**: Monitoring transaksi yang sedang berjalan maupun selesai.
- **Pembatalan Pesanan**: Fitur penanganan retur / *void* pesanan.
- **Kelola Menu & Stok**: Penambahan, pengeditan harga, dan status stok bahan.

### 4. 📊 Laporan & Integrasi
- **Laporan Harian / Ringkasan**: Rekapitulasi penjualan dan performa menu.
- **Notifikasi WhatsApp**: Integrasi kirim nota/konfirmasi pesanan langsung via WhatsApp.

---

## 🛠️ Teknologi yang Digunakan
- **Frontend**: HTML5, CSS3 (Modern Flexbox & Grid), JavaScript (Vanilla JS)
- **Desain & UI**: Bricolage Grotesque & DM Sans Typography
- **Tools**: Git & GitHub

---

## 🚀 Cara Menjalankan Project

1. **Clone repository ini**:
   ```bash
   git clone https://github.com/sherapinne/umkm-nara-kitchen.git
   ```

2. **Buka folder proyek**:
   ```bash
   cd umkm-nara-kitchen
   ```

3. **Jalankan web server lokal** (atau gunakan ekstensi *Live Server* di VS Code):
   - Menggunakan Python:
     ```bash
     python -m http.server 8000
     ```
   - Lalu buka browser dan kunjungi `http://localhost:8000`

---

## 👥 Tim Pengembang
Tugas Mata Kuliah Sistem Informasi Manajemen (SIM)

- **Anggota / Pengembang**: Nisa Azza Salamah, Adinda Anisa Rizkyani Santoso, Nadya Kamiila Rahmadiansyah, Muhammad Gibran Ali Hasballah
- **Program Studi**: Teknik Informatika'2
- **Universitas**: Universitas Negeri Semarang