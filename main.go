package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"chirpy/internal/auth"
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
	jwtSecret      string
	platform       platform
	queries        *database.Queries
}

type chirpResponse struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func convertToChirpResponse(chirp database.Chirp) chirpResponse {
	return chirpResponse{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	}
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
	fmt.Fprintf(w, `
		<html>
			<body>
				<h1>Welcome, Chirpy Admin</h1>
				<p>Chirpy has been visited %d times!</p>
			</body>
		</html>`, cfg.fileserverHits.Load())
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
		platform:  platform(os.Getenv("PLATFORM")),
		jwtSecret: os.Getenv("JWT_SECRET"),
		queries:   queries,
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

	mux.HandleFunc("GET /api/chirps/{id}", func(w http.ResponseWriter, r *http.Request) {
		chirpID := r.PathValue("id")

		if chirpID == "" {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error": "Chirp ID is required"}`))
			return
		}

		chirp, err := queries.GetChirp(context.Background(), uuid.MustParse(chirpID))
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				w.WriteHeader(http.StatusNotFound)
				w.Write([]byte(`{"error": "Chirp not found"}`))
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error": "Something went wrong"}`))
			return
		}

		response := convertToChirpResponse(chirp)

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	})

	mux.HandleFunc("GET /api/chirps", func(w http.ResponseWriter, r *http.Request) {
		data, err := queries.GetAllChirps(context.Background())

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error": "Something went wrong"}`))
			return
		}

		response := make([]chirpResponse, len(data))
		for i := range data {
			response[i] = convertToChirpResponse(data[i])
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	})

	mux.HandleFunc("POST /api/chirps", func(w http.ResponseWriter, r *http.Request) {
		type requestBody struct {
			Body string `json:"body"`
		}

		tokenString, err := auth.GetBearerToken(r.Header)

		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": "` + err.Error() + `"}`))
			return
		}

		userID, err := auth.ValidateJWT(tokenString, cfg.jwtSecret)

		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": "` + err.Error() + `"}`))
			return
		}

		decoder := json.NewDecoder(r.Body)

		defer r.Body.Close()

		data := requestBody{}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")

		if err := decoder.Decode(&data); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error": "Something went wrong"}`))
			return
		}

		symbolsNumber := utf8.RuneCountInString(data.Body)

		if symbolsNumber > 140 {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error": "Chirp is too long"}`))
			return
		}

		badWords := []string{"kerfuffle", "sharbert", "fornax"}
		wordsToBeReplaced := []string{}

		for _, word := range strings.Fields(data.Body) {
			for _, badWord := range badWords {
				if strings.Contains(strings.ToLower(word), badWord) {
					wordsToBeReplaced = append(wordsToBeReplaced, word)
				}
			}
		}

		for _, word := range wordsToBeReplaced {
			data.Body = strings.ReplaceAll(data.Body, word, "****")
		}

		chirp, err := queries.CreateChirp(context.Background(), database.CreateChirpParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Body:      data.Body,
			UserID:    userID,
		})

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error": "Something went wrong"}`))
			return
		}

		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, `{"id": "%s", "created_at": "%s", "updated_at": "%s", "body": "%s", "user_id": "%s"}`, chirp.ID, chirp.CreatedAt, chirp.UpdatedAt, chirp.Body, chirp.UserID)
	})

	mux.HandleFunc("POST /api/users", func(w http.ResponseWriter, r *http.Request) {
		type requestBody struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}

		decoder := json.NewDecoder(r.Body)
		data := requestBody{}

		defer r.Body.Close()

		if err := decoder.Decode(&data); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error": "Something went wrong"}`))
			return
		}

		hashedPassword, err := auth.HashPassword(data.Password)

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error": "Something went wrong"}`))
			return
		}

		user, err := queries.CreateUser(r.Context(), database.CreateUserParams{
			Email:          data.Email,
			ID:             uuid.New(),
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
			HashedPassword: hashedPassword,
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

	mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, r *http.Request) {
		type requestBody struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}

		decoder := json.NewDecoder(r.Body)
		data := requestBody{}

		defer r.Body.Close()

		if err := decoder.Decode(&data); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error": "Something went wrong"}`))
			return
		}

		user, err := queries.GetUserByEmail(r.Context(), data.Email)

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error": "Something went wrong"}`))
			return
		}

		valid, err := auth.CheckPasswordHash(data.Password, user.HashedPassword)

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error": "Something went wrong"}`))
			return
		}

		if !valid {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": "Invalid credentials"}`))
			return
		}

		accessToken, err := auth.MakeJWT(user.ID, cfg.jwtSecret)

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error": "Something went wrong"}`))
			return
		}

		refreshTokenString, err := auth.MakeRefreshToken()

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error": "Something went wrong"}`))
			return
		}

		_, err = queries.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Token:     refreshTokenString,
			UserID:    user.ID,
			ExpiresAt: time.Now().Add(time.Hour * 24 * 30),
		})

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error": "Something went wrong"}`))
			return
		}

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error": "Something went wrong"}`))
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"id": "%s", "created_at": "%s", "updated_at": "%s", "email": "%s", "token": "%s", "refresh_token": "%s"}`, user.ID, user.CreatedAt, user.UpdatedAt, user.Email, accessToken, refreshTokenString)
	})

	mux.HandleFunc("POST /api/refresh", func(w http.ResponseWriter, r *http.Request) {
		refreshTokenString, err := auth.GetBearerToken(r.Header)

		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": "` + err.Error() + `"}`))
			return
		}

		if refreshTokenString == "" {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": "Refresh token is required"}`))
			return
		}

		refreshToken, err := queries.GetRefreshTokenByToken(r.Context(), refreshTokenString)

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error": "Something went wrong"}`))
			return
		}

		if refreshToken.ExpiresAt.Before(time.Now()) {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": "Refresh token expired"}`))
			return
		}

		if refreshToken.RevokedAt.Valid {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": "Refresh token revoked"}`))
			return
		}

		userID, err := queries.GetUserFromRefreshToken(r.Context(), refreshTokenString)

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error": "Something went wrong"}`))
			return
		}

		accessToken, err := auth.MakeJWT(userID, cfg.jwtSecret)

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error": "Something went wrong"}`))
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"token": "%s"}`, accessToken)
	})

	mux.HandleFunc("POST /api/revoke", func(w http.ResponseWriter, r *http.Request) {
		refreshTokenString, err := auth.GetBearerToken(r.Header)

		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": "` + err.Error() + `"}`))
			return
		}

		if refreshTokenString == "" {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": "Refresh token is required"}`))
			return
		}

		_, err = queries.UpdateRefreshToken(r.Context(), database.UpdateRefreshTokenParams{
			RevokedAt: sql.NullTime{Time: time.Now(), Valid: true},
			UpdatedAt: time.Now(),
			Token:     refreshTokenString,
		})

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error": "Something went wrong during refresh token revocation"}`))
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusNoContent)
		fmt.Fprintf(w, `{"message": "Refresh token revoked"}`)
	})

	mux.HandleFunc("PUT /api/users", func(w http.ResponseWriter, r *http.Request) {
		type requestBody struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}

		decoder := json.NewDecoder(r.Body)
		data := requestBody{}

		defer r.Body.Close()

		accessToken, err := auth.GetBearerToken(r.Header)

		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": "` + err.Error() + `"}`))
			return
		}

		userID, err := auth.ValidateJWT(accessToken, cfg.jwtSecret)

		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": "` + err.Error() + `"}`))
			return
		}

		if err := decoder.Decode(&data); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error": "Something went wrong during user data decoding"}`))
			return
		}

		user, err := queries.GetUserByID(r.Context(), userID)

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error": "Something went wrong during user ID retrieval"}`))
			return
		}

		if user.ID != userID {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": "Unauthorized to update this user"}`))
			return
		}

		hashedPassword, err := auth.HashPassword(data.Password)

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error": "Something went wrong during password hashing"}`))
			return
		}

		user, err = queries.UpdateUser(r.Context(), database.UpdateUserParams{
			ID:             user.ID,
			Email:          data.Email,
			HashedPassword: hashedPassword,
		})

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error": "Something went wrong during user update"}`))
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"id": "%s", "created_at": "%s", "updated_at": "%s", "email": "%s"}`, user.ID, user.CreatedAt, user.UpdatedAt, user.Email)
	})

	mux.HandleFunc("DELETE /api/chirps/{chirpID}", func(w http.ResponseWriter, r *http.Request) {
		chirpID := r.PathValue("chirpID")

		if chirpID == "" {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error": "Chirp ID is required"}`))
			return
		}

		accessToken, err := auth.GetBearerToken(r.Header)

		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": "` + err.Error() + `"}`))
			return
		}

		userID, err := auth.ValidateJWT(accessToken, cfg.jwtSecret)

		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": "` + err.Error() + `"}`))
			return
		}

		chirp, err := queries.GetChirp(r.Context(), uuid.MustParse(chirpID))

		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				w.WriteHeader(http.StatusNotFound)
				w.Write([]byte(`{"error": "Chirp not found"}`))
				return
			}

			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error": "Something went wrong during chirp retrieval"}`))
			return
		}

		if chirp.UserID != userID {
			w.WriteHeader(http.StatusForbidden)
			w.Write([]byte(`{"error": "Unauthorized to delete this chirp"}`))
			return
		}

		err = queries.DeleteChirpByID(r.Context(), uuid.MustParse(chirpID))

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error": "Something went wrong during chirp deletion"}`))
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusNoContent)
		fmt.Fprintf(w, `{"message": "Chirp deleted"}`)
	})

	server := http.Server{
		Handler: mux,
		Addr:    ":8080",
	}

	server.ListenAndServe()
}
