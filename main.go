package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	apiConfig "chirpy/internal/api"
	"chirpy/internal/database"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	db, err := sql.Open("postgres", os.Getenv("DB_URL"))
	if err != nil {
		log.Fatal("Error opening database: ", err)
	}
	defer db.Close()

	queries := database.New(db)

	mux := http.NewServeMux()

	cfg := apiConfig.Config{
		Platform:           apiConfig.Platform(os.Getenv("PLATFORM")),
		JWTSecret:          os.Getenv("JWT_SECRET"),
		Queries:            queries,
		PolkaWebhookSecret: os.Getenv("POLKA_WEBHOOK_SECRET"),
	}

	cfg.RegisterRoutes(mux)

	server := http.Server{
		Handler: mux,
		Addr:    ":8080",
	}

	log.Println("--------------------------------")
	log.Println("Server starting on :8080")
	log.Println("--------------------------------")
	server.ListenAndServe()
}
