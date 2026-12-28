package main

import (
	"errors"
	"io/fs"
	"log"
	"os"

	"finly/backend/storage"
	"finly/backend/web"
	"github.com/comhendrik/appkit/auth"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Variables already set in the environment take precedence over .env.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("read .env: %v", err)
	}
	oidc, err := auth.NewClient(auth.ConfigFromEnv())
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
	server, err := web.NewServer(db, oidc)
	if err != nil {
		log.Fatalf("prepare server: %v", err)
	}
	router, err := server.Router()
	if err != nil {
		log.Fatalf("load templates: %v", err)
	}
	address := envOr("ADDR", ":"+envOr("PORT", "8080"))
	log.Printf("Finly listening on %s", address)
	if err := router.Run(address); err != nil {
		log.Fatalf("run server: %v", err)
	}
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
