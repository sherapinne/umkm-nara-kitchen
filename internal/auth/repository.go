package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	DB *pgxpool.Pool
}

type User struct {
	ID       int
	Username string
	Email    string
	NoHP     string
	Password string
	Role     string
}

type Session struct {
	ID        int
	UserID    int
	ExpiresAt time.Time
}

// Mengambil pengguna berdasarkan email.
func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	var user User

	query := `
		SELECT id_user, username, email, COALESCE(no_hp, ''), password, role
		FROM users
		WHERE LOWER(email) = LOWER($1)
	`

	err := r.DB.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.NoHP,
		&user.Password,
		&user.Role,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

// Membuat hash SHA-256 dari token session.
func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

// Menyimpan session baru.
func (r *Repository) CreateSession(
	ctx context.Context,
	userID int,
	tokenHash string,
	expiresAt time.Time,
) error {
	query := `
		INSERT INTO sessions (id_user, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`

	_, err := r.DB.Exec(ctx, query, userID, tokenHash, expiresAt)
	return err
}

// Mengambil session berdasarkan hash token.
func (r *Repository) GetSession(ctx context.Context, tokenHash string) (*Session, error) {
	var session Session

	query := `
		SELECT id_session, id_user, expires_at
		FROM sessions
		WHERE token_hash = $1
		  AND expires_at > NOW()
	`

	err := r.DB.QueryRow(ctx, query, tokenHash).Scan(
		&session.ID,
		&session.UserID,
		&session.ExpiresAt,
	)

	if err != nil {
		return nil, err
	}

	return &session, nil
}

// Menghapus session ketika pengguna logout.
func (r *Repository) DeleteSession(ctx context.Context, tokenHash string) error {
	query := `
		DELETE FROM sessions
		WHERE token_hash = $1
	`

	_, err := r.DB.Exec(ctx, query, tokenHash)
	return err
}

// Membantu membedakan session yang tidak ditemukan.
func IsNotFound(err error) bool {
	return err == pgx.ErrNoRows
}

func (r *Repository) CreateUser(
	ctx context.Context,
	username string,
	email string,
	noHP string,
	password string,
	role string,
) error {
	query := `
        INSERT INTO users (username, email, no_hp, password, role)
        VALUES ($1, $2, $3, $4, $5)
    `

	_, err := r.DB.Exec(ctx, query, username, email, noHP, password, role)
	return err
}

func (r *Repository) GetUserByID(ctx context.Context, id int) (*User, error) {
	var user User

	query := `
		SELECT id_user, username, email, COALESCE(no_hp, ''), password, role
		FROM users
		WHERE id_user = $1
	`

	err := r.DB.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.NoHP,
		&user.Password,
		&user.Role,
	)

	if err != nil {
		return nil, err
	}

	user.Password = ""
	return &user, nil
}
