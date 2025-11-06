package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"

	"github.com/joho/godotenv"

	"github.com/AsryanAA/wallet_service/internal/api"
	"github.com/AsryanAA/wallet_service/internal/repository"
	"github.com/AsryanAA/wallet_service/internal/service"
)

func main() {
	var err error

	// load env
	_ = godotenv.Load("config/.env")

	dsn := os.Getenv("DATABASE_URL")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	var db *sql.DB
	if db, err = sql.Open("postgres", dsn); err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer func(db *sql.DB) {
		if err = db.Close(); err != nil {
			log.Fatalf("db close: %v", err)
		}
	}(db)

	if err = db.Ping(); err != nil {
		log.Fatalf("db ping: %v", err)
	}

	repo := repository.New(db)
	srv := service.NewWalletService(repo)
	h := api.NewHandler(srv)

	addr := fmt.Sprintf(":%s", port)
	log.Printf("listening %s", addr)

	log.Fatal(http.ListenAndServe(addr, h.Routes()))
}
