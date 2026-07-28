package main

import (
	"context"
	"log"
	"os"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"

	"ecommerce-api/internal/config"
	"ecommerce-api/internal/database"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	email := getEnvOrDefault("ADMIN_EMAIL", "admin@tokomu.local")
	password := getEnvOrDefault("ADMIN_PASSWORD", "admin12345")
	name := getEnvOrDefault("ADMIN_NAME", "Admin Tokomu")

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("hash password admin: %v", err)
	}

	ctx := context.Background()
	_, err = db.ExecContext(ctx, `
		INSERT INTO users (email, password_hash, name, role)
		VALUES ($1, $2, $3, 'admin')
		ON CONFLICT (email) DO NOTHING
	`, email, passwordHash, name)
	if err != nil {
		log.Fatalf("seed admin: %v", err)
	}

	log.Printf("admin siap: email=%s", email)
}

func getEnvOrDefault(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
