package api

import (
	"sync/atomic"

	"chirpy/internal/database"

	"github.com/google/uuid"
)

type Platform string

const (
	PlatformDevelopment Platform = "development"
	PlatformProduction  Platform = "production"
)

type Config struct {
	FileserverHits     atomic.Int32
	JWTSecret          string
	Platform           Platform
	Queries            *database.Queries
	PolkaWebhookSecret string
}

type ChirpResponse struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt string    `json:"created_at"`
	UpdatedAt string    `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

type UserResponse struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    string    `json:"created_at"`
	UpdatedAt    string    `json:"updated_at"`
	Email        string    `json:"email"`
	IsChirpyRed  bool      `json:"is_chirpy_red"`
	Token        string    `json:"token,omitempty"`
	RefreshToken string    `json:"refresh_token,omitempty"`
}
