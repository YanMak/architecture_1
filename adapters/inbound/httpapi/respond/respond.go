package respond

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
)

// JSON: выставляет Content-Type и X-Request-ID
func JSON(w http.ResponseWriter, r *http.Request, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	if rid := middleware.GetReqID(r.Context()); rid != "" {
		w.Header().Set("X-Request-ID", rid)
	}
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// NoContent: только статус + X-Request-ID
func NoContent(w http.ResponseWriter, r *http.Request) {
	if rid := middleware.GetReqID(r.Context()); rid != "" {
		w.Header().Set("X-Request-ID", rid)
	}
	w.WriteHeader(http.StatusNoContent)
}
