package httpapi

import (
	"encoding/json"
	"net/http"

	"campus-lost-found/internal/errs"
	"campus-lost-found/internal/service"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, err error) {
	if e, ok := err.(*errs.Error); ok {
		status := e.Status
		if status == 0 {
			status = http.StatusInternalServerError
		}
		writeJSON(w, status, e)
		return
	}
	writeJSON(w, http.StatusInternalServerError, errs.Internal(err))
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if ct := r.Header.Get("Content-Type"); ct != "" && ct != "application/json" {
		writeError(w, errs.InvalidInput("content-type must be application/json"))
		return false
	}
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeError(w, errs.InvalidInput("invalid JSON body"))
		return false
	}
	return true
}

// API wraps the service and exposes HTTP handlers.
type API struct {
	svc  *service.Service
	auth *service.AuthService
}

func New(svc *service.Service) *API {
	return &API{svc: svc, auth: service.NewAuthService(svc.Store())}
}

// Router builds the full http.Handler with middleware and routes.
func (a *API) Router() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", a.handleHealth)
	mux.HandleFunc("POST /api/v1/items", a.handleCreateItem)
	mux.HandleFunc("GET /api/v1/items", a.handleListItems)
	mux.HandleFunc("GET /api/v1/items/{id}", a.handleGetItem)
	mux.HandleFunc("POST /api/v1/items/{id}/claims", a.handleCreateClaim)
	mux.HandleFunc("GET /api/v1/items/{id}/claims", a.handleListClaims)
	mux.HandleFunc("POST /api/v1/claims/{id}/review", a.handleReviewClaim)
	mux.HandleFunc("POST /api/v1/items/{id}/status", a.handleItemStatus)
	mux.HandleFunc("GET /api/v1/items/{id}/changelogs", a.handleListChangeLogs)
	mux.HandleFunc("GET /api/v1/items/{id}/changelogs/export", a.handleExportChangeLogs)
	mux.HandleFunc("GET /api/v1/my/items", a.handleMyItems)
	mux.HandleFunc("GET /api/v1/my/claims", a.handleMyClaims)
	mux.HandleFunc("GET /api/v1/admin/stats", a.handleDashboard)
	mux.HandleFunc("POST /api/v1/items/{id}/images", a.handleUploadImage)
	mux.HandleFunc("GET /api/v1/items/{id}/images", a.handleListImages)
	mux.HandleFunc("GET /api/v1/images/{id}", a.handleServeImage)
	mux.HandleFunc("POST /api/v1/register", a.handleRegister)
	mux.HandleFunc("POST /api/v1/login", a.handleLogin)

	return recoverMiddleware(logMiddleware(corsMiddleware(rateLimitMiddleware(mux))))
}
