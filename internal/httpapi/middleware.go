package httpapi

import (
	"log"
	"net/http"
	"time"

	"campus-lost-found/internal/errs"
	"campus-lost-found/internal/model"
)

func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic: %v", rec)
				writeJSON(w, http.StatusInternalServerError, map[string]any{
					"code": "INTERNAL_ERROR", "message": "internal server error",
				})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type,X-User-Id,X-User-Role")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// actorFromHeader extracts the acting identity, defaulting to anonymous user.
func actorFromHeader(r *http.Request) model.Actor {
	or := func(key, def string) string {
		if v := r.Header.Get(key); v != "" {
			return v
		}
		return def
	}
	return model.Actor{
		ID:   or("X-User-Id", "anonymous"),
		Name: or("X-User-Name", "anonymous"),
		Role: or("X-User-Role", model.RoleUser),
	}
}

// requireAdmin rejects non-admin actors with 401/403 semantics.
func requireAdmin(w http.ResponseWriter, r *http.Request) (model.Actor, bool) {
	a := actorFromHeader(r)
	if a.ID == "anonymous" {
		writeError(w, errs.Unauthorized("authentication required"))
		return a, false
	}
	if a.Role != model.RoleAdmin {
		writeError(w, errs.Forbidden("admin role required"))
		return a, false
	}
	return a, true
}
