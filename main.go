package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"database/sql"

	"chirpy/internal/database"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type platform string

const (
	platformDevelopment platform = "development"
	platformProduction  platform = "production"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	platform       platform
	queries        *database.Queries
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) getMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf(`
	<html>
		<body>
			<h1>Welcome, Chirpy Admin</h1>
			<p>Chirpy has been visited %d times!</p>
		</body>
	</html>`, cfg.fileserverHits.Load())))
}

func (cfg *apiConfig) reset(w http.ResponseWriter, r *http.Request) {
	cfg.fileserverHits.Store(0)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	if cfg.platform == platformProduction {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("Forbidden"))
		return
	}

	if err := cfg.queries.DeleteAllUsers(r.Context()); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error deleting users"))
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Hits reset to 0"))
}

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

	cfg := apiConfig{
		platform: platform(os.Getenv("PLATFORM")),
		queries:  queries,
	}

	mux.Handle("/app/", http.StripPrefix("/app/", cfg.middlewareMetricsInc(http.FileServer(http.Dir(".")))))

	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	mux.HandleFunc("GET /admin/metrics", cfg.getMetrics)
	mux.HandleFunc("POST /admin/reset", func(w http.ResponseWriter, r *http.Request) {
		queries.DeleteAllUsers(r.Context())
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("All users deleted"))
	})

	mux.HandleFunc("POST /api/validate_chirp", func(w http.ResponseWriter, r *http.Request) {
		type requestBody struct {
			Body string `json:"body"`
		}

		decoder := json.NewDecoder(r.Body)

		defer r.Body.Close()

		req := requestBody{}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")

		if err := decoder.Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error": "Something went wrong"}`))
			return
		}

		symbolsNumber := utf8.RuneCountInString(req.Body)

		if symbolsNumber > 140 {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error": "Chirp is too long"}`))
			return
		}

		badWords := []string{"kerfuffle", "sharbert", "fornax"}
		wordsToBeReplaced := []string{}

		for _, word := range strings.Fields(req.Body) {
			for _, badWord := range badWords {
				if strings.Contains(strings.ToLower(word), badWord) {
					wordsToBeReplaced = append(wordsToBeReplaced, word)
				}
			}
		}

		for _, word := range wordsToBeReplaced {
			req.Body = strings.ReplaceAll(req.Body, word, "****")
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(fmt.Sprintf(`{"cleaned_body": "%s"}`, req.Body)))
	})

	mux.HandleFunc("POST /api/users", func(w http.ResponseWriter, r *http.Request) {
		type requestBody struct {
			Email string `json:"email"`
		}

		decoder := json.NewDecoder(r.Body)
		req := requestBody{}

		defer r.Body.Close()

		if err := decoder.Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error": "Something went wrong"}`))
			return
		}

		user, err := queries.CreateUser(r.Context(), database.CreateUserParams{
			Email:     req.Email,
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		})

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error": "Something went wrong"}`))
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, `{"id": "%s", "created_at": "%s", "updated_at": "%s", "email": "%s"}`, user.ID, user.CreatedAt, user.UpdatedAt, user.Email)
	})

	server := http.Server{
		Handler: mux,
		Addr:    ":8080",
	}

	server.ListenAndServe()
}
