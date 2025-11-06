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
	FileserverHits atomic.Int32
	JWTSecret      string
	Platform       Platform
	Queries        *database.Queries
}

type ChirpResponse struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt string    `json:"created_at"`
	UpdatedAt string    `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}
