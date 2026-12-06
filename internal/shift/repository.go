package shift

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ DB *pgxpool.Pool }

type Shift struct {
	ID                int        `json:"id"`
	UserID            int        `json:"user_id"`
	AdminKasirID      int        `json:"admin_kasir_id"`
	NamaKasir         string     `json:"nama_kasir"`
	WaktuMulai        time.Time  `json:"waktu_mulai"`
	ModalAwal         int        `json:"modal_awal"`
	WaktuSelesai      *time.Time `json:"waktu_selesai,omitempty"`
	UangAkhirFisik    *int       `json:"uang_akhir_fisik,omitempty"`
	KasSeharusnya     *int       `json:"kas_seharusnya,omitempty"`
	SelisihKas        *int       `json:"selisih_kas,omitempty"`
	Status            string     `json:"status"`
	CatatanTutup      *string    `json:"catatan_tutup,omitempty"`
	JumlahTransaksi   int        `json:"jumlah_transaksi"`
	TotalPenjualan    int64      `json:"total_penjualan"`
	PenjualanTunai    int64      `json:"penjualan_tunai"`
	PenjualanNonTunai int64      `json:"penjualan_non_tunai"`
}

type Cashier struct {
	ID           int
	Nama         string
	TanggalLahir string
	Usia         int
	Alamat       string
	NoHP         string
	Email        string
}

func (r *Repository) GetActiveShift(ctx context.Context, userID int) (*Shift, error) {
	var s Shift
	err := r.DB.QueryRow(ctx, `
		SELECT s.id_shift, s.id_user, COALESCE(a.nama_admin, u.username), s.waktu_mulai, s.modal_awal, s.status,
		       COALESCE(s.id_admin_kasir, 0)
		FROM shift_kasir s JOIN users u ON u.id_user=s.id_user
		LEFT JOIN admin_kasir a ON a.id_admin_kasir=s.id_admin_kasir
		WHERE s.id_user=$1 AND s.status='AKTIF'`, userID).
		Scan(&s.ID, &s.UserID, &s.NamaKasir, &s.WaktuMulai, &s.ModalAwal, &s.Status, &s.AdminKasirID)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *Repository) StartShift(ctx context.Context, userID, adminKasirID, modalAwal int) (int, error) {
	var id int
	err := r.DB.QueryRow(ctx, `INSERT INTO shift_kasir (id_user,id_admin_kasir,modal_awal)
		SELECT $1,a.id_admin_kasir,$3 FROM admin_kasir a WHERE a.id_admin_kasir=$2 AND a.aktif=TRUE
		RETURNING id_shift`, userID, adminKasirID, modalAwal).Scan(&id)
	return id, err
}

func (r *Repository) ListCashiers(ctx context.Context) ([]Cashier, error) {
	rows, err := r.DB.Query(ctx, `
		SELECT id_admin_kasir, nama_admin,
		       COALESCE(TO_CHAR(tanggal_lahir, 'YYYY-MM-DD'), ''),
		       COALESCE(EXTRACT(YEAR FROM AGE(CURRENT_DATE, tanggal_lahir))::INT, 0),
		       COALESCE(alamat, ''), COALESCE(no_hp, ''), COALESCE(email, '')
		FROM admin_kasir
		WHERE aktif=TRUE
		ORDER BY nama_admin
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Cashier, 0)
	for rows.Next() {
		var c Cashier
		if err := rows.Scan(&c.ID, &c.Nama, &c.TanggalLahir, &c.Usia, &c.Alamat, &c.NoHP, &c.Email); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *Repository) AddCashier(ctx context.Context, c Cashier) error {
	_, err := r.DB.Exec(ctx, `
		INSERT INTO admin_kasir(nama_admin, tanggal_lahir, alamat, no_hp, email)
		VALUES($1, NULLIF($2, '')::DATE, NULLIF($3, ''), NULLIF($4, ''), NULLIF($5, ''))
	`, strings.TrimSpace(c.Nama), strings.TrimSpace(c.TanggalLahir),
		strings.TrimSpace(c.Alamat), strings.TrimSpace(c.NoHP), strings.TrimSpace(c.Email))
	return err
}

func (r *Repository) UpdateCashier(ctx context.Context, id int, c Cashier) error {
	tag, err := r.DB.Exec(ctx, `
		UPDATE admin_kasir
		SET nama_admin=$2, tanggal_lahir=NULLIF($3, '')::DATE,
		    alamat=NULLIF($4, ''), no_hp=NULLIF($5, ''), email=NULLIF($6, '')
		WHERE id_admin_kasir=$1 AND aktif=TRUE
	`, id, strings.TrimSpace(c.Nama), strings.TrimSpace(c.TanggalLahir),
		strings.TrimSpace(c.Alamat), strings.TrimSpace(c.NoHP), strings.TrimSpace(c.Email))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
func (r *Repository) DeactivateCashier(ctx context.Context, id int) error {
	_, err := r.DB.Exec(ctx, `UPDATE admin_kasir SET aktif=FALSE WHERE id_admin_kasir=$1 AND NOT EXISTS
		(SELECT 1 FROM shift_kasir WHERE id_admin_kasir=$1 AND status='AKTIF')`, id)
	return err
}

const summarySelect = `
SELECT s.id_shift,s.id_user,COALESCE(a.nama_admin,u.username),s.waktu_mulai,s.modal_awal,
 s.waktu_selesai,s.uang_akhir_fisik,s.kas_seharusnya,s.selisih_kas,s.status,s.catatan_tutup,
 COUNT(p.id_pesanan) FILTER(WHERE p.status_pesanan<>'DIBATALKAN')::INT,
 COALESCE(SUM(p.total_harga) FILTER(WHERE p.status_pesanan<>'DIBATALKAN' AND p.status_pembayaran='LUNAS'),0)::BIGINT,
 COALESCE(SUM(p.total_harga) FILTER(WHERE p.status_pesanan<>'DIBATALKAN' AND p.status_pembayaran='LUNAS' AND UPPER(p.metode_pembayaran) IN('TUNAI','CASH')),0)::BIGINT,
 COALESCE(SUM(p.total_harga) FILTER(WHERE p.status_pesanan<>'DIBATALKAN' AND p.status_pembayaran='LUNAS' AND UPPER(p.metode_pembayaran) NOT IN('TUNAI','CASH')),0)::BIGINT
FROM shift_kasir s JOIN users u ON u.id_user=s.id_user
LEFT JOIN admin_kasir a ON a.id_admin_kasir=s.id_admin_kasir
LEFT JOIN pesanan p ON p.id_shift=s.id_shift
WHERE s.id_shift=$1 GROUP BY s.id_shift,u.username,a.nama_admin`

func scanSummary(row pgx.Row) (*Shift, error) {
	var s Shift
	err := row.Scan(&s.ID, &s.UserID, &s.NamaKasir, &s.WaktuMulai, &s.ModalAwal, &s.WaktuSelesai, &s.UangAkhirFisik, &s.KasSeharusnya, &s.SelisihKas, &s.Status, &s.CatatanTutup, &s.JumlahTransaksi, &s.TotalPenjualan, &s.PenjualanTunai, &s.PenjualanNonTunai)
	if err != nil {
		return nil, err
	}
	return &s, nil
}
func (r *Repository) GetShiftSummary(ctx context.Context, id int) (*Shift, error) {
	return scanSummary(r.DB.QueryRow(ctx, summarySelect, id))
}

func (r *Repository) ListActiveShifts(ctx context.Context, adminID int) ([]Shift, error) {
	rows, err := r.DB.Query(ctx, `SELECT s.id_shift,s.id_user,COALESCE(a.nama_admin,u.username),s.waktu_mulai,s.modal_awal,s.status,COALESCE(s.id_admin_kasir,0)
	FROM shift_kasir s JOIN users u ON u.id_user=s.id_user LEFT JOIN admin_kasir a ON a.id_admin_kasir=s.id_admin_kasir
	WHERE s.status='AKTIF' AND ($1=0 OR s.id_admin_kasir=$1) ORDER BY s.waktu_mulai DESC`, adminID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Shift, 0)
	for rows.Next() {
		var s Shift
		if err := rows.Scan(&s.ID, &s.UserID, &s.NamaKasir, &s.WaktuMulai, &s.ModalAwal, &s.Status, &s.AdminKasirID); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
func (r *Repository) ListRecentShifts(ctx context.Context, adminID, limit int) ([]Shift, error) {
	rows, err := r.DB.Query(ctx, `SELECT s.id_shift,s.id_user,COALESCE(a.nama_admin,u.username),s.waktu_mulai,s.modal_awal,s.waktu_selesai,s.uang_akhir_fisik,s.kas_seharusnya,s.selisih_kas,s.status,s.catatan_tutup,COALESCE(s.id_admin_kasir,0)
	FROM shift_kasir s JOIN users u ON u.id_user=s.id_user LEFT JOIN admin_kasir a ON a.id_admin_kasir=s.id_admin_kasir
	WHERE ($1=0 OR s.id_admin_kasir=$1) ORDER BY s.waktu_mulai DESC LIMIT $2`, adminID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Shift, 0)
	for rows.Next() {
		var s Shift
		if err := rows.Scan(&s.ID, &s.UserID, &s.NamaKasir, &s.WaktuMulai, &s.ModalAwal, &s.WaktuSelesai, &s.UangAkhirFisik, &s.KasSeharusnya, &s.SelisihKas, &s.Status, &s.CatatanTutup, &s.AdminKasirID); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
func (r *Repository) CloseShift(ctx context.Context, shiftID, userID, uangAkhir int, catatan string) error {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var modal int
	err = tx.QueryRow(ctx, `SELECT modal_awal FROM shift_kasir WHERE id_shift=$1 AND id_user=$2 AND status='AKTIF' FOR UPDATE`, shiftID, userID).Scan(&modal)
	if err != nil {
		return err
	}
	var tunai int64
	err = tx.QueryRow(ctx, `SELECT COALESCE(SUM(total_harga),0)::BIGINT FROM pesanan WHERE id_shift=$1 AND status_pesanan<>'DIBATALKAN' AND status_pembayaran='LUNAS' AND UPPER(metode_pembayaran) IN('TUNAI','CASH')`, shiftID).Scan(&tunai)
	if err != nil {
		return err
	}
	seharusnya := int64(modal) + tunai
	selisih := int64(uangAkhir) - seharusnya
	_, err = tx.Exec(ctx, `UPDATE shift_kasir SET status='SELESAI',waktu_selesai=NOW(),uang_akhir_fisik=$3,kas_seharusnya=$4,selisih_kas=$5,catatan_tutup=NULLIF($6,'') WHERE id_shift=$1 AND id_user=$2 AND status='AKTIF'`, shiftID, userID, uangAkhir, seharusnya, selisih, catatan)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
