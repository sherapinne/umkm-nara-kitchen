package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("email atau password salah")
	ErrInvalidRole        = errors.New("role pengguna tidak valid")
)

type Service struct {
	Repo *Repository
}

type LoginResult struct {
	User      *User
	Token     string
	ExpiresAt time.Time
}

// Login memvalidasi akun dan membuat session baru.
func (s *Service) Login(
	ctx context.Context,
	email string,
	password string,
) (*LoginResult, error) {

	// Mengambil data pengguna berdasarkan email.
	user, err := s.Repo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	// Memeriksa password menggunakan bcrypt.
	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(password),
	)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	// Memastikan role sesuai dengan ketentuan database.
	switch user.Role {
	case "pelanggan", "kasir", "owner", "produksi":
	default:
		return nil, ErrInvalidRole
	}

	// Membuat token session acak.
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, err
	}

	token := base64.RawURLEncoding.EncodeToString(tokenBytes)

	// Token asli tidak disimpan di database.
	tokenHash := HashToken(token)

	// Session berlaku selama 24 jam.
	expiresAt := time.Now().Add(24 * time.Hour)

	err = s.Repo.CreateSession(
		ctx,
		user.ID,
		tokenHash,
		expiresAt,
	)
	if err != nil {
		return nil, err
	}

	// Jangan mengirim hash password ke handler.
	user.Password = ""

	return &LoginResult{
		User:      user,
		Token:     token,
		ExpiresAt: expiresAt,
	}, nil
}

// Logout menghapus session dari database.
func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}

	tokenHash := HashToken(token)

	return s.Repo.DeleteSession(ctx, tokenHash)
}

// Memeriksa apakah token session masih aktif.
func (s *Service) ValidateSession(
	ctx context.Context,
	token string,
) (*Session, error) {
	if token == "" {
		return nil, ErrInvalidCredentials
	}

	tokenHash := HashToken(token)

	session, err := s.Repo.GetSession(ctx, tokenHash)
	if err != nil {
		return nil, err
	}

	return session, nil
}

func (s *Service) Register(
	ctx context.Context,
	username string,
	email string,
	noHP string,
	password string,
) error {
	username = strings.TrimSpace(username)
	email = strings.TrimSpace(email)
	noHP = strings.TrimSpace(noHP)

	if username == "" || email == "" || password == "" {
		return errors.New("semua data wajib diisi")
	}

	if len(password) < 8 {
		return errors.New("password minimal 8 karakter")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return err
	}

	return s.Repo.CreateUser(
		ctx,
		username,
		email,
		noHP,
		string(hashedPassword),
		"pelanggan",
	)
}
