package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"chirpy/internal/auth"
	"chirpy/internal/database"

	"github.com/google/uuid"
)

func (cfg *Config) CreateUser(w http.ResponseWriter, r *http.Request) {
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

	user, err := cfg.Queries.CreateUser(r.Context(), database.CreateUserParams{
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

	response := UserResponse{
		ID:          user.ID,
		CreatedAt:   user.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   user.UpdatedAt.Format(time.RFC3339),
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed.Valid && user.IsChirpyRed.Bool,
	}

	json.NewEncoder(w).Encode(response)
}

func (cfg *Config) UpdateUser(w http.ResponseWriter, r *http.Request) {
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

	userID, err := auth.ValidateJWT(accessToken, cfg.JWTSecret)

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

	user, err := cfg.Queries.GetUserByID(r.Context(), userID)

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

	updatedUser, err := cfg.Queries.UpdateUserByID(r.Context(), database.UpdateUserByIDParams{
		ID:             userID,
		Email:          data.Email,
		HashedPassword: hashedPassword,
		UpdatedAt:      time.Now(),
	})

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "Something went wrong during user update"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	response := UserResponse{
		ID:          updatedUser.ID,
		CreatedAt:   updatedUser.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   updatedUser.UpdatedAt.Format(time.RFC3339),
		Email:       updatedUser.Email,
		IsChirpyRed: updatedUser.IsChirpyRed.Valid && updatedUser.IsChirpyRed.Bool,
	}

	json.NewEncoder(w).Encode(response)
}

func (cfg *Config) UpdateUserIsChirpyRed(w http.ResponseWriter, r *http.Request) {
	type requestBody struct {
		Event string `json:"event"`
		Data  struct {
			UserID string `json:"user_id"`
		} `json:"data"`
	}

	decoder := json.NewDecoder(r.Body)
	data := requestBody{}

	defer r.Body.Close()

	apiKey, err := auth.GetAPIKey(r.Header)

	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error": "Error during API key retrieval: ` + err.Error() + `"}`))
		return
	}

	if apiKey != cfg.PolkaWebhookSecret {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error": "Wrong API key provided"}`))
		return
	}

	if err := decoder.Decode(&data); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error": "Something went wrong during request body decoding"}`))
		return
	}

	if data.Event != "user.upgraded" {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	userID, err := uuid.Parse(data.Data.UserID)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error": "Something went wrong during user ID parsing"}`))
		return
	}

	err = cfg.Queries.UpdateUserIsChirpyRedByID(r.Context(), database.UpdateUserIsChirpyRedByIDParams{
		IsChirpyRed: sql.NullBool{Bool: true, Valid: true},
		ID:          userID,
	})

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error": "User not found"}`))
			return
		}

		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "Something went wrong during user is Chirpy Red update"}`))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
