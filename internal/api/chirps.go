package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"chirpy/internal/auth"
	"chirpy/internal/database"

	"github.com/google/uuid"
)

func (cfg *Config) GetChirp(w http.ResponseWriter, r *http.Request) {
	chirpID := r.PathValue("id")

	if chirpID == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error": "Chirp ID is required"}`))
		return
	}

	chirp, err := cfg.Queries.GetChirp(context.Background(), uuid.MustParse(chirpID))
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

	response := ChirpResponse{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt.Format(time.RFC3339),
		UpdatedAt: chirp.UpdatedAt.Format(time.RFC3339),
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (cfg *Config) GetAllChirps(w http.ResponseWriter, r *http.Request) {
	authorID := r.URL.Query().Get("author_id")
	sort := r.URL.Query().Get("sort")

	if sort != "" && sort != "asc" && sort != "desc" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error": "Invalid sort parameter"}`))
		return
	}

	var data []database.Chirp
	var err error

	if authorID != "" {
		data, err = cfg.Queries.GetAllChirpsByAuthorID(context.Background(), database.GetAllChirpsByAuthorIDParams{
			UserID:  uuid.MustParse(authorID),
			SortAsc: sort == "asc" || sort == "",
		})
	} else {
		data, err = cfg.Queries.GetAllChirps(context.Background(), sort == "asc" || sort == "")
	}

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "Something went wrong"}`))
		return
	}

	response := make([]ChirpResponse, len(data))
	for i := range data {
		response[i] = ChirpResponse{
			ID:        data[i].ID,
			CreatedAt: data[i].CreatedAt.Format(time.RFC3339),
			UpdatedAt: data[i].UpdatedAt.Format(time.RFC3339),
			Body:      data[i].Body,
			UserID:    data[i].UserID,
		}
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (cfg *Config) CreateChirp(w http.ResponseWriter, r *http.Request) {
	type requestBody struct {
		Body string `json:"body"`
	}

	tokenString, err := auth.GetBearerToken(r.Header)

	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error": "` + err.Error() + `"}`))
		return
	}

	userID, err := auth.ValidateJWT(tokenString, cfg.JWTSecret)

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

	chirp, err := cfg.Queries.CreateChirp(context.Background(), database.CreateChirpParams{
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
	fmt.Fprintf(w, `{"id": "%s", "created_at": "%s", "updated_at": "%s", "body": "%s", "user_id": "%s"}`, chirp.ID, chirp.CreatedAt.Format(time.RFC3339), chirp.UpdatedAt.Format(time.RFC3339), chirp.Body, chirp.UserID)
}

func (cfg *Config) DeleteChirp(w http.ResponseWriter, r *http.Request) {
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

	userID, err := auth.ValidateJWT(accessToken, cfg.JWTSecret)

	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error": "` + err.Error() + `"}`))
		return
	}

	chirp, err := cfg.Queries.GetChirp(r.Context(), uuid.MustParse(chirpID))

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

	err = cfg.Queries.DeleteChirpByID(r.Context(), uuid.MustParse(chirpID))

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "Something went wrong during chirp deletion"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusNoContent)
	fmt.Fprintf(w, `{"message": "Chirp deleted"}`)
}
