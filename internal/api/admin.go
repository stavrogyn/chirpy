package api

import (
	"net/http"
)

func (cfg *Config) Reset(w http.ResponseWriter, r *http.Request) {
	cfg.FileserverHits.Store(0)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	if cfg.Platform == PlatformProduction {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("Forbidden"))
		return
	}

	if err := cfg.Queries.DeleteAllUsers(r.Context()); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error deleting users"))
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Hits reset to 0"))
}
