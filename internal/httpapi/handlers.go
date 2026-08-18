package httpapi

import (
	"net/http"
	"strconv"

	"campus-lost-found/internal/errs"
	"campus-lost-found/internal/model"
	"campus-lost-found/internal/store"
)

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, errs.InvalidInput("invalid id"))
		return 0, false
	}
	return id, true
}

func (a *API) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) handleCreateItem(w http.ResponseWriter, r *http.Request) {
	var in model.CreateItemInput
	if !decodeJSON(w, r, &in) {
		return
	}
	actor := actorFromHeader(r)
	it, logs, err := a.svc.CreateItem(r.Context(), in, actor)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"item": it, "changelogs": logs})
}

func (a *API) handleListItems(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, err := strconv.Atoi(q.Get("page"))
	if err != nil || page < 1 {
		page = 1
	}
	pageSize, err := strconv.Atoi(q.Get("page_size"))
	if err != nil || pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 || page < 1 {
		writeError(w, errs.InvalidInput("invalid pagination"))
		return
	}
	f := store.ItemFilter{
		ItemType: q.Get("type"),
		Category: q.Get("category"),
		Keyword:  q.Get("keyword"),
		Status:   q.Get("status"),
		Page:     page,
		PageSize: pageSize,
	}
	res, err := a.svc.ListItems(r.Context(), f, actorFromHeader(r).Role)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) handleGetItem(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	it, err := a.svc.GetItem(r.Context(), id, actorFromHeader(r).Role)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, it)
}

func (a *API) handleCreateClaim(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in model.CreateClaimInput
	if !decodeJSON(w, r, &in) {
		return
	}
	c, err := a.svc.CreateClaim(r.Context(), id, in, actorFromHeader(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (a *API) handleListClaims(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	claims, err := a.svc.ListClaims(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"claims": claims})
}

func (a *API) handleReviewClaim(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Action string `json:"action"`
		Note   string `json:"note"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	cl, it, err := a.svc.ReviewClaim(r.Context(), id, in.Action, in.Note, actorFromHeader(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"claim": cl, "item": it})
}

func (a *API) handleItemStatus(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	it, err := a.svc.UpdateItemStatus(r.Context(), id, in.Status, in.Reason, actorFromHeader(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, it)
}

func (a *API) handleListChangeLogs(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	logs, err := a.svc.ListChangeLogs(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"changelogs": logs})
}
