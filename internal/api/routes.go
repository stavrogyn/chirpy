package api

import (
	"net/http"
)

func (cfg *Config) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("/app/", http.StripPrefix("/app/", cfg.MiddlewareMetricsInc(http.FileServer(http.Dir(".")))))

	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	mux.HandleFunc("GET /admin/metrics", cfg.GetMetrics)
	mux.HandleFunc("POST /admin/reset", cfg.Reset)

	mux.HandleFunc("GET /api/chirps/{id}", cfg.GetChirp)
	mux.HandleFunc("GET /api/chirps", cfg.GetAllChirps)
	mux.HandleFunc("POST /api/chirps", cfg.CreateChirp)
	mux.HandleFunc("DELETE /api/chirps/{chirpID}", cfg.DeleteChirp)

	mux.HandleFunc("POST /api/users", cfg.CreateUser)
	mux.HandleFunc("PUT /api/users", cfg.UpdateUser)
	mux.HandleFunc("POST /api/polka/webhooks", cfg.UpdateUserIsChirpyRed)

	mux.HandleFunc("POST /api/login", cfg.Login)
	mux.HandleFunc("POST /api/refresh", cfg.RefreshToken)
	mux.HandleFunc("POST /api/revoke", cfg.RevokeToken)

}
