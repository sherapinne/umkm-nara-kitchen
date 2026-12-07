package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/nara/narakitchen/internal/auth"
	"github.com/nara/narakitchen/internal/db"
	"github.com/nara/narakitchen/internal/owner"
	"github.com/nara/narakitchen/internal/shift"
	"github.com/nara/narakitchen/internal/view"
)

//go:embed static
var staticFS embed.FS

//go:embed templates
var templatesFS embed.FS

func nilIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func main() {
	_ = godotenv.Load()

	ctx := context.Background()

	// Koneksi database
	pool, err := db.NewPostgres(ctx)
	if err != nil {
		log.Fatal("Gagal menghubungkan database: ", err)
	}
	defer pool.Close()

	log.Println("Koneksi PostgreSQL berhasil")

	// Inisialisasi autentikasi
	authRepo := &auth.Repository{
		DB: pool,
	}

	authService := &auth.Service{
		Repo: authRepo,
	}

	// Renderer HTML
	renderer := view.NewRenderer(templatesFS)

	// Konfigurasi port
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	shiftRepo := &shift.Repository{
		DB: pool,
	}

	shiftHandler := shift.NewHandler(
		shiftRepo,
		authService,
		authRepo,
		renderer,
	)

	// Routing
	mux := http.NewServeMux()

	shiftHandler.Register(mux)
	ownerHandler := owner.NewHandler(pool, authService, authRepo, renderer)
	ownerHandler.Register(mux)

	// File CSS, JavaScript, dan aset
	mux.Handle("GET /static/", http.FileServerFS(staticFS))

	// Halaman landing
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		err := renderer.RenderAuth(w, "landing.html", nil)
		if err != nil {
			log.Println("Gagal menampilkan landing:", err)
			http.Error(w, "Terjadi kesalahan pada halaman", http.StatusInternalServerError)
		}
	})

	// Menampilkan halaman login
	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		pembeli := r.URL.Query().Get("peran") == "pembeli"

		data := map[string]any{
			"Pembeli": pembeli,
			"Email":   "",
			"Galat":   "",
		}

		err := renderer.RenderAuth(w, "login.html", data)
		if err != nil {
			log.Println("Gagal menampilkan login:", err)
			http.Error(w, "Terjadi kesalahan pada halaman", http.StatusInternalServerError)
		}
	})

	// Menampilkan halaman registrasi
	mux.HandleFunc("GET /register", func(w http.ResponseWriter, r *http.Request) {
		data := map[string]any{
			"Nama":  "",
			"Email": "",
			"Galat": "",
		}

		if err := renderer.RenderAuth(w, "register.html", data); err != nil {
			log.Println("Gagal menampilkan register:", err)
			http.Error(w, "Terjadi kesalahan pada halaman", http.StatusInternalServerError)
		}
	})

	// Memproses registrasi pembeli
	mux.HandleFunc("POST /register", func(w http.ResponseWriter, r *http.Request) {
		nama := r.FormValue("nama")
		email := r.FormValue("email")
		password := r.FormValue("password")

		tampilkanGalat := func(pesan string) {
			data := map[string]any{
				"Nama":  nama,
				"Email": email,
				"Galat": pesan,
			}

			if err := renderer.RenderAuth(w, "register.html", data); err != nil {
				log.Println("Gagal menampilkan pesan register:", err)
				http.Error(w, "Terjadi kesalahan pada halaman", http.StatusInternalServerError)
			}
		}

		err := authService.Register(
			r.Context(),
			nama,
			email,
			"",
			password,
		)

		if err != nil {
			log.Println("Registrasi gagal:", err)
			tampilkanGalat("Registrasi gagal. Periksa kembali data yang kamu masukkan.")
			return
		}

		http.Redirect(w, r, "/login?peran=pembeli", http.StatusSeeOther)
	})

	// Memproses login
	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		pembeli := r.FormValue("peran") == "pembeli"
		email := r.FormValue("email")
		password := r.FormValue("password")

		// Fungsi untuk menampilkan kembali halaman login jika gagal.
		tampilkanGalat := func(pesan string) {
			data := map[string]any{
				"Pembeli": pembeli,
				"Email":   email,
				"Galat":   pesan,
			}

			if err := renderer.RenderAuth(w, "login.html", data); err != nil {
				log.Println("Gagal menampilkan pesan login:", err)
				http.Error(w, "Terjadi kesalahan pada halaman", http.StatusInternalServerError)
			}
		}

		if email == "" || password == "" {
			tampilkanGalat("Email dan password wajib diisi.")
			return
		}

		// Memeriksa email dan password.
		result, err := authService.Login(r.Context(), email, password)
		if err != nil {
			tampilkanGalat("Email atau password salah.")
			return
		}

		// Memastikan jenis akun sesuai pilihan login.
		if pembeli && result.User.Role != "pelanggan" {
			_ = authService.Logout(r.Context(), result.Token)
			tampilkanGalat("Gunakan akun pembeli untuk masuk melalui halaman ini.")
			return
		}

		if !pembeli && result.User.Role == "pelanggan" {
			_ = authService.Logout(r.Context(), result.Token)
			tampilkanGalat("Gunakan pilihan login pembeli untuk akun ini.")
			return
		}

		// Menentukan halaman tujuan berdasarkan role.
		var tujuan string

		switch result.User.Role {
		case "pelanggan":
			tujuan = "/pesan"
		case "kasir":
			tujuan = "/kasir/transaksi"
		case "owner":
			tujuan = "/owner"
		default:
			_ = authService.Logout(r.Context(), result.Token)
			tampilkanGalat("Role akun belum memiliki halaman tujuan.")
			return
		}

		// Membuat cookie session.
		cookie := &http.Cookie{
			Name:     "nara_session",
			Value:    result.Token,
			Path:     "/",
			HttpOnly: true,
			Secure:   os.Getenv("APP_ENV") == "production",
			SameSite: http.SameSiteLaxMode,
			Expires:  result.ExpiresAt,
			MaxAge:   int(time.Until(result.ExpiresAt).Seconds()),
		}

		http.SetCookie(w, cookie)

		log.Printf("Login berhasil: %s (%s)", result.User.Email, result.User.Role)

		// Mengarahkan pengguna ke halaman sesuai role.
		http.Redirect(w, r, tujuan, http.StatusSeeOther)
	})

	// Menampilkan halaman pemesanan pembeli.
	mux.HandleFunc("GET /pesan", func(w http.ResponseWriter, r *http.Request) {
		// Periksa cookie session.
		cookie, err := r.Cookie("nara_session")
		if err != nil {
			http.Redirect(w, r, "/login?peran=pembeli", http.StatusSeeOther)
			return
		}

		// Validasi session.
		session, err := authService.ValidateSession(r.Context(), cookie.Value)
		if err != nil {
			http.SetCookie(w, &http.Cookie{
				Name:   "nara_session",
				Value:  "",
				Path:   "/",
				MaxAge: -1,
			})
			http.Redirect(w, r, "/login?peran=pembeli", http.StatusSeeOther)
			return
		}

		// Ambil data pengguna.
		user, err := authRepo.GetUserByID(r.Context(), session.UserID)
		if err != nil || user.Role != "pelanggan" {
			http.Error(w, "Akses ditolak", http.StatusForbidden)
			return
		}

		// Ambil daftar menu dan kategori.
		rows, err := pool.Query(r.Context(), `
		SELECT
			m.id_menu,
			m.nama_menu,
			m.harga,
			k.nama_kategori,
			m.tersedia
		FROM menu m
		JOIN kategori_menu k ON m.id_kategori = k.id_kategori
		ORDER BY m.id_menu
	`)
		if err != nil {
			log.Println("Gagal mengambil menu:", err)
			http.Error(w, "Gagal mengambil data menu", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		type Produk struct {
			ID       int
			Nama     string
			Harga    int
			Kategori string
			Aktif    bool
		}

		var produk []Produk

		for rows.Next() {
			var p Produk

			if err := rows.Scan(
				&p.ID,
				&p.Nama,
				&p.Harga,
				&p.Kategori,
				&p.Aktif,
			); err != nil {
				log.Println("Gagal membaca data menu:", err)
				http.Error(w, "Gagal membaca data menu", http.StatusInternalServerError)
				return
			}

			produk = append(produk, p)
		}

		if err := rows.Err(); err != nil {
			log.Println("Gagal membaca daftar menu:", err)
			http.Error(w, "Gagal membaca data menu", http.StatusInternalServerError)
			return
		}

		data := map[string]any{
			"User": map[string]any{
				"Nama":  user.Username,
				"Email": user.Email,
				"Role":  user.Role,
			},
			"Produk":        produk,
			"Aktif":         "pesan",
			"PesanBerhasil": r.URL.Query().Get("status") == "berhasil",
			"KodePesanan":   r.URL.Query().Get("kode"),
		}

		if err := renderer.RenderApp(
			w,
			"pembeli/pembeli_pesan.html",
			data,
		); err != nil {
			log.Println("Gagal menampilkan halaman pesan:", err)
			http.Error(w, "Terjadi kesalahan pada halaman", http.StatusInternalServerError)
		}
	})

	// Memproses checkout pesanan pembeli.
	mux.HandleFunc("POST /pesan", func(w http.ResponseWriter, r *http.Request) {
		// 1. Memeriksa session pembeli.
		cookie, err := r.Cookie("nara_session")
		if err != nil {
			http.Redirect(w, r, "/login?peran=pembeli", http.StatusSeeOther)
			return
		}

		session, err := authService.ValidateSession(r.Context(), cookie.Value)
		if err != nil {
			http.Redirect(w, r, "/login?peran=pembeli", http.StatusSeeOther)
			return
		}

		user, err := authRepo.GetUserByID(r.Context(), session.UserID)
		if err != nil {
			http.Error(w, "Pengguna tidak ditemukan", http.StatusInternalServerError)
			return
		}

		// 2. Membaca data formulir.
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Data formulir tidak valid", http.StatusBadRequest)
			return
		}

		nama := strings.TrimSpace(r.FormValue("pemesan"))
		noHP := strings.TrimSpace(r.FormValue("wa"))
		metodePengambilan := r.FormValue("metode_pengambilan")
		metodePembayaran := r.FormValue("metode_pembayaran")
		alamat := strings.TrimSpace(r.FormValue("alamat_pengiriman"))
		catatan := strings.TrimSpace(r.FormValue("catatan"))

		if nama == "" || noHP == "" {
			http.Error(w, "Nama dan nomor WhatsApp wajib diisi", http.StatusBadRequest)
			return
		}

		switch metodePembayaran {
		case "QRIS", "TRANSFER", "CASH":
			// Metode pembayaran valid.
		default:
			http.Error(w, "Metode pembayaran tidak valid", http.StatusBadRequest)
			return
		}

		// 3. Menentukan saluran dan metode pengambilan.
		// Semua pesanan yang dibuat melalui aplikasi memiliki sumber Aplikasi.
		idSaluran := 5
		var alamatPengiriman any

		switch metodePengambilan {
		case "Ambil di outlet":
			alamatPengiriman = nil

		case "Antar ke alamat":
			if alamat == "" {
				http.Error(w, "Alamat pengiriman wajib diisi", http.StatusBadRequest)
				return
			}
			alamatPengiriman = alamat

		default:
			http.Error(w, "Metode pengambilan tidak valid", http.StatusBadRequest)
			return
		}

		// 4. Membaca daftar menu dan jumlah dari keranjang.
		produkIDs := r.Form["produk_id"]
		quantities := r.Form["qty"]

		if len(produkIDs) == 0 || len(produkIDs) != len(quantities) {
			http.Error(w, "Keranjang pesanan kosong atau tidak valid", http.StatusBadRequest)
			return
		}

		if len(produkIDs) > 50 {
			http.Error(w, "Jumlah jenis menu terlalu banyak", http.StatusBadRequest)
			return
		}

		type ItemPesanan struct {
			ID       int
			Jumlah   int
			Harga    int
			Subtotal int64
		}

		var items []ItemPesanan
		seen := make(map[int]bool)
		var total int64

		// 5. Membuat transaksi database.
		tx, err := pool.Begin(r.Context())
		if err != nil {
			log.Println("Gagal memulai transaksi:", err)
			http.Error(w, "Gagal memproses pesanan", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(r.Context())

		// 6. Mengambil harga terbaru langsung dari database.
		for i := range produkIDs {
			id, err := strconv.Atoi(produkIDs[i])
			if err != nil || id <= 0 {
				http.Error(w, "ID menu tidak valid", http.StatusBadRequest)
				return
			}

			qty, err := strconv.Atoi(quantities[i])
			if err != nil || qty <= 0 || qty > 100 {
				http.Error(w, "Jumlah menu tidak valid", http.StatusBadRequest)
				return
			}

			if seen[id] {
				http.Error(w, "Menu yang sama dikirim lebih dari sekali", http.StatusBadRequest)
				return
			}
			seen[id] = true

			var harga int
			err = tx.QueryRow(r.Context(), `
				SELECT harga
				FROM menu
				WHERE id_menu = $1 AND tersedia = TRUE
			`, id).Scan(&harga)

			if err != nil {
				log.Println("Menu tidak ditemukan atau tidak tersedia:", err)
				http.Error(w, "Ada menu yang sudah tidak tersedia", http.StatusBadRequest)
				return
			}

			subtotal := int64(harga) * int64(qty)
			total += subtotal

			if subtotal > 2147483647 || total > 2147483647 {
				http.Error(w, "Total pesanan terlalu besar", http.StatusBadRequest)
				return
			}

			items = append(items, ItemPesanan{
				ID:       id,
				Jumlah:   qty,
				Harga:    harga,
				Subtotal: subtotal,
			})
		}

		// 7. Membuat kode pesanan unik.
		randomBytes := make([]byte, 4)
		if _, err := rand.Read(randomBytes); err != nil {
			log.Println("Gagal membuat kode pesanan:", err)
			http.Error(w, "Gagal membuat kode pesanan", http.StatusInternalServerError)
			return
		}

		kodePesanan := fmt.Sprintf(
			"NK-%s-%s",
			time.Now().Format("20060102"),
			strings.ToUpper(hex.EncodeToString(randomBytes)),
		)

		statusPembayaran := "BELUM_LUNAS"
		if metodePembayaran == "QRIS" || metodePembayaran == "TRANSFER" {
			statusPembayaran = "LUNAS"
		}

		// 8. Menyimpan data utama pesanan.
		var idPesanan int

		err = tx.QueryRow(r.Context(), `
			INSERT INTO pesanan (
				kode_pesanan,
				id_user,
				id_saluran,
				nama_pelanggan,
				no_hp,
				metode_pengambilan,
				alamat_pengiriman,
				catatan,
				total_harga,
				metode_pembayaran,
				status_pembayaran,
				status_pesanan
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
			RETURNING id_pesanan
		`,
			kodePesanan,
			user.ID,
			idSaluran,
			nama,
			noHP,
			metodePengambilan,
			alamatPengiriman,
			nilIfEmpty(catatan),
			int(total),
			metodePembayaran,
			statusPembayaran,
			"MENUNGGU_KONFIRMASI",
		).Scan(&idPesanan)

		if err != nil {
			log.Println("Gagal menyimpan pesanan:", err)
			http.Error(w, "Gagal menyimpan pesanan", http.StatusInternalServerError)
			return
		}

		// 9. Menyimpan setiap item ke detail_pesanan.
		for _, item := range items {
			_, err := tx.Exec(r.Context(), `
				INSERT INTO detail_pesanan (
					id_pesanan,
					id_menu,
					jumlah,
					harga_satuan,
					subtotal
				)
				VALUES ($1, $2, $3, $4, $5)
			`,
				idPesanan,
				item.ID,
				item.Jumlah,
				item.Harga,
				int(item.Subtotal),
			)

			if err != nil {
				log.Println("Gagal menyimpan detail pesanan:", err)
				http.Error(w, "Gagal menyimpan rincian pesanan", http.StatusInternalServerError)
				return
			}
		}

		// 10. Menyelesaikan transaksi.
		if err := tx.Commit(r.Context()); err != nil {
			log.Println("Gagal menyelesaikan transaksi:", err)
			http.Error(w, "Gagal menyelesaikan pesanan", http.StatusInternalServerError)
			return
		}

		log.Printf("Pesanan %s berhasil dibuat oleh user %d", kodePesanan, user.ID)

		http.Redirect(
			w,
			r,
			"/pesan?status=berhasil&kode="+kodePesanan,
			http.StatusSeeOther,
		)
	})

	// Menampilkan riwayat pesanan milik pembeli.
	mux.HandleFunc("GET /pesanan-saya", func(w http.ResponseWriter, r *http.Request) {
		// 1. Memeriksa session.
		cookie, err := r.Cookie("nara_session")
		if err != nil {
			http.Redirect(w, r, "/login?peran=pembeli", http.StatusSeeOther)
			return
		}

		session, err := authService.ValidateSession(r.Context(), cookie.Value)
		if err != nil {
			http.Redirect(w, r, "/login?peran=pembeli", http.StatusSeeOther)
			return
		}

		user, err := authRepo.GetUserByID(r.Context(), session.UserID)
		if err != nil {
			http.Error(w, "Pengguna tidak ditemukan", http.StatusInternalServerError)
			return
		}

		// 2. Menyiapkan struktur data untuk template.
		type ItemPesanan struct {
			Nama     string
			Qty      int
			Harga    int
			Subtotal int
		}

		type Pesanan struct {
			ID      int
			Kode    string
			Waktu   time.Time
			Status  string
			Dibayar bool
			Total   int
			Items   []ItemPesanan
		}

		var daftar []Pesanan

		// 3. Mengambil pesanan milik pelanggan yang sedang login.
		rows, err := pool.Query(r.Context(), `
			SELECT
				id_pesanan,
				kode_pesanan,
				created_at,
				status_pesanan,
				status_pembayaran,
				total_harga
			FROM pesanan
			WHERE id_user = $1
			ORDER BY created_at DESC
		`, user.ID)

		if err != nil {
			log.Println("Gagal mengambil riwayat pesanan:", err)
			http.Error(w, "Gagal mengambil riwayat pesanan", http.StatusInternalServerError)
			return
		}

		// Simpan ID pesanan untuk mengambil detailnya.
		var idPesananList []int

		for rows.Next() {
			var id int
			var p Pesanan
			var statusPembayaran string

			err := rows.Scan(
				&id,
				&p.Kode,
				&p.Waktu,
				&p.Status,
				&statusPembayaran,
				&p.Total,
			)

			if err != nil {
				rows.Close()
				log.Println("Gagal membaca riwayat pesanan:", err)
				http.Error(w, "Gagal membaca riwayat pesanan", http.StatusInternalServerError)
				return
			}

			p.ID = id
			p.Dibayar = statusPembayaran == "LUNAS"

			daftar = append(daftar, p)
			idPesananList = append(idPesananList, id)
		}

		if err := rows.Err(); err != nil {
			rows.Close()
			log.Println("Gagal membaca daftar pesanan:", err)
			http.Error(w, "Gagal membaca daftar pesanan", http.StatusInternalServerError)
			return
		}

		rows.Close()

		// 4. Mengambil detail menu untuk setiap pesanan.
		for i, idPesanan := range idPesananList {
			itemRows, err := pool.Query(r.Context(), `
				SELECT
					m.nama_menu,
					dp.jumlah,
					dp.harga_satuan,
					dp.subtotal
				FROM detail_pesanan dp
				JOIN menu m ON m.id_menu = dp.id_menu
				WHERE dp.id_pesanan = $1
				ORDER BY dp.id_detail
			`, idPesanan)

			if err != nil {
				log.Println("Gagal mengambil detail pesanan:", err)
				http.Error(w, "Gagal mengambil detail pesanan", http.StatusInternalServerError)
				return
			}

			for itemRows.Next() {
				var item ItemPesanan

				if err := itemRows.Scan(
					&item.Nama,
					&item.Qty,
					&item.Harga,
					&item.Subtotal,
				); err != nil {
					itemRows.Close()
					log.Println("Gagal membaca detail pesanan:", err)
					http.Error(w, "Gagal membaca detail pesanan", http.StatusInternalServerError)
					return
				}

				daftar[i].Items = append(daftar[i].Items, item)
			}

			if err := itemRows.Err(); err != nil {
				itemRows.Close()
				log.Println("Gagal membaca daftar detail:", err)
				http.Error(w, "Gagal membaca detail pesanan", http.StatusInternalServerError)
				return
			}

			itemRows.Close()
		}

		// 5. Mengirim data ke template.
		data := map[string]any{
			"User": map[string]any{
				"Nama":  user.Username,
				"Email": user.Email,
				"Role":  user.Role,
			},
			"Daftar": daftar,
			"Aktif":  "pesanan",
		}

		if err := renderer.RenderApp(
			w,
			"pembeli/pembeli_riwayat.html",
			data,
		); err != nil {
			log.Println("Gagal menampilkan riwayat pesanan:", err)
			http.Error(w, "Terjadi kesalahan pada halaman", http.StatusInternalServerError)
		}
	})

	// Menampilkan detail pesanan milik pembeli.
	mux.HandleFunc("GET /pesanan-saya/{id}", func(w http.ResponseWriter, r *http.Request) {
		// 1. Memeriksa session pembeli.
		cookie, err := r.Cookie("nara_session")
		if err != nil {
			http.Redirect(w, r, "/login?peran=pembeli", http.StatusSeeOther)
			return
		}

		session, err := authService.ValidateSession(r.Context(), cookie.Value)
		if err != nil {
			http.Redirect(w, r, "/login?peran=pembeli", http.StatusSeeOther)
			return
		}

		user, err := authRepo.GetUserByID(r.Context(), session.UserID)
		if err != nil {
			http.Error(w, "Pengguna tidak ditemukan", http.StatusInternalServerError)
			return
		}

		// 2. Membaca ID pesanan dari URL.
		idPesanan, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || idPesanan <= 0 {
			http.NotFound(w, r)
			return
		}

		// 3. Menyiapkan struktur data.
		type ItemPesanan struct {
			Nama     string
			Qty      int
			Harga    int
			Subtotal int
		}

		type DetailPesanan struct {
			Kode              string
			Waktu             time.Time
			Status            string
			StatusPembayaran  string
			Total             int
			NamaPelanggan     string
			NoHP              string
			MetodePengambilan string
			AlamatPengiriman  string
			Catatan           string
			Items             []ItemPesanan
		}

		var pesanan DetailPesanan

		// 4. Mengambil pesanan milik pelanggan yang sedang login.
		err = pool.QueryRow(r.Context(), `
			SELECT
				kode_pesanan,
				created_at,
				status_pesanan,
				status_pembayaran,
				total_harga,
				nama_pelanggan,
				COALESCE(no_hp, ''),
				metode_pengambilan,
				COALESCE(alamat_pengiriman, ''),
				COALESCE(catatan, '')
			FROM pesanan
			WHERE id_pesanan = $1 AND id_user = $2
		`, idPesanan, user.ID).Scan(
			&pesanan.Kode,
			&pesanan.Waktu,
			&pesanan.Status,
			&pesanan.StatusPembayaran,
			&pesanan.Total,
			&pesanan.NamaPelanggan,
			&pesanan.NoHP,
			&pesanan.MetodePengambilan,
			&pesanan.AlamatPengiriman,
			&pesanan.Catatan,
		)

		if err != nil {
			log.Println("Pesanan tidak ditemukan:", err)
			http.NotFound(w, r)
			return
		}

		// 5. Mengambil rincian menu pesanan.
		rows, err := pool.Query(r.Context(), `
			SELECT
				m.nama_menu,
				dp.jumlah,
				dp.harga_satuan,
				dp.subtotal
			FROM detail_pesanan dp
			JOIN menu m ON m.id_menu = dp.id_menu
			WHERE dp.id_pesanan = $1
			ORDER BY dp.id_detail
		`, idPesanan)

		if err != nil {
			log.Println("Gagal mengambil detail menu:", err)
			http.Error(w, "Gagal mengambil detail pesanan", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var item ItemPesanan

			if err := rows.Scan(
				&item.Nama,
				&item.Qty,
				&item.Harga,
				&item.Subtotal,
			); err != nil {
				log.Println("Gagal membaca detail menu:", err)
				http.Error(w, "Gagal membaca detail pesanan", http.StatusInternalServerError)
				return
			}

			pesanan.Items = append(pesanan.Items, item)
		}

		if err := rows.Err(); err != nil {
			log.Println("Gagal membaca daftar menu:", err)
			http.Error(w, "Gagal membaca detail pesanan", http.StatusInternalServerError)
			return
		}

		// 6. Mengirim data ke template.
		data := map[string]any{
			"User": map[string]any{
				"Nama":  user.Username,
				"Email": user.Email,
				"Role":  user.Role,
			},
			"Pesanan": pesanan,
			"Aktif":   "pesanan",
		}

		if err := renderer.RenderApp(
			w,
			"pembeli/pembeli_detail_pesanan.html",
			data,
		); err != nil {
			log.Println("Gagal menampilkan detail pesanan:", err)
			http.Error(w, "Terjadi kesalahan pada halaman", http.StatusInternalServerError)
		}
	})

	// Menampilkan halaman profil pembeli.
	mux.HandleFunc("GET /profil", func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("nara_session")
		if err != nil {
			http.Redirect(w, r, "/login?peran=pembeli", http.StatusSeeOther)
			return
		}

		session, err := authService.ValidateSession(r.Context(), cookie.Value)
		if err != nil {
			http.Redirect(w, r, "/login?peran=pembeli", http.StatusSeeOther)
			return
		}

		user, err := authRepo.GetUserByID(r.Context(), session.UserID)
		if err != nil {
			http.Error(w, "Pengguna tidak ditemukan", http.StatusInternalServerError)
			return
		}

		data := map[string]any{
			"User": map[string]any{
				"Nama":  user.Username,
				"Email": user.Email,
				"NoHP":  user.NoHP,
				"Role":  user.Role,
			},
			"FlashOk":  r.URL.Query().Get("ok"),
			"FlashErr": r.URL.Query().Get("err"),
			"Aktif":    "profil",
		}

		if err := renderer.RenderApp(w, "profil.html", data); err != nil {
			log.Println("Gagal menampilkan profil:", err)
			http.Error(w, "Terjadi kesalahan pada halaman", http.StatusInternalServerError)
		}
	})

	// Menyimpan perubahan profil pengguna (nama dan nomor HP).
	mux.HandleFunc("POST /profil", func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("nara_session")
		if err != nil {
			http.Redirect(w, r, "/login?peran=pembeli", http.StatusSeeOther)
			return
		}

		session, err := authService.ValidateSession(r.Context(), cookie.Value)
		if err != nil {
			http.Redirect(w, r, "/login?peran=pembeli", http.StatusSeeOther)
			return
		}

		nama := strings.TrimSpace(r.FormValue("nama"))
		noHP := strings.TrimSpace(r.FormValue("no_hp"))
		if nama == "" {
			http.Redirect(w, r, "/profil?err=Nama+tidak+boleh+kosong", http.StatusSeeOther)
			return
		}

		_, err = pool.Exec(r.Context(), `UPDATE users SET username = $1, no_hp = $2 WHERE id_user = $3`, nama, noHP, session.UserID)
		if err != nil {
			log.Println("Gagal memperbarui profil:", err)
			http.Redirect(w, r, "/profil?err=Gagal+menyimpan+profil", http.StatusSeeOther)
			return
		}

		http.Redirect(w, r, "/profil?ok=Profil+berhasil+diperbarui", http.StatusSeeOther)
	})

	// Menampilkan pesanan masuk dari pelanggan aplikasi.
	mux.HandleFunc("GET /kasir/pesanan-masuk", func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("nara_session")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		session, err := authService.ValidateSession(r.Context(), cookie.Value)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		user, err := authRepo.GetUserByID(r.Context(), session.UserID)
		if err != nil {
			http.Error(w, "Pengguna tidak ditemukan", http.StatusInternalServerError)
			return
		}

		if user.Role != "kasir" {
			http.Error(w, "Akses ditolak", http.StatusForbidden)
			return
		}

		type PesananMasuk struct {
			ID          int
			Kode        string
			Waktu       time.Time
			Pemesan     string
			NoHP        string
			Pengambilan string
			Alamat      string
			Total       int
			MetodeBayar string
			StatusBayar string
		}

		rows, err := pool.Query(r.Context(), `
			SELECT
				p.id_pesanan,
				p.kode_pesanan,
				p.created_at,
				p.nama_pelanggan,
				COALESCE(p.no_hp, ''),
				p.metode_pengambilan,
				COALESCE(p.alamat_pengiriman, ''),
				p.total_harga,
				COALESCE(p.metode_pembayaran, ''),
				p.status_pembayaran
			FROM pesanan p
			WHERE p.id_saluran = 5
			  AND p.status_pesanan = 'MENUNGGU_KONFIRMASI'
			ORDER BY p.created_at ASC
		`)
		if err != nil {
			log.Println("Gagal mengambil pesanan masuk:", err)
			http.Error(w, "Gagal mengambil pesanan masuk", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var daftar []PesananMasuk

		for rows.Next() {
			var p PesananMasuk

			if err := rows.Scan(
				&p.ID,
				&p.Kode,
				&p.Waktu,
				&p.Pemesan,
				&p.NoHP,
				&p.Pengambilan,
				&p.Alamat,
				&p.Total,
				&p.MetodeBayar,
				&p.StatusBayar,
			); err != nil {
				log.Println("Gagal membaca pesanan masuk:", err)
				http.Error(w, "Gagal membaca pesanan masuk", http.StatusInternalServerError)
				return
			}

			daftar = append(daftar, p)
		}

		if err := rows.Err(); err != nil {
			log.Println("Gagal membaca daftar pesanan:", err)
			http.Error(w, "Gagal membaca daftar pesanan", http.StatusInternalServerError)
			return
		}

		data := map[string]any{
			"User": map[string]any{
				"Nama":  user.Username,
				"Email": user.Email,
				"Role":  user.Role,
			},
			"Daftar": daftar,
			"Aktif":  "pesanan-masuk",
		}

		if err := renderer.RenderApp(
			w,
			"kasir/kasir_pesanan_masuk.html",
			data,
		); err != nil {
			log.Println("Gagal menampilkan pesanan masuk:", err)
			http.Error(w, "Terjadi kesalahan pada halaman pesanan masuk", http.StatusInternalServerError)
		}
	})

	// Menampilkan detail pesanan aplikasi untuk kasir.
	mux.HandleFunc("GET /kasir/pesanan-masuk/{id}", func(w http.ResponseWriter, r *http.Request) {
		// 1. Memeriksa session.
		cookie, err := r.Cookie("nara_session")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		session, err := authService.ValidateSession(r.Context(), cookie.Value)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		user, err := authRepo.GetUserByID(r.Context(), session.UserID)
		if err != nil || user.Role != "kasir" {
			http.Error(w, "Akses ditolak", http.StatusForbidden)
			return
		}

		// 2. Membaca ID pesanan.
		idPesanan, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || idPesanan <= 0 {
			http.NotFound(w, r)
			return
		}

		// 3. Struktur data detail pesanan.
		type ItemDetail struct {
			Nama     string
			Harga    int
			Qty      int
			Subtotal int
		}

		type DetailPesanan struct {
			ID                int
			Kode              string
			Waktu             time.Time
			Sumber            string
			Pemesan           string
			WA                string
			Status            string
			Dibayar           bool
			Metode            string
			MetodePengambilan string
			AlamatPengiriman  string
			Total             int
			Catatan           string
			Items             []ItemDetail
		}

		var p DetailPesanan
		var statusPembayaran string

		// 4. Mengambil pesanan aplikasi yang masih menunggu konfirmasi.
		err = pool.QueryRow(r.Context(), `
			SELECT
				id_pesanan,
				kode_pesanan,
				created_at,
				nama_pelanggan,
				COALESCE(no_hp, ''),
				status_pesanan,
				status_pembayaran,
				COALESCE(metode_pembayaran, ''),
				metode_pengambilan,
				COALESCE(alamat_pengiriman, ''),
				total_harga,
				COALESCE(catatan, '')
			FROM pesanan
			WHERE id_pesanan = $1
			AND id_saluran = 5
			AND status_pesanan = 'MENUNGGU_KONFIRMASI'
		`, idPesanan).Scan(
			&p.ID,
			&p.Kode,
			&p.Waktu,
			&p.Pemesan,
			&p.WA,
			&p.Status,
			&statusPembayaran,
			&p.Metode,
			&p.MetodePengambilan,
			&p.AlamatPengiriman,
			&p.Total,
			&p.Catatan,
		)

		if err != nil {
			log.Println("Pesanan tidak ditemukan:", err)
			http.NotFound(w, r)
			return
		}

		p.Sumber = "Aplikasi"
		p.Dibayar = statusPembayaran == "LUNAS"

		// 5. Mengambil rincian menu.
		rows, err := pool.Query(r.Context(), `
			SELECT
				m.nama_menu,
				dp.harga_satuan,
				dp.jumlah,
				dp.subtotal
			FROM detail_pesanan dp
			JOIN menu m ON m.id_menu = dp.id_menu
			WHERE dp.id_pesanan = $1
			ORDER BY dp.id_detail
		`, idPesanan)

		if err != nil {
			log.Println("Gagal mengambil detail menu:", err)
			http.Error(w, "Gagal mengambil detail pesanan", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var item ItemDetail

			if err := rows.Scan(
				&item.Nama,
				&item.Harga,
				&item.Qty,
				&item.Subtotal,
			); err != nil {
				log.Println("Gagal membaca detail menu:", err)
				http.Error(w, "Gagal membaca detail pesanan", http.StatusInternalServerError)
				return
			}

			p.Items = append(p.Items, item)
		}

		if err := rows.Err(); err != nil {
			log.Println("Gagal membaca daftar menu:", err)
			http.Error(w, "Gagal membaca detail pesanan", http.StatusInternalServerError)
			return
		}

		// 6. Mengirim data ke template.
		data := map[string]any{
			"User": map[string]any{
				"Nama":  user.Username,
				"Email": user.Email,
				"Role":  user.Role,
			},
			"T":     p,
			"Aktif": "pesanan-masuk",
		}

		if err := renderer.RenderApp(w, "kasir/kasir_detail.html", data); err != nil {
			log.Println("Gagal menampilkan detail pesanan:", err)
			http.Error(w, "Terjadi kesalahan pada halaman detail pesanan", http.StatusInternalServerError)
		}
	})

	// Menerima pesanan aplikasi dari pelanggan.
	mux.HandleFunc("POST /kasir/pesanan-masuk/{id}/terima", func(w http.ResponseWriter, r *http.Request) {
		// 1. Periksa session.
		cookie, err := r.Cookie("nara_session")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		session, err := authService.ValidateSession(r.Context(), cookie.Value)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// 2. Pastikan pengguna adalah kasir.
		user, err := authRepo.GetUserByID(r.Context(), session.UserID)
		if err != nil || user.Role != "kasir" {
			http.Error(w, "Akses ditolak", http.StatusForbidden)
			return
		}

		// 3. Ambil ID pesanan dari URL.
		idPesanan, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || idPesanan <= 0 {
			http.NotFound(w, r)
			return
		}

		// 4. Ubah status hanya jika pesanan masih menunggu konfirmasi.
		tag, err := pool.Exec(r.Context(), `
			UPDATE pesanan
			SET status_pesanan = 'DIPROSES',
				updated_at = NOW()
			WHERE id_pesanan = $1
			AND id_saluran = 5
			AND status_pesanan = 'MENUNGGU_KONFIRMASI'
		`, idPesanan)

		if err != nil {
			log.Println("Gagal menerima pesanan:", err)
			http.Error(w, "Gagal menerima pesanan", http.StatusInternalServerError)
			return
		}

		// 5. Pastikan ada pesanan yang berhasil diperbarui.
		if tag.RowsAffected() == 0 {
			http.Error(w, "Pesanan tidak ditemukan atau sudah diproses", http.StatusConflict)
			return
		}

		// 6. Kembali ke daftar pesanan masuk.
		http.Redirect(w, r, "/kasir/pesanan-masuk", http.StatusSeeOther)
	})

	// Menampilkan halaman transaksi kasir.
	mux.HandleFunc("GET /kasir/transaksi", func(w http.ResponseWriter, r *http.Request) {
		// 1. Periksa cookie session.
		cookie, err := r.Cookie("nara_session")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// 2. Validasi session.
		session, err := authService.ValidateSession(r.Context(), cookie.Value)
		if err != nil {
			http.SetCookie(w, &http.Cookie{
				Name:     "nara_session",
				Value:    "",
				Path:     "/",
				HttpOnly: true,
				MaxAge:   -1,
			})
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// 3. Ambil data pengguna.
		user, err := authRepo.GetUserByID(r.Context(), session.UserID)
		if err != nil {
			http.Error(w, "Pengguna tidak ditemukan", http.StatusInternalServerError)
			return
		}

		// Owner juga boleh bertugas sebagai operator POS.
		if user.Role != "kasir" && user.Role != "owner" {
			http.Error(w, "Akses ditolak", http.StatusForbidden)
			return
		}

		// Setiap operator wajib memiliki shift aktif sebelum membuka POS.
		shiftAktif, err := shiftRepo.GetActiveShift(r.Context(), user.ID)
		if err != nil {
			log.Println("Gagal memeriksa shift sebelum membuka POS:", err)
			http.Error(w, "Gagal memeriksa shift aktif", http.StatusInternalServerError)
			return
		}
		if shiftAktif == nil {
			http.Redirect(w, r, "/kasir/shift?error=Buka+shift+terlebih+dahulu+sebelum+melakukan+transaksi", http.StatusSeeOther)
			return
		}

		// 5. Ambil daftar menu.
		rows, err := pool.Query(r.Context(), `
			SELECT
				m.id_menu,
				m.nama_menu,
				m.harga,
				k.nama_kategori,
				m.tersedia
			FROM menu m
			JOIN kategori_menu k ON m.id_kategori = k.id_kategori
			ORDER BY m.id_menu
		`)
		if err != nil {
			log.Println("Gagal mengambil menu kasir:", err)
			http.Error(w, "Gagal mengambil data menu", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		type ProdukKasir struct {
			ID       int
			Nama     string
			Harga    int
			Kategori string
			Aktif    bool
		}

		var produk []ProdukKasir

		for rows.Next() {
			var p ProdukKasir

			if err := rows.Scan(
				&p.ID,
				&p.Nama,
				&p.Harga,
				&p.Kategori,
				&p.Aktif,
			); err != nil {
				log.Println("Gagal membaca menu kasir:", err)
				http.Error(w, "Gagal membaca data menu", http.StatusInternalServerError)
				return
			}

			produk = append(produk, p)
		}

		if err := rows.Err(); err != nil {
			log.Println("Gagal membaca daftar menu kasir:", err)
			http.Error(w, "Gagal membaca data menu", http.StatusInternalServerError)
			return
		}

		// 6. Kirim data ke template.
		data := map[string]any{
			"User": map[string]any{
				"Nama":  user.Username,
				"Email": user.Email,
				"Role":  user.Role,
			},
			"Produk": produk,
			"Aktif":  "kasir",
		}

		// 7. Render halaman transaksi kasir.
		if err := renderer.RenderApp(
			w,
			"kasir/kasir_transaksi.html",
			data,
		); err != nil {
			log.Println("Gagal menampilkan halaman kasir:", err)
			http.Error(w, "Terjadi kesalahan pada halaman kasir", http.StatusInternalServerError)
		}
	})

	// Menampilkan riwayat pesanan untuk kasir.
	mux.HandleFunc("GET /kasir/riwayat", func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("nara_session")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		session, err := authService.ValidateSession(r.Context(), cookie.Value)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		user, err := authRepo.GetUserByID(r.Context(), session.UserID)
		if err != nil || user.Role != "kasir" {
			http.Error(w, "Akses ditolak", http.StatusForbidden)
			return
		}

		type PesananRiwayat struct {
			ID      int
			Kode    string
			Waktu   time.Time
			Sumber  string
			Total   int
			Dibayar bool
			Metode  string
			Status  string
		}

		filter := r.URL.Query().Get("status")
		switch filter {
		case "", "DIPROSES", "SELESAI", "DIBATALKAN":
		default:
			filter = ""
		}

		rows, err := pool.Query(r.Context(), `
			SELECT
				id_pesanan,
				kode_pesanan,
				created_at,
				CASE id_saluran
					WHEN 1 THEN 'Outlet'
					WHEN 2 THEN 'WhatsApp'
					WHEN 3 THEN 'ShopeeFood'
					WHEN 5 THEN 'Aplikasi'
					ELSE 'Lainnya'
				END AS sumber,
				total_harga,
				status_pembayaran,
				COALESCE(metode_pembayaran, ''),
				status_pesanan
			FROM pesanan
			WHERE status_pesanan IN ('DIPROSES', 'SELESAI', 'DIBATALKAN')
			ORDER BY
				CASE status_pesanan
					WHEN 'DIPROSES' THEN 1
					WHEN 'SELESAI' THEN 2
					WHEN 'DIBATALKAN' THEN 3
					ELSE 4
				END,
				created_at DESC
		`)
		if err != nil {
			log.Println("Gagal mengambil riwayat pesanan:", err)
			http.Error(w, "Gagal mengambil riwayat pesanan", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		daftar := make([]PesananRiwayat, 0)
		hitung := map[string]int{
			"":           0,
			"DIPROSES":   0,
			"SELESAI":    0,
			"DIBATALKAN": 0,
		}

		for rows.Next() {
			var p PesananRiwayat
			var statusPembayaran string

			if err := rows.Scan(
				&p.ID,
				&p.Kode,
				&p.Waktu,
				&p.Sumber,
				&p.Total,
				&statusPembayaran,
				&p.Metode,
				&p.Status,
			); err != nil {
				log.Println("Gagal membaca riwayat pesanan:", err)
				http.Error(w, "Gagal membaca riwayat pesanan", http.StatusInternalServerError)
				return
			}

			p.Dibayar = statusPembayaran == "LUNAS"
			hitung[""]++
			hitung[p.Status]++

			if filter == "" || filter == p.Status {
				daftar = append(daftar, p)
			}
		}

		if err := rows.Err(); err != nil {
			log.Println("Gagal membaca daftar riwayat:", err)
			http.Error(w, "Gagal membaca daftar riwayat", http.StatusInternalServerError)
			return
		}

		data := map[string]any{
			"User": map[string]any{
				"Nama":  user.Username,
				"Email": user.Email,
				"Role":  user.Role,
			},
			"Daftar": daftar,
			"Filter": filter,
			"Hitung": hitung,
			"Aktif":  "riwayat",
		}

		if err := renderer.RenderApp(
			w,
			"kasir/kasir_riwayat.html",
			data,
		); err != nil {
			log.Println("Gagal menampilkan riwayat pesanan:", err)
			http.Error(w, "Terjadi kesalahan pada halaman riwayat", http.StatusInternalServerError)
		}
	})

	// Menampilkan detail transaksi untuk kasir.
	mux.HandleFunc("GET /transaksi/{id}", func(w http.ResponseWriter, r *http.Request) {
		// 1. Memeriksa session.
		cookie, err := r.Cookie("nara_session")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		session, err := authService.ValidateSession(r.Context(), cookie.Value)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		user, err := authRepo.GetUserByID(r.Context(), session.UserID)
		if err != nil || user.Role != "kasir" {
			http.Error(w, "Akses ditolak", http.StatusForbidden)
			return
		}

		// 2. Membaca ID transaksi.
		idPesanan, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || idPesanan <= 0 {
			http.NotFound(w, r)
			return
		}

		// 3. Struktur data yang digunakan template kasir_detail.html.
		type ItemDetail struct {
			Nama     string
			Harga    int
			Qty      int
			Subtotal int
		}

		type DetailPesanan struct {
			ID                int
			Kode              string
			Waktu             time.Time
			Sumber            string
			Pemesan           string
			WA                string
			Status            string
			AlasanBatal       string
			Dibayar           bool
			Metode            string
			MetodePengambilan string
			AlamatPengiriman  string
			Total             int
			Terima            int
			Catatan           string
			Items             []ItemDetail
		}

		var p DetailPesanan
		var statusPembayaran string

		// 4. Mengambil data transaksi.
		err = pool.QueryRow(r.Context(), `
			SELECT
				id_pesanan,
				kode_pesanan,
				created_at,
				CASE id_saluran
					WHEN 1 THEN 'Outlet'
					WHEN 2 THEN 'WhatsApp'
					WHEN 3 THEN 'ShopeeFood'
					WHEN 5 THEN 'Aplikasi'
					ELSE 'Lainnya'
				END,
				COALESCE(nama_pelanggan, ''),
				COALESCE(no_hp, ''),
				status_pesanan,
				COALESCE(alasan_batal, ''),
				status_pembayaran,
				COALESCE(metode_pembayaran, ''),
				COALESCE(metode_pengambilan, ''),
				COALESCE(alamat_pengiriman, ''),
				total_harga,
				COALESCE(catatan, '')
			FROM pesanan
			WHERE id_pesanan = $1
		`, idPesanan).Scan(
			&p.ID,
			&p.Kode,
			&p.Waktu,
			&p.Sumber,
			&p.Pemesan,
			&p.WA,
			&p.Status,
			&p.AlasanBatal,
			&statusPembayaran,
			&p.Metode,
			&p.MetodePengambilan,
			&p.AlamatPengiriman,
			&p.Total,
			&p.Catatan,
		)

		if err != nil {
			log.Println("Gagal mengambil detail transaksi:", err)
			http.NotFound(w, r)
			return
		}

		p.Dibayar = statusPembayaran == "LUNAS"

		// 5. Mengambil rincian menu.
		rows, err := pool.Query(r.Context(), `
			SELECT
				m.nama_menu,
				dp.harga_satuan,
				dp.jumlah,
				dp.subtotal
			FROM detail_pesanan dp
			JOIN menu m ON m.id_menu = dp.id_menu
			WHERE dp.id_pesanan = $1
			ORDER BY dp.id_detail
		`, idPesanan)

		if err != nil {
			log.Println("Gagal mengambil rincian transaksi:", err)
			http.Error(w, "Gagal mengambil rincian transaksi", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var item ItemDetail

			if err := rows.Scan(
				&item.Nama,
				&item.Harga,
				&item.Qty,
				&item.Subtotal,
			); err != nil {
				log.Println("Gagal membaca rincian transaksi:", err)
				http.Error(w, "Gagal membaca rincian transaksi", http.StatusInternalServerError)
				return
			}

			p.Items = append(p.Items, item)
		}

		if err := rows.Err(); err != nil {
			log.Println("Gagal membaca daftar rincian transaksi:", err)
			http.Error(w, "Gagal membaca rincian transaksi", http.StatusInternalServerError)
			return
		}

		// 6. Mengirim data ke template.
		data := map[string]any{
			"User": map[string]any{
				"Nama":  user.Username,
				"Email": user.Email,
				"Role":  user.Role,
			},
			"T":     p,
			"Aktif": "riwayat",
		}

		if err := renderer.RenderApp(w, "kasir/kasir_detail.html", data); err != nil {
			log.Println("Gagal menampilkan detail transaksi:", err)
			http.Error(w, "Terjadi kesalahan pada halaman detail transaksi", http.StatusInternalServerError)
		}
	})

	// Membatalkan pesanan oleh kasir.
	mux.HandleFunc("POST /transaksi/{id}/batal", func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("nara_session")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		session, err := authService.ValidateSession(r.Context(), cookie.Value)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		user, err := authRepo.GetUserByID(r.Context(), session.UserID)
		if err != nil || user.Role != "kasir" {
			http.Error(w, "Akses ditolak", http.StatusForbidden)
			return
		}

		idPesanan, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || idPesanan <= 0 {
			http.NotFound(w, r)
			return
		}

		alasan := strings.TrimSpace(r.FormValue("alasan_batal"))
		if alasan == "" {
			http.Error(w, "Alasan pembatalan wajib diisi", http.StatusBadRequest)
			return
		}

		if len(alasan) > 255 {
			http.Error(w, "Alasan pembatalan maksimal 255 karakter", http.StatusBadRequest)
			return
		}

		tag, err := pool.Exec(r.Context(), `
			UPDATE pesanan
			SET status_pesanan = 'DIBATALKAN',
				alasan_batal = $2,
				updated_at = NOW()
			WHERE id_pesanan = $1
			  AND status_pesanan IN ('MENUNGGU_KONFIRMASI', 'DIPROSES')
		`, idPesanan, alasan)

		if err != nil {
			log.Println("Gagal membatalkan pesanan:", err)
			http.Error(w, "Gagal membatalkan pesanan", http.StatusInternalServerError)
			return
		}

		if tag.RowsAffected() == 0 {
			http.Error(w, "Pesanan tidak ditemukan atau tidak dapat dibatalkan", http.StatusConflict)
			return
		}

		http.Redirect(w, r, "/kasir/riwayat", http.StatusSeeOther)
	})

	// Menandai pesanan sebagai selesai.
	mux.HandleFunc("POST /transaksi/{id}/selesai", func(w http.ResponseWriter, r *http.Request) {
		// 1. Memeriksa session.
		cookie, err := r.Cookie("nara_session")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		session, err := authService.ValidateSession(r.Context(), cookie.Value)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// 2. Memastikan pengguna adalah kasir.
		user, err := authRepo.GetUserByID(r.Context(), session.UserID)
		if err != nil || user.Role != "kasir" {
			http.Error(w, "Akses ditolak", http.StatusForbidden)
			return
		}

		// 3. Membaca ID pesanan.
		idPesanan, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || idPesanan <= 0 {
			http.NotFound(w, r)
			return
		}

		// 4. Mengubah status hanya jika pesanan sedang diproses.
		tag, err := pool.Exec(r.Context(), `
		UPDATE pesanan
		SET status_pesanan = 'SELESAI',
			status_pembayaran = CASE
				WHEN metode_pembayaran = 'CASH' THEN 'LUNAS'
				ELSE status_pembayaran
			END,
			updated_at = NOW()
		WHERE id_pesanan = $1
		AND status_pesanan = 'DIPROSES'
		`, idPesanan)

		if err != nil {
			log.Println("Gagal menyelesaikan pesanan:", err)
			http.Error(w, "Gagal menyelesaikan pesanan", http.StatusInternalServerError)
			return
		}

		if tag.RowsAffected() == 0 {
			http.Error(w, "Pesanan tidak ditemukan atau bukan berstatus DIPROSES", http.StatusConflict)
			return
		}

		// 5. Kembali ke halaman riwayat.
		http.Redirect(w, r, "/kasir/riwayat", http.StatusSeeOther)
	})

	// Memproses logout pengguna.
	mux.HandleFunc("POST /logout", func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("nara_session")

		if err == nil {
			// Menghapus session dari database.
			if err := authService.Logout(r.Context(), cookie.Value); err != nil {
				log.Println("Gagal menghapus session:", err)
			}
		}

		// Menghapus cookie session dari browser.
		http.SetCookie(w, &http.Cookie{
			Name:     "nara_session",
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   -1,
		})

		http.Redirect(w, r, "/login?peran=pembeli", http.StatusSeeOther)
	})

	log.Println("Server berjalan di :", port)

	log.Fatal(http.ListenAndServe(":"+port, mux))
}
