package backend

import (
	"errors"
	"io/fs"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func Run() {
	// Variables already set in the environment take precedence over .env.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("read .env: %v", err)
	}
	secureCookie := os.Getenv("COOKIE_SECURE") != "false"
	oidc, err := oidcClientFromEnv(secureCookie)
	if err != nil {
		log.Fatalf("configure Pocket ID: %v", err)
	}
	databasePath := os.Getenv("DATABASE_PATH")
	if databasePath == "" {
		databasePath = "data/finly.db"
	}
	db, err := openDatabase(databasePath)
	if err != nil {
		log.Fatalf("open database %s: %v", databasePath, err)
	}
	defer db.Close()

	app := NewApp(db)
	app.secureCookie, app.oidc = secureCookie, oidc
	if err := app.load(); err != nil {
		log.Fatalf("load data: %v", err)
	}

	gin.SetMode(gin.ReleaseMode)
	server := app.router()

	address := os.Getenv("ADDR")
	if address == "" {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		address = ":" + port
	}

	log.Printf("Finly listening on %s", address)
	if err := server.Run(address); err != nil {
		log.Fatalf("run server: %v", err)
	}
}
