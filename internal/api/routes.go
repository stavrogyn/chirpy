package api

import (
	"net/http"

	"chirpy/internal/logger"
)

func (cfg *Config) RegisterRoutes(mux *http.ServeMux) {
	logger := logger.NewLogger()

	mux.Handle("/app/", http.StripPrefix("/app/", cfg.MiddlewareMetricsInc(http.FileServer(http.Dir(".")))))

	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	mux.HandleFunc("GET /admin/metrics", logger.LoggingMiddleware(cfg.GetMetrics))
	mux.HandleFunc("POST /admin/reset", logger.LoggingMiddleware(cfg.Reset))

	mux.HandleFunc("GET /api/chirps/{id}", logger.LoggingMiddleware(cfg.GetChirp))
	mux.HandleFunc("GET /api/chirps", logger.LoggingMiddleware(cfg.GetAllChirps))
	mux.HandleFunc("POST /api/chirps", logger.LoggingMiddleware(cfg.CreateChirp))
	mux.HandleFunc("DELETE /api/chirps/{chirpID}", logger.LoggingMiddleware(cfg.DeleteChirp))

	mux.HandleFunc("POST /api/users", logger.LoggingMiddleware(cfg.CreateUser))
	mux.HandleFunc("PUT /api/users", logger.LoggingMiddleware(cfg.UpdateUser))
	mux.HandleFunc("POST /api/polka/webhooks", logger.LoggingMiddleware(cfg.UpdateUserIsChirpyRed))

	mux.HandleFunc("POST /api/login", logger.LoggingMiddleware(cfg.Login))
	mux.HandleFunc("POST /api/refresh", logger.LoggingMiddleware(cfg.RefreshToken))
	mux.HandleFunc("POST /api/revoke", logger.LoggingMiddleware(cfg.RevokeToken))

}
