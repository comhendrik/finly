package backend

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"log"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func Run() {
	// Variables already set in the environment take precedence over .env.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) { log.Fatalf("read .env: %v", err) }
	secureCookie := os.Getenv("COOKIE_SECURE") != "false"
	oidc, err := oidcClientFromEnv(secureCookie)
	if err != nil { log.Fatalf("configure Pocket ID: %v", err) }
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" { log.Fatal("DATABASE_URL is required") }
	db, err := sql.Open("pgx", databaseURL)
	if err != nil { log.Fatalf("open PostgreSQL: %v", err) }
	defer db.Close()
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	for attempt := 0; ; attempt++ {
		err := db.PingContext(ctx)
		if err == nil { break }
		if ctx.Err() != nil { log.Fatalf("connect to PostgreSQL: %v", err) }
		if attempt%10 == 0 { log.Printf("waiting for PostgreSQL, is the database running? %v", err) }
		time.Sleep(time.Second)
	}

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
		if port == "" { port = "8080" }
		address = ":" + port
	}

	log.Printf("Finly listening on %s", address)
	if err := server.Run(address); err != nil {
		log.Fatalf("run server: %v", err)
	}
}
