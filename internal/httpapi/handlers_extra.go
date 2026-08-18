package httpapi

import (
	"net/http"
	"strconv"

	"campus-lost-found/internal/errs"
)

// handleDashboard returns the admin overview aggregation (admin-only).
func (a *API) handleDashboard(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}
	d, err := a.svc.Dashboard(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

// handleMyItems lists the requesting user's published records.
func (a *API) handleMyItems(w http.ResponseWriter, r *http.Request) {
	actor := actorFromHeader(r)
	if actor.ID == "anonymous" {
		writeError(w, errs.Unauthorized("authentication required"))
		return
	}
	page, pageSize := parseListParams(r)
	res, err := a.svc.MyItemsPaginated(r.Context(), actor.ID, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// handleMyClaims lists the requesting user's submitted claims.
func (a *API) handleMyClaims(w http.ResponseWriter, r *http.Request) {
	actor := actorFromHeader(r)
	if actor.ID == "anonymous" {
		writeError(w, errs.Unauthorized("authentication required"))
		return
	}
	page, pageSize := parseListParams(r)
	res, err := a.svc.MyClaimsPaginated(r.Context(), actor.ID, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// handleExportChangeLogs streams an item's audit trail as a CSV attachment.
func (a *API) handleExportChangeLogs(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	data, err := a.svc.ExportChangeLogsCSV(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	filename := "changelogs-" + strconv.FormatInt(id, 10) + "-" + nowRFC3339() + ".csv"
	writeAttachment(w, filename, data)
}
