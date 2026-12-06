package shift

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/nara/narakitchen/internal/auth"
	"github.com/nara/narakitchen/internal/view"
)

type Handler struct {
	Repo        *Repository
	AuthService *auth.Service
	AuthRepo    *auth.Repository
	Renderer    *view.Renderer
}

func NewHandler(repo *Repository, authService *auth.Service, authRepo *auth.Repository, renderer *view.Renderer) *Handler {
	return &Handler{Repo: repo, AuthService: authService, AuthRepo: authRepo, Renderer: renderer}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /kasir/shift", h.index)
	mux.HandleFunc("GET /kasir/shift/data", h.data)
	mux.HandleFunc("POST /kasir/shift/buka", h.buka)
	mux.HandleFunc("POST /kasir/shift/tutup", h.tutup)
	mux.HandleFunc("POST /kasir/shift/admin/tambah", h.tambahAdmin)
	mux.HandleFunc("POST /kasir/shift/admin/ubah", h.ubahAdmin)
	mux.HandleFunc("POST /kasir/shift/admin/hapus", h.hapusAdmin)
}

func (h *Handler) getOperator(w http.ResponseWriter, r *http.Request) (*auth.User, bool) {
	cookie, err := r.Cookie("nara_session")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return nil, false
	}
	session, err := h.AuthService.ValidateSession(r.Context(), cookie.Value)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return nil, false
	}
	user, err := h.AuthRepo.GetUserByID(r.Context(), session.UserID)
	if err != nil {
		http.Error(w, "Pengguna tidak ditemukan", http.StatusInternalServerError)
		return nil, false
	}
	if user.Role != "kasir" && user.Role != "owner" {
		http.Error(w, "Akses ditolak", http.StatusForbidden)
		return nil, false
	}
	return user, true
}

func parseCashierFilter(r *http.Request, isOwner bool) (int, error) {
	if !isOwner {
		return 0, nil
	}
	raw := strings.TrimSpace(r.URL.Query().Get("admin_id"))
	if raw == "" || raw == "semua" {
		return 0, nil
	}
	id, err := strconv.Atoi(raw)
	if err != nil || id <= 0 {
		return 0, errors.New("filter admin tidak valid")
	}
	return id, nil
}

func (h *Handler) index(w http.ResponseWriter, r *http.Request) {
	user, ok := h.getOperator(w, r)
	if !ok {
		return
	}

	selectedID, err := parseCashierFilter(r, user.Role == "owner")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ownShift, err := h.Repo.GetActiveShift(r.Context(), user.ID)
	if err != nil {
		log.Println("Gagal mengambil shift pengguna:", err)
		http.Error(w, "Gagal mengambil data shift", http.StatusInternalServerError)
		return
	}

	var summary *Shift
	if ownShift != nil {
		summary, err = h.Repo.GetShiftSummary(r.Context(), ownShift.ID)
		if err != nil {
			log.Println("Gagal mengambil rekap shift:", err)
			http.Error(w, "Gagal mengambil rekap shift", http.StatusInternalServerError)
			return
		}
	}

	filterID := selectedID

	active, err := h.Repo.ListActiveShifts(r.Context(), filterID)
	if err != nil {
		log.Println("Gagal mengambil daftar shift aktif:", err)
		http.Error(w, "Gagal mengambil daftar shift", http.StatusInternalServerError)
		return
	}
	for i := range active {
		summary, summaryErr := h.Repo.GetShiftSummary(r.Context(), active[i].ID)
		if summaryErr != nil {
			log.Println("Gagal menghitung rekap shift aktif:", summaryErr)
			http.Error(w, "Gagal menghitung rekap shift", http.StatusInternalServerError)
			return
		}
		active[i] = *summary
	}

	history, err := h.Repo.ListRecentShifts(r.Context(), filterID, 20)
	if err != nil {
		log.Println("Gagal mengambil riwayat shift:", err)
		http.Error(w, "Gagal mengambil riwayat shift", http.StatusInternalServerError)
		return
	}
	for i := range history {
		summary, summaryErr := h.Repo.GetShiftSummary(r.Context(), history[i].ID)
		if summaryErr != nil {
			log.Println("Gagal menghitung rekap riwayat shift:", summaryErr)
			http.Error(w, "Gagal menghitung rekap riwayat shift", http.StatusInternalServerError)
			return
		}
		history[i] = *summary
	}

	cashiers, err := h.Repo.ListCashiers(r.Context())
	if err != nil {
		log.Println("Gagal mengambil daftar admin kasir:", err)
		http.Error(w, "Gagal mengambil daftar admin kasir", http.StatusInternalServerError)
		return
	}

	data := map[string]any{
		"User":            map[string]any{"Nama": user.Username, "Email": user.Email, "Role": user.Role},
		"Shift":           summary,
		"ActiveShifts":    active,
		"History":         history,
		"Cashiers":        cashiers,
		"SelectedAdminID": selectedID,
		"IsOwner":         user.Role == "owner",
		"Aktif":           "shift",
		"Galat":           r.URL.Query().Get("error"),
		"Pesan":           r.URL.Query().Get("status"),
	}
	if err := h.Renderer.RenderApp(w, "shift/index.html", data); err != nil {
		log.Println("Gagal menampilkan halaman shift:", err)
		http.Error(w, "Terjadi kesalahan pada halaman shift", http.StatusInternalServerError)
	}
}

func (h *Handler) data(w http.ResponseWriter, r *http.Request) {
	user, ok := h.getOperator(w, r)
	if !ok {
		return
	}
	targetID := 0
	if user.Role == "owner" {
		raw := strings.TrimSpace(r.URL.Query().Get("admin_id"))
		if raw != "" && raw != "semua" {
			id, err := strconv.Atoi(raw)
			if err != nil || id <= 0 {
				http.Error(w, "Filter admin tidak valid", http.StatusBadRequest)
				return
			}
			targetID = id
		} else {
			targetID = 0
		}
	}

	active, err := h.Repo.ListActiveShifts(r.Context(), targetID)
	if err != nil {
		http.Error(w, "Gagal mengambil data shift", http.StatusInternalServerError)
		return
	}

	type response struct {
		ActiveShifts []Shift `json:"active_shifts"`
		OwnShift     *Shift  `json:"own_shift"`
	}
	var own *Shift
	ownActive, err := h.Repo.GetActiveShift(r.Context(), user.ID)
	if err != nil {
		http.Error(w, "Gagal mengambil shift pribadi", http.StatusInternalServerError)
		return
	}
	if ownActive != nil {
		own, err = h.Repo.GetShiftSummary(r.Context(), ownActive.ID)
		if err != nil {
			http.Error(w, "Gagal mengambil rekap shift", http.StatusInternalServerError)
			return
		}
	}
	for i := range active {
		summary, err := h.Repo.GetShiftSummary(r.Context(), active[i].ID)
		if err != nil {
			http.Error(w, "Gagal menghitung rekap shift", http.StatusInternalServerError)
			return
		}
		active[i] = *summary
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(response{ActiveShifts: active, OwnShift: own})
}

func (h *Handler) buka(w http.ResponseWriter, r *http.Request) {
	user, ok := h.getOperator(w, r)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Form tidak valid", http.StatusBadRequest)
		return
	}
	modalAwal, err := strconv.Atoi(strings.TrimSpace(r.FormValue("modal_awal")))
	if err != nil || modalAwal < 0 {
		http.Error(w, "Modal awal harus berupa angka nol atau lebih", http.StatusBadRequest)
		return
	}
	adminKasirID, err := strconv.Atoi(strings.TrimSpace(r.FormValue("admin_kasir_id")))
	if err != nil || adminKasirID <= 0 {
		http.Error(w, "Pilih nama admin kasir yang bertugas", http.StatusBadRequest)
		return
	}
	active, err := h.Repo.GetActiveShift(r.Context(), user.ID)
	if err != nil {
		http.Error(w, "Gagal memeriksa shift aktif", http.StatusInternalServerError)
		return
	}
	if active != nil {
		http.Redirect(w, r, "/kasir/shift?error=Kamu+masih+memiliki+shift+aktif", http.StatusSeeOther)
		return
	}
	if _, err := h.Repo.StartShift(r.Context(), user.ID, adminKasirID, modalAwal); err != nil {
		log.Println("Gagal membuka shift:", err)
		http.Redirect(w, r, "/kasir/shift?error=Shift+gagal+dibuka.+Periksa+apakah+shift+aktif+masih+ada", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/kasir/shift?status=Shift+berhasil+dibuka", http.StatusSeeOther)
}

func (h *Handler) tutup(w http.ResponseWriter, r *http.Request) {
	user, ok := h.getOperator(w, r)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Form tidak valid", http.StatusBadRequest)
		return
	}
	shiftID, err := strconv.Atoi(r.FormValue("id_shift"))
	if err != nil || shiftID <= 0 {
		http.Error(w, "Shift tidak valid", http.StatusBadRequest)
		return
	}
	uangAkhir, err := strconv.Atoi(strings.TrimSpace(r.FormValue("uang_akhir_fisik")))
	if err != nil || uangAkhir < 0 {
		http.Error(w, "Uang akhir fisik harus berupa angka nol atau lebih", http.StatusBadRequest)
		return
	}
	catatan := strings.TrimSpace(r.FormValue("catatan_tutup"))
	if len(catatan) > 1000 {
		http.Error(w, "Catatan maksimal 1000 karakter", http.StatusBadRequest)
		return
	}
	err = h.Repo.CloseShift(r.Context(), shiftID, user.ID, uangAkhir, catatan)
	if err == pgx.ErrNoRows {
		http.Error(w, "Shift aktif tidak ditemukan atau bukan milik akun ini", http.StatusForbidden)
		return
	}
	if err != nil {
		log.Println("Gagal menutup shift:", err)
		http.Error(w, "Shift gagal ditutup. Silakan periksa kembali data dan coba lagi.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/kasir/shift?status=Shift+berhasil+ditutup", http.StatusSeeOther)
}

func (h *Handler) tambahAdmin(w http.ResponseWriter, r *http.Request) {
	user, ok := h.getOperator(w, r)
	if !ok {
		return
	}
	if user.Role != "owner" {
		http.Error(w, "Hanya owner yang dapat mengelola nama admin kasir", http.StatusForbidden)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Form tidak valid", http.StatusBadRequest)
		return
	}
	c := Cashier{
		Nama:         strings.TrimSpace(r.FormValue("nama_admin")),
		TanggalLahir: strings.TrimSpace(r.FormValue("tanggal_lahir")),
		Alamat:       strings.TrimSpace(r.FormValue("alamat")),
		NoHP:         strings.TrimSpace(r.FormValue("no_hp")),
		Email:        strings.TrimSpace(r.FormValue("email")),
	}
	if c.Nama == "" || len([]rune(c.Nama)) > 100 || len([]rune(c.Alamat)) > 500 ||
		len([]rune(c.NoHP)) > 30 || len([]rune(c.Email)) > 150 {
		http.Redirect(w, r, "/kasir/shift?error=Periksa+kembali+data+admin+kasir", http.StatusSeeOther)
		return
	}
	if err := h.Repo.AddCashier(r.Context(), c); err != nil {
		log.Println("Gagal menambah admin kasir:", err)
		http.Redirect(w, r, "/kasir/shift?error=Nama+admin+gagal+ditambahkan.+Pastikan+tidak+duplikat", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/kasir/shift?status=Nama+admin+kasir+berhasil+ditambahkan", http.StatusSeeOther)
}

func (h *Handler) ubahAdmin(w http.ResponseWriter, r *http.Request) {
	user, ok := h.getOperator(w, r)
	if !ok {
		return
	}
	if user.Role != "owner" {
		http.Error(w, "Hanya owner yang dapat mengelola data admin kasir", http.StatusForbidden)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Form tidak valid", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(r.FormValue("id_admin_kasir"))
	if err != nil || id <= 0 {
		http.Error(w, "Admin kasir tidak valid", http.StatusBadRequest)
		return
	}
	c := Cashier{
		Nama:         strings.TrimSpace(r.FormValue("nama_admin")),
		TanggalLahir: strings.TrimSpace(r.FormValue("tanggal_lahir")),
		Alamat:       strings.TrimSpace(r.FormValue("alamat")),
		NoHP:         strings.TrimSpace(r.FormValue("no_hp")),
		Email:        strings.TrimSpace(r.FormValue("email")),
	}
	if c.Nama == "" || len([]rune(c.Nama)) > 100 || len([]rune(c.Alamat)) > 500 ||
		len([]rune(c.NoHP)) > 30 || len([]rune(c.Email)) > 150 {
		http.Redirect(w, r, "/kasir/shift?error=Periksa+kembali+data+admin+kasir", http.StatusSeeOther)
		return
	}
	if err := h.Repo.UpdateCashier(r.Context(), id, c); err != nil {
		log.Println("Gagal memperbarui admin kasir:", err)
		http.Redirect(w, r, "/kasir/shift?error=Data+admin+kasir+gagal+diperbarui", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/kasir/shift?status=Data+admin+kasir+berhasil+diperbarui", http.StatusSeeOther)
}

func (h *Handler) hapusAdmin(w http.ResponseWriter, r *http.Request) {
	user, ok := h.getOperator(w, r)
	if !ok {
		return
	}
	if user.Role != "owner" {
		http.Error(w, "Hanya owner yang dapat mengelola nama admin kasir", http.StatusForbidden)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Form tidak valid", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(r.FormValue("id_admin_kasir"))
	if err != nil || id <= 0 {
		http.Error(w, "Nama admin tidak valid", http.StatusBadRequest)
		return
	}
	if err := h.Repo.DeactivateCashier(r.Context(), id); err != nil {
		log.Println("Gagal menonaktifkan admin kasir:", err)
		http.Redirect(w, r, "/kasir/shift?error=Nama+admin+tidak+dapat+dihapus+saat+sedang+bertugas", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/kasir/shift?status=Nama+admin+kasir+berhasil+dihapus", http.StatusSeeOther)
}
