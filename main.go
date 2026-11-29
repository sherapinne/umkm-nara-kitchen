package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	port := ":8080"
	// Melayani root direktori (termasuk folder templates, assets, style.css)
	http.Handle("/", http.FileServer(http.Dir(".")))

	fmt.Println("==================================================================")
	fmt.Println("    Nara's Kitchen - Sistem Informasi Manajemen (SIM) UMKM        ")
	fmt.Println("==================================================================")
	fmt.Printf("🌐 Server lokal aktif di: http://localhost%s\n", port)
	fmt.Println("------------------------------------------------------------------")
	fmt.Printf("👉 Halaman Utama (Pilih Role): http://localhost%s/index.html\n", port)
	fmt.Printf("👉 Login Admin / Kasir       : http://localhost%s/templates/auth/login.html\n", port)
	fmt.Printf("👉 Kasir (POS)               : http://localhost%s/templates/kasir/index.html\n", port)
	fmt.Printf("👉 Kelola Menu & Stok        : http://localhost%s/templates/pencatatan/kelola-menu.html\n", port)
	fmt.Printf("👉 Laporan Harian            : http://localhost%s/templates/pencatatan/laporan.html\n", port)
	fmt.Printf("👉 Riwayat Transaksi         : http://localhost%s/templates/pencatatan/riwayat-pesanan.html\n", port)
	fmt.Printf("👉 Web Pemesanan Pelanggan   : http://localhost%s/templates/pelanggan/index.html\n", port)
	fmt.Println("------------------------------------------------------------------")
	fmt.Println("Tekan Ctrl+C untuk menghentikan server.")
	fmt.Println("==================================================================")

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
