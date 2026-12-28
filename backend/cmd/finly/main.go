package main

import (
	"errors"
	"io/fs"
	"log"
	"os"

	"finly/backend/auth"
	"finly/backend/storage"
	"finly/backend/web"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Variables already set in the environment take precedence over .env.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("read .env: %v", err)
	}
	secureCookie := os.Getenv("COOKIE_SECURE") != "false"
	oidc, err := auth.NewClient(auth.Config{
		Issuer:       os.Getenv("OIDC_ISSUER_URL"),
		ClientID:     os.Getenv("OIDC_CLIENT_ID"),
		ClientSecret: os.Getenv("OIDC_CLIENT_SECRET"),
		RedirectURI:  os.Getenv("OIDC_REDIRECT_URI"),
		SecureCookie: secureCookie,
	})
	if err != nil {
		log.Fatalf("configure Pocket ID: %v", err)
	}
	databasePath := envOr("DATABASE_PATH", "data/finly.db")
	db, err := storage.Open(databasePath)
	if err != nil {
		log.Fatalf("open database %s: %v", databasePath, err)
	}
	defer db.Close()

	gin.SetMode(gin.ReleaseMode)
	address := envOr("ADDR", ":"+envOr("PORT", "8080"))
	log.Printf("Finly listening on %s", address)
	if err := web.NewServer(db, oidc, secureCookie).Router().Run(address); err != nil {
		log.Fatalf("run server: %v", err)
	}
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
