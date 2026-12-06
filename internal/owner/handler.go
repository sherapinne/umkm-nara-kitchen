package owner

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nara/narakitchen/internal/auth"
	"github.com/nara/narakitchen/internal/view"
)

type Handler struct {
	db          *pgxpool.Pool
	authService *auth.Service
	authRepo    *auth.Repository
	renderer    *view.Renderer
}

func NewHandler(db *pgxpool.Pool, as *auth.Service, ar *auth.Repository, vr *view.Renderer) *Handler {
	return &Handler{db: db, authService: as, authRepo: ar, renderer: vr}
}

type userView struct{ Nama, Email, Role string }

func (h *Handler) current(w http.ResponseWriter, r *http.Request, roles ...string) (*auth.User, bool) {
	c, err := r.Cookie("nara_session")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return nil, false
	}
	s, err := h.authService.ValidateSession(r.Context(), c.Value)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return nil, false
	}
	u, err := h.authRepo.GetUserByID(r.Context(), s.UserID)
	if err != nil {
		http.Error(w, "Pengguna tidak ditemukan", 500)
		return nil, false
	}
	for _, role := range roles {
		if u.Role == role {
			return u, true
		}
	}
	http.Error(w, "Akses ditolak", http.StatusForbidden)
	return nil, false
}
func (h *Handler) render(w http.ResponseWriter, u *auth.User, page, active string, extra map[string]any) {
	d := map[string]any{"User": userView{u.Username, u.Email, u.Role}, "Aktif": active}
	for k, v := range extra {
		d[k] = v
	}
	if err := h.renderer.RenderApp(w, page, d); err != nil {
		log.Printf("render %s: %v", page, err)
		http.Error(w, "Terjadi kesalahan pada halaman", 500)
	}
}
func (h *Handler) Register(m *http.ServeMux) {
	m.HandleFunc("GET /owner", h.dashboard)
	m.HandleFunc("GET /laporan", h.report)
	m.HandleFunc("GET /menu", h.menu)
	m.HandleFunc("POST /menu/status", h.menuStatus)
	m.HandleFunc("POST /menu/tambah", h.menuAdd)
	m.HandleFunc("POST /menu/ubah", h.menuUpdate)
	m.HandleFunc("POST /menu/hapus", h.menuDelete)
	m.HandleFunc("GET /menu/{id}/bahan", h.menuMaterials)
	m.HandleFunc("POST /menu/{id}/bahan", h.saveMenuMaterials)
	m.HandleFunc("GET /stok", h.stock)
	m.HandleFunc("GET /stok/tambah", h.stockForm)
	m.HandleFunc("POST /stok/tambah", h.stockAdd)
	m.HandleFunc("POST /stok/bahan/tambah", h.materialAdd)
	m.HandleFunc("GET /stok/pemakaian", h.usageForm)
	m.HandleFunc("POST /stok/pemakaian", h.stockUse)
	m.HandleFunc("GET /stok/riwayat", h.stockHistory)
	m.HandleFunc("POST /notifikasi/{id}/baca", h.readNotification)
}

func (h *Handler) dashboard(w http.ResponseWriter, r *http.Request) {
	u, ok := h.current(w, r, "owner")
	if !ok {
		return
	}
	ctx := r.Context()
	var totalMenu, menuOff, totalBahan, stokMenipis, notif int
	var sales int64
	_ = h.db.QueryRow(ctx, `SELECT COUNT(*) FROM menu`).Scan(&totalMenu)
	_ = h.db.QueryRow(ctx, `SELECT COUNT(*) FROM menu WHERE tersedia=FALSE`).Scan(&menuOff)
	_ = h.db.QueryRow(ctx, `SELECT COUNT(*) FROM bahan_baku`).Scan(&totalBahan)
	_ = h.db.QueryRow(ctx, `SELECT COUNT(*) FROM bahan_baku b WHERE COALESCE((SELECT SUM(bb.jumlah_sisa) FROM batch_bahan bb WHERE bb.id_bahan=b.id_bahan),0)<=b.stok_minimum`).Scan(&stokMenipis)
	_ = h.db.QueryRow(ctx, `SELECT COALESCE(SUM(total_harga),0) FROM pesanan WHERE status_pembayaran='LUNAS' AND status_pesanan<>'DIBATALKAN' AND tanggal_pesanan::date=CURRENT_DATE`).Scan(&sales)
	_ = h.db.QueryRow(ctx, `SELECT COUNT(*) FROM notifikasi_owner WHERE dibaca_pada IS NULL`).Scan(&notif)
	rows, err := h.db.Query(ctx, `SELECT id_notifikasi,jenis,judul,pesan,dibuat_pada FROM notifikasi_owner ORDER BY dibuat_pada DESC LIMIT 8`)
	type Notice struct {
		ID                  int64
		Jenis, Judul, Pesan string
		Waktu               time.Time
	}
	var notices []Notice
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var n Notice
			if rows.Scan(&n.ID, &n.Jenis, &n.Judul, &n.Pesan, &n.Waktu) == nil {
				notices = append(notices, n)
			}
		}
	}
	type AnalitikRow struct {
		Nama   string
		Jumlah int
		Persen int
	}
	var menuAnalitik, saluranAnalitik []AnalitikRow
	if mRows, err := h.db.Query(ctx, `
		WITH tot AS (
			SELECT COALESCE(SUM(dp.jumlah), 0) AS total
			FROM detail_pesanan dp
			JOIN pesanan p ON p.id_pesanan = dp.id_pesanan
			WHERE p.status_pesanan <> 'DIBATALKAN'
		)
		SELECT m.nama_menu, SUM(dp.jumlah)::int AS qty,
		       COALESCE(ROUND(SUM(dp.jumlah) * 100.0 / NULLIF((SELECT total FROM tot), 0))::int, 0) AS persen
		FROM detail_pesanan dp
		JOIN menu m ON m.id_menu = dp.id_menu
		JOIN pesanan p ON p.id_pesanan = dp.id_pesanan
		WHERE p.status_pesanan <> 'DIBATALKAN'
		GROUP BY m.id_menu, m.nama_menu
		ORDER BY qty DESC, m.nama_menu ASC
		LIMIT 5
	`); err == nil {
		defer mRows.Close()
		for mRows.Next() {
			var a AnalitikRow
			if mRows.Scan(&a.Nama, &a.Jumlah, &a.Persen) == nil {
				menuAnalitik = append(menuAnalitik, a)
			}
		}
	}
	if sRows, err := h.db.Query(ctx, `
		WITH tot AS (
			SELECT COUNT(*) AS total
			FROM pesanan
			WHERE status_pesanan <> 'DIBATALKAN'
		)
		SELECT s.nama_saluran, COUNT(p.id_pesanan)::int AS qty,
		       COALESCE(ROUND(COUNT(p.id_pesanan) * 100.0 / NULLIF((SELECT total FROM tot), 0))::int, 0) AS persen
		FROM pesanan p
		JOIN saluran_pemesanan s ON s.id_saluran = p.id_saluran
		WHERE p.status_pesanan <> 'DIBATALKAN'
		GROUP BY s.id_saluran, s.nama_saluran
		ORDER BY qty DESC, s.nama_saluran ASC
	`); err == nil {
		defer sRows.Close()
		for sRows.Next() {
			var a AnalitikRow
			if sRows.Scan(&a.Nama, &a.Jumlah, &a.Persen) == nil {
				saluranAnalitik = append(saluranAnalitik, a)
			}
		}
	}
	h.render(w, u, "owner/dashboard.html", "dashboard", map[string]any{
		"TotalMenu":       totalMenu,
		"MenuOff":         menuOff,
		"TotalBahan":      totalBahan,
		"StokMenipis":     stokMenipis,
		"Penjualan":       sales,
		"JumlahNotif":     notif,
		"Notifikasi":      notices,
		"MenuAnalitik":    menuAnalitik,
		"SaluranAnalitik": saluranAnalitik,
	})
}
func (h *Handler) report(w http.ResponseWriter, r *http.Request) {
	u, ok := h.current(w, r, "owner")
	if !ok {
		return
	}
	tanggal := r.URL.Query().Get("tanggal")
	if tanggal == "" {
		tanggal = time.Now().Format("2006-01-02")
	}
	var sales int64
	var count int
	_ = h.db.QueryRow(r.Context(), `SELECT COALESCE(SUM(total_harga) FILTER(WHERE status_pembayaran='LUNAS'),0),COUNT(*) FROM pesanan WHERE tanggal_pesanan::date=$1 AND status_pesanan<>'DIBATALKAN'`, tanggal).Scan(&sales, &count)
	type Item struct {
		Nama  string
		Qty   int
		Total int64
	}
	rows, err := h.db.Query(r.Context(), `SELECT m.nama_menu,SUM(d.jumlah)::int,SUM(d.subtotal)::bigint FROM detail_pesanan d JOIN pesanan p ON p.id_pesanan=d.id_pesanan JOIN menu m ON m.id_menu=d.id_menu WHERE p.tanggal_pesanan::date=$1 AND p.status_pesanan<>'DIBATALKAN' GROUP BY m.nama_menu ORDER BY SUM(d.jumlah) DESC LIMIT 8`, tanggal)
	var best []Item
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var x Item
			if rows.Scan(&x.Nama, &x.Qty, &x.Total) == nil {
				best = append(best, x)
			}
		}
	}
	h.render(w, u, "laporan/laporan.html", "laporan", map[string]any{"L": map[string]any{"Tanggal": tanggal, "Penjualan": sales, "JmlPesanan": count, "Terlaris": best}})
}

type MenuItem struct {
	ID, IDKategori                          int
	Nama, Kategori, Deskripsi, Foto, Status string
	Harga                                   int
}
type Category struct {
	ID   int
	Nama string
}

func (h *Handler) menu(w http.ResponseWriter, r *http.Request) {
	u, ok := h.current(w, r, "owner", "kasir")
	if !ok {
		return
	}
	rows, err := h.db.Query(r.Context(), `SELECT m.id_menu,m.id_kategori,m.nama_menu,COALESCE(k.nama_kategori,''),COALESCE(m.deskripsi,''),m.harga,COALESCE(m.foto_url,''),CASE WHEN m.tersedia THEN 'TERSEDIA' ELSE 'TIDAK_TERSEDIA' END FROM menu m LEFT JOIN kategori_menu k ON k.id_kategori=m.id_kategori ORDER BY m.nama_menu`)
	if err != nil {
		log.Printf("ERROR mengambil menu: %v", err)
		http.Error(w, "Gagal mengambil menu", 500)
		return
	}
	defer rows.Close()
	var items []MenuItem
	for rows.Next() {
		var x MenuItem
		if rows.Scan(&x.ID, &x.IDKategori, &x.Nama, &x.Kategori, &x.Deskripsi, &x.Harga, &x.Foto, &x.Status) == nil {
			items = append(items, x)
		}
	}
	cats := []Category{}
	cr, err := h.db.Query(r.Context(), `SELECT id_kategori,nama_kategori FROM kategori_menu ORDER BY nama_kategori`)
	if err == nil {
		defer cr.Close()
		for cr.Next() {
			var c Category
			if cr.Scan(&c.ID, &c.Nama) == nil {
				cats = append(cats, c)
			}
		}
	}
	h.render(w, u, "menu/list.html", "menu", map[string]any{"Menu": items, "Kategori": cats, "Owner": u.Role == "owner", "Pesan": r.URL.Query().Get("pesan")})
}
func (h *Handler) menuStatus(w http.ResponseWriter, r *http.Request) {
	u, ok := h.current(w, r, "owner", "kasir")
	if !ok {
		return
	}
	id, _ := strconv.Atoi(r.FormValue("id"))
	status := r.FormValue("status")
	alasan := strings.TrimSpace(r.FormValue("alasan"))
	if id <= 0 || (status != "TERSEDIA" && status != "TIDAK_TERSEDIA") {
		http.Error(w, "Data tidak valid", 400)
		return
	}
	tx, err := h.db.Begin(r.Context())
	if err != nil {
		http.Error(w, "Gagal memproses", 500)
		return
	}
	defer tx.Rollback(r.Context())
	var before string
	err = tx.QueryRow(r.Context(), `SELECT CASE WHEN tersedia THEN 'TERSEDIA' ELSE 'TIDAK_TERSEDIA' END FROM menu WHERE id_menu=$1 FOR UPDATE`, id).Scan(&before)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if _, err = tx.Exec(r.Context(), `UPDATE menu SET tersedia=($2='TERSEDIA') WHERE id_menu=$1`, id, status); err != nil {
		http.Error(w, "Gagal memperbarui menu", 500)
		return
	}
	if before != status {
		_, err = tx.Exec(r.Context(), `INSERT INTO perubahan_status_menu(id_menu,id_user,status_sebelum,status_sesudah,alasan) VALUES($1,$2,$3,$4,$5)`, id, u.ID, before, status, nilIfBlank(alasan))
		if err != nil {
			http.Error(w, "Gagal mencatat perubahan", 500)
			return
		}
		var name string
		_ = tx.QueryRow(r.Context(), `SELECT nama_menu FROM menu WHERE id_menu=$1`, id).Scan(&name)
		_, err = tx.Exec(r.Context(), `INSERT INTO notifikasi_owner(jenis,judul,pesan,id_menu,id_user) VALUES('MENU_STATUS',$1,$2,$3,$4)`, `Status menu berubah: `+name, fmt.Sprintf("%s mengubah %s menjadi %s. %s", u.Username, name, status, alasan), id, u.ID)
		if err != nil {
			http.Error(w, "Gagal membuat notifikasi", 500)
			return
		}
	}
	if err = tx.Commit(r.Context()); err != nil {
		http.Error(w, "Gagal menyimpan", 500)
		return
	}
	http.Redirect(w, r, "/menu?pesan=Status+menu+diperbarui", http.StatusSeeOther)
}
func nilIfBlank(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return strings.TrimSpace(s)
}
func (h *Handler) menuAdd(w http.ResponseWriter, r *http.Request) {
	u, ok := h.current(w, r, "owner")
	if !ok {
		return
	}
	id, _ := strconv.Atoi(r.FormValue("kategori"))
	price, _ := strconv.Atoi(r.FormValue("harga"))
	name := strings.TrimSpace(r.FormValue("nama"))
	if id <= 0 || price < 0 || name == "" {
		http.Error(w, "Nama, kategori, dan harga wajib valid", 400)
		return
	}
	_, err := h.db.Exec(r.Context(), `INSERT INTO menu(id_kategori,nama_menu,deskripsi,harga,tersedia) VALUES($1,$2,$3,$4,TRUE)`, id, name, nilIfBlank(r.FormValue("deskripsi")), price)
	if err != nil {
		log.Printf("menu add user %d: %v", u.ID, err)
		http.Error(w, "Gagal menambahkan menu. Pastikan nama menu belum digunakan.", 400)
		return
	}
	http.Redirect(w, r, "/menu?pesan=Menu+ditambahkan", 303)
}
func (h *Handler) menuUpdate(w http.ResponseWriter, r *http.Request) {
	_, ok := h.current(w, r, "owner")
	if !ok {
		return
	}
	id, _ := strconv.Atoi(r.FormValue("id"))
	cat, _ := strconv.Atoi(r.FormValue("kategori"))
	price, _ := strconv.Atoi(r.FormValue("harga"))
	if id <= 0 || cat <= 0 || price < 0 || strings.TrimSpace(r.FormValue("nama")) == "" {
		http.Error(w, "Data menu tidak valid", 400)
		return
	}
	_, err := h.db.Exec(r.Context(), `UPDATE menu SET id_kategori=$2,nama_menu=$3,deskripsi=$4,harga=$5 WHERE id_menu=$1`, id, cat, strings.TrimSpace(r.FormValue("nama")), nilIfBlank(r.FormValue("deskripsi")), price)
	if err != nil {
		http.Error(w, "Gagal memperbarui menu", 400)
		return
	}
	http.Redirect(w, r, "/menu?pesan=Menu+diperbarui", 303)
}
func (h *Handler) menuMaterials(w http.ResponseWriter, r *http.Request) {
	u, ok := h.current(w, r, "owner")
	if !ok {
		return
	}
	id, _ := strconv.Atoi(r.PathValue("id"))
	if id <= 0 {
		http.NotFound(w, r)
		return
	}
	var menuName string
	if err := h.db.QueryRow(r.Context(), `SELECT nama_menu FROM menu WHERE id_menu=$1`, id).Scan(&menuName); err != nil {
		http.NotFound(w, r)
		return
	}
	rows, err := h.db.Query(r.Context(), `SELECT b.id_bahan,b.nama_bahan,b.satuan,EXISTS(SELECT 1 FROM menu_bahan mb WHERE mb.id_menu=$1 AND mb.id_bahan=b.id_bahan) FROM bahan_baku b ORDER BY b.nama_bahan`, id)
	if err != nil {
		http.Error(w, "Gagal mengambil bahan", 500)
		return
	}
	defer rows.Close()
	type Material struct {
		ID           int
		Nama, Satuan string
		Dipilih      bool
	}
	var items []Material
	for rows.Next() {
		var x Material
		if rows.Scan(&x.ID, &x.Nama, &x.Satuan, &x.Dipilih) == nil {
			items = append(items, x)
		}
	}
	h.render(w, u, "menu/bahan.html", "menu", map[string]any{"MenuID": id, "MenuNama": menuName, "Bahan": items})
}
func (h *Handler) saveMenuMaterials(w http.ResponseWriter, r *http.Request) {
	_, ok := h.current(w, r, "owner")
	if !ok {
		return
	}
	id, _ := strconv.Atoi(r.PathValue("id"))
	if id <= 0 {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	tx, err := h.db.Begin(ctx)
	if err != nil {
		http.Error(w, "Gagal menyimpan", 500)
		return
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `DELETE FROM menu_bahan WHERE id_menu=$1`, id); err != nil {
		http.Error(w, "Gagal menyimpan relasi", 500)
		return
	}
	for _, raw := range r.Form["id_bahan"] {
		bid, e := strconv.Atoi(raw)
		if e != nil || bid <= 0 {
			continue
		}
		if _, err = tx.Exec(ctx, `INSERT INTO menu_bahan(id_menu,id_bahan) VALUES($1,$2) ON CONFLICT DO NOTHING`, id, bid); err != nil {
			http.Error(w, "Gagal menyimpan bahan menu", 500)
			return
		}
	}
	if err = tx.Commit(ctx); err != nil {
		http.Error(w, "Gagal menyimpan", 500)
		return
	}
	http.Redirect(w, r, "/menu?pesan=Relasi+bahan+menu+diperbarui", 303)
}

func (h *Handler) menuDelete(w http.ResponseWriter, r *http.Request) {
	_, ok := h.current(w, r, "owner")
	if !ok {
		return
	}
	id, _ := strconv.Atoi(r.FormValue("id"))
	if id <= 0 {
		http.Error(w, "ID tidak valid", 400)
		return
	}
	_, err := h.db.Exec(r.Context(), `UPDATE menu SET tersedia=FALSE WHERE id_menu=$1`, id)
	if err != nil {
		http.Error(w, "Gagal menonaktifkan menu", 400)
		return
	}
	http.Redirect(w, r, "/menu?pesan=Menu+dinonaktifkan", 303)
}

type StockItem struct {
	ID                   int
	Nama, Satuan, Status string
	Jumlah, Minimum      float64
	BatchAktif           int
	Expiry               *time.Time
}

func (h *Handler) stock(w http.ResponseWriter, r *http.Request) {
	u, ok := h.current(w, r, "owner", "kasir")
	if !ok {
		return
	}
	rows, err := h.db.Query(r.Context(), `SELECT b.id_bahan,b.nama_bahan,b.satuan,COALESCE(SUM(bb.jumlah_sisa),0)::float8,b.stok_minimum,CASE WHEN COALESCE(SUM(bb.jumlah_sisa),0)<=0 THEN 'HABIS' WHEN COALESCE(SUM(bb.jumlah_sisa),0)<=b.stok_minimum THEN 'MENIPIS' ELSE 'TERSEDIA' END,COUNT(bb.id_batch) FILTER(WHERE bb.jumlah_sisa>0)::int,MIN(bb.tanggal_kedaluwarsa) FILTER(WHERE bb.jumlah_sisa>0 AND bb.tanggal_kedaluwarsa IS NOT NULL) FROM bahan_baku b LEFT JOIN batch_bahan bb ON bb.id_bahan=b.id_bahan GROUP BY b.id_bahan,b.nama_bahan,b.satuan,b.stok_minimum ORDER BY b.nama_bahan`)
	if err != nil {
		log.Printf("ERROR mengambil stok: %v", err)
		http.Error(w, "Gagal mengambil stok", 500)
		return
	}
	defer rows.Close()
	var items []StockItem
	var total, menipis, habis int
	for rows.Next() {
		var x StockItem
		if rows.Scan(&x.ID, &x.Nama, &x.Satuan, &x.Jumlah, &x.Minimum, &x.Status, &x.BatchAktif, &x.Expiry) == nil {
			items = append(items, x)
			total++
			if x.Jumlah <= 0 {
				habis++
			} else if x.Jumlah <= x.Minimum {
				menipis++
			}
		}
	}
	h.render(w, u, "stok/list.html", "stok", map[string]any{"Bahan": items, "TotalBahan": total, "Menipis": menipis, "Habis": habis, "Owner": u.Role == "owner", "Pesan": r.URL.Query().Get("pesan")})
}
func (h *Handler) stockForm(w http.ResponseWriter, r *http.Request) {
	u, ok := h.current(w, r, "owner", "kasir")
	if !ok {
		return
	}
	var bahan []StockItem
	rows, err := h.db.Query(r.Context(), `SELECT b.id_bahan,b.nama_bahan,b.satuan,COALESCE((SELECT SUM(bb.jumlah_sisa) FROM batch_bahan bb WHERE bb.id_bahan=b.id_bahan),0)::float8,b.stok_minimum,CASE WHEN COALESCE((SELECT SUM(bb.jumlah_sisa) FROM batch_bahan bb WHERE bb.id_bahan=b.id_bahan),0)<=0 THEN 'HABIS' WHEN COALESCE((SELECT SUM(bb.jumlah_sisa) FROM batch_bahan bb WHERE bb.id_bahan=b.id_bahan),0)<=b.stok_minimum THEN 'MENIPIS' ELSE 'TERSEDIA' END,0::int,NULL::date FROM bahan_baku b ORDER BY b.nama_bahan`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var x StockItem
			_ = rows.Scan(&x.ID, &x.Nama, &x.Satuan, &x.Jumlah, &x.Minimum, &x.Status, &x.BatchAktif, &x.Expiry)
			bahan = append(bahan, x)
		}
	}
	h.render(w, u, "stok/form.html", "stok", map[string]any{"Bahan": bahan, "Mode": "MASUK"})
}
func (h *Handler) materialAdd(w http.ResponseWriter, r *http.Request) {
	_, ok := h.current(w, r, "owner")
	if !ok {
		return
	}
	name := strings.TrimSpace(r.FormValue("nama_bahan"))
	unit := strings.TrimSpace(r.FormValue("satuan"))
	minimum, err := strconv.ParseFloat(strings.ReplaceAll(r.FormValue("stok_minimum"), ",", "."), 64)
	if name == "" || unit == "" || err != nil || minimum < 0 {
		http.Error(w, "Data bahan tidak valid", 400)
		return
	}
	_, err = h.db.Exec(r.Context(), `INSERT INTO bahan_baku(nama_bahan,satuan,stok_minimum) VALUES($1,$2,$3)`, name, unit, minimum)
	if err != nil {
		http.Error(w, "Gagal menambahkan bahan. Pastikan nama belum digunakan.", 400)
		return
	}
	http.Redirect(w, r, "/stok?pesan=Bahan+baru+ditambahkan", 303)
}

func (h *Handler) stockAdd(w http.ResponseWriter, r *http.Request) {
	u, ok := h.current(w, r, "owner", "kasir")
	if !ok {
		return
	}
	id, _ := strconv.Atoi(r.FormValue("id_bahan"))
	qty, e1 := strconv.ParseFloat(strings.ReplaceAll(r.FormValue("jumlah"), ",", "."), 64)
	price, _ := strconv.Atoi(r.FormValue("harga_beli"))
	if id <= 0 || e1 != nil || qty <= 0 || price < 0 {
		http.Error(w, "Data restock tidak valid", 400)
		return
	}
	ctx := r.Context()
	tx, err := h.db.Begin(ctx)
	if err != nil {
		http.Error(w, "Gagal memulai transaksi", 500)
		return
	}
	defer tx.Rollback(ctx)
	var name, unit string
	if err = tx.QueryRow(ctx, `SELECT nama_bahan,satuan FROM bahan_baku WHERE id_bahan=$1 FOR UPDATE`, id).Scan(&name, &unit); err != nil {
		http.NotFound(w, r)
		return
	}
	var expiry any
	if v := r.FormValue("tanggal_kedaluwarsa"); v != "" {
		t, e := time.Parse("2006-01-02", v)
		if e != nil {
			http.Error(w, "Tanggal kedaluwarsa tidak valid", 400)
			return
		}
		expiry = t
	}
	var batch int
	err = tx.QueryRow(ctx, `INSERT INTO batch_bahan(id_bahan,tanggal_kedaluwarsa,jumlah_awal,jumlah_sisa,harga_beli,id_user_pencatat,catatan) VALUES($1,$2,$3,$3,$4,$5,$6) RETURNING id_batch`, id, expiry, qty, price, u.ID, nilIfBlank(r.FormValue("catatan"))).Scan(&batch)
	if err != nil {
		http.Error(w, "Gagal menyimpan batch: "+err.Error(), 400)
		return
	}
	_, err = tx.Exec(ctx, `INSERT INTO stok_masuk_keluar(id_batch,id_user,jenis_mutasi,jumlah,keterangan) VALUES($1,$2,'MASUK',$3,$4)`, batch, u.ID, qty, nilIfBlank(r.FormValue("catatan")))
	if err != nil {
		http.Error(w, "Gagal mencatat stok masuk", 500)
		return
	}
	var old float64
	if err = tx.QueryRow(ctx, `SELECT COALESCE(SUM(jumlah_sisa),0)::float8 FROM batch_bahan WHERE id_bahan=$1`, id).Scan(&old); err != nil {
		http.Error(w, "Gagal menghitung stok", 500)
		return
	}
	newTotal := old
	_, err = tx.Exec(ctx, `INSERT INTO notifikasi_owner(jenis,judul,pesan,id_bahan,id_user) VALUES('RESTOCK',$1,$2,$3,$4)`, `Restock: `+name, fmt.Sprintf("%s mencatat pembelian %.3f %s. Total stok sekarang %.3f %s; biaya Rp %d.", u.Username, qty, unit, newTotal, unit, price), id, u.ID)
	if err != nil {
		http.Error(w, "Gagal membuat notifikasi", 500)
		return
	}
	if err = tx.Commit(ctx); err != nil {
		http.Error(w, "Gagal menyimpan restock", 500)
		return
	}
	http.Redirect(w, r, "/stok?pesan=Restock+berhasil+dicatat", 303)
}
func (h *Handler) usageForm(w http.ResponseWriter, r *http.Request) {
	u, ok := h.current(w, r, "owner", "kasir")
	if !ok {
		return
	}
	rows, err := h.db.Query(r.Context(), `SELECT b.id_bahan,b.nama_bahan,b.satuan,COALESCE((SELECT SUM(bb.jumlah_sisa) FROM batch_bahan bb WHERE bb.id_bahan=b.id_bahan),0)::float8,b.stok_minimum,CASE WHEN COALESCE((SELECT SUM(bb.jumlah_sisa) FROM batch_bahan bb WHERE bb.id_bahan=b.id_bahan),0)<=0 THEN 'HABIS' WHEN COALESCE((SELECT SUM(bb.jumlah_sisa) FROM batch_bahan bb WHERE bb.id_bahan=b.id_bahan),0)<=b.stok_minimum THEN 'MENIPIS' ELSE 'TERSEDIA' END,0::int,NULL::date FROM bahan_baku b ORDER BY b.nama_bahan`)
	var items []StockItem
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var x StockItem
			_ = rows.Scan(&x.ID, &x.Nama, &x.Satuan, &x.Jumlah, &x.Minimum, &x.Status, &x.BatchAktif, &x.Expiry)
			items = append(items, x)
		}
	}
	h.render(w, u, "stok/pemakaian.html", "stok", map[string]any{"Bahan": items})
}
func (h *Handler) stockUse(w http.ResponseWriter, r *http.Request) {
	u, ok := h.current(w, r, "owner", "kasir")
	if !ok {
		return
	}
	id, _ := strconv.Atoi(r.FormValue("id_bahan"))
	qty, err := strconv.ParseFloat(strings.ReplaceAll(r.FormValue("jumlah"), ",", "."), 64)
	if id <= 0 || err != nil || qty <= 0 {
		http.Error(w, "Jumlah pemakaian tidak valid", 400)
		return
	}
	ctx := r.Context()
	tx, err := h.db.Begin(ctx)
	if err != nil {
		http.Error(w, "Gagal memulai transaksi", 500)
		return
	}
	defer tx.Rollback(ctx)
	var name, unit string
	if err = tx.QueryRow(ctx, `SELECT nama_bahan,satuan FROM bahan_baku WHERE id_bahan=$1 FOR UPDATE`, id).Scan(&name, &unit); err != nil {
		http.NotFound(w, r)
		return
	}
	var total float64
	if err = tx.QueryRow(ctx, `SELECT COALESCE(SUM(jumlah_sisa),0)::float8 FROM batch_bahan WHERE id_bahan=$1`, id).Scan(&total); err != nil {
		http.Error(w, "Gagal menghitung stok", 500)
		return
	}
	if qty > total {
		http.Error(w, "Pemakaian melebihi stok tersedia", 400)
		return
	}
	// FEFO: tanggal kedaluwarsa paling dekat dipakai lebih dahulu; batch tanpa ED diurutkan terakhir.
	rows, err := tx.Query(ctx, `SELECT id_batch,jumlah_sisa FROM batch_bahan WHERE id_bahan=$1 AND jumlah_sisa>0 AND (tanggal_kedaluwarsa IS NULL OR tanggal_kedaluwarsa::date>=CURRENT_DATE) ORDER BY tanggal_kedaluwarsa ASC NULLS LAST,tanggal_masuk ASC,id_batch ASC FOR UPDATE`, id)
	if err != nil {
		http.Error(w, "Gagal mengambil batch", 500)
		return
	}
	type Batch struct {
		ID   int
		Sisa float64
	}
	var batches []Batch
	for rows.Next() {
		var b Batch
		if rows.Scan(&b.ID, &b.Sisa) == nil {
			batches = append(batches, b)
		}
	}
	rows.Close()
	remaining := qty
	for _, b := range batches {
		if remaining <= 0 {
			break
		}
		take := b.Sisa
		if take > remaining {
			take = remaining
		}
		_, err = tx.Exec(ctx, `UPDATE batch_bahan SET jumlah_sisa=jumlah_sisa-$2 WHERE id_batch=$1`, b.ID, take)
		if err != nil {
			http.Error(w, "Gagal mengurangi batch", 500)
			return
		}
		_, err = tx.Exec(ctx, `INSERT INTO stok_masuk_keluar(id_batch,id_user,jenis_mutasi,jumlah,keterangan) VALUES($1,$2,'KELUAR',-$3,$4)`, b.ID, u.ID, take, nilIfBlank(r.FormValue("keterangan")))
		if err != nil {
			http.Error(w, "Gagal mencatat pemakaian", 500)
			return
		}
		remaining -= take
	}
	if remaining > 0 {
		http.Error(w, "Stok batch yang belum kedaluwarsa tidak mencukupi", 400)
		return
	}
	newTotal := total - qty
	if newTotal <= 0 {
		_, err = tx.Exec(ctx, `INSERT INTO notifikasi_owner(jenis,judul,pesan,id_bahan,id_user) VALUES('STOK_HABIS',$1,$2,$3,$4)`, `Bahan habis: `+name, fmt.Sprintf("Stok %s habis setelah dicatat oleh %s. Periksa menu yang terkait.", name, u.Username), id, u.ID)
		if err != nil {
			http.Error(w, "Gagal membuat notifikasi", 500)
			return
		}
		menuRows, e := tx.Query(ctx, `SELECT m.id_menu,m.nama_menu FROM menu_bahan mb JOIN menu m ON m.id_menu=mb.id_menu WHERE mb.id_bahan=$1 AND m.tersedia=TRUE`, id)
		if e == nil {
			type Affected struct {
				ID   int
				Name string
			}
			var affected []Affected
			for menuRows.Next() {
				var a Affected
				if menuRows.Scan(&a.ID, &a.Name) == nil {
					affected = append(affected, a)
				}
			}
			menuRows.Close()
			for _, a := range affected {
				_, e = tx.Exec(ctx, `INSERT INTO notifikasi_owner(jenis,judul,pesan,id_bahan,id_menu,id_user) VALUES('MENU_TERDAMPAK',$1,$2,$3,$4,$5)`, `Periksa ketersediaan menu: `+a.Name, fmt.Sprintf("Bahan %s habis; menu %s menggunakan bahan ini. Admin kasir perlu mengonfirmasi ketersediaannya.", name, a.Name), id, a.ID, u.ID)
				if e != nil {
					http.Error(w, "Gagal membuat notifikasi menu", 500)
					return
				}
			}
		}
	}
	if err = tx.Commit(ctx); err != nil {
		http.Error(w, "Gagal menyimpan pemakaian stok", 500)
		return
	}
	http.Redirect(w, r, "/stok?pesan=Pemakaian+stok+berhasil+dicatat", 303)
}

type Movement struct {
	Nama, Petugas, Jenis, Keterangan string
	Jumlah                           float64
	Waktu                            time.Time
}

func (h *Handler) stockHistory(w http.ResponseWriter, r *http.Request) {
	u, ok := h.current(w, r, "owner", "kasir")
	if !ok {
		return
	}
	rows, err := h.db.Query(r.Context(), `SELECT b.nama_bahan,u.username,s.jenis_mutasi,s.jumlah,s.created_at,COALESCE(s.keterangan,'') FROM stok_masuk_keluar s JOIN batch_bahan bb ON bb.id_batch=s.id_batch JOIN bahan_baku b ON b.id_bahan=bb.id_bahan JOIN users u ON u.id_user=s.id_user ORDER BY s.created_at DESC LIMIT 150`)
	if err != nil {
		http.Error(w, "Gagal mengambil riwayat", 500)
		return
	}
	defer rows.Close()
	var items []Movement
	for rows.Next() {
		var x Movement
		if rows.Scan(&x.Nama, &x.Petugas, &x.Jenis, &x.Jumlah, &x.Waktu, &x.Keterangan) == nil {
			items = append(items, x)
		}
	}
	h.render(w, u, "stok/detail.html", "stok", map[string]any{"Riwayat": items})
}
func (h *Handler) readNotification(w http.ResponseWriter, r *http.Request) {
	_, ok := h.current(w, r, "owner")
	if !ok {
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if id > 0 {
		_, _ = h.db.Exec(r.Context(), `UPDATE notifikasi_owner SET dibaca_pada=NOW() WHERE id_notifikasi=$1`, id)
	}
	http.Redirect(w, r, "/owner", 303)
}
