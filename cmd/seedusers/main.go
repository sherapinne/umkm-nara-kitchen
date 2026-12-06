package main

import (
	"context"
	"log"

	"github.com/joho/godotenv"
	"github.com/nara/narakitchen/internal/db"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	_ = godotenv.Load()

	ctx := context.Background()

	pool, err := db.NewPostgres(ctx)
	if err != nil {
		log.Fatal("Gagal menghubungkan database:", err)
	}
	defer pool.Close()

	// Data akun internal yang disediakan pengelola.
	accounts := []struct {
		username string
		email    string
		password string
		role     string
	}{
		{
			username: "owner",
			email:    "owner@nara.id",
			password: "passwordowner",
			role:     "owner",
		},
		{
			username: "kasir",
			email:    "kasir@nara.id",
			password: "passwordkasir",
			role:     "kasir",
		},
	}

	for _, account := range accounts {
		hashedPassword, err := bcrypt.GenerateFromPassword(
			[]byte(account.password),
			bcrypt.DefaultCost,
		)
		if err != nil {
			log.Fatal("Gagal mengenkripsi password:", err)
		}

		query := `
		INSERT INTO users (username, email, password, role)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (username)
		DO UPDATE SET
			email = EXCLUDED.email,
			password = EXCLUDED.password,
			role = EXCLUDED.role
		`

		_, err = pool.Exec(
			ctx,
			query,
			account.username,
			account.email,
			string(hashedPassword),
			account.role,
		)

		if err != nil {
			log.Fatalf("Gagal membuat akun %s: %v", account.username, err)
		}

		// Memastikan password yang tersimpan cocok dengan password akun.
		var storedHash string

		err = pool.QueryRow(
			ctx,
			`SELECT password FROM users WHERE username = $1`,
			account.username,
		).Scan(&storedHash)

		if err != nil {
			log.Fatalf("Gagal memeriksa password %s: %v", account.username, err)
		}

		err = bcrypt.CompareHashAndPassword(
			[]byte(storedHash),
			[]byte(account.password),
		)

		if err != nil {
			log.Printf("VERIFIKASI PASSWORD %s: GAGAL", account.username)
		} else {
			log.Printf("VERIFIKASI PASSWORD %s: BERHASIL", account.username)
		}

		log.Printf("Proses akun %s selesai.", account.username)
	}

	log.Println("Seed akun internal selesai.")
}
