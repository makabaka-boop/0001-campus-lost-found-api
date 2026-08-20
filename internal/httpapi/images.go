package httpapi

import (
	"context"
	"io"
	"net/http"
	"strconv"

	"campus-lost-found/internal/errs"
	"campus-lost-found/internal/service"
)

// serviceMaxImageBytes exposes the service-layer upload size limit to handlers.
func serviceMaxImageBytes() int64 {
	return service.MaxImageBytes()
}

// handleUploadImage accepts a multipart image upload for an item.
func (a *API) handleUploadImage(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := r.ParseMultipartForm(serviceMaxImageBytes()); err != nil {
		writeError(w, errs.InvalidInput("invalid multipart form"))
		return
	}
	file, header, err := r.FormFile("image")
	if err != nil {
		writeError(w, errs.InvalidInput("image field required"))
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, serviceMaxImageBytes()+1))
	if err != nil {
		writeError(w, err)
		return
	}
	img, err := a.svc.SaveImage(context.Background(), id, header.Filename, data)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, img)
}

// handleListImages returns image metadata for an item.
func (a *API) handleListImages(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	images, err := a.svc.ListImages(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"images": images})
}

// handleServeImage streams a stored image back to the client.
func (a *API) handleServeImage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, errs.InvalidInput("invalid image id"))
		return
	}
	img, rc, err := a.svc.OpenImage(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	defer rc.Close()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(img.Bytes, 10))
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, rc)
}
